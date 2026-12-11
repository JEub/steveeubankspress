package config

import (
	"log/slog"
	"testing"
)

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("ADDR", "")
	t.Setenv("DB_PATH", "")
	t.Setenv("SITE_URL", "")
	t.Setenv("LOG_LEVEL", "")

	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" || cfg.DBPath != "data/site.db" || cfg.SiteURL != "https://jseubanks.com" {
		t.Fatalf("%+v", cfg)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Fatalf("level %v", cfg.LogLevel)
	}
}

func TestFromEnvTrimsSiteURLAndReadsLevel(t *testing.T) {
	t.Setenv("ADDR", ":9090")
	t.Setenv("DB_PATH", "/tmp/site.db")
	t.Setenv("SITE_URL", "https://example.com/")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9090" || cfg.DBPath != "/tmp/site.db" || cfg.SiteURL != "https://example.com" {
		t.Fatalf("%+v", cfg)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("level %v", cfg.LogLevel)
	}
}

func TestFromEnvRejectsBadValues(t *testing.T) {
	t.Setenv("SITE_URL", "jseubanks.com")
	t.Setenv("LOG_LEVEL", "info")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected SITE_URL error")
	}

	t.Setenv("SITE_URL", "https://jseubanks.com")
	t.Setenv("LOG_LEVEL", "loud")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected LOG_LEVEL error")
	}
}
