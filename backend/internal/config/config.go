// Package config loads application settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all runtime settings.
type Config struct {
	Port            string
	MongoURI        string
	MongoDB         string
	CORSOrigin      string
	MaxBodyBytes    int64
	DefaultPageSize int
	LogLevel        string
}

// Load reads the environment and fails fast when required values are missing.
func Load() (Config, error) {
	c := Config{
		Port:       getenv("PORT", "8080"),
		MongoURI:   os.Getenv("MONGODB_URI"),
		MongoDB:    os.Getenv("MONGODB_DB"),
		CORSOrigin: os.Getenv("CORS_ORIGIN"),
		LogLevel:   getenv("LOG_LEVEL", "info"),
	}
	for name, v := range map[string]string{"MONGODB_URI": c.MongoURI, "MONGODB_DB": c.MongoDB, "CORS_ORIGIN": c.CORSOrigin} {
		if v == "" {
			return c, fmt.Errorf("missing required environment variable %s", name)
		}
	}
	var err error
	if c.MaxBodyBytes, err = getInt64("MAX_BODY_BYTES", 1<<20); err != nil {
		return c, err
	}
	n, err := getInt64("DEFAULT_PAGE_SIZE", 10)
	if err != nil {
		return c, err
	}
	c.DefaultPageSize = int(n)
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getInt64(k string, def int64) (int64, error) {
	v := os.Getenv(k)
	if v == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid %s: must be a positive integer", k)
	}
	return n, nil
}
