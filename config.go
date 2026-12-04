package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Listen           string
	VerifyKey        string
	AllowedHosts     map[string]struct{}
	MinWidth         int
	MinHeight        int
	MaxWidth         int
	MaxHeight        int
	MinRatio         float64
	MaxRatio         float64
	MaxBytes         int64
	HeaderBytes      int64
	MaxURLs          int
	Concurrency      int
	RequestTimeout   time.Duration
	ConnectTimeout   time.Duration
	AllowPrivateIPs  bool
	CacheTTL         time.Duration
	CacheEntries     int
}

func LoadConfig(getenv func(string) string) (Config, error) {
	cfg := Config{
		Listen:           env(getenv, "LISTEN", "127.0.0.1:8787"),
		VerifyKey:        getenv("VERIFY_KEY"),
		MinWidth:         300,
		MinHeight:        300,
		MaxWidth:         6000,
		MaxHeight:        6000,
		MinRatio:         0.39,
		MaxRatio:         2.50,
		MaxBytes:         30 << 20,
		HeaderBytes:      256 << 10,
		MaxURLs:          30,
		Concurrency:      8,
		RequestTimeout:   8 * time.Second,
		ConnectTimeout:   3 * time.Second,
		AllowPrivateIPs:  false,
		CacheTTL:         5 * time.Minute,
		CacheEntries:     4096,
	}
	if cfg.VerifyKey == "" {
		return Config{}, errors.New("VERIFY_KEY is required")
	}
	var err error
	if cfg.MinWidth, err = envInt(getenv, "MIN_WIDTH", cfg.MinWidth, 0, 1<<20); err != nil {
		return Config{}, err
	}
	if cfg.MinHeight, err = envInt(getenv, "MIN_HEIGHT", cfg.MinHeight, 0, 1<<20); err != nil {
		return Config{}, err
	}
	if cfg.MaxWidth, err = envInt(getenv, "MAX_WIDTH", cfg.MaxWidth, 1, 1<<20); err != nil {
		return Config{}, err
	}
	if cfg.MaxHeight, err = envInt(getenv, "MAX_HEIGHT", cfg.MaxHeight, 1, 1<<20); err != nil {
		return Config{}, err
	}
	if cfg.MaxURLs, err = envInt(getenv, "MAX_URLS", cfg.MaxURLs, 1, 100); err != nil {
		return Config{}, err
	}
	if cfg.Concurrency, err = envInt(getenv, "CONCURRENCY", cfg.Concurrency, 1, 64); err != nil {
		return Config{}, err
	}
	if cfg.CacheEntries, err = envInt(getenv, "CACHE_ENTRIES", cfg.CacheEntries, 0, 1<<20); err != nil {
		return Config{}, err
	}
	if cfg.MaxBytes, err = envBytes(getenv, "MAX_BYTES", cfg.MaxBytes); err != nil {
		return Config{}, err
	}
	if cfg.HeaderBytes, err = envBytes(getenv, "HEADER_BYTES", cfg.HeaderBytes); err != nil {
		return Config{}, err
	}
	if cfg.MinRatio, err = envFloat(getenv, "MIN_RATIO", cfg.MinRatio); err != nil {
		return Config{}, err
	}
	if cfg.MaxRatio, err = envFloat(getenv, "MAX_RATIO", cfg.MaxRatio); err != nil {
		return Config{}, err
	}
	if cfg.RequestTimeout, err = envDuration(getenv, "REQUEST_TIMEOUT", cfg.RequestTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ConnectTimeout, err = envDuration(getenv, "CONNECT_TIMEOUT", cfg.ConnectTimeout); err != nil {
		return Config{}, err
	}
	if cfg.CacheTTL, err = envDuration(getenv, "CACHE_TTL", cfg.CacheTTL); err != nil {
		return Config{}, err
	}
	cfg.AllowPrivateIPs = envBool(getenv, "ALLOW_PRIVATE_IPS", cfg.AllowPrivateIPs)
	cfg.AllowedHosts = parseHosts(getenv("ALLOWED_HOSTS"))

	if cfg.MinRatio <= 0 || cfg.MaxRatio <= 0 || cfg.MinRatio > cfg.MaxRatio {
		return Config{}, errors.New("MIN_RATIO and MAX_RATIO must be positive and ordered")
	}
	if cfg.MinWidth > cfg.MaxWidth || cfg.MinHeight > cfg.MaxHeight {
		return Config{}, errors.New("MIN_WIDTH and MIN_HEIGHT must not exceed their maximums")
	}
	if cfg.MaxBytes < 1 || cfg.HeaderBytes < 1 {
		return Config{}, errors.New("MAX_BYTES and HEADER_BYTES must be positive")
	}
	return cfg, nil
}

func env(getenv func(string) string, name, fallback string) string {
	if value := strings.TrimSpace(getenv(name)); value != "" {
		return value
	}
	return fallback
}

func envInt(getenv func(string) string, name string, fallback, min, max int) (int, error) {
	raw := strings.TrimSpace(getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < min || value > max {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", name, min, max)
	}
	return value, nil
}

func envFloat(getenv func(string) string, name string, fallback float64) (float64, error) {
	raw := strings.TrimSpace(getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive number", name)
	}
	return value, nil
}

func envBytes(getenv func(string) string, name string, fallback int64) (int64, error) {
	raw := strings.TrimSpace(getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 1 {
		return 0, fmt.Errorf("%s must be a positive byte count", name)
	}
	return value, nil
}

func envDuration(getenv func(string) string, name string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 8s", name)
	}
	return value, nil
}

func envBool(getenv func(string) string, name string, fallback bool) bool {
	raw := strings.ToLower(strings.TrimSpace(getenv(name)))
	if raw == "" {
		return fallback
	}
	return raw == "1" || raw == "true" || raw == "yes" || raw == "on"
}

func parseHosts(raw string) map[string]struct{} {
	hosts := map[string]struct{}{}
	for _, item := range strings.Split(raw, ",") {
		host := strings.ToLower(strings.TrimSpace(item))
		if host != "" {
			hosts[host] = struct{}{}
		}
	}
	return hosts
}
