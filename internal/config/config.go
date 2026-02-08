package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	DefaultLocale   string
	GooglePlacesKey string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8085"),
		DatabaseURL:     getEnv("DATABASE_URL", ""),
		JWTSecret:       getEnv("JWT_SECRET", "dev-secret"),
		DefaultLocale:   getEnv("DEFAULT_LOCALE", "en"),
		GooglePlacesKey: getEnv("GOOGLE_PLACES_API_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func GetEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
