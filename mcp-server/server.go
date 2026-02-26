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
	"log"
	"net/http"
	"strings"
	"sync"

	nytapi "nyt_api/api"
	"nyt_api/mcp-server/cache"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server holds the MCP server and its dependencies
type Server struct {
	mcpServer    *mcp.Server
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
	// Create cache
	cacheInst := cache.NewLRUCache(config.CacheSize, config.CacheTTL)

	// Create NY Times API client
	client := NewNYTClient(cacheInst)

	// Create worker pool (10 concurrent workers)
	workerPool := NewWorkerPool(10)

	// Create stats tracker
	statsTracker := &StatsTracker{}

	// Create MCP server
	mcpServer := mcp.NewServer(
		&mcp.Implementation{
			Name:    config.ServerName,
			Version: config.ServerVersion,
		},
		nil,
	)

	server := &Server{
		mcpServer:    mcpServer,
		client:       client,
		config:       config,
		cache:        cacheInst,
		workerPool:   workerPool,
		statsTracker: statsTracker,
	}

	// Register tools and resources
	server.registerTools()
	server.registerResources()

	return server, nil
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
func (s *Server) registerTools() {
	// Register search_articles tool
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "search_articles",
			Description: "Search NY Times articles with caching. Results are cached to reduce API calls and improve performance. Supports concurrent requests.",
		},
		s.handleSearchArticles,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "get_archive",
			Description: "Get NY Times archive for a specific month.",
		},
		s.handleGetArchive,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "get_books_list",
			Description: "Get Best Sellers list.",
		},
		s.handleGetBooksList,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "get_books_overview",
			Description: "Get Best Sellers overview.",
		},
		s.handleGetBooksOverview,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "get_most_popular",
			Description: "Get most popular articles (emailed, shared, viewed).",
		},
		s.handleGetMostPopular,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "get_rss",
			Description: "Get RSS feed for a section.",
		},
		s.handleGetRSS,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "get_times_wire",
			Description: "Get Times Wire content.",
		},
		s.handleGetTimesWire,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "get_top_stories",
			Description: "Get Top Stories for a section.",
		},
		s.handleGetTopStories,
	)
}

// registerResources registers MCP resources
func (s *Server) registerResources() {
	// Register cache statistics resource
	s.mcpServer.AddResource(
		&mcp.Resource{
			URI:         "nytimes://cache/stats",
			Name:        "Cache Statistics",
			Description: "Current cache statistics including hits, misses, and hit rate",
			MIMEType:    "application/json",
		},
		s.handleCacheStatsResource,
	)

	// Register server statistics resource
	s.mcpServer.AddResource(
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

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{Text: err.Error()},
			},
		}, nil, nil
	}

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
	output, err := s.client.SearchArticles(ctx, apiKey, input)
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

	// Update statisticsx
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
	log.Printf("Starting %s v%s on port %d", s.config.ServerName, s.config.ServerVersion, s.config.Port)
	log.Printf("Cache: size=%d, TTL=%s", s.config.CacheSize, s.config.CacheTTL)
	log.Printf("Worker Pool: %d concurrent workers", s.workerPool.workers)
	log.Println("Server ready. Listening on HTTP port...")
	log.Println("Thread-safe components: Cache (RWMutex), Rate Limiter, Worker Pool, Stats Tracker")

	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return s.mcpServer
	}, &mcp.StreamableHTTPOptions{JSONResponse: true})

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.Port),
		Handler: AuthMiddleware(handler),
	}

	go func() {
		<-ctx.Done()
		httpServer.Close()
	}()

	return httpServer.ListenAndServe()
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

type contextKey string

const apiKeyContextKey contextKey = "nyt_api_key"

// AuthMiddleware extracts the API key from the request headers
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-NYT-API-Key")
		if apiKey == "" {
			// Try Authorization header
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				apiKey = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		ctx := context.WithValue(r.Context(), apiKeyContextKey, apiKey)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// getAPIKey extracts the API key from context
func getAPIKey(ctx context.Context) (string, error) {
	apiKey, ok := ctx.Value(apiKeyContextKey).(string)
	if !ok || apiKey == "" {
		return "", fmt.Errorf("NYT API key is required. Please provide it via the 'Authorization: Bearer <key>' or 'X-NYT-API-Key' header")
	}
	return apiKey, nil
}

func (s *Server) handleGetArchive(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ArchiveInput,
) (*mcp.CallToolResult, interface{}, error) {
	s.statsTracker.IncrementTotalRequests()

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetArchive(ctx, apiKey, input)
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

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetBooksList(ctx, apiKey, input)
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

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetBooksOverview(ctx, apiKey, input)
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

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetMostPopular(ctx, apiKey, input)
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

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetRSS(ctx, apiKey, input)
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

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetTimesWire(ctx, apiKey, input)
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

	apiKey, err := getAPIKey(ctx)
	if err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	if err := s.workerPool.Acquire(ctx); err != nil {
		s.statsTracker.IncrementFailedRequests()
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Server busy: %v", err)}}}, nil, nil
	}
	defer s.workerPool.Release()

	output, err := s.client.GetTopStories(ctx, apiKey, input)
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
