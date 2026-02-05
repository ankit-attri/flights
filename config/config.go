package config

import (
	"time"
)

// Config holds the application configuration
type Config struct {
	Server   ServerConfig
	Providers ProvidersConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// ProvidersConfig holds provider-related configuration
type ProvidersConfig struct {
	SearchTimeout time.Duration
	RetryAttempts int
}

// LoadConfig loads the application configuration
func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:            "8080",
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    10 * time.Second,
			ShutdownTimeout: 5 * time.Second,
		},
		Providers: ProvidersConfig{
			SearchTimeout: 5 * time.Second,
			RetryAttempts: 3,
		},
	}
}
