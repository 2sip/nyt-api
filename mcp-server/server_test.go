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
		APIKey:        "test-key",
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
	ctx := context.Background()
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
		APIKey:        "test-key",
		CacheSize:     100,
		CacheTTL:      1 * time.Minute,
		ServerName:    "test-server",
		ServerVersion: "1.0.0",
	}
	server, err := NewServer(config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	ctx := context.Background()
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
