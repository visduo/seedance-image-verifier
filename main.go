package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

var version = "dev"

func main() {
	cfg, err := LoadConfig(os.Getenv)
	if err != nil {
		log.Fatalf("configuration: %v", err)
	}

	verifier := NewVerifier(cfg)
	server := &http.Server{
		Addr:              cfg.Listen,
		Handler:           NewHandler(cfg, verifier),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("seedance-image-verifier %s listening on %s", version, cfg.Listen)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve: %v", err)
	}
}
