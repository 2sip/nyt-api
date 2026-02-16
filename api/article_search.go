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

// Package nytapi provides a Go client for the New York Times Article Search API.
//
// This package allows you to search New York Times articles from 1851 to present,
// with built-in rate limiting to automatically respect API limits (10 calls/min, 4000 calls/day).
//
// Basic usage:
//
//	params := nytapi.SearchParams{
//	    Query:  "climate change",
//	    APIKey: "your-api-key",
//	    Sort:   "newest",
//	}
//	result, err := nytapi.SearchArticles(params)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// For more control with context support:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	result, err := nytapi.SearchArticlesWithContext(ctx, params)
//
// See https://developer.nytimes.com/docs/articlesearch-product/1/overview for API documentation.
package nytapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	// APIBaseURL is the base URL for the NY Times Article Search API.
	// It is a variable to allow overriding in tests.
	APIBaseURL = "https://api.nytimes.com/svc/search/v2/articlesearch.json"
)

// SearchParams contains all parameters for the Article Search API request.
// Only APIKey is required; all other fields are optional.
//
// Example:
//
//	params := SearchParams{
//	    Query:       "climate change",
//	    FilterQuery: `news_desk:("Science")`,
//	    BeginDate:   "20240101",
//	    EndDate:     "20241231",
//	    Sort:        "newest",
//	    Page:        0,
//	    APIKey:      "your-api-key",
//	}
type SearchParams struct {
	// Query is the main search query string (q parameter).
	// Searches article body, headline, and byline for matches.
	Query string

	// FilterQuery is a Lucene-syntax filter query (fq parameter).
	// Example: `news_desk:("Sports" "Foreign")` or `glocations:("NEW YORK CITY")`
	FilterQuery string

	// BeginDate filters articles published on or after this date.
	// Format: YYYYMMDD (e.g., "20240101" for January 1, 2024)
	BeginDate string

	// EndDate filters articles published on or before this date.
	// Format: YYYYMMDD (e.g., "20241231" for December 31, 2024)
	EndDate string

	// Page specifies which page of results to return (0-based).
	// Each page contains up to 10 results. Maximum: 100 pages (1000 results total).
	Page int

	// Sort specifies the sort order: "newest", "oldest", or "relevance".
	// Default is "relevance" if not specified.
	Sort string

	// FL specifies which fields to return in the response.
	// Example: []string{"web_url", "headline", "pub_date"}
	// If not specified, all fields are returned.
	FL []string

	// APIKey is your NY Times API key (required).
	// Get one at https://developer.nytimes.com/
	APIKey string
}

// SearchArticles performs a search using the NY Times Article Search API.
// It automatically respects rate limits (10 calls/min, 4000 calls/day).
//
// This is a convenience wrapper around SearchArticlesWithContext that uses
// context.Background(). For more control over cancellation and timeouts,
// use SearchArticlesWithContext instead.
//
// Parameters:
//   - params: Search parameters including query, filters, and API key
//
// Returns:
//   - *ArticleSearchResult: The search results including articles and metadata
//   - error: Any error that occurred during the search
//
// Example:
//
//	params := nytapi.SearchParams{
//	    Query:  "climate change",
//	    APIKey: "your-api-key",
//	    Sort:   "newest",
//	}
//	result, err := nytapi.SearchArticles(params)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Found %d articles\n", result.Resp.MetaData.Hits)
func SearchArticles(params SearchParams) (*ArticleSearchResult, error) {
	return SearchArticlesWithContext(context.Background(), params)
}

// SearchArticlesWithContext performs a search using the NY Times Article Search API
// with context support for cancellation, timeouts, and deadlines.
// It automatically respects rate limits (10 calls/min, 4000 calls/day).
//
// The function will wait for available rate limit tokens before making the API request.
// If the context is cancelled or times out while waiting, the function returns immediately
// with an error.
//
// Parameters:
//   - ctx: Context for cancellation and timeout control
//   - params: Search parameters including query, filters, and API key
//
// Returns:
//   - *ArticleSearchResult: The search results including articles and metadata
//   - error: Any error that occurred, including context cancellation, timeout, or API errors
//
// Example with timeout:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//
//	params := nytapi.SearchParams{
//	    Query:  "technology",
//	    APIKey: "your-api-key",
//	}
//	result, err := nytapi.SearchArticlesWithContext(ctx, params)
//	if err != nil {
//	    if errors.Is(err, context.DeadlineExceeded) {
//	        log.Println("Request timed out")
//	    }
//	    return err
//	}
func SearchArticlesWithContext(ctx context.Context, params SearchParams) (*ArticleSearchResult, error) {
	if params.APIKey == "" {
		return nil, errors.New("API key is required")
	}

	// Wait for rate limit tokens (respects both minute and day limits)
	if err := waitForRateLimit(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter error: %w", err)
	}

	// Build the request URL with query parameters
	reqURL, err := buildRequestURL(params)
	if err != nil {
		return nil, fmt.Errorf("failed to build request URL: %w", err)
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Make the GET request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make API request: %w", err)
	}
	defer resp.Body.Close()

	// Check for HTTP errors
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Read and parse the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ArticleSearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &result, nil
}

// buildRequestURL constructs the full API request URL with query parameters.
// It takes the search parameters and encodes them into a properly formatted URL.
//
// Parameters:
//   - params: Search parameters to encode into the URL
//
// Returns:
//   - string: The complete URL with encoded query parameters
//   - error: Any error that occurred during URL construction
func buildRequestURL(params SearchParams) (string, error) {
	baseURL, err := url.Parse(APIBaseURL)
	if err != nil {
		return "", err
	}

	query := baseURL.Query()

	// Add required API key
	query.Set("api-key", params.APIKey)

	// Add optional parameters
	if params.Query != "" {
		query.Set("q", params.Query)
	}

	if params.FilterQuery != "" {
		query.Set("fq", params.FilterQuery)
	}

	if params.BeginDate != "" {
		query.Set("begin_date", params.BeginDate)
	}

	if params.EndDate != "" {
		query.Set("end_date", params.EndDate)
	}

	if params.Page > 0 {
		query.Set("page", fmt.Sprintf("%d", params.Page))
	}

	if params.Sort != "" {
		query.Set("sort", params.Sort)
	}

	if len(params.FL) > 0 {
		query.Set("fl", strings.Join(params.FL, ","))
	}

	baseURL.RawQuery = query.Encode()
	return baseURL.String(), nil
}
