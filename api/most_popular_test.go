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
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetMostEmailed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/emailed/7.json" {
			t.Errorf("Expected path /emailed/7.json, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("api-key") != "test-key" {
			t.Errorf("Expected api-key=test-key, got %s", r.URL.Query().Get("api-key"))
		}

		response := PopularResponse{
			Status: "OK",
			Results: []*PopularArticle{
				{
					Title: "Test Article",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	originalURL := MostPopularBaseURL
	MostPopularBaseURL = server.URL
	defer func() {
		MostPopularBaseURL = originalURL
	}()

	result, err := GetMostEmailed(7, "test-key")
	if err != nil {
		t.Fatalf("GetMostEmailed failed: %v", err)
	}

	if result.Status != "OK" {
		t.Errorf("Expected status OK, got %s", result.Status)
	}

	if len(result.Results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(result.Results))
	}
	// Test API Error
	t.Run("API Error", func(t *testing.T) {
		server500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal Server Error"))
		}))
		defer server500.Close()

		originalURL := MostPopularBaseURL
		MostPopularBaseURL = server500.URL
		defer func() {
			MostPopularBaseURL = originalURL
		}()

		_, err := GetMostEmailed(7, "test-key")
		if err == nil {
			t.Error("Expected API error")
		} else {
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Errorf("Expected APIError, got %T: %v", err, err)
			} else if apiErr.StatusCode != 500 {
				t.Errorf("Expected status 500, got %d", apiErr.StatusCode)
			}
		}
	})

	// Test Network Error
	t.Run("Network Error", func(t *testing.T) {
		originalURL := MostPopularBaseURL
		MostPopularBaseURL = "http://invalid-url-that-does-not-exist"
		defer func() {
			MostPopularBaseURL = originalURL
		}()

		_, err := GetMostEmailed(7, "test-key")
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

func TestGetMostShared(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/shared/1/facebook.json" {
			t.Errorf("Expected path /shared/1/facebook.json, got %s", r.URL.Path)
		}

		response := PopularResponse{
			Status: "OK",
			Results: []*PopularArticle{
				{
					Title: "Test Shared Article",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	originalURL := MostPopularBaseURL
	MostPopularBaseURL = server.URL
	defer func() {
		MostPopularBaseURL = originalURL
	}()

	result, err := GetMostShared(1, "facebook", "test-key")
	if err != nil {
		t.Fatalf("GetMostShared failed: %v", err)
	}

	if result.Results[0].Title != "Test Shared Article" {
		t.Errorf("Expected title 'Test Shared Article', got %s", result.Results[0].Title)
	}
}

func TestGetMostViewed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/viewed/30.json" {
			t.Errorf("Expected path /viewed/30.json, got %s", r.URL.Path)
		}

		response := PopularResponse{
			Status: "OK",
			Results: []*PopularArticle{
				{
					Title: "Test Viewed Article",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	originalURL := MostPopularBaseURL
	MostPopularBaseURL = server.URL
	defer func() {
		MostPopularBaseURL = originalURL
	}()

	result, err := GetMostViewed(30, "test-key")
	if err != nil {
		t.Fatalf("GetMostViewed failed: %v", err)
	}

	if result.Results[0].Title != "Test Viewed Article" {
		t.Errorf("Expected title 'Test Viewed Article', got %s", result.Results[0].Title)
	}
}

func TestGetMostPopular_InvalidParams(t *testing.T) {
	_, err := GetMostEmailed(5, "test-key")
	if err == nil {
		t.Error("Expected error for invalid period")
	} else {
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		} else if valErr.Field != "period" {
			t.Errorf("Expected error on field 'period', got '%s'", valErr.Field)
		}
	}

	_, err = GetMostViewed(1, "")
	if err == nil {
		t.Error("Expected error for empty API key")
	} else {
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		} else if valErr.Field != "apiKey" {
			t.Errorf("Expected error on field 'apiKey', got '%s'", valErr.Field)
		}
	}
}

func TestGetMostViewed_ApprovedForSyndicationType(t *testing.T) {
	// detailed mock response with approved_for_syndication as a number
	mockResponse := `{
		"status": "OK",
		"results": [
			{
				"title": "Test Article",
				"media": [
					{
						"type": "image",
						"approved_for_syndication": 1
					}
				]
			}
		]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	originalURL := MostPopularBaseURL
	MostPopularBaseURL = server.URL
	defer func() {
		MostPopularBaseURL = originalURL
	}()

	result, err := GetMostViewed(1, "test-key")
	if err != nil {
		t.Fatalf("GetMostViewed failed: %v", err)
	}

	if len(result.Results) == 0 {
		t.Fatal("Expected at least one result")
	}

	if len(result.Results[0].Media) == 0 {
		t.Fatal("Expected at least one media item")
	}

	if result.Results[0].Media[0].ApprovedForSyndication != 1 {
		t.Errorf("Expected ApprovedForSyndication to be 1, got %v", result.Results[0].Media[0].ApprovedForSyndication)
	}
}
