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
	// TimesWireBaseURL is the base URL for the NY Times Newswire API.
	TimesWireBaseURL = "https://api.nytimes.com/svc/news/v3"
)

// WireArticle represents an article in the Times Newswire API.
type WireArticle struct {
	Section           string       `json:"section,omitempty"`
	Subsection        string       `json:"subsection,omitempty"`
	Title             string       `json:"title,omitempty"`
	Abstract          string       `json:"abstract,omitempty"`
	URI               string       `json:"uri,omitempty"`
	URL               string       `json:"url,omitempty"`
	ShortURL          string       `json:"short_url,omitempty"`
	Byline            string       `json:"byline,omitempty"`
	ThumbnailStandard string       `json:"thumbnail_standard,omitempty"`
	ItemType          string       `json:"item_type,omitempty"`
	Source            string       `json:"source,omitempty"`
	UpdatedDate       string       `json:"updated_date,omitempty"`
	CreatedDate       string       `json:"created_date,omitempty"`
	PublishedDate     string       `json:"published_date,omitempty"`
	MaterialTypeFacet string       `json:"material_type_facet,omitempty"`
	Kicker            string       `json:"kicker,omitempty"`
	Headline          string       `json:"headline,omitempty"`
	DesFacet          []string     `json:"des_facet,omitempty"`
	OrgFacet          interface{}  `json:"org_facet,omitempty"` // Can be string or array
	PerFacet          []string     `json:"per_facet,omitempty"`
	GeoFacet          []string     `json:"geo_facet,omitempty"`
	BlogName          string       `json:"blog_name,omitempty"`
	RelatedURLs       []RelatedURL `json:"related_urls,omitempty"`
	Multimedia        []WireMedia  `json:"multimedia,omitempty"`
}

// RelatedURL represents a related URL in a wire article.
type RelatedURL struct {
	SuggestedLinkText string `json:"suggested_link_text,omitempty"`
	URL               string `json:"url,omitempty"`
}

// WireMedia represents media content in a wire article.
type WireMedia struct {
	URL       string `json:"url,omitempty"`
	Format    string `json:"format,omitempty"`
	Height    int    `json:"height,omitempty"`
	Width     int    `json:"width,omitempty"`
	Type      string `json:"type,omitempty"`
	Subtype   string `json:"subtype,omitempty"`
	Caption   string `json:"caption,omitempty"`
	Copyright string `json:"copyright,omitempty"`
}

// WireResponse represents the response from the Times Newswire API.
type WireResponse struct {
	Status     string         `json:"status,omitempty"`
	Copyright  string         `json:"copyright,omitempty"`
	NumResults int            `json:"num_results,omitempty"`
	Results    []*WireArticle `json:"results,omitempty"`
}

// GetContent retrieves a stream of articles.
//
// Parameters:
//   - source: "all", "nyt", or "inyt"
//   - section: Section name or "all"
//   - limit: Number of results (default 20, max 500)
//   - offset: Starting point (default 0)
//   - apiKey: Your NY Times API key
func GetContent(source, section string, limit, offset int, apiKey string) (*WireResponse, error) {
	return GetContentWithContext(context.Background(), source, section, limit, offset, apiKey)
}

// GetContentWithContext retrieves a stream of articles with context support.
func GetContentWithContext(ctx context.Context, source, section string, limit, offset int, apiKey string) (*WireResponse, error) {
	if apiKey == "" {
		return nil, &ValidationError{Field: "apiKey", Message: "API key is required"}
	}
	if source == "" {
		return nil, &ValidationError{Field: "source", Message: "source is required"}
	}
	if section == "" {
		return nil, &ValidationError{Field: "section", Message: "section is required"}
	}

	// Apply rate limiting
	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	reqURL, err := buildContentURL(source, section, limit, offset, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to build request URL: %w", err)
	}

	return executeWireRequest(ctx, reqURL)
}

// GetContentByURL retrieves article metadata by URL.
//
// Parameters:
//   - url: The article URL
//   - apiKey: Your NY Times API key
func GetContentByURL(articleURL string, apiKey string) (*WireResponse, error) {
	return GetContentByURLWithContext(context.Background(), articleURL, apiKey)
}

// GetContentByURLWithContext retrieves article metadata by URL with context support.
func GetContentByURLWithContext(ctx context.Context, articleURL string, apiKey string) (*WireResponse, error) {
	if apiKey == "" {
		return nil, &ValidationError{Field: "apiKey", Message: "API key is required"}
	}

	if articleURL == "" {
		return nil, &ValidationError{Field: "url", Message: "article URL is required"}
	}

	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	reqURL, err := buildContentByURL(articleURL, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to build request URL: %w", err)
	}

	return executeWireRequest(ctx, reqURL)
}

func executeWireRequest(ctx context.Context, reqURL string) (*WireResponse, error) {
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

	var result WireResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, &APIError{
			StatusCode: http.StatusOK,
			Message:    fmt.Sprintf("failed to parse JSON response: %v", err),
			Response:   string(body),
		}
	}

	return &result, nil
}

func buildContentURL(source, section string, limit, offset int, apiKey string) (string, error) {
	baseURL, err := url.Parse(fmt.Sprintf("%s/content/%s/%s.json", TimesWireBaseURL, source, section))
	if err != nil {
		return "", err
	}

	query := baseURL.Query()
	query.Set("api-key", apiKey)
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if offset > 0 {
		query.Set("offset", fmt.Sprintf("%d", offset))
	}
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}

func buildContentByURL(articleURL, apiKey string) (string, error) {
	baseURL, err := url.Parse(fmt.Sprintf("%s/content.json", TimesWireBaseURL))
	if err != nil {
		return "", err
	}

	query := baseURL.Query()
	query.Set("api-key", apiKey)
	query.Set("url", articleURL)
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}
