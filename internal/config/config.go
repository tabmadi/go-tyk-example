// Package config provides configuration management.
package config

import "time"

const defaultTimeout = 15 * time.Second

// Config holds server configuration settings.
type Config struct {
	ListenAddress string
	TimeOut       time.Duration
}

// Load initializes and returns a Config instance with default values.
func Load() *Config {
	cfg := &Config{
		ListenAddress: "0.0.0.0:8080",
		TimeOut:       defaultTimeout,
	}

	return cfg
}
