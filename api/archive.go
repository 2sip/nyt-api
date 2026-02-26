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
