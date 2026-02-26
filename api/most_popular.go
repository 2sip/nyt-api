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
	// MostPopularBaseURL is the base URL for the NY Times Most Popular API.
	MostPopularBaseURL = "https://api.nytimes.com/svc/mostpopular/v2"
)

// PopularArticle represents an article in the Most Popular API response.
type PopularArticle struct {
	URL           string         `json:"url,omitempty"`
	AdxKeywords   string         `json:"adx_keywords,omitempty"`
	Subsection    string         `json:"subsection,omitempty"`
	Section       string         `json:"section,omitempty"`
	ID            int64          `json:"id,omitempty"`
	AssetID       int64          `json:"asset_id,omitempty"`
	NYTDSection   string         `json:"nytdsection,omitempty"`
	Byline        string         `json:"byline,omitempty"`
	Type          string         `json:"type,omitempty"`
	Title         string         `json:"title,omitempty"`
	Abstract      string         `json:"abstract,omitempty"`
	PublishedDate string         `json:"published_date,omitempty"`
	Source        string         `json:"source,omitempty"`
	Updated       string         `json:"updated,omitempty"`
	DesFacet      []string       `json:"des_facet,omitempty"`
	OrgFacet      []string       `json:"org_facet,omitempty"`
	PerFacet      []string       `json:"per_facet,omitempty"`
	GeoFacet      []string       `json:"geo_facet,omitempty"`
	Media         []PopularMedia `json:"media,omitempty"`
	URI           string         `json:"uri,omitempty"`
}

// PopularMedia represents media content in the Most Popular API.
type PopularMedia struct {
	Type                   string          `json:"type,omitempty"`
	SubType                string          `json:"subtype,omitempty"`
	Caption                string          `json:"caption,omitempty"`
	Copyright              string          `json:"copyright,omitempty"`
	ApprovedForSyndication int             `json:"approved_for_syndication,omitempty"`
	MediaMetadata          []MediaMetadata `json:"media-metadata,omitempty"`
}

// MediaMetadata represents metadata for media in the Most Popular API.
type MediaMetadata struct {
	URL    string `json:"url,omitempty"`
	Format string `json:"format,omitempty"`
	Height int    `json:"height,omitempty"`
	Width  int    `json:"width,omitempty"`
}

// PopularResponse represents the response from the Most Popular API.
type PopularResponse struct {
	Status     string            `json:"status,omitempty"`
	Copyright  string            `json:"copyright,omitempty"`
	NumResults int               `json:"num_results,omitempty"`
	Results    []*PopularArticle `json:"results,omitempty"`
}

// GetMostEmailed retrieves the most emailed articles for the specified period.
//
// Parameters:
//   - period: Time period in days (1, 7, or 30)
//   - apiKey: Your NY Times API key
func GetMostEmailed(period int, apiKey string) (*PopularResponse, error) {
	return GetMostEmailedWithContext(context.Background(), period, apiKey)
}

// GetMostEmailedWithContext retrieves the most emailed articles with context support.
func GetMostEmailedWithContext(ctx context.Context, period int, apiKey string) (*PopularResponse, error) {
	return getPopularArticles(ctx, "emailed", period, "", apiKey)
}

// GetMostShared retrieves the most shared articles for the specified period and share type.
//
// Parameters:
//   - period: Time period in days (1, 7, or 30)
//   - shareType: Share type (e.g., "facebook"). If empty, defaults to no share type in URL.
//   - apiKey: Your NY Times API key
func GetMostShared(period int, shareType, apiKey string) (*PopularResponse, error) {
	return GetMostSharedWithContext(context.Background(), period, shareType, apiKey)
}

// GetMostSharedWithContext retrieves the most shared articles with context support.
func GetMostSharedWithContext(ctx context.Context, period int, shareType, apiKey string) (*PopularResponse, error) {
	return getPopularArticles(ctx, "shared", period, shareType, apiKey)
}

// GetMostViewed retrieves the most viewed articles for the specified period.
//
// Parameters:
//   - period: Time period in days (1, 7, or 30)
//   - apiKey: Your NY Times API key
func GetMostViewed(period int, apiKey string) (*PopularResponse, error) {
	return GetMostViewedWithContext(context.Background(), period, apiKey)
}

// GetMostViewedWithContext retrieves the most viewed articles with context support.
func GetMostViewedWithContext(ctx context.Context, period int, apiKey string) (*PopularResponse, error) {
	return getPopularArticles(ctx, "viewed", period, "", apiKey)
}

func getPopularArticles(ctx context.Context, resourceType string, period int, shareType, apiKey string) (*PopularResponse, error) {
	if apiKey == "" {
		return nil, &ValidationError{Field: "apiKey", Message: "API key is required"}
	}
	if resourceType == "" {
		return nil, &ValidationError{Field: "resourceType", Message: "resource type is required"}
	}
	// Section is not used in this API

	if period != 1 && period != 7 && period != 30 {
		return nil, &ValidationError{Field: "period", Message: fmt.Sprintf("invalid period: %d (must be 1, 7, or 30)", period)}
	}

	// Apply rate limiting
	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	reqURL, err := buildPopularURL(resourceType, period, shareType, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to build request URL: %w", err)
	}

	// Create HTTP client with 30 second timeout (standard for API requests)
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, &NetworkError{Err: err, URL: reqURL}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    "API request failed",
			Response:   string(body),
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &NetworkError{Err: err, URL: reqURL}
	}

	var result PopularResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, &APIError{
			StatusCode: http.StatusOK,
			Message:    fmt.Sprintf("failed to parse JSON response: %v", err),
			Response:   string(body),
		}
	}

	return &result, nil
}

func buildPopularURL(resourceType string, period int, shareType, apiKey string) (string, error) {
	var urlStr string
	if resourceType == "shared" && shareType != "" {
		urlStr = fmt.Sprintf("%s/%s/%d/%s.json", MostPopularBaseURL, resourceType, period, shareType)
	} else {
		urlStr = fmt.Sprintf("%s/%s/%d.json", MostPopularBaseURL, resourceType, period)
	}

	baseURL, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}

	query := baseURL.Query()
	query.Set("api-key", apiKey)
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}
