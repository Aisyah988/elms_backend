// Package config memuat konfigurasi aplikasi dan koneksi database.
package config

import (
	"fmt"
	"os"
)

type Config struct {
	Env          string // development | staging | production
	HTTPAddr     string
	LogLevel     string // debug | info | warn | error
	DatabaseURL  string
	CookieSecure bool // true di luar development (cookie hanya lewat HTTPS)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Load membaca environment variable dan memvalidasinya.
func Load() (Config, error) {
	c := Config{
		Env:         getenv("APP_ENV", "development"),
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		LogLevel:    getenv("LOG_LEVEL", "info"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	switch c.Env {
	case "development", "staging", "production":
	default:
		return Config{}, fmt.Errorf("APP_ENV tidak valid: %q", c.Env)
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("LOG_LEVEL tidak valid: %q", c.LogLevel)
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL wajib diisi")
	}
	c.CookieSecure = c.Env != "development"
	return c, nil
}
