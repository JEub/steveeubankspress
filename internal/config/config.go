// Package config reads the process environment. The four variables are the
// whole configuration surface: there is no config file to deploy.
package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
)

// Config is everything the process needs to bind, log, and build absolute URLs.
type Config struct {
	Addr     string
	DBPath   string
	SiteURL  string
	LogLevel slog.Level
}

// FromEnv reads ADDR, DB_PATH, SITE_URL, and LOG_LEVEL.
// Empty values fall back to defaults that work on a laptop.
func FromEnv() (Config, error) {
	cfg := Config{
		Addr:     env("ADDR", ":8080"),
		DBPath:   env("DB_PATH", "data/site.db"),
		SiteURL:  strings.TrimRight(env("SITE_URL", "https://jseubanks.com"), "/"),
		LogLevel: slog.LevelInfo,
	}
	switch strings.ToLower(env("LOG_LEVEL", "info")) {
	case "debug":
		cfg.LogLevel = slog.LevelDebug
	case "info":
		cfg.LogLevel = slog.LevelInfo
	case "warn", "warning":
		cfg.LogLevel = slog.LevelWarn
	case "error":
		cfg.LogLevel = slog.LevelError
	default:
		return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error")
	}

	u, err := url.Parse(cfg.SiteURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return Config{}, fmt.Errorf("SITE_URL must be an absolute http(s) URL, got %q", cfg.SiteURL)
	}
	return cfg, nil
}

func env(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}
