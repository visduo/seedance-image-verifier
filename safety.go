package main

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
)

var errBlockedAddress = errors.New("address is not public")

func validateURL(raw string, cfg Config) (*url.URL, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, errors.New("url is empty")
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return nil, errors.New("url is invalid")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, errors.New("url must use http or https")
	}
	if parsed.User != nil {
		return nil, errors.New("url must not carry credentials")
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host == "" {
		return nil, errors.New("url host is empty")
	}
	port := parsed.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	if port != "80" && port != "443" {
		return nil, errors.New("url port must be 80 or 443")
	}
	if len(cfg.AllowedHosts) > 0 {
		hostPort := net.JoinHostPort(host, port)
		_, hostOK := cfg.AllowedHosts[host]
		_, hostPortOK := cfg.AllowedHosts[hostPort]
		if !hostOK && !hostPortOK {
			return nil, errors.New("url host is not allowed")
		}
	}
	return parsed, nil
}

func resolvePublicIPs(ctx context.Context, resolver *net.Resolver, host string, allowPrivate bool) ([]net.IP, error) {
	ips, err := resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, errors.New("url host cannot be resolved")
	}
	if len(ips) == 0 {
		return nil, errors.New("url host has no address")
	}
	result := make([]net.IP, 0, len(ips))
	for _, addr := range ips {
		if !allowPrivate && !isPublicIP(addr.IP) {
			return nil, errBlockedAddress
		}
		result = append(result, addr.IP)
	}
	return result, nil
}

func isPublicIP(ip net.IP) bool {
	if ip == nil || ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 0 || ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return false
		}
		if ip4[0] == 169 && ip4[1] == 254 {
			return false
		}
		if ip4[0] == 192 && ip4[1] == 0 && ip4[2] == 0 {
			return false
		}
		if ip4[0] == 198 && (ip4[1] == 18 || ip4[1] == 19) {
			return false
		}
		if ip4[0] >= 240 {
			return false
		}
		return true
	}
	if ip.To16() == nil {
		return false
	}
	if ip[0] == 0xfc || ip[0] == 0xfd || ip[0] == 0xfe && ip[1]&0xc0 == 0x80 {
		return false
	}
	return true
}

func hostPortFor(parsed *url.URL, ip net.IP) string {
	port := parsed.Port()
	if port == "" {
		if strings.EqualFold(parsed.Scheme, "https") {
			port = "443"
		} else {
			port = "80"
		}
	}
	return net.JoinHostPort(ip.String(), port)
}
