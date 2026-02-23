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
	"log"
	"net/http"
	"sync"

	nytapi "nyt_api/api"
	"nyt_api/mcp-server/cache"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server holds the MCP server and its dependencies
type Server struct {
	client       *NYTClient
	config       *Config
	cache        *cache.LRUCache
	workerPool   *WorkerPool
	statsTracker *StatsTracker
}

// WorkerPool manages concurrent request processing
type WorkerPool struct {
	workers   int
	semaphore chan struct{}
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(workers int) *WorkerPool {
	if workers <= 0 {
		workers = 10 // Default to 10 concurrent workers
	}
	return &WorkerPool{
		workers:   workers,
		semaphore: make(chan struct{}, workers),
	}
}

// Acquire acquires a worker from the pool (blocks if all busy)
func (wp *WorkerPool) Acquire(ctx context.Context) error {
	select {
	case wp.semaphore <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release releases a worker back to the pool
func (wp *WorkerPool) Release() {
	<-wp.semaphore
}

// StatsTracker tracks server statistics thread-safely
type StatsTracker struct {
	mu                 sync.RWMutex
	totalRequests      int64
	successfulRequests int64
	failedRequests     int64
	cacheHits          int64
	cacheMisses        int64
}

// IncrementTotalRequests increments total request counter
func (st *StatsTracker) IncrementTotalRequests() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.totalRequests++
}

// IncrementSuccessfulRequests increments successful request counter
func (st *StatsTracker) IncrementSuccessfulRequests() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.successfulRequests++
}

// IncrementFailedRequests increments failed request counter
func (st *StatsTracker) IncrementFailedRequests() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.failedRequests++
}

// IncrementCacheHit increments cache hit counter
func (st *StatsTracker) IncrementCacheHit() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.cacheHits++
}

// IncrementCacheMiss increments cache miss counter
func (st *StatsTracker) IncrementCacheMiss() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.cacheMisses++
}

// GetStats returns a snapshot of current statistics
func (st *StatsTracker) GetStats() (total, success, failed, hits, misses int64) {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return st.totalRequests, st.successfulRequests, st.failedRequests, st.cacheHits, st.cacheMisses
}

// NewServer creates a new MCP server instance
func NewServer(config *Config) (*Server, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("NYT_API_KEY environment variable is required")
	}

	// Create cache
	cacheInst := cache.NewLRUCache(config.CacheSize, config.CacheTTL)

	// Create NY Times API client
	client := NewNYTClient(config.APIKey, cacheInst)

	// Create worker pool (10 concurrent workers)
	workerPool := NewWorkerPool(10)

	// Create stats tracker
	statsTracker := &StatsTracker{}

	server := &Server{
		client:       client,
		config:       config,
		cache:        cacheInst,
		workerPool:   workerPool,
		statsTracker: statsTracker,
	}

	return server, nil
}

// createMCPServer creates a new MCP server instance and registers tools/resources
func (s *Server) createMCPServer() *mcp.Server {
	// Create MCP server
	mcpServer := mcp.NewServer(
		&mcp.Implementation{
			Name:    s.config.ServerName,
			Version: s.config.ServerVersion,
		},
		nil,
	)

	// Register tools and resources
	s.registerTools(mcpServer)
	s.registerResources(mcpServer)

	return mcpServer
}

// formatError formats an error into a user-friendly string
func formatError(err error) string {
	var rateLimitErr *nytapi.RateLimitError
	if errors.As(err, &rateLimitErr) {
		return fmt.Sprintf("Rate limit exceeded. Please retry after %v.", rateLimitErr.RetryAfter)
	}

	var valErr *nytapi.ValidationError
	if errors.As(err, &valErr) {
		return fmt.Sprintf("Invalid parameters: field '%s' - %s", valErr.Field, valErr.Message)
	}

	var apiErr *nytapi.APIError
	if errors.As(err, &apiErr) {
		return fmt.Sprintf("NYT API Error (%d): %s", apiErr.StatusCode, apiErr.Message)
	}

	var netErr *nytapi.NetworkError
	if errors.As(err, &netErr) {
		return fmt.Sprintf("Network error: %v", netErr)
	}

	return fmt.Sprintf("Error: %v", err)
}

// registerTools registers MCP tools
func (s *Server) registerTools(mcpServer *mcp.Server) {
	// Register search_articles tool
	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "search_articles",
			Description: "Search NY Times articles with caching. Results are cached to reduce API calls and improve performance. Supports concurrent requests.",
		},
		s.handleSearchArticles,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "get_archive",
			Description: "Get NY Times archive for a specific month.",
		},
		s.handleGetArchive,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "get_books_list",
			Description: "Get Best Sellers list.",
		},
		s.handleGetBooksList,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "get_books_overview",
			Description: "Get Best Sellers overview.",
		},
		s.handleGetBooksOverview,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "get_most_popular",
			Description: "Get most popular articles (emailed, shared, viewed).",
		},
		s.handleGetMostPopular,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "get_rss",
			Description: "Get RSS feed for a section.",
		},
		s.handleGetRSS,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "get_times_wire",
			Description: "Get Times Wire content.",
		},
		s.handleGetTimesWire,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "get_top_stories",
			Description: "Get Top Stories for a section.",
		},
		s.handleGetTopStories,
	)
}

// registerResources registers MCP resources
func (s *Server) registerResources(mcpServer *mcp.Server) {
	// Register cache statistics resource
	mcpServer.AddResource(
		&mcp.Resource{
			URI:         "nytimes://cache/stats",
			Name:        "Cache Statistics",
			Description: "Current cache statistics including hits, misses, and hit rate",
			MIMEType:    "application/json",
		},
		s.handleCacheStatsResource,
	)

	// Register server statistics resource
	mcpServer.AddResource(
		&mcp.Resource{
			URI:         "nytimes://server/stats",
			Name:        "Server Statistics",
			Description: "Server request statistics including total, successful, and failed requests",
			MIMEType:    "application/json",
		},
		s.handleServerStatsResource,
	)
}

// handleSearchArticles handles the search_articles tool with concurrent processing
func (s *Server) handleSearchArticles(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input SearchArticlesInput,
) (*mcp.CallToolResult, interface{}, error) {
	// Track request
	s.statsTracker.IncrementTotalRequests()

	// Acquire worker from pool (supports concurrent requests)
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("Server busy: %v", err),
				},
			},
		}, nil, nil
	}
	defer s.workerPool.Release()

	// Call the API with caching (thread-safe)
	output, err := s.client.SearchArticles(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: formatError(err),
				},
			},
		}, nil, nil
	}

	// Update statistics
	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	// Format the results
	articlesText := FormatArticles(output.Result.Resp.Docs)

	// Add cache hit information
	cacheInfo := ""
	if output.CacheHit {
		cacheInfo = "✓ Cache hit - results served from cache\n\n"
	} else {
		cacheInfo = "✗ Cache miss - results fetched from API\n\n"
	}

	// Create result with formatted articles
	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("%s**Total Results:** %d\n\n%s", cacheInfo, output.TotalHits, articlesText),
			},
		},
	}

	return result, output, nil
}

// handleCacheStatsResource handles the cache statistics resource
func (s *Server) handleCacheStatsResource(
	ctx context.Context,
	req *mcp.ReadResourceRequest,
) (*mcp.ReadResourceResult, error) {
	stats := s.client.GetCacheStats()
	statsJSON := FormatCacheStats(stats)

	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{
				URI:      "nytimes://cache/stats",
				MIMEType: "application/json",
				Text:     statsJSON,
			},
		},
	}, nil
}

// handleServerStatsResource handles the server statistics resource
func (s *Server) handleServerStatsResource(
	ctx context.Context,
	req *mcp.ReadResourceRequest,
) (*mcp.ReadResourceResult, error) {
	total, success, failed, hits, misses := s.statsTracker.GetStats()

	statsJSON := fmt.Sprintf(`{
  "total_requests": %d,
  "successful_requests": %d,
  "failed_requests": %d,
  "cache_hits": %d,
  "cache_misses": %d,
  "success_rate": %.2f,
  "cache_hit_rate": %.2f
}`, total, success, failed, hits, misses,
		float64(success)/float64(max(total, 1)),
		float64(hits)/float64(max(hits+misses, 1)))

	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{
				URI:      "nytimes://server/stats",
				MIMEType: "application/json",
				Text:     statsJSON,
			},
		},
	}, nil
}

// Run starts the MCP server
func (s *Server) Run(ctx context.Context) error {
	log.Printf("Starting %s v%s", s.config.ServerName, s.config.ServerVersion)
	log.Printf("Cache: size=%d, TTL=%s", s.config.CacheSize, s.config.CacheTTL)
	log.Printf("Worker Pool: %d concurrent workers", s.workerPool.workers)
	log.Println("Thread-safe components: Cache (RWMutex), Rate Limiter, Worker Pool, Stats Tracker")

	if s.config.Transport == "http" {
		log.Printf("Starting HTTP server on port %s", s.config.Port)
		handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
			return s.createMCPServer()
		}, nil)

		http.Handle("/sse", handler)
		http.Handle("/messages", handler)
		return http.ListenAndServe(":"+s.config.Port, nil)
	}

	log.Println("Server ready. Listening on stdio...")
	// Run server with stdio transport
	mcpServer := s.createMCPServer()
	transport := &mcp.StdioTransport{}
	return mcpServer.Run(ctx, transport)
}

// Close shuts down the server gracefully
func (s *Server) Close() error {
	log.Println("Shutting down server...")
	if s.cache != nil {
		s.cache.Close()
	}
	return nil
}

// max returns the maximum of two int64 values
func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func (s *Server) handleGetArchive(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ArchiveInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetArchive(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: formatError(err)}}}, nil, nil
	}

	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Archive returned %d docs.", len(output.Result.Resp.Docs)),
			},
		},
	}
	return result, output, nil
}

func (s *Server) handleGetBooksList(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input BooksListInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetBooksList(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: formatError(err)}}}, nil, nil
	}

	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Found %d books in list %s.", output.Result.NumResults, output.Result.Results.ListName),
			},
		},
	}
	return result, output, nil
}

func (s *Server) handleGetBooksOverview(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input BooksOverviewInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetBooksOverview(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: formatError(err)}}}, nil, nil
	}

	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Overview returned %d lists.", len(output.Result.Results.Lists)),
			},
		},
	}
	return result, output, nil
}

func (s *Server) handleGetMostPopular(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MostPopularInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetMostPopular(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: formatError(err)}}}, nil, nil
	}

	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Found %d most popular articles.", output.Result.NumResults),
			},
		},
	}
	return result, output, nil
}

func (s *Server) handleGetRSS(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input RSSInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetRSS(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: formatError(err)}}}, nil, nil
	}

	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("RSS feed '%s' returned %d items.", output.Result.Channel.Title, len(output.Result.Channel.Items)),
			},
		},
	}
	return result, output, nil
}

func (s *Server) handleGetTimesWire(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input TimesWireInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetTimesWire(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: formatError(err)}}}, nil, nil
	}

	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Times Wire returned %d results.", output.Result.NumResults),
			},
		},
	}
	return result, output, nil
}

func (s *Server) handleGetTopStories(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input TopStoriesInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()
	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetTopStories(ctx, input)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: formatError(err)}}}, nil, nil
	}

	s.statsTracker.IncrementSuccessfulRequests()
	if output.CacheHit {
		s.statsTracker.IncrementCacheHit()
	} else {
		s.statsTracker.IncrementCacheMiss()
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Top Stories returned %d results.", output.Result.NumResults),
			},
		},
	}
	return result, output, nil
}
