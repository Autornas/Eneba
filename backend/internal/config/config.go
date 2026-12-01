// Package config reads runtime configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env         string // "development" | "production"
	Port        string
	DatabaseURL string
	DBMaxConns  int32
	SeedDemo    bool // load the demo catalog on startup (SEED_DEMO_DATA, default true)

	// MAINTENANCE_INTERVAL_MIN: how often the housekeeping loop runs (default 60 minutes: each
	// run wakes the database, and Neon's free plan counts compute-hours; see docs/architecture.md).
	MaintenanceInterval time.Duration

	// Auth
	CookieSecure     bool // COOKIE_SECURE: send the session cookie only over HTTPS (default true)
	BcryptCost       int  // BCRYPT_COST: password hashing cost (default 10, see docs/architecture.md)
	TrustedProxyHops int  // TRUSTED_PROXY_HOPS: proxies in front of the API that append to X-Forwarded-For
	AuthRatePerMin   int  // AUTH_RATE_LIMIT_PER_MIN: login/register attempts per IP per minute
}

func Load() (Config, error) {
	cfg := Config{
		Env:         getenv("APP_ENV", "development"),
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	var err error
	if cfg.SeedDemo, err = envBool("SEED_DEMO_DATA", true); err != nil {
		return Config{}, err
	}
	if cfg.CookieSecure, err = envBool("COOKIE_SECURE", true); err != nil {
		return Config{}, err
	}
	maxConns, err := envInt("DB_MAX_CONNS", 5, 1, 100)
	if err != nil {
		return Config{}, err
	}
	cfg.DBMaxConns = int32(maxConns)
	if cfg.BcryptCost, err = envInt("BCRYPT_COST", 10, 10, 15); err != nil {
		return Config{}, err
	}
	if cfg.TrustedProxyHops, err = envInt("TRUSTED_PROXY_HOPS", 0, 0, 5); err != nil {
		return Config{}, err
	}
	if cfg.AuthRatePerMin, err = envInt("AUTH_RATE_LIMIT_PER_MIN", 10, 1, 10000); err != nil {
		return Config{}, err
	}
	minutes, err := envInt("MAINTENANCE_INTERVAL_MIN", 60, 1, 1440)
	if err != nil {
		return Config{}, err
	}
	cfg.MaintenanceInterval = time.Duration(minutes) * time.Minute

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return b, nil
}

func envInt(key string, fallback, min, max int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", key, min, max)
	}
	return n, nil
}
