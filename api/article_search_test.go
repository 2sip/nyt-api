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
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// TestSearchParamsValidation tests parameter validation
func TestSearchParamsValidation(t *testing.T) {
	tests := []struct {
		name      string
		params    SearchParams
		shouldErr bool
	}{
		{
			name: "Valid params",
			params: SearchParams{
				Query:  "test",
				APIKey: "test-key",
			},
			shouldErr: false,
		},
		{
			name: "Missing API key",
			params: SearchParams{
				Query: "test",
			},
			shouldErr: true,
		},
		{
			name: "Invalid page",
			params: SearchParams{
				APIKey: "test-key",
				Page:   -1,
			},
			shouldErr: true,
		},
		{
			name: "Invalid sort",
			params: SearchParams{
				APIKey: "test-key",
				Sort:   "invalid",
			},
			shouldErr: true,
		},
		{
			name: "Invalid begin date format",
			params: SearchParams{
				APIKey:    "test-key",
				BeginDate: "2024-01-01",
			},
			shouldErr: true,
		},
		{
			name: "Invalid end date format",
			params: SearchParams{
				APIKey:  "test-key",
				EndDate: "2024/01/01",
			},
			shouldErr: true,
		},
		{
			name: "Empty query is allowed",
			params: SearchParams{
				APIKey: "test-key",
			},
			shouldErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				response := ArticleSearchResult{
					Status: "OK",
					Resp: &Response{
						Docs:     []*ArticleT{},
						MetaData: &MetaT{Hits: 0},
					},
				}
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			// Temporarily override API base URL for testing
			originalURL := APIBaseURL
			APIBaseURL = server.URL
			defer func() {
				APIBaseURL = originalURL
			}()

			_, err := SearchArticles(tt.params)

			if tt.shouldErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.shouldErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

// TestBuildRequestURL tests URL building
func TestBuildRequestURL(t *testing.T) {
	tests := []struct {
		name   string
		params SearchParams
		want   string
	}{
		{
			name: "Basic query",
			params: SearchParams{
				Query:  "climate change",
				APIKey: "test-key",
			},
			want: "q=climate+change&api-key=test-key",
		},
		{
			name: "With structured filters",
			params: SearchParams{
				Query:  "tech",
				APIKey: "test-key",
				Filters: &Filters{
					NewsDesk:    []string{"Science", "Technology"},
					SectionName: []string{"Business"},
					PubYear:     2024,
				},
			},
			want: `fq=news_desk:("Science" "Technology") AND section_name:("Business") AND pub_year:2024`,
		},
		{
			name: "With mixed filters",
			params: SearchParams{
				Query:       "tech",
				APIKey:      "test-key",
				FilterQuery: `source:("NYT")`,
				Filters: &Filters{
					Glocations: []string{"New York"},
				},
			},
			want: `fq=(source:("NYT")) AND (glocations:("New York"))`,
		},
		{
			name: "With date range",
			params: SearchParams{
				Query:     "technology",
				BeginDate: "20240101",
				EndDate:   "20241231",
				APIKey:    "test-key",
			},
			want: "begin_date=20240101&end_date=20241231",
		},
		{
			name: "With pagination",
			params: SearchParams{
				Query:  "test",
				Page:   5,
				APIKey: "test-key",
			},
			want: "page=5",
		},
		{
			name: "With sort",
			params: SearchParams{
				Query:  "test",
				Sort:   "newest",
				APIKey: "test-key",
			},
			want: "sort=newest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uStr, err := buildRequestURL(tt.params)
			if err != nil {
				t.Errorf("buildRequestURL() error = %v", err)
				return
			}

			u, err := url.Parse(uStr)
			if err != nil {
				t.Errorf("failed to parse URL: %v", err)
				return
			}

			// Check query params manually because order might differ
			qParams := u.Query()

			// Decode 'want' string to map
			wantParams, _ := url.ParseQuery(tt.want)

			for k, v := range wantParams {
				got := qParams.Get(k)
				want := v[0]
				if k == "fq" {
					// Unescape for easier comparison if needed, but here we just check raw string logic
					// The buildRequestURL does not URL-encode the values yet?
					// Wait, buildRequestURL returns baseURL.String() which encodes the query.
					// So uStr is encoded. u.Query() decodes it.
					// So we are comparing decoded values.
				}
				if got != want {
					// Check for loose match on FQ due to map ordering?
					// Ideally we should sort the parts of FQ, but the implementation order is fixed.
					t.Errorf("param %s = %s, want %s", k, got, want)
				}
			}
		})
	}
}

// TestSearchArticlesWithContext tests context handling
func TestSearchArticlesWithContext(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate slow response
		time.Sleep(100 * time.Millisecond)

		response := ArticleSearchResult{
			Status: "OK",
			Resp: &Response{
				Docs:     []*ArticleT{},
				MetaData: &MetaT{Hits: 0},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Temporarily override API base URL for testing
	originalURL := APIBaseURL
	APIBaseURL = server.URL
	defer func() {
		APIBaseURL = originalURL
	}()

	t.Run("Context timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()

		params := SearchParams{
			Query:  "test",
			APIKey: "test-key",
		}

		_, err := SearchArticlesWithContext(ctx, params)
		if err == nil {
			t.Error("Expected timeout error")
		}
	})

	t.Run("Context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		params := SearchParams{
			Query:  "test",
			APIKey: "test-key",
		}

		_, err := SearchArticlesWithContext(ctx, params)
		if err == nil {
			t.Error("Expected cancellation error")
		} else if !errors.Is(err, context.Canceled) {
			t.Errorf("Expected context.Canceled error, got %v", err)
		}
	})

	t.Run("API Error", func(t *testing.T) {
		// Mock server returning 500
		server500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal Server Error"))
		}))
		defer server500.Close()

		originalURL := APIBaseURL
		APIBaseURL = server500.URL
		defer func() {
			APIBaseURL = originalURL
		}()

		params := SearchParams{
			Query:  "test",
			APIKey: "test-key",
		}

		ctx := context.Background()
		_, err := SearchArticlesWithContext(ctx, params)
		if err == nil {
			t.Error("Expected API error")
		} else {
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Errorf("Expected APIError, got %T: %v", err, err)
			} else if apiErr.StatusCode != 500 {
				t.Errorf("Expected status 500, got %d", apiErr.StatusCode)
			} else if !apiErr.IsServerError() {
				t.Error("Expected IsServerError() to be true")
			}
		}
	})

	t.Run("Network Error", func(t *testing.T) {
		// Set invalid URL to force network error
		originalURL := APIBaseURL
		APIBaseURL = "http://invalid-url-that-does-not-exist"
		defer func() {
			APIBaseURL = originalURL
		}()

		params := SearchParams{
			Query:  "test",
			APIKey: "test-key",
		}

		ctx := context.Background()
		_, err := SearchArticlesWithContext(ctx, params)
		if err == nil {
			t.Error("Expected network error")
		} else {
			var netErr *NetworkError
			if !errors.As(err, &netErr) {
				t.Errorf("Expected NetworkError, got %T: %v", err, err)
			}
		}
	})
}

// TestArticleSearchResultParsing tests JSON parsing
func TestArticleSearchResultParsing(t *testing.T) {
	jsonData := `{
		"status": "OK",
		"copyright": "Copyright (c) 2024 The New York Times Company.",
		"response": {
			"docs": [
				{
					"web_url": "https://www.nytimes.com/test",
					"snippet": "Test article snippet",
					"headline": {
						"main": "Test Headline"
					},
					"pub_date": "2024-01-01T00:00:00Z"
				}
			],
			"meta": {
				"hits": 1,
				"offset": 0,
				"time": 10
			}
		}
	}`

	var result ArticleSearchResult
	err := json.Unmarshal([]byte(jsonData), &result)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if result.Status != "OK" {
		t.Errorf("Expected status OK, got %s", result.Status)
	}

	if result.Resp == nil {
		t.Fatal("Response is nil")
	}

	if len(result.Resp.Docs) != 1 {
		t.Errorf("Expected 1 document, got %d", len(result.Resp.Docs))
	}

	if result.Resp.MetaData.Hits != 1 {
		t.Errorf("Expected 1 hit, got %d", result.Resp.MetaData.Hits)
	}

	article := result.Resp.Docs[0]
	if article.WebUrl != "https://www.nytimes.com/test" {
		t.Errorf("Unexpected web URL: %s", article.WebUrl)
	}

	if article.Headline == nil || article.Headline.Main != "Test Headline" {
		t.Error("Headline not parsed correctly")
	}
}

// TestSearchParamsStructure tests SearchParams struct
func TestSearchParamsStructure(t *testing.T) {
	params := SearchParams{
		Query:       "test query",
		FilterQuery: `news_desk:("Technology")`,
		BeginDate:   "20240101",
		EndDate:     "20241231",
		Page:        0,
		Sort:        "newest",
		FL:          []string{"web_url", "headline"},
		APIKey:      "test-key",
	}

	if params.Query != "test query" {
		t.Error("Query not set correctly")
	}

	if len(params.FL) != 2 {
		t.Error("FL fields not set correctly")
	}

	if params.Page != 0 {
		t.Error("Page not set correctly")
	}
}

func TestBuildFilterQuery(t *testing.T) {
	filters := &Filters{
		NewsDesk: []string{"Politics", "Washington"},
		PubYear:  2024,
	}

	got := buildFilterQuery(filters)

	// Check for components rather than exact string due to map iteration (though slice iteration is stable)
	// Actually struct fields are iterated in order in buildFilterQuery, so output is deterministic.

	expected := `news_desk:("Politics" "Washington") AND pub_year:2024`
	if got != expected {
		t.Errorf("buildFilterQuery() = %s, want %s", got, expected)
	}
}

// BenchmarkBuildRequestURL benchmarks URL building
func BenchmarkBuildRequestURL(b *testing.B) {
	params := SearchParams{
		Query:       "test",
		FilterQuery: `news_desk:("Technology")`,
		BeginDate:   "20240101",
		EndDate:     "20241231",
		Sort:        "newest",
		Page:        0,
		APIKey:      "test-key",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buildRequestURL(params)
	}
}
