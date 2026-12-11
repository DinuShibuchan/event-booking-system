package config

import (
	"errors"
	"os"
)

// Config holds application runtime configuration loaded from environment variables.
type Config struct {
	ServerPort  string
	DatabaseURL string
}

// Load reads configuration from environment variables and validates required settings.
func Load() (Config, error) {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, errors.New("DATABASE_URL environment variable is required")
	}

	return Config{
		ServerPort:  port,
		DatabaseURL: dbURL,
	}, nil
}
