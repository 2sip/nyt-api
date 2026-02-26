package main

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	// Setup initial environment variables
	os.Setenv("NYT_API_KEY", "test-key-config")
	defer os.Unsetenv("NYT_API_KEY")

	os.Setenv("MCP_SERVER_PORT", "9090")
	defer os.Unsetenv("MCP_SERVER_PORT")

	os.Setenv("CACHE_SIZE", "50")
	defer os.Unsetenv("CACHE_SIZE")

	os.Setenv("CACHE_TTL", "30m")
	defer os.Unsetenv("CACHE_TTL")

	os.Setenv("MCP_SERVER_NAME", "custom-server")
	defer os.Unsetenv("MCP_SERVER_NAME")

	os.Setenv("MCP_SERVER_VERSION", "2.0.0")
	defer os.Unsetenv("MCP_SERVER_VERSION")

	config := LoadConfig()

	if config.APIKey != "test-key-config" {
		t.Errorf("Expected APIKey to be 'test-key-config', got '%s'", config.APIKey)
	}
	if config.Port != 9090 {
		t.Errorf("Expected Port to be 9090, got '%d'", config.Port)
	}
	if config.CacheSize != 50 {
		t.Errorf("Expected CacheSize to be 50, got '%d'", config.CacheSize)
	}
	if config.CacheTTL != 30*time.Minute {
		t.Errorf("Expected CacheTTL to be 30m, got '%v'", config.CacheTTL)
	}
	if config.ServerName != "custom-server" {
		t.Errorf("Expected ServerName to be 'custom-server', got '%s'", config.ServerName)
	}
	if config.ServerVersion != "2.0.0" {
		t.Errorf("Expected ServerVersion to be '2.0.0', got '%s'", config.ServerVersion)
	}
}

func TestGetEnvAsInt_DefaultValue(t *testing.T) {
	os.Unsetenv("NON_EXISTENT_INT")
	val := getEnvAsInt("NON_EXISTENT_INT", 1234)
	if val != 1234 {
		t.Errorf("Expected default value 1234, got %d", val)
	}
}

func TestGetEnvAsInt_InvalidValue(t *testing.T) {
	os.Setenv("INVALID_INT", "notanumber")
	defer os.Unsetenv("INVALID_INT")

	val := getEnvAsInt("INVALID_INT", 4321)
	if val != 4321 {
		t.Errorf("Expected fallback to default 4321, got %d", val)
	}
}
