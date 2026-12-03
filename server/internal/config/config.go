// Package config loads Kestrel's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Config holds every runtime setting for the server.
type Config struct {
	Addr         string        // KESTREL_ADDR: listen address
	DatabaseURL  string        // KESTREL_DATABASE_URL: Postgres connection string (required)
	LibraryDir   string        // KESTREL_LIBRARY: folder that Kestrel browses
	CacheDir     string        // KESTREL_CACHE: thumbnails and other generated files
	MLURL        string        // KESTREL_ML_URL: ML service base URL; empty disables ML
	ReadOnly     bool          // KESTREL_READ_ONLY: block uploads, renames and deletes
	ScanInterval time.Duration // KESTREL_SCAN_INTERVAL: full rescan period; 0 scans only at startup
	Workers      int           // KESTREL_WORKERS: background job workers
}

// Load reads the configuration from the environment.
func Load() (Config, error) {
	c := Config{
		Addr:        env("KESTREL_ADDR", ":8080"),
		DatabaseURL: os.Getenv("KESTREL_DATABASE_URL"),
		LibraryDir:  env("KESTREL_LIBRARY", "/data"),
		CacheDir:    env("KESTREL_CACHE", "/cache"),
		MLURL:       strings.TrimRight(os.Getenv("KESTREL_ML_URL"), "/"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("KESTREL_DATABASE_URL is required")
	}

	var err error
	if c.ReadOnly, err = boolEnv("KESTREL_READ_ONLY", false); err != nil {
		return c, err
	}
	if c.ScanInterval, err = durationEnv("KESTREL_SCAN_INTERVAL", 6*time.Hour); err != nil {
		return c, err
	}
	if c.Workers, err = intEnv("KESTREL_WORKERS", runtime.NumCPU()); err != nil {
		return c, err
	}
	if c.Workers < 1 {
		c.Workers = 1
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func boolEnv(key string, fallback bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: %w", key, err)
	}
	return b, nil
}

func intEnv(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return n, nil
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}
