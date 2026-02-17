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

package nytapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	// ArchiveBaseURL is the base URL for the NY Times Archive API.
	ArchiveBaseURL = "https://api.nytimes.com/svc/archive/v1"
)

// GetArchive retrieves the list of articles for a specific year and month.
// The response can be large (~20mb).
//
// Parameters:
//   - year: The year (e.g. 2024)
//   - month: The month (1-12)
//   - apiKey: Your NY Times API key
//
// Returns:
//   - *ArticleSearchResult: The search results (reused struct as format is same as Article Search)
//   - error: Any error that occurred
func GetArchive(year, month int, apiKey string) (*ArticleSearchResult, error) {
	return GetArchiveWithContext(context.Background(), year, month, apiKey)
}

// GetArchiveWithContext retrieves the list of articles for a specific year and month with context support.
func GetArchiveWithContext(ctx context.Context, year, month int, apiKey string) (*ArticleSearchResult, error) {
	if apiKey == "" {
		return nil, &ValidationError{Field: "apiKey", Message: "API key is required"}
	}
	if year < 1851 || year > time.Now().Year() {
		return nil, &ValidationError{Field: "year", Message: fmt.Sprintf("invalid year: %d (must be between 1851 and current year)", year)}
	}
	if month < 1 || month > 12 {
		return nil, &ValidationError{Field: "month", Message: fmt.Sprintf("invalid month: %d", month)}
	}

	// Apply rate limiting
	if err := waitForRateLimit(context.Background()); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	// Build the request URL
	reqURL, err := buildArchiveURL(year, month, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to build request URL: %w", err)
	}

	// Create HTTP client with timeout (longer timeout for archive as it's large)
	client := &http.Client{
		Timeout: 60 * time.Second,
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
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &result, nil
}

func buildArchiveURL(year, month int, apiKey string) (string, error) {
	baseURL, err := url.Parse(fmt.Sprintf("%s/%d/%d.json", ArchiveBaseURL, year, month))
	if err != nil {
		return "", err
	}

	query := baseURL.Query()
	query.Set("api-key", apiKey)
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}
