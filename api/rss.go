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
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	// RSSBaseURL is the base URL for the NY Times RSS feeds.
	RSSBaseURL = "https://rss.nytimes.com/services/xml/rss/nyt"
)

// RSSFeed represents the root RSS element.
type RSSFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Channel RSSChannel `xml:"channel"`
}

// RSSChannel represents the RSS channel element.
type RSSChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	Copyright     string    `xml:"copyright"`
	LastBuildDate string    `xml:"lastBuildDate"`
	Image         RSSImage  `xml:"image"`
	Items         []RSSItem `xml:"item"`
}

// RSSImage represents the channel image.
type RSSImage struct {
	URL   string `xml:"url"`
	Title string `xml:"title"`
	Link  string `xml:"link"`
}

// RSSItem represents an article item in the feed.
type RSSItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        string   `xml:"guid"`
	Description string   `xml:"description"`
	Creator     string   `xml:"creator"`
	PubDate     string   `xml:"pubDate"`
	Category    []string `xml:"category"`
	Media       RSSMedia `xml:"content"`
}

// RSSMedia represents media content in an item.
type RSSMedia struct {
	URL         string `xml:"url,attr"`
	Medium      string `xml:"medium,attr"`
	Height      int    `xml:"height,attr"`
	Width       int    `xml:"width,attr"`
	Description string `xml:"description"`
	Credit      string `xml:"credit"`
}

// GetRSSFeed retrieves the RSS feed for a specific section.
// No API key is required.
//
// Parameters:
//   - section: Section name (e.g., "HomePage", "World", "Technology")
//
// Returns:
//   - *RSSFeed: The parsed RSS feed
//   - error: Any error that occurred
func GetRSSFeed(section string) (*RSSFeed, error) {
	return GetRSSFeedWithContext(context.Background(), section)
}

// GetRSSFeedWithContext retrieves the RSS feed with context support.
func GetRSSFeedWithContext(ctx context.Context, section string) (*RSSFeed, error) {
	if section == "" {
		section = "HomePage"
	}

	// Apply rate limiting for consistency with all other APIs
	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	reqURL, err := buildRSSURL(section)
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

	var feed RSSFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, &APIError{
			StatusCode: http.StatusOK,
			Message:    fmt.Sprintf("failed to parse XML response: %v", err),
			Response:   string(body),
		}
	}

	return &feed, nil
}

func buildRSSURL(section string) (string, error) {
	baseURL, err := url.Parse(fmt.Sprintf("%s/%s.xml", RSSBaseURL, section))
	if err != nil {
		return "", err
	}
	return baseURL.String(), nil
}
