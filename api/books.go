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
	// BooksBaseURL is the base URL for the NY Times Books API.
	BooksBaseURL = "https://api.nytimes.com/svc/books/v3"
)

// Book represents a book on the Best Sellers list.
type Book struct {
	Rank             int    `json:"rank,omitempty"`
	RankLastWeek     int    `json:"rank_last_week,omitempty"`
	WeeksOnList      int    `json:"weeks_on_list,omitempty"`
	Asterisk         int    `json:"asterisk,omitempty"`
	Dagger           int    `json:"dagger,omitempty"`
	PrimaryISBN13    string `json:"primary_isbn13,omitempty"`
	Publisher        string `json:"publisher,omitempty"`
	Description      string `json:"description,omitempty"`
	Title            string `json:"title,omitempty"`
	Author           string `json:"author,omitempty"`
	Contributor      string `json:"contributor,omitempty"`
	BookImage        string `json:"book_image,omitempty"`
	AmazonProductURL string `json:"amazon_product_url,omitempty"`
	AgeGroup         string `json:"age_group,omitempty"`
	BookReviewLink   string `json:"book_review_link,omitempty"`
	SundayReviewLink string `json:"sunday_review_link,omitempty"`
}

// ListResults represents the results for a specific Best Sellers list.
type ListResults struct {
	ListName              string        `json:"list_name,omitempty"`
	ListNameEncoded       string        `json:"list_name_encoded,omitempty"`
	DisplayName           string        `json:"display_name,omitempty"`
	BestsellersDate       string        `json:"bestsellers_date,omitempty"`
	PublishedDate         string        `json:"published_date,omitempty"`
	PreviousPublishedDate string        `json:"previous_published_date,omitempty"`
	NextPublishedDate     string        `json:"next_published_date,omitempty"`
	NormalListEndsAt      int           `json:"normal_list_ends_at,omitempty"`
	Updated               string        `json:"updated,omitempty"`
	Books                 []Book        `json:"books,omitempty"`
	Corrections           []interface{} `json:"corrections,omitempty"`
}

// ListResponse represents the response for a specific Best Sellers list.
type ListResponse struct {
	Status     string      `json:"status,omitempty"`
	Copyright  string      `json:"copyright,omitempty"`
	NumResults int         `json:"num_results,omitempty"`
	Results    ListResults `json:"results,omitempty"`
}

// OverviewList represents a list within the overview response.
type OverviewList struct {
	ListID          int    `json:"list_id,omitempty"`
	ListName        string `json:"list_name,omitempty"`
	ListNameEncoded string `json:"list_name_encoded,omitempty"`
	DisplayName     string `json:"display_name,omitempty"`
	Updated         string `json:"updated,omitempty"`
	ListImage       string `json:"list_image,omitempty"`
	Books           []Book `json:"books,omitempty"`
}

// OverviewResults represents the results for the Best Sellers overview.
type OverviewResults struct {
	BestsellersDate       string         `json:"bestsellers_date,omitempty"`
	PublishedDate         string         `json:"published_date,omitempty"`
	PreviousPublishedDate string         `json:"previous_published_date,omitempty"`
	NextPublishedDate     string         `json:"next_published_date,omitempty"`
	Lists                 []OverviewList `json:"lists,omitempty"`
}

// OverviewResponse represents the response for the Best Sellers overview.
type OverviewResponse struct {
	Status     string          `json:"status,omitempty"`
	Copyright  string          `json:"copyright,omitempty"`
	NumResults int             `json:"num_results,omitempty"`
	Results    OverviewResults `json:"results,omitempty"`
}

// GetBestSellersList retrieves data for a given list name and date.
//
// Parameters:
//   - date: YYYY-MM-DD or "current"
//   - listName: Name of the Best Sellers List (e.g. "hardcover-fiction")
//   - apiKey: Your NY Times API key
func GetBestSellersList(date, listName, apiKey string) (*ListResponse, error) {
	return GetBestSellersListWithContext(context.Background(), date, listName, apiKey)
}

// GetBestSellersListWithContext retrieves data for a given list name and date with context support.
func GetBestSellersListWithContext(ctx context.Context, date, listName, apiKey string) (*ListResponse, error) {
	if apiKey == "" {
		return nil, &ValidationError{Field: "apiKey", Message: "API key is required"}
	}

	if date == "" {
		date = "current"
	}

	if listName == "" {
		return nil, &ValidationError{Field: "listName", Message: "list name is required"}
	}

	// Apply rate limiting
	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	reqURL, err := buildBestSellersListURL(date, listName, apiKey)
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

	var result ListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, &APIError{
			StatusCode: http.StatusOK,
			Message:    fmt.Sprintf("failed to parse JSON response: %v", err),
			Response:   string(body),
		}
	}

	return &result, nil
}

// GetBestSellersOverview retrieves all books for all the Best Sellers lists for a specified date.
//
// Parameters:
//   - publishedDate: YYYY-MM-DD (optional, pass "" for current)
//   - apiKey: Your NY Times API key
func GetBestSellersOverview(publishedDate, apiKey string) (*OverviewResponse, error) {
	return GetBestSellersOverviewWithContext(context.Background(), publishedDate, apiKey)
}

// GetBestSellersOverviewWithContext retrieves all books for all the Best Sellers lists with context support.
func GetBestSellersOverviewWithContext(ctx context.Context, publishedDate, apiKey string) (*OverviewResponse, error) {
	if apiKey == "" {
		return nil, &ValidationError{Field: "apiKey", Message: "API key is required"}
	}

	// Apply rate limiting
	if err := waitForRateLimit(ctx); err != nil {
		return nil, &RateLimitError{RetryAfter: 5 * time.Second}
	}

	reqURL, err := buildBestSellersOverviewURL(publishedDate, apiKey)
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

	var result OverviewResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, &APIError{
			StatusCode: http.StatusOK,
			Message:    fmt.Sprintf("failed to parse JSON response: %v", err),
			Response:   string(body),
		}
	}

	return &result, nil
}

func buildBestSellersListURL(date, listName, apiKey string) (string, error) {
	baseURL, err := url.Parse(fmt.Sprintf("%s/lists/%s/%s.json", BooksBaseURL, date, listName))
	if err != nil {
		return "", err
	}

	query := baseURL.Query()
	query.Set("api-key", apiKey)
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}

func buildBestSellersOverviewURL(publishedDate, apiKey string) (string, error) {
	baseURL, err := url.Parse(fmt.Sprintf("%s/lists/overview.json", BooksBaseURL))
	if err != nil {
		return "", err
	}

	query := baseURL.Query()
	query.Set("api-key", apiKey)
	if publishedDate != "" {
		query.Set("published_date", publishedDate)
	}
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}
