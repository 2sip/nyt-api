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

const (
	// APIBaseURL is the base URL for the NY Times Article Search API.
	APIBaseURL = "https://api.nytimes.com/svc/search/v2/articlesearch.json"
)

// EndPoint represents an API endpoint configuration.
// This struct is currently not used in the main API implementation.
type EndPoint struct {
	host     string
	basePath string
	endPoint string
}

// FilterQuery represents advanced filter options for the Article Search API.
// These fields can be used to construct complex Lucene-syntax filter queries.
// Most users should use the SearchParams.FilterQuery string field instead.
//
// Note: This struct is provided for reference but is not currently used in the main API.
// Use SearchParams.FilterQuery with Lucene syntax for filtering.
type FilterQuery struct {
	Body                   []string `json:"body,omitempty"`                      // Multiple tokens
	BodySearch             []string `json:"body.search,omitempty"`               // Left-edge n-grams
	CreativeWorks          string   `json:"creative_works,omitempty"`            // Single token
	CreativeWorksContains  []string `json:"creative_works.contains,omitempty"`   // Multiple tokens
	DayofWeek              string   `json:"day_of_week,omitempty"`               // Single token
	DocumentType           string   `json:"document_type,omitempty"`             // Case-sensitive exact match
	Glocations             string   `json:"glocations,omitempty"`                // Single token
	GlocationsContains     []string `json:"glocations.contains,omitempty"`       // Multiple tokens
	Headline               []string `json:"headline,omitempty"`                  // Multiple tokens
	HeadlineSearch         []string `json:"headline.search,omitempty"`           // Left-edge n-grams
	Kicker                 string   `json:"kicker,omitempty"`                    // Single token
	KickerContains         []string `json:"kicker.contains,omitempty"`           // Multiple tokens
	NewsDesk               string   `json:"news_desk,omitempty"`                 // Single token
	NewsDeskContains       []string `json:"news_desk.contains,omitempty"`        // Multiple tokens
	Organizations          string   `json:"organizations,omitempty"`             // Single token
	OrganizationsContains  []string `json:"organizations.contains,omitempty"`    // Multiple tokens
	Persons                string   `json:"persons,omitempty"`                   // Single token
	PersonsContains        []string `json:"persons.contains,omitempty"`          // Multiple tokens
	PubDate                string   `json:"pub_date,omitempty"`                  // Timestamp (YYYY-MM-DD)
	PubYear                int      `json:"pub_year,omitempty"`                  // Integer
	Secpg                  []string `json:"secpg,omitempty"`                     // Multiple tokens
	Source                 string   `json:"source,omitempty"`                    // Single token
	SourceContains         []string `json:"source.contains,omitempty"`           // Multiple tokens
	Subject                string   `json:"subject,omitempty"`                   // Single token
	SubjectContains        []string `json:"subject.contains,omitempty"`          // Multiple tokens
	SectionName            string   `json:"section_name,omitempty"`              // Single token
	SectionNameContains    []string `json:"section_name.contains,omitempty"`     // Multiple tokens
	TypeOfMaterial         string   `json:"type_of_material,omitempty"`          // Single token
	TypeOfMaterialContains []string `json:"type_of_material.contains,omitempty"` // Multiple tokens
	WebUrl                 string   `json:"web_url,omitempty"`                   // Single token (case-sensitive)
	WordCount              int      `json:"word_count,omitempty"`                // Integer

}

// Facet represents faceted search options.
// This struct is currently not used in the main API implementation.
type Facet struct {
	facets []string
}

// MultiMediaT represents multimedia content associated with an article.
// This includes images, videos, and other media with their metadata.
// Simplified per API spec (Sep 2025).
type MultiMediaT struct {
	Rank      int     `json:"rank,omitempty"`
	SubType   string  `json:"subtype,omitempty"`
	Caption   string  `json:"caption,omitempty"`
	Credit    string  `json:"credit,omitempty"`
	Type      string  `json:"type,omitempty"`
	URL       string  `json:"url,omitempty"`
	Height    int     `json:"height,omitempty"`
	Width     int     `json:"width,omitempty"`
	Default   *ImageT `json:"default,omitempty"`
	Thumbnail *ImageT `json:"thumbnail,omitempty"` // Corrected spelling based on live API
	CropName  string  `json:"crop_name,omitempty"`
}

// ImageT represents an image asset with its dimensions and URL.
type ImageT struct {
	URL    string `json:"url,omitempty"`
	Height int    `json:"height,omitempty"`
	Width  int    `json:"width,omitempty"`
}

// HeadlineT contains various headline formats for an article.
type HeadlineT struct {
	Main          string `json:"main,omitempty"`
	Kicker        string `json:"kicker,omitempty"`
	ContentKicker string `json:"content_kicker,omitempty"`
	PrintHeadline string `json:"print_headline,omitempty"`
	Name          string `json:"name,omitempty"`
	Seo           string `json:"seo,omitempty"`
	Sub           string `json:"sub,omitempty"`
}

// KeywordT represents a keyword or tag associated with an article.
type KeywordT struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
	Rank  int    `json:"rank,omitempty"`
	Major string `json:"major,omitempty"`
}

// PersonT represents a person mentioned in or associated with an article.
type PersonT struct {
	FirstName    string `json:"firstname,omitempty"`
	MiddleName   string `json:"middlename,omitempty"`
	LastName     string `json:"lastname,omitempty"`
	Qualifier    string `json:"qualifier,omitempty"`
	Title        string `json:"title,omitempty"`
	Role         string `json:"role,omitempty"`
	Organization string `json:"organization,omitempty"`
	Rank         int    `json:"rank,omitempty"`
}

// BylineT contains byline information for an article, including authors and organizations.
type BylineT struct {
	Original     string     `json:"original,omitempty"`
	Person       *[]PersonT `json:"person,omitempty"`
	Organization string     `json:"organization,omitempty"`
}

// ArticleT represents a single New York Times article with all its metadata.
// This is the main data structure returned by the Article Search API.
type ArticleT struct {
	WebUrl         string         `json:"web_url,omitempty"`
	Snippet        string         `json:"snippet,omitempty"`
	PrintPage      string         `json:"print_page,omitempty"`
	PrintSection   string         `json:"print_section,omitempty"`
	Source         string         `json:"source,omitempty"`
	Media          *MultiMediaT   `json:"multimedia,omitempty"`
	Headline       *HeadlineT     `json:"headline,omitempty"`
	Keywords       []*KeywordT    `json:"keywords,omitempty"`
	PubDate        string         `json:"pub_date,omitempty"`
	DocumentType   string         `json:"document_type,omitempty"`
	NewsDesk       string         `json:"news_desk,omitempty"`
	SectionName    string         `json:"section_name,omitempty"`
	Byline         *BylineT       `json:"byline,omitempty"`
	TypeOfMaterial string         `json:"type_of_material,omitempty"`
	Id             string         `json:"_id,omitempty"`
	URI            string         `json:"uri,omitempty"`
}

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

// Response contains the main response data from the Article Search API.
type Response struct {
	// Docs is the array of articles returned by the search.
	Docs []*ArticleT `json:"docs,omitempty"`

	// MetaData contains metadata about the search results.
	MetaData *MetaT `json:"metadata,omitempty"`
}

// MetaT contains metadata about the search results.
type MetaT struct {
	// Hits is the total number of articles matching the search query.
	Hits int `json:"hits,omitempty"`

	// Offset is the starting position of the current page of results.
	Offset int `json:"offset,omitempty"`

	// Time is the response time in milliseconds.
	Time int `json:"time,omitempty"`
}

// ArticleSearchResult is the top-level response from the Article Search API.
type ArticleSearchResult struct {
	// Status indicates the API response status (e.g., "OK").
	Status string `json:"status,omitempty"`

	// Copyright contains the copyright notice.
	Copyright string `json:"copyright,omitempty"`

	// Resp contains the actual search results and metadata.
	Resp *Response `json:"response,omitempty"`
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
