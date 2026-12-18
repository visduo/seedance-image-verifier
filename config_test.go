package main

import "testing"

func TestLoadConfigDefaults(t *testing.T) {
	values := map[string]string{"VERIFY_KEY": "secret"}
	cfg, err := LoadConfig(func(name string) string { return values[name] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != "127.0.0.1:8787" || cfg.MinWidth != 300 || cfg.MaxWidth != 6000 ||
		cfg.MinRatio != 0.40 || cfg.MaxRatio != 2.50 || cfg.MaxBytes != 30<<20 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadConfigRequiresKey(t *testing.T) {
	if _, err := LoadConfig(func(string) string { return "" }); err == nil {
		t.Fatal("expected an error")
	}
}

func TestLoadConfigRejectsInvertedBounds(t *testing.T) {
	values := map[string]string{"VERIFY_KEY": "secret", "MIN_WIDTH": "7000", "MAX_WIDTH": "6000"}
	if _, err := LoadConfig(func(name string) string { return values[name] }); err == nil {
		t.Fatal("expected an error")
	}
}
