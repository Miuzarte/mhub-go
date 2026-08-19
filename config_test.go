package mhub

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigMissing(t *testing.T) {
	cfg, err := loadConfigFile(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("loadConfigFile: %v", err)
	}
	if cfg.Tickrate != 0 {
		t.Fatalf("expected zero tickrate, got %d", cfg.Tickrate)
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfigFile(path); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestLoadConfigTickrate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(path, []byte(`{"tickrate":125}`), 0o644)
	cfg, err := loadConfigFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Tickrate != 125 {
		t.Fatalf("tickrate = %d, want 125", cfg.Tickrate)
	}
}
