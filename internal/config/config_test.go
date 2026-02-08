package config

import "testing"

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DEFAULT_LOCALE", "")
	t.Setenv("GOOGLE_PLACES_API_KEY", "")

	cfg := Load()
	if cfg.Port != "8085" {
		t.Fatalf("expected default port, got %s", cfg.Port)
	}
	if cfg.JWTSecret != "dev-secret" {
		t.Fatalf("expected default jwt secret")
	}
	if cfg.DefaultLocale != "en" {
		t.Fatalf("expected default locale")
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("DATABASE_URL", "postgres://")
	t.Setenv("JWT_SECRET", "secret")
	t.Setenv("DEFAULT_LOCALE", "pt-BR")
	t.Setenv("GOOGLE_PLACES_API_KEY", "key")

	cfg := Load()
	if cfg.Port != "9000" || cfg.DatabaseURL != "postgres://" || cfg.JWTSecret != "secret" || cfg.DefaultLocale != "pt-BR" || cfg.GooglePlacesKey != "key" {
		t.Fatalf("env override failed")
	}
}

func TestGetEnvInt(t *testing.T) {
	t.Setenv("TEST_INT", "42")
	value := GetEnvInt("TEST_INT", 10)
	if value != 42 {
		t.Fatalf("expected 42, got %d", value)
	}
	t.Setenv("TEST_INT", "bad")
	value = GetEnvInt("TEST_INT", 10)
	if value != 10 {
		t.Fatalf("expected fallback")
	}
}
