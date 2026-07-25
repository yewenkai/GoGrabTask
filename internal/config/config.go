package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment            string
	BindAddress            string
	Port                   string
	DatabaseURL            string
	DatabaseMaxConns       int32
	DatabaseMinConns       int32
	RedisURL               string
	JWTSecret              string
	SessionTTL             time.Duration
	AllowedOrigins         []string
	TrustedProxies         []string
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
	if err != nil || sessionTTL <= 0 {
		return Config{}, fmt.Errorf("SESSION_TTL must be a positive duration")
	}
	maxUploadMB, err := strconv.ParseInt(env("MAX_UPLOAD_MB", "25"), 10, 64)
	if err != nil || maxUploadMB < 1 {
		return Config{}, fmt.Errorf("MAX_UPLOAD_MB must be a positive integer")
	}
	maxPreferences, err := strconv.Atoi(env("MAX_PREFERENCES", "3"))
	if err != nil || maxPreferences < 1 || maxPreferences > 20 {
		return Config{}, fmt.Errorf("MAX_PREFERENCES must be between 1 and 20")
	}
	databaseMaxConns, err := parseInt32("DB_MAX_CONNS", 20, 1, 500)
	if err != nil {
		return Config{}, err
	}
	databaseMinConns, err := parseInt32("DB_MIN_CONNS", 2, 0, databaseMaxConns)
	if err != nil {
		return Config{}, err
	}
	cookieSecure, err := envBool("COOKIE_SECURE", false)
	if err != nil {
		return Config{}, err
	}
	seedDemoData, err := envBool("SEED_DEMO_DATA", false)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Environment:            strings.ToLower(env("APP_ENV", "development")),
		BindAddress:            env("BIND_ADDRESS", "0.0.0.0"),
		Port:                   env("PORT", "8080"),
		DatabaseURL:            env("DATABASE_URL", "postgres://gograbtask:gograbtask@localhost:5432/gograbtask?sslmode=disable"),
		DatabaseMaxConns:       databaseMaxConns,
		DatabaseMinConns:       databaseMinConns,
		RedisURL:               env("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:              env("JWT_SECRET", "development-only-change-me"),
		SessionTTL:             sessionTTL,
		AllowedOrigins:         splitCSV(env("ALLOWED_ORIGINS", "http://localhost:8080,http://localhost:5173")),
		TrustedProxies:         splitCSV(env("TRUSTED_PROXIES", "")),
		CookieSecure:           cookieSecure,
		UploadDir:              env("UPLOAD_DIR", "./data/uploads"),
		MaxUploadBytes:         maxUploadMB * 1024 * 1024,
		BootstrapAdminUsername: env("BOOTSTRAP_ADMIN_USERNAME", "admin"),
		BootstrapAdminPassword: env("BOOTSTRAP_ADMIN_PASSWORD", "admin123"),
		BootstrapAdminName:     env("BOOTSTRAP_ADMIN_NAME", "System Administrator"),
		BootstrapDepartment:    env("BOOTSTRAP_ADMIN_DEPARTMENT", "Platform"),
		SeedDemoData:           seedDemoData,
		MaxPreferences:         maxPreferences,
	}

	if err := validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func validate(cfg Config) error {
	if cfg.Environment != "development" && cfg.Environment != "production" && cfg.Environment != "test" {
		return fmt.Errorf("APP_ENV must be development, production, or test")
	}
	if net.ParseIP(cfg.BindAddress) == nil {
		return fmt.Errorf("BIND_ADDRESS must be an IP address")
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("PORT must be between 1 and 65535")
	}
	if len(cfg.AllowedOrigins) == 0 {
		return fmt.Errorf("ALLOWED_ORIGINS must contain at least one exact origin")
	}
	for _, origin := range cfg.AllowedOrigins {
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Path != "" ||
			parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") {
			return fmt.Errorf("ALLOWED_ORIGINS contains invalid origin %q", origin)
		}
	}
	for _, proxy := range cfg.TrustedProxies {
		if net.ParseIP(proxy) == nil {
			if _, _, err := net.ParseCIDR(proxy); err != nil {
				return fmt.Errorf("TRUSTED_PROXIES contains invalid address %q", proxy)
			}
		}
	}
	if cfg.Environment == "production" {
		knownDevelopmentSecrets := map[string]bool{
			"development-only-change-me":                          true,
			"compose-development-secret-change-before-production": true,
		}
		if len(cfg.JWTSecret) < 32 || knownDevelopmentSecrets[cfg.JWTSecret] ||
			strings.Contains(strings.ToLower(cfg.JWTSecret), "replace-with") {
			return fmt.Errorf("JWT_SECRET must contain at least 32 non-development characters in production")
		}
		if len(cfg.BootstrapAdminPassword) < 12 || cfg.BootstrapAdminPassword == "admin123" ||
			strings.Contains(strings.ToLower(cfg.BootstrapAdminPassword), "replace-with") {
			return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD must contain at least 12 characters in production")
		}
		if strings.Contains(strings.ToLower(cfg.DatabaseURL), "replace-with") {
			return fmt.Errorf("DATABASE_URL must not contain placeholder credentials in production")
		}
		if !cfg.CookieSecure {
			return fmt.Errorf("COOKIE_SECURE must be true in production")
		}
		if cfg.SeedDemoData {
			return fmt.Errorf("SEED_DEMO_DATA must be false in production")
		}
		for _, origin := range cfg.AllowedOrigins {
			if !strings.HasPrefix(origin, "https://") {
				return fmt.Errorf("ALLOWED_ORIGINS must use HTTPS in production")
			}
		}
	}
	return nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func envBool(key string, fallback bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return parsed, nil
}

func parseInt32(key string, fallback, minimum, maximum int32) (int32, error) {
	value, err := strconv.ParseInt(env(key, strconv.FormatInt(int64(fallback), 10)), 10, 32)
	if err != nil || value < int64(minimum) || value > int64(maximum) {
		return 0, fmt.Errorf("%s must be between %d and %d", key, minimum, maximum)
	}
	return int32(value), nil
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
