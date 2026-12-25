// Package config reads the application settings from the environment.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds everything that is fixed for the lifetime of the process.
type Config struct {
	// DatabaseURL may be empty, in which case the standard PG* variables apply.
	DatabaseURL string
	ListenAddr  string
	DataDir     string
	// BaseURL is the public address without a trailing slash, or empty to
	// derive it from each request.
	BaseURL    string
	TrustProxy bool
}

// Load reads and validates the environment.
func Load() (Config, error) {
	c := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		ListenAddr:  env("LISTEN_ADDR", ":8080"),
		DataDir:     env("DATA_DIR", "./data"),
		BaseURL:     strings.TrimRight(os.Getenv("BASE_URL"), "/"),
	}
	if v := os.Getenv("TRUST_PROXY"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return c, fmt.Errorf("TRUST_PROXY must be true or false, got %q", v)
		}
		c.TrustProxy = b
	}
	if c.BaseURL != "" {
		u, err := url.Parse(c.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" {
			return c, fmt.Errorf("BASE_URL must look like https://example.org without a path, got %q", c.BaseURL)
		}
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
