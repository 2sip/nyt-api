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

	// Rate limiting might not be strictly required for RSS as per docs "No API key is required",
	// but it's good practice to respect general site limits.
	// However, usually RSS feeds are cached and served statically.
	// We'll skip rate limiting for RSS to be safe or use a separate limiter if needed.
	// For now, let's assume standard scraping etiquette applies.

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
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var feed RSSFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("failed to parse XML response: %w", err)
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
