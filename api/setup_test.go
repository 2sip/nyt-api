package nytapi

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Disable rate limiting for all tests
	DisableRateLimit = true

	// Run tests
	code := m.Run()

	os.Exit(code)
}
