package config

import "testing"

func TestProductionRejectsDevelopmentSecrets(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "compose-development-secret-change-before-production")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "A-secure-bootstrap-password-123")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("ALLOWED_ORIGINS", "https://tasks.example.com")
	t.Setenv("SEED_DEMO_DATA", "false")
	if _, err := Load(); err == nil {
		t.Fatal("expected production configuration to reject development secrets")
	}
}

func TestProductionRejectsUnchangedPlaceholders(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "replace-with-at-least-32-random-characters")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "A-secure-bootstrap-password-123")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("ALLOWED_ORIGINS", "https://tasks.example.com")
	t.Setenv("SEED_DEMO_DATA", "false")
	if _, err := Load(); err == nil {
		t.Fatal("expected production configuration to reject placeholder credentials")
	}
}

func TestProductionConfigurationIsStrict(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "a-random-production-secret-with-more-than-32-characters")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "A-secure-bootstrap-password-123")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("ALLOWED_ORIGINS", "https://tasks.example.com")
	t.Setenv("SEED_DEMO_DATA", "false")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected a valid production configuration: %v", err)
	}
	if !cfg.CookieSecure || cfg.SeedDemoData {
		t.Fatalf("unexpected production flags: %+v", cfg)
	}
}

func TestInvalidBooleanIsRejected(t *testing.T) {
	t.Setenv("COOKIE_SECURE", "sometimes")
	if _, err := Load(); err == nil {
		t.Fatal("expected an invalid boolean to fail instead of using a fallback")
	}
}

func TestDatabasePoolBoundsAreValidated(t *testing.T) {
	t.Setenv("DB_MAX_CONNS", "5")
	t.Setenv("DB_MIN_CONNS", "6")
	if _, err := Load(); err == nil {
		t.Fatal("expected DB_MIN_CONNS above DB_MAX_CONNS to fail")
	}
}

func TestDevelopmentDefaultsAreRunnable(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "development-only-change-me")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "admin123")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("SEED_DEMO_DATA", "false")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if cfg.BindAddress != "0.0.0.0" || cfg.Port != "8080" ||
		cfg.DatabaseMaxConns != 20 || cfg.DatabaseMinConns != 2 ||
		cfg.MaxPreferences != 3 || cfg.MaxUploadBytes != 25*1024*1024 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}
