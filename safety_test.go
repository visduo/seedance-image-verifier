package main

import (
	"net"
	"testing"
)

func TestIsPublicIP(t *testing.T) {
	tests := []struct {
		address string
		public  bool
	}{
		{address: "8.8.8.8", public: true},
		{address: "1.1.1.1", public: true},
		{address: "127.0.0.1", public: false},
		{address: "10.0.0.1", public: false},
		{address: "172.16.0.1", public: false},
		{address: "192.168.1.1", public: false},
		{address: "169.254.169.254", public: false},
		{address: "100.64.0.1", public: false},
		{address: "::1", public: false},
		{address: "fc00::1", public: false},
		{address: "fe80::1", public: false},
		{address: "2606:4700:4700::1111", public: true},
	}
	for _, testCase := range tests {
		t.Run(testCase.address, func(t *testing.T) {
			if got := isPublicIP(net.ParseIP(testCase.address)); got != testCase.public {
				t.Fatalf("isPublicIP(%s) = %v, want %v", testCase.address, got, testCase.public)
			}
		})
	}
}

func TestValidateURL(t *testing.T) {
	cfg := Config{AllowedHosts: map[string]struct{}{"cdn.example.com": {}}}
	tests := []struct {
		name string
		url  string
		ok   bool
	}{
		{name: "https", url: "https://cdn.example.com/a.jpg", ok: true},
		{name: "http", url: "http://cdn.example.com/a.jpg", ok: true},
		{name: "explicit port", url: "https://cdn.example.com:443/a.jpg", ok: true},
		{name: "credentials", url: "https://user:pass@cdn.example.com/a.jpg"},
		{name: "ftp", url: "ftp://cdn.example.com/a.jpg"},
		{name: "port 8080", url: "https://cdn.example.com:8080/a.jpg"},
		{name: "not listed", url: "https://other.example.com/a.jpg"},
		{name: "empty", url: ""},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := validateURL(testCase.url, cfg)
			if (err == nil) != testCase.ok {
				t.Fatalf("validateURL(%q) error = %v, want ok=%v", testCase.url, err, testCase.ok)
			}
		})
	}
}

func TestParseContentRangeTotal(t *testing.T) {
	tests := map[string]int64{
		"bytes 0-65535/123456": 123456,
		"bytes 0-65535/*":      0,
		"":                     0,
		"garbage":              0,
	}
	for value, expected := range tests {
		if got := parseContentRangeTotal(value); got != expected {
			t.Fatalf("parseContentRangeTotal(%q) = %d, want %d", value, got, expected)
		}
	}
}
