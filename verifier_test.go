package main

import (
	"context"
	"testing"
	"time"
)

func TestVerifyRejectsBlockedAddress(t *testing.T) {
	cfg := testConfig()
	cfg.Concurrency = 1
	cfg.RequestTimeout = time.Second
	cfg.ConnectTimeout = time.Second
	cfg.HeaderBytes = 64 << 10
	verifier := NewVerifier(cfg)
	result := verifier.Verify(context.Background(), "http://127.0.0.1/image.png")
	if result.OK || result.Code != "image.unreachable" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestVerifyRejectsInvalidURLBeforeNetwork(t *testing.T) {
	cfg := testConfig()
	cfg.Concurrency = 1
	cfg.RequestTimeout = time.Second
	cfg.ConnectTimeout = time.Second
	cfg.HeaderBytes = 64 << 10
	verifier := NewVerifier(cfg)
	result := verifier.Verify(context.Background(), "data:image/png;base64,AAAA")
	if result.OK || result.Code != "image.url_invalid" {
		t.Fatalf("unexpected result: %+v", result)
	}
}
