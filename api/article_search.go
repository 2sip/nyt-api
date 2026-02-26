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

// Filters represents the structured fields available for filtering.
// These map to the Lucene filter fields in the API.
type Filters struct {
	Body           []string // field: body
	Headline       []string // field: headline
	NewsDesk       []string // field: news_desk (or desk)
	SectionName    []string // field: section_name
	Glocations     []string // field: glocations
	Persons        []string // field: persons
	Organizations  []string // field: organizations
	Subject        []string // field: subject
	TypeOfMaterial []string // field: type_of_material
	Source         []string // field: source (or source.vernacular)
	DayOfWeek      []string // field: day_of_week
	DocumentType   []string // field: document_type
	PubYear        int      // field: pub_year (exact match)
}

// SearchParams contains all parameters for the Article Search API request.
// Only APIKey is required; all other fields are optional.
//
// Example:
//
//	params := SearchParams{
//	    Query:       "climate change",
//	    Filters: &Filters{
//	        NewsDesk: []string{"Science", "Technology"},
//	    },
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
	// If Filters struct is provided, this field is ignored or appended depending on implementation logic.
	// Current implementation: Filters struct takes precedence if both are set, or one is chosen.
	// To be safe: Use either FilterQuery OR Filters.
	FilterQuery string

	// Filters allows structured construction of the filter query.
	Filters *Filters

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

// Validate checks if the search parameters are valid.
func (p SearchParams) Validate() error {
	// Validate required parameters
	if p.APIKey == "" {
		return &ValidationError{Field: "APIKey", Message: "API key is required"}
	}
	if p.Page < 0 || p.Page > 100 {
		return errors.New("page must be between 0 and 100")
	}
	if p.Sort != "" && p.Sort != "newest" && p.Sort != "oldest" && p.Sort != "relevance" && p.Sort != "best" {
		return errors.New("sort must be one of: newest, oldest, relevance, best")
	}
	if p.BeginDate != "" {
		if len(p.BeginDate) != 8 {
			return errors.New("begin_date must be YYYYMMDD")
		}
		if _, err := time.Parse("20060102", p.BeginDate); err != nil {
			return fmt.Errorf("invalid begin_date format: %v", err)
		}
	}
	if p.EndDate != "" {
		if len(p.EndDate) != 8 {
			return errors.New("end_date must be YYYYMMDD")
		}
		if _, err := time.Parse("20060102", p.EndDate); err != nil {
			return fmt.Errorf("invalid end_date format: %v", err)
		}
	}
	return nil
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
	if err := params.Validate(); err != nil {
		return nil, err
	}

	// Apply rate limiting
	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second} // Default retry
	}

	// Build the request URL with query parameters
	reqURL, err := buildRequestURL(params)
	if err != nil {
		return nil, fmt.Errorf("failed to build request URL: %w", err)
	}

	// Create HTTP client with timeout.
	// This 30-second timeout acts as a default safety upper bound.
	// Since we use http.NewRequestWithContext below, the request will also be cancelled
	// if the passed context is cancelled or expires before this timeout.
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
		return nil, &NetworkError{Err: err, URL: reqURL}
	}
	defer resp.Body.Close()

	// Check for HTTP errors
	// Check for HTTP errors
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    "API request failed",
			Response:   string(body),
		}
	}

	// Read and parse the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &NetworkError{Err: err, URL: reqURL}
	}

	var result ArticleSearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, &APIError{
			StatusCode: http.StatusOK,
			Message:    fmt.Sprintf("failed to parse JSON response: %v", err),
			Response:   string(body),
		}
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

	// Build filter query string
	fq := params.FilterQuery
	if params.Filters != nil {
		structuredFQ := buildFilterQuery(params.Filters)
		if structuredFQ != "" {
			if fq != "" {
				fq = fmt.Sprintf("(%s) AND (%s)", fq, structuredFQ)
			} else {
				fq = structuredFQ
			}
		}
	}

	if fq != "" {
		query.Set("fq", fq)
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

// buildFilterQuery converts the Filters struct into a Lucene query string.
func buildFilterQuery(f *Filters) string {
	var parts []string

	addPart := func(field string, values []string) {
		if len(values) > 0 {
			quotedValues := make([]string, len(values))
			for i, v := range values {
				quotedValues[i] = fmt.Sprintf(`"%s"`, strings.ReplaceAll(v, `"`, `\"`))
			}
			parts = append(parts, fmt.Sprintf(`%s:(%s)`, field, strings.Join(quotedValues, " ")))
		}
	}

	addPart("body", f.Body)
	addPart("headline", f.Headline)
	addPart("news_desk", f.NewsDesk)
	addPart("section_name", f.SectionName)
	addPart("glocations", f.Glocations)
	addPart("persons", f.Persons)
	addPart("organizations", f.Organizations)
	addPart("subject", f.Subject)
	addPart("type_of_material", f.TypeOfMaterial)
	addPart("source", f.Source)
	addPart("day_of_week", f.DayOfWeek)
	addPart("document_type", f.DocumentType)

	if f.PubYear > 0 {
		parts = append(parts, fmt.Sprintf("pub_year:%d", f.PubYear))
	}

	return strings.Join(parts, " AND ")
}
