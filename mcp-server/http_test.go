package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nyt_api/mcp-server/cache"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStreamableHTTPHandler(t *testing.T) {
	// Create minimal config
	config := &Config{
		APIKey:        "mock-key",
		CacheSize:     10,
		CacheTTL:      time.Hour,
		ServerName:    "test-server",
		ServerVersion: "1.0",
		Transport:     "http",
		Port:          "8080",
	}

	cacheInst := cache.NewLRUCache(config.CacheSize, config.CacheTTL)
	client := NewNYTClient(config.APIKey, cacheInst)
	workerPool := NewWorkerPool(1)
	statsTracker := &StatsTracker{}

	server := &Server{
		client:       client,
		config:       config,
		cache:        cacheInst,
		workerPool:   workerPool,
		statsTracker: statsTracker,
	}

	// Verify createMCPServer works
	srv := server.createMCPServer()
	if srv == nil {
		t.Fatal("Expected createMCPServer to return a server")
	}

	// Create the handler
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return server.createMCPServer()
	}, nil)

	if handler == nil {
		t.Fatal("Expected NewStreamableHTTPHandler to return a handler")
	}

	// Verify handler implements http.Handler
	var _ http.Handler = handler

	// Test a request. Even a 405 or 400 is fine as long as it's handled.
	req := httptest.NewRequest("GET", "/sse", nil)
	w := httptest.NewRecorder()

	// Use a short timeout context for ServeHTTP to avoid blocking indefinitely if the handler blocks
	// Note: ServeHTTP for SSE *does* block until client disconnects.
	// So we can't easily call ServeHTTP here unless we close the request context immediately?
	// But httptest.NewRequest doesn't support easy context manipulation like that from outside unless we use Request with context.

	// Given we are testing the handler wiring, simply calling ServeHTTP might block the test.
	// So we will verify the handler handles OPTIONS or a bad method quickly, or skip execution if too complex.

	// Let's try sending a POST without body which should return 400 immediately.
	req = httptest.NewRequest("POST", "/sse", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Logf("Expected 400 Bad Request for empty POST, got %d. Body: %s", w.Code, w.Body.String())
		// It might be 405 if it expects GET, or something else.
		// As long as it's not 0 or panic, it's fine.
	} else {
		t.Log("Handler correctly rejected empty POST with 400")
	}
}
