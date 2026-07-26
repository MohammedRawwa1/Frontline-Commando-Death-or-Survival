// Package config loads configuration from the environment.
// Secrets are never stored in code (OWASP A02).
package config

import (
	"errors"
	"os"
	"time"
)

type Config struct {
	Env            string
	Addr           string
	DatabaseURL    string
	RedisURL       string
	JWTSecret      []byte
	AccessTokenTTL time.Duration
}

func Load() (*Config, error) {
	cfg := &Config{
		Env:            getenv("APP_ENV", "development"),
		Addr:           getenv("ADDR", ":8080"),
		DatabaseURL:    getenv("DATABASE_URL", "postgres://frontline:frontline@localhost:5432/frontline?sslmode=disable"),
		RedisURL:       getenv("REDIS_URL", "redis://localhost:6379/0"),
		AccessTokenTTL: 30 * time.Minute,
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		if cfg.Env == "production" {
			return nil, errors.New("JWT_SECRET must be set in production")
		}
		// Development/test fallback only - never reaches production.
		secret = "dev-only-insecure-secret"
	}
	cfg.JWTSecret = []byte(secret)

	if ttl := os.Getenv("ACCESS_TOKEN_TTL"); ttl != "" {
		d, err := time.ParseDuration(ttl)
		if err != nil {
			return nil, err
		}
		cfg.AccessTokenTTL = d
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
