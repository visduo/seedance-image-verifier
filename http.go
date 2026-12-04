package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	cfg      Config
	verifier *Verifier
}

type verifyRequest struct {
	URLs []string `json:"urls"`
}

type verifyResponse struct {
	Results []ImageResult `json:"results"`
}

type errorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func NewHandler(cfg Config, verifier *Verifier) http.Handler {
	mux := http.NewServeMux()
	handler := &Handler{cfg: cfg, verifier: verifier}
	mux.HandleFunc("/healthz", handler.health)
	mux.HandleFunc("/verify", handler.verify)
	return mux
}

func (h *Handler) health(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) verify(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeError(writer, http.StatusMethodNotAllowed, "method_not_allowed", "POST is required")
		return
	}
	if !h.authorized(request) {
		writeError(writer, http.StatusUnauthorized, "unauthorized", "missing or invalid X-Verify-Key")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, 1<<20))
	if err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_body", "request body cannot be read")
		return
	}
	var payload verifyRequest
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_json", "request body must be JSON with a urls array")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(writer, http.StatusBadRequest, "invalid_json", "request body must contain one JSON object")
		return
	}
	if len(payload.URLs) == 0 {
		writeError(writer, http.StatusBadRequest, "urls_required", "urls must contain at least one URL")
		return
	}
	if len(payload.URLs) > h.cfg.MaxURLs {
		writeError(writer, http.StatusBadRequest, "too_many_urls", "at most "+strconv.Itoa(h.cfg.MaxURLs)+" URLs are allowed")
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), h.cfg.RequestTimeout)
	defer cancel()
	results := h.verifier.VerifyAll(ctx, payload.URLs)
	writeJSON(writer, http.StatusOK, verifyResponse{Results: results})
}

func (h *Handler) authorized(request *http.Request) bool {
	provided := strings.TrimSpace(request.Header.Get("X-Verify-Key"))
	expected := h.cfg.VerifyKey
	if provided == "" || expected == "" || len(provided) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, code, message string) {
	var response errorResponse
	response.Error.Code = code
	response.Error.Message = message
	writeJSON(writer, status, response)
}
