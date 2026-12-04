package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ImageResult struct {
	Index   int     `json:"i"`
	OK      bool    `json:"ok"`
	Width   int     `json:"width,omitempty"`
	Height  int     `json:"height,omitempty"`
	Ratio   float64 `json:"ratio,omitempty"`
	MIME    string  `json:"mime,omitempty"`
	Format  string  `json:"format,omitempty"`
	Bytes   int64   `json:"bytes,omitempty"`
	Code    string  `json:"code,omitempty"`
	Message string  `json:"message,omitempty"`
	Cached  bool    `json:"cached,omitempty"`
}

type Verifier struct {
	cfg    Config
	cache  *resultCache
	client *http.Client
	sem    chan struct{}
}

func NewVerifier(cfg Config) *Verifier {
	dialer := &net.Dialer{Timeout: cfg.ConnectTimeout, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   8,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   cfg.ConnectTimeout,
		ResponseHeaderTimeout: cfg.RequestTimeout,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
	}
	client := &http.Client{Transport: transport, Timeout: cfg.RequestTimeout}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Verifier{cfg: cfg, cache: newResultCache(cfg.CacheEntries, cfg.CacheTTL), client: client, sem: make(chan struct{}, cfg.Concurrency)}
}

func (v *Verifier) VerifyAll(ctx context.Context, urls []string) []ImageResult {
	results := make([]ImageResult, len(urls))
	var wg sync.WaitGroup
	for index, raw := range urls {
		index, raw := index, raw
		wg.Add(1)
		go func() {
			defer wg.Done()
			result := v.Verify(ctx, raw)
			result.Index = index
			results[index] = result
		}()
	}
	wg.Wait()
	return results
}

func (v *Verifier) Verify(ctx context.Context, raw string) ImageResult {
	parsed, err := validateURL(raw, v.cfg)
	if err != nil {
		return failure("image.url_invalid", err.Error())
	}
	cacheKey := cacheKey(parsed)
	if cached, ok := v.cache.get(cacheKey); ok {
		cached.Cached = true
		return cached
	}
	select {
	case v.sem <- struct{}{}:
		defer func() { <-v.sem }()
	case <-ctx.Done():
		return failure("image.timeout", "verification timed out")
	}
	return v.check(ctx, parsed, cacheKey)
}

func (v *Verifier) check(ctx context.Context, parsed *url.URL, baseKey string) ImageResult {
	ips, err := resolvePublicIPs(ctx, net.DefaultResolver, parsed.Hostname(), v.cfg.AllowPrivateIPs)
	if err != nil {
		return failure("image.unreachable", err.Error())
	}
	header, size, err := v.fetchHeader(ctx, parsed, ips)
	if err != nil {
		return failureForFetch(err)
	}
	info, err := decodeImageConfig(header)
	if err != nil {
		if errors.Is(err, errUnsupportedImage) {
			return failure("image.type", "unsupported image format")
		}
		return failure("image.unreadable", err.Error())
	}
	if size > 0 && size > v.cfg.MaxBytes {
		return failure("image.too_large", fmt.Sprintf("image is %d bytes, above %d", size, v.cfg.MaxBytes))
	}
	if size <= 0 {
		return failure("image.size_unknown", "image size cannot be determined")
	}
	result := v.evaluate(info.Width, info.Height, size)
	if !result.OK {
		return result
	}
	result.MIME = info.MIME
	result.Format = info.Format
	v.cache.put(baseKey, result)
	return result
}

func (v *Verifier) evaluate(width, height int, size int64) ImageResult {
	if size > 0 && size > v.cfg.MaxBytes {
		return failure("image.too_large", fmt.Sprintf("image is %d bytes, above %d", size, v.cfg.MaxBytes))
	}
	if width < v.cfg.MinWidth {
		return failure("image.width", fmt.Sprintf("width %d is below the minimum %d", width, v.cfg.MinWidth))
	}
	if width > v.cfg.MaxWidth {
		return failure("image.width", fmt.Sprintf("width %d is above the maximum %d", width, v.cfg.MaxWidth))
	}
	if height < v.cfg.MinHeight {
		return failure("image.height", fmt.Sprintf("height %d is below the minimum %d", height, v.cfg.MinHeight))
	}
	if height > v.cfg.MaxHeight {
		return failure("image.height", fmt.Sprintf("height %d is above the maximum %d", height, v.cfg.MaxHeight))
	}
	ratio := float64(width) / float64(height)
	if ratio < v.cfg.MinRatio {
		return failure("image.aspect_ratio", fmt.Sprintf("aspect ratio %.3f is below the minimum %.2f", ratio, v.cfg.MinRatio))
	}
	if ratio > v.cfg.MaxRatio {
		return failure("image.aspect_ratio", fmt.Sprintf("aspect ratio %.3f is above the maximum %.2f", ratio, v.cfg.MaxRatio))
	}
	return ImageResult{OK: true, Width: width, Height: height, Ratio: ratio, Bytes: size}
}

func (v *Verifier) fetchHeader(ctx context.Context, parsed *url.URL, ips []net.IP) ([]byte, int64, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, 0, errors.New("url is invalid")
	}
	request.Header.Set("Range", "bytes=0-"+strconv.FormatInt(v.cfg.HeaderBytes-1, 10))
	request.Header.Set("Accept", "image/jpeg,image/png,image/webp,image/gif,image/bmp")
	request.Header.Set("User-Agent", "seedance-image-verifier/1.0")
	transport := v.client.Transport.(*http.Transport).Clone()
	transport.DialContext = func(dialCtx context.Context, network, address string) (net.Conn, error) {
		var lastErr error
		for _, ip := range ips {
			dialer := &net.Dialer{Timeout: v.cfg.ConnectTimeout}
			conn, err := dialer.DialContext(dialCtx, network, hostPortFor(parsed, ip))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		if lastErr == nil {
			lastErr = errors.New("no address")
		}
		return nil, lastErr
	}
	client := &http.Client{Transport: transport, Timeout: v.cfg.RequestTimeout}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	defer transport.CloseIdleConnections()
	response, err := client.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return nil, 0, ctx.Err()
		}
		return nil, 0, errors.New("image cannot be downloaded")
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 && response.StatusCode < 400 {
		return nil, 0, errors.New("image redirect is not allowed")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, 0, fmt.Errorf("image returned HTTP %d", response.StatusCode)
	}
	size := response.ContentLength
	if response.StatusCode == http.StatusPartialContent {
		size = parseContentRangeTotal(response.Header.Get("Content-Range"))
	}
	header, err := readLimited(response.Body, v.cfg.HeaderBytes)
	if err != nil {
		return nil, 0, errors.New("image cannot be read")
	}
	return header, size, nil
}

func failureForFetch(err error) ImageResult {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return failure("image.timeout", "verification timed out")
	}
	message := err.Error()
	code := "image.unreachable"
	if strings.Contains(message, "redirect") {
		code = "image.redirect"
	}
	return failure(code, message)
}

func failure(code, message string) ImageResult {
	return ImageResult{OK: false, Code: code, Message: message}
}

func parseContentRangeTotal(value string) int64 {
	index := strings.LastIndexByte(value, '/')
	if index < 0 {
		return 0
	}
	total, err := strconv.ParseInt(strings.TrimSpace(value[index+1:]), 10, 64)
	if err != nil || total < 0 {
		return 0
	}
	return total
}

func cacheKey(parsed *url.URL) string {
	sum := sha256.Sum256([]byte(parsed.String()))
	return hex.EncodeToString(sum[:])
}
