package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestLiveGetTopStoriesCacheHit(t *testing.T) {
	apiKey := os.Getenv("NYT_API_KEY")
	if apiKey == "" {
		t.Skip("NYT_API_KEY is not set. Skipping live test.")
	}

	config := &Config{
		APIKey:        apiKey,
		CacheSize:     100,
		CacheTTL:      1 * time.Minute,
		ServerName:    "test-live-server",
		ServerVersion: "1.0.0",
	}

	server, err := NewServer(config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer server.Close()

	ctx := context.Background()
	req := &mcp.CallToolRequest{}
	input := TopStoriesInput{Section: "home"}

	t.Log("Sending first request to live API...")
	result1, _, err := server.handleGetTopStories(ctx, req, input)
	if err != nil {
		t.Fatalf("First request failed: %v", err)
	}

	_, _, _, hits1, misses1 := server.statsTracker.GetStats()
	if misses1 != 1 {
		t.Errorf("Expected 1 cache miss on first request, got %d", misses1)
	}
	t.Logf("Stats after first request: misses=%d, hits=%d", misses1, hits1)

	t.Log("Sending second request to live API...")
	result2, _, err := server.handleGetTopStories(ctx, req, input)
	if err != nil {
		t.Fatalf("Second request failed: %v", err)
	}

	_, _, _, hits2, misses2 := server.statsTracker.GetStats()
	if misses2 != 1 {
		t.Errorf("Expected still 1 cache miss on second request, got %d", misses2)
	}
	if hits2 != 1 {
		t.Errorf("Expected 1 cache hit on second request, got %d", hits2)
	}
	t.Logf("Stats after second request: misses=%d, hits=%d", misses2, hits2)

	if len(result1.Content) == 0 || len(result2.Content) == 0 {
		t.Fatal("Results contain no content")
	}

	// Verify the content is the same
	text1 := result1.Content[0].(*mcp.TextContent).Text
	text2 := result2.Content[0].(*mcp.TextContent).Text

	if text1 != text2 {
		t.Errorf("Expected second response to match first response exactly. Differs.")
	}
	t.Log("Live test verified LRU cache behavior successfully!")
}
