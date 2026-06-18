package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds all validated environment variables required to run the application.
// This single source of truth prevents os.Getenv calls scattered across the codebase.
type Config struct {
	AppPort            string
	DatabaseURL        string
	CORSAllowedOrigins []string
}

// Load reads every required environment variable once at startup.
// It fails fast with a clear error listing the missing variable if one is required.
func Load() (*Config, error) {
	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		return nil, fmt.Errorf("missing required environment variable: APP_PORT")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("missing required environment variable: DATABASE_URL")
	}

	corsOriginsRaw := os.Getenv("CORS_ALLOWED_ORIGINS")
	if corsOriginsRaw == "" {
		return nil, fmt.Errorf("missing required environment variable: CORS_ALLOWED_ORIGINS")
	}

	// Parse comma-separated list into a slice, trimming whitespace
	origins := strings.Split(corsOriginsRaw, ",")
	for i, origin := range origins {
		origins[i] = strings.TrimSpace(origin)
	}

	return &Config{
		AppPort:            appPort,
		DatabaseURL:        dbURL,
		CORSAllowedOrigins: origins,
	}, nil
}
