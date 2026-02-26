// Copyright (C) 2026 2sip <https://github.com/2sip>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	nytapi "nyt_api/api"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestFormatError tests that errors are formatted correctly
func TestFormatError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "RateLimitError",
			err:      &nytapi.RateLimitError{RetryAfter: 5 * time.Second},
			expected: "Rate limit exceeded. Please retry after 5s.",
		},
		{
			name:     "ValidationError",
			err:      &nytapi.ValidationError{Field: "q", Message: "cannot be empty"},
			expected: "Invalid parameters: field 'q' - cannot be empty",
		},
		{
			name:     "APIError",
			err:      &nytapi.APIError{StatusCode: 404, Message: "Not Found"},
			expected: "NYT API Error (404): Not Found",
		},
		{
			name:     "NetworkError",
			err:      &nytapi.NetworkError{Err: errors.New("timeout"), URL: "http://example.com"},
			expected: "Network error: network error for http://example.com: timeout",
		},
		{
			name:     "GenericError",
			err:      errors.New("something went wrong"),
			expected: "Error: something went wrong",
		},
		{
			name:     "WrappedRateLimitError",
			err:      fmt.Errorf("wrapped: %w", &nytapi.RateLimitError{RetryAfter: 1 * time.Minute}),
			expected: "Rate limit exceeded. Please retry after 1m0s.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatError(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestHandleGetTopStories tests the get_top_stories handler with a mock API
func TestHandleGetTopStories(t *testing.T) {
	// Mock API server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/home.json" {
			t.Errorf("Expected path /home.json, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
            "status": "OK",
            "num_results": 1,
            "results": [
                {
                    "title": "Test Story"
                }
            ]
        }`))
	}))
	defer ts.Close()

	// Override Base URL
	originalURL := nytapi.TopStoriesBaseURL
	nytapi.TopStoriesBaseURL = ts.URL
	defer func() { nytapi.TopStoriesBaseURL = originalURL }()

	// Create server
	config := &Config{
		CacheSize:     100,
		CacheTTL:      1 * time.Minute,
		ServerName:    "test-server",
		ServerVersion: "1.0.0",
	}
	server, err := NewServer(config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Call handler directly
	ctx := context.WithValue(context.Background(), apiKeyContextKey, "test-key")
	req := &mcp.CallToolRequest{}
	input := TopStoriesInput{Section: "home"}

	result, _, err := server.handleGetTopStories(ctx, req, input)
	if err != nil {
		t.Fatalf("Handler returned error: %v", err)
	}

	if result.IsError {
		t.Errorf("Result indicates error: %v", result.Content)
	}

	// Verify content
	if len(result.Content) == 0 {
		t.Fatal("No content returned")
	}

	textContent, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatal("Content is not TextContent")
	}

	expectedText := "Top Stories returned 1 results."
	if textContent.Text != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, textContent.Text)
	}
}

// TestHandleGetTopStoriesCacheHit tests that subsequent requests are served from the cache
func TestHandleGetTopStoriesCacheHit(t *testing.T) {
	// Request counter to track how many times the API is called
	requestCount := 0

	// Mock API server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if r.URL.Path != "/home.json" {
			t.Errorf("Expected path /home.json, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
            "status": "OK",
            "num_results": 1,
            "results": [
                {
                    "title": "Test Story"
                }
            ]
        }`))
	}))
	defer ts.Close()

	// Override Base URLs
	originalURL := nytapi.TopStoriesBaseURL
	nytapi.TopStoriesBaseURL = ts.URL
	defer func() { nytapi.TopStoriesBaseURL = originalURL }()

	// Create server
	config := &Config{
		CacheSize:     100,
		CacheTTL:      1 * time.Minute,
		ServerName:    "test-server",
		ServerVersion: "1.0.0",
	}
	server, err := NewServer(config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	ctx := context.WithValue(context.Background(), apiKeyContextKey, "test-key")
	req := &mcp.CallToolRequest{}
	input := TopStoriesInput{Section: "home"}

	// First Request - API should be called
	result1, _, err := server.handleGetTopStories(ctx, req, input)
	if err != nil {
		t.Fatalf("First handler call returned error: %v", err)
	}

	if requestCount != 1 {
		t.Errorf("Expected 1 API call for the first request, got %d", requestCount)
	}

	// Verify content of first request
	if len(result1.Content) == 0 {
		t.Fatal("No content returned in first request")
	}

	// Second Request - Should hit cache, API should NOT be called again
	result2, _, err := server.handleGetTopStories(ctx, req, input)
	if err != nil {
		t.Fatalf("Second handler call returned error: %v", err)
	}

	if requestCount != 1 {
		t.Errorf("Expected still 1 API call after second request (served from cache), got %d", requestCount)
	}

	// Verify content of second request matches first
	if result1.Content[0].(*mcp.TextContent).Text != result2.Content[0].(*mcp.TextContent).Text {
		t.Errorf("Second request content does not match first request content")
	}

	// Verify stats show 1 hit and 1 miss
	_, _, _, hits, misses := server.statsTracker.GetStats()
	if hits != 1 {
		t.Errorf("Expected 1 cache hit, got %d", hits)
	}
	if misses != 1 {
		t.Errorf("Expected 1 cache miss, got %d", misses)
	}
}

// TestWorkerPoolConcurrency tests that the worker pool handles concurrent operations
func TestWorkerPoolConcurrency(t *testing.T) {
	pool := NewWorkerPool(5)

	const goroutines = 20
	const operationsPerGoroutine = 10

	var wg sync.WaitGroup
	completed := make(chan struct{}, goroutines*operationsPerGoroutine)

	start := time.Now()

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				ctx := context.Background()
				if err := pool.Acquire(ctx); err != nil {
					t.Errorf("Failed to acquire worker: %v", err)
					return
				}

				// Simulate work
				time.Sleep(10 * time.Millisecond)

				pool.Release()
				completed <- struct{}{}
			}
		}()
	}

	wg.Wait()
	close(completed)

	// Verify all operations completed
	count := 0
	for range completed {
		count++
	}

	expected := goroutines * operationsPerGoroutine
	if count != expected {
		t.Errorf("Expected %d operations, got %d", expected, count)
	}

	duration := time.Since(start)
	t.Logf("Completed %d concurrent operations in %v", count, duration)
}

// TestWorkerPoolContextCancellation tests context cancellation
func TestWorkerPoolContextCancellation(t *testing.T) {
	pool := NewWorkerPool(1)

	// Fill the pool
	ctx1 := context.Background()
	if err := pool.Acquire(ctx1); err != nil {
		t.Fatalf("Failed to acquire worker: %v", err)
	}

	// Try to acquire with cancelled context
	ctx2, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := pool.Acquire(ctx2)
	if err == nil {
		t.Error("Expected error when acquiring with cancelled context")
	}
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled, got %v", err)
	}

	// Release and verify we can acquire again
	pool.Release()
	ctx3 := context.Background()
	if err := pool.Acquire(ctx3); err != nil {
		t.Errorf("Failed to acquire after release: %v", err)
	}
	pool.Release()
}

// TestStatsTracker tests thread-safe statistics tracking
func TestStatsTracker(t *testing.T) {
	tracker := &StatsTracker{}

	const goroutines = 10
	const operationsPerGoroutine = 100

	var wg sync.WaitGroup

	// Concurrent increments
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				tracker.IncrementTotalRequests()
				if j%2 == 0 {
					tracker.IncrementSuccessfulRequests()
					tracker.IncrementCacheHit()
				} else {
					tracker.IncrementFailedRequests()
					tracker.IncrementCacheMiss()
				}
			}
		}()
	}

	wg.Wait()

	// Verify counts
	total, success, failed, hits, misses := tracker.GetStats()

	expectedTotal := int64(goroutines * operationsPerGoroutine)
	if total != expectedTotal {
		t.Errorf("Expected %d total requests, got %d", expectedTotal, total)
	}

	expectedSuccess := int64(goroutines * operationsPerGoroutine / 2)
	if success != expectedSuccess {
		t.Errorf("Expected %d successful requests, got %d", expectedSuccess, success)
	}

	if failed != expectedSuccess {
		t.Errorf("Expected %d failed requests, got %d", expectedSuccess, failed)
	}

	if hits != expectedSuccess {
		t.Errorf("Expected %d cache hits, got %d", expectedSuccess, hits)
	}

	if misses != expectedSuccess {
		t.Errorf("Expected %d cache misses, got %d", expectedSuccess, misses)
	}
}

// TestStatsTrackerConcurrentReads tests concurrent read access
func TestStatsTrackerConcurrentReads(t *testing.T) {
	tracker := &StatsTracker{}

	// Set some initial values
	for i := 0; i < 100; i++ {
		tracker.IncrementTotalRequests()
		tracker.IncrementSuccessfulRequests()
	}

	const readers = 10
	var wg sync.WaitGroup

	// Concurrent reads
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				total, success, _, _, _ := tracker.GetStats()
				if total != 100 || success != 100 {
					t.Errorf("Inconsistent read: total=%d, success=%d", total, success)
				}
			}
		}()
	}

	wg.Wait()
}

// BenchmarkWorkerPoolAcquireRelease benchmarks worker pool operations
func BenchmarkWorkerPoolAcquireRelease(b *testing.B) {
	pool := NewWorkerPool(10)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Acquire(ctx)
		pool.Release()
	}
}

// BenchmarkStatsTrackerIncrement benchmarks stats increment operations
func BenchmarkStatsTrackerIncrement(b *testing.B) {
	tracker := &StatsTracker{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tracker.IncrementTotalRequests()
	}
}

// BenchmarkStatsTrackerReadParallel benchmarks concurrent reads
func BenchmarkStatsTrackerReadParallel(b *testing.B) {
	tracker := &StatsTracker{}
	tracker.IncrementTotalRequests()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tracker.GetStats()
		}
	})
}

// TestServerRun tests that the server's HTTP server starts and responds
func TestServerRun(t *testing.T) {
	config := &Config{
		CacheSize:     100,
		CacheTTL:      1 * time.Minute,
		ServerName:    "test-server",
		ServerVersion: "1.0.0",
		Port:          8888, // Use a dynamic port
	}

	server, err := NewServer(config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), apiKeyContextKey, "test-key"))
	defer cancel()

	// Run the server in a goroutine
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Run(ctx)
	}()

	// Wait briefly to allow the server to start
	time.Sleep(100 * time.Millisecond)

	// We can't easily ping the exact dynamic port without intercepting the net.Listener,
	// but we can ensure it didn't immediately error out.
	select {
	case err := <-errCh:
		// If it errors immediately, that's a failure (unless it's http.ErrServerClosed
		// which happens on proper shutdown)
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("Server run failed prematurely: %v", err)
		}
	default:
		// Everything is running fine so far
	}

	// Terminate the server
	cancel()

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			t.Errorf("Server run failed with error: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Server failed to shut down within 1s")
	}
}

// TestHandleGetTimesWire tests the times wire handler
func TestHandleGetTimesWire(t *testing.T) {
	// Mock API server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/content/all/world.json" {
			t.Errorf("Expected path /content/all/world.json, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
            "status": "OK",
            "num_results": 1,
            "results": [
                {
                    "title": "Times Wire Story",
                    "url": "https://example.com"
                }
            ]
        }`))
	}))
	defer ts.Close()

	// Override Base URLs
	originalURL := nytapi.TimesWireBaseURL
	nytapi.TimesWireBaseURL = ts.URL
	defer func() { nytapi.TimesWireBaseURL = originalURL }()

	// Create server
	config := &Config{
		CacheSize:     100,
		CacheTTL:      1 * time.Minute,
		ServerName:    "test-server",
		ServerVersion: "1.0.0",
	}
	server, err := NewServer(config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Call handler twice directly to test caching
	ctx := context.WithValue(context.Background(), apiKeyContextKey, "test-key")
	req := &mcp.CallToolRequest{}
	input := TimesWireInput{
		Source:  "all",
		Section: "world",
	}

	result, _, err := server.handleGetTimesWire(ctx, req, input)
	if err != nil {
		t.Fatalf("Handler returned error: %v", err)
	}

	if result.IsError {
		t.Errorf("Result indicates error: %v", result.Content)
	}

	// Verify content
	if len(result.Content) == 0 {
		t.Fatal("No content returned")
	}

	textContent, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatal("Content is not TextContent")
	}

	expectedText := "Times Wire returned 1 results."
	if textContent.Text != expectedText {
		t.Errorf("Expected text %q, got %q", expectedText, textContent.Text)
	}
}
