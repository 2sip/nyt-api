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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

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
	Media          []*MultiMediaT `json:"multimedia,omitempty"`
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

// UnmarshalJSON gracefully unmarshals an ArticleT from JSON.
//
// The NYT API represents the `multimedia` field inconsistently across its various endpoints:
//  1. In the Archive API and older Article Search endpoints, `multimedia` is returned as a JSON array (`[]`) containing multiple media objects.
//  2. In the newer Article Search API spec, `multimedia` is returned as a single JSON object (`{}`) containing "default" and "thumbnail" image references.
//  3. Occasionally, endpoints might return an empty string (`""`) when there is no media.
//
// Because the Go struct strictly types `ArticleT.Media` as a slice (`[]*MultiMediaT`), the standard library's `json.Unmarshal`
// will fail with a type mismatch error when it encounters the single object format (`{}`).
//
// This method resolves the inconsistency by intercepting the unmarshaling process for the `multimedia` field:
//   - It uses an aliased struct to unmarshal all standard fields normally while capturing `multimedia` as `json.RawMessage` (raw bytes).
//   - It inspects the first non-whitespace character of the raw bytes to determine the underlying JSON type:
//   - If it's `[` (an array), it unmarshals directly into a slice.
//   - If it's `{` (an object), it unmarshals into a single `MultiMediaT` struct and wraps it in a slice (`[]*MultiMediaT{...}`).
//   - If it's `"` (a string) and equals `""`, it treats the media field as nil.
func (a *ArticleT) UnmarshalJSON(data []byte) error {
	type Alias ArticleT
	aux := &struct {
		Media json.RawMessage `json:"multimedia,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(a),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if len(aux.Media) == 0 {
		return nil
	}

	mediaData := []byte(strings.TrimSpace(string(aux.Media)))
	if len(mediaData) == 0 || string(mediaData) == "null" {
		return nil
	}

	if mediaData[0] == '[' {
		if err := json.Unmarshal(mediaData, &a.Media); err != nil {
			return err
		}
	} else if mediaData[0] == '{' {
		var singleMedia MultiMediaT
		if err := json.Unmarshal(mediaData, &singleMedia); err != nil {
			return err
		}
		a.Media = []*MultiMediaT{&singleMedia}
	} else if mediaData[0] == '"' {
		if string(mediaData) != `""` {
			return fmt.Errorf("unexpected string in multimedia field: %s", string(mediaData))
		}
		a.Media = nil
	} else {
		return fmt.Errorf("unexpected format for multimedia field: %s", string(mediaData))
	}

	return nil
}

// Response contains the main response data from the Article Search API.
type Response struct {
	// Docs is the array of articles returned by the search.
	Docs []*ArticleT `json:"docs,omitempty"`

	// MetaData contains metadata about the search results.
	MetaData *MetaT `json:"meta,omitempty"`
}

// UnmarshalJSON gracefully unmarshals a Response handling both "meta" and "metadata" keys.
// The NYT Article Search API historically returned "meta", but newer responses use "metadata".
func (r *Response) UnmarshalJSON(data []byte) error {
	type Alias Response
	aux := &struct {
		MetaDataAlt *MetaT `json:"metadata,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// If the "metadata" key was present rather than "meta", map it back into the main struct field.
	if aux.MetaDataAlt != nil && r.MetaData == nil {
		r.MetaData = aux.MetaDataAlt
	}

	return nil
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

// ValidationError represents an invalid parameter error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// RateLimitError represents a rate limit exceeded error
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limit exceeded, retry after %v", e.RetryAfter)
}

// APIError represents an HTTP error from the NYT API
type APIError struct {
	StatusCode int
	Message    string
	Response   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// IsClientError returns true for 4xx errors
func (e *APIError) IsClientError() bool {
	return e.StatusCode >= 400 && e.StatusCode < 500
}

// IsServerError returns true for 5xx errors
func (e *APIError) IsServerError() bool {
	return e.StatusCode >= 500
}

// NetworkError represents a network/connection error
type NetworkError struct {
	Err error
	URL string
}

func (e *NetworkError) Error() string {
	if e.URL != "" {
		return fmt.Sprintf("network error for %s: %v", e.URL, e.Err)
	}
	return fmt.Sprintf("network error: %v", e.Err)
}

func (e *NetworkError) Unwrap() error {
	return e.Err
}

// IsRetryable returns true if the error is likely temporary and should be retried.
// This includes network errors, rate limit errors, and 5xx server errors.
func IsRetryable(err error) bool {
	var netErr *NetworkError
	if errors.As(err, &netErr) {
		return true
	}

	var rateLimitErr *RateLimitError
	if errors.As(err, &rateLimitErr) {
		return true
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.IsServerError() || apiErr.StatusCode == http.StatusTooManyRequests
	}

	return false
}
