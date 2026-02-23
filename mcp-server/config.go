// Copyright (C) 2026 2sip <https://github.com/2sip>
//
// This file is part of nyt-api.
//
// nyt-api is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// nyt-api is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with nyt-api. If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"os"
	"strconv"
	"time"
)

// Config holds the MCP server configuration
type Config struct {
	// NYT API Key
	APIKey string

	// Cache settings
	CacheSize int
	CacheTTL  time.Duration

	// Server settings
	ServerName    string
	ServerVersion string
	Port          string
	Transport     string
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	return &Config{
		APIKey:        getEnv("NYT_API_KEY", ""),
		CacheSize:     getEnvAsInt("CACHE_SIZE", 100),
		CacheTTL:      getEnvAsDuration("CACHE_TTL", 1*time.Hour),
		ServerName:    getEnv("SERVER_NAME", "nyt-mcp-server"),
		ServerVersion: getEnv("SERVER_VERSION", "1.0.0"),
		Port:          getEnv("MCP_PORT", "8080"),
		Transport:     getEnv("TRANSPORT", "http"),
	}
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets an environment variable as integer with a default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsDuration gets an environment variable as duration with a default value
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
