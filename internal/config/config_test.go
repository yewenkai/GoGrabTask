package config

import "testing"

func TestProductionRejectsDevelopmentSecrets(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "development-only-change-me")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "admin123")
	if _, err := Load(); err == nil {
		t.Fatal("expected production configuration to reject development secrets")
	}
}

func TestDevelopmentDefaultsAreRunnable(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "development-only-change-me")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "admin123")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	if cfg.Port != "8080" || cfg.MaxPreferences != 3 || cfg.MaxUploadBytes != 25*1024*1024 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}
