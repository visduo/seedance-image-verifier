package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestVerifyRequiresKey(t *testing.T) {
	cfg := testConfig()
	cfg.VerifyKey = "secret"
	cfg.MaxURLs = 10
	cfg.Concurrency = 1
	cfg.RequestTimeout = time.Second
	handler := NewHandler(cfg, NewVerifier(cfg))
	request := httptest.NewRequest(http.MethodPost, "/verify", strings.NewReader(`{"urls":["https://example.com/a.png"]}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", recorder.Code)
	}
}

func TestVerifyRejectsInvalidJSON(t *testing.T) {
	cfg := testConfig()
	cfg.VerifyKey = "secret"
	cfg.MaxURLs = 10
	cfg.Concurrency = 1
	cfg.RequestTimeout = time.Second
	handler := NewHandler(cfg, NewVerifier(cfg))
	request := httptest.NewRequest(http.MethodPost, "/verify", strings.NewReader(`{"urls":`))
	request.Header.Set("X-Verify-Key", "secret")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
}

func TestVerifyRejectsInvalidURLWithoutNetwork(t *testing.T) {
	cfg := testConfig()
	cfg.VerifyKey = "secret"
	cfg.MaxURLs = 10
	cfg.Concurrency = 1
	cfg.RequestTimeout = time.Second
	handler := NewHandler(cfg, NewVerifier(cfg))
	request := httptest.NewRequest(http.MethodPost, "/verify", strings.NewReader(`{"urls":["ftp://example.com/a.png"]}`))
	request.Header.Set("X-Verify-Key", "secret")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	var response verifyResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Results) != 1 || response.Results[0].OK || response.Results[0].Code != "image.url_invalid" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestHealth(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler(cfg, NewVerifier(cfg))
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
}
