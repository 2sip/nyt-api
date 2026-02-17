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
	// TopStoriesBaseURL is the base URL for the NY Times Top Stories API.
	TopStoriesBaseURL = "https://api.nytimes.com/svc/topstories/v2"
)

// TopStoryArticle represents an article in the Top Stories API.
type TopStoryArticle struct {
	Section           string          `json:"section,omitempty"`
	Subsection        string          `json:"subsection,omitempty"`
	Title             string          `json:"title,omitempty"`
	Abstract          string          `json:"abstract,omitempty"`
	URL               string          `json:"url,omitempty"`
	URI               string          `json:"uri,omitempty"`
	Byline            string          `json:"byline,omitempty"`
	ItemType          string          `json:"item_type,omitempty"`
	UpdatedDate       string          `json:"updated_date,omitempty"`
	CreatedDate       string          `json:"created_date,omitempty"`
	PublishedDate     string          `json:"published_date,omitempty"`
	MaterialTypeFacet string          `json:"material_type_facet,omitempty"`
	Kicker            string          `json:"kicker,omitempty"`
	DesFacet          []string        `json:"des_facet,omitempty"`
	OrgFacet          []string        `json:"org_facet,omitempty"`
	PerFacet          []string        `json:"per_facet,omitempty"`
	GeoFacet          []string        `json:"geo_facet,omitempty"`
	Multimedia        []TopStoryMedia `json:"multimedia,omitempty"`
	ShortURL          string          `json:"short_url,omitempty"`
}

// TopStoryMedia represents media content in a top story.
type TopStoryMedia struct {
	URL       string `json:"url,omitempty"`
	Format    string `json:"format,omitempty"`
	Height    int    `json:"height,omitempty"`
	Width     int    `json:"width,omitempty"`
	Type      string `json:"type,omitempty"`
	Subtype   string `json:"subtype,omitempty"`
	Caption   string `json:"caption,omitempty"`
	Copyright string `json:"copyright,omitempty"`
}

// TopStoriesResponse represents the response from the Top Stories API.
type TopStoriesResponse struct {
	Status      string             `json:"status,omitempty"`
	Copyright   string             `json:"copyright,omitempty"`
	Section     string             `json:"section,omitempty"`
	LastUpdated string             `json:"last_updated,omitempty"`
	NumResults  int                `json:"num_results,omitempty"`
	Results     []*TopStoryArticle `json:"results,omitempty"`
}

// GetTopStories retrieves the top stories for a specific section.
//
// Parameters:
//   - section: Section name (e.g., "home", "arts", "science")
//   - apiKey: Your NY Times API key
func GetTopStories(section string, apiKey string) (*TopStoriesResponse, error) {
	return GetTopStoriesWithContext(context.Background(), section, apiKey)
}

// GetTopStoriesWithContext retrieves the top stories with context support.
func GetTopStoriesWithContext(ctx context.Context, section string, apiKey string) (*TopStoriesResponse, error) {
	if apiKey == "" {
		return nil, &ValidationError{Field: "apiKey", Message: "API key is required"}
	}
	if section == "" {
		return nil, &ValidationError{Field: "section", Message: "section is required"}
	}

	// Apply rate limiting
	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	reqURL, err := buildTopStoriesURL(section, apiKey)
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

	var result TopStoriesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, &APIError{
			StatusCode: http.StatusOK,
			Message:    fmt.Sprintf("failed to parse JSON response: %v", err),
			Response:   string(body),
		}
	}

	return &result, nil
}

func buildTopStoriesURL(section, apiKey string) (string, error) {
	baseURL, err := url.Parse(fmt.Sprintf("%s/%s.json", TopStoriesBaseURL, section))
	if err != nil {
		return "", err
	}

	query := baseURL.Query()
	query.Set("api-key", apiKey)
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}
