package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment            string
	Port                   string
	DatabaseURL            string
	RedisURL               string
	JWTSecret              string
	SessionTTL             time.Duration
	AllowedOrigins         []string
	CookieSecure           bool
	UploadDir              string
	MaxUploadBytes         int64
	BootstrapAdminUsername string
	BootstrapAdminPassword string
	BootstrapAdminName     string
	BootstrapDepartment    string
	SeedDemoData           bool
	MaxPreferences         int
}

func Load() (Config, error) {
	sessionTTL, err := time.ParseDuration(env("SESSION_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("parse SESSION_TTL: %w", err)
	}
	maxUploadMB, err := strconv.ParseInt(env("MAX_UPLOAD_MB", "25"), 10, 64)
	if err != nil || maxUploadMB < 1 {
		return Config{}, fmt.Errorf("MAX_UPLOAD_MB must be a positive integer")
	}
	maxPreferences, err := strconv.Atoi(env("MAX_PREFERENCES", "3"))
	if err != nil || maxPreferences < 1 || maxPreferences > 20 {
		return Config{}, fmt.Errorf("MAX_PREFERENCES must be between 1 and 20")
	}

	cfg := Config{
		Environment:            env("APP_ENV", "development"),
		Port:                   env("PORT", "8080"),
		DatabaseURL:            env("DATABASE_URL", "postgres://gograbtask:gograbtask@localhost:5432/gograbtask?sslmode=disable"),
		RedisURL:               env("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:              env("JWT_SECRET", "development-only-change-me"),
		SessionTTL:             sessionTTL,
		AllowedOrigins:         splitCSV(env("ALLOWED_ORIGINS", "http://localhost:8080,http://localhost:5173")),
		CookieSecure:           envBool("COOKIE_SECURE", false),
		UploadDir:              env("UPLOAD_DIR", "./data/uploads"),
		MaxUploadBytes:         maxUploadMB * 1024 * 1024,
		BootstrapAdminUsername: env("BOOTSTRAP_ADMIN_USERNAME", "admin"),
		BootstrapAdminPassword: env("BOOTSTRAP_ADMIN_PASSWORD", "admin123"),
		BootstrapAdminName:     env("BOOTSTRAP_ADMIN_NAME", "System Administrator"),
		BootstrapDepartment:    env("BOOTSTRAP_ADMIN_DEPARTMENT", "Platform"),
		SeedDemoData:           envBool("SEED_DEMO_DATA", false),
		MaxPreferences:         maxPreferences,
	}

	if strings.EqualFold(cfg.Environment, "production") {
		if len(cfg.JWTSecret) < 32 || cfg.JWTSecret == "development-only-change-me" {
			return Config{}, fmt.Errorf("JWT_SECRET must contain at least 32 characters in production")
		}
		if len(cfg.BootstrapAdminPassword) < 12 || cfg.BootstrapAdminPassword == "admin123" {
			return Config{}, fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD must contain at least 12 characters in production")
		}
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(value string) []string {
	var values []string
	for _, item := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
