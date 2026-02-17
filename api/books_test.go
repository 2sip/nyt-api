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
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetBestSellersList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lists/current/hardcover-fiction.json" {
			t.Errorf("Expected path /lists/current/hardcover-fiction.json, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("api-key") != "test-key" {
			t.Errorf("Expected api-key=test-key, got %s", r.URL.Query().Get("api-key"))
		}

		response := ListResponse{
			Status: "OK",
			Results: ListResults{
				ListName: "Hardcover Fiction",
				Books: []Book{
					{
						Title:  "Test Book",
						Author: "Test Author",
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	originalURL := BooksBaseURL
	BooksBaseURL = server.URL
	defer func() {
		BooksBaseURL = originalURL
	}()

	result, err := GetBestSellersList("current", "hardcover-fiction", "test-key")
	if err != nil {
		t.Fatalf("GetBestSellersList failed: %v", err)
	}

	if result.Status != "OK" {
		t.Errorf("Expected status OK, got %s", result.Status)
	}

	if len(result.Results.Books) != 1 {
		t.Errorf("Expected 1 book, got %d", len(result.Results.Books))
	}

	if result.Results.Books[0].Title != "Test Book" {
		t.Errorf("Expected title 'Test Book', got %s", result.Results.Books[0].Title)
	}
	// Test API Error
	t.Run("API Error", func(t *testing.T) {
		server500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal Server Error"))
		}))
		defer server500.Close()

		originalURL := BooksBaseURL
		BooksBaseURL = server500.URL
		defer func() {
			BooksBaseURL = originalURL
		}()

		_, err := GetBestSellersList("current", "hardcover-fiction", "test-key")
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
		originalURL := BooksBaseURL
		BooksBaseURL = "http://invalid-url-that-does-not-exist"
		defer func() {
			BooksBaseURL = originalURL
		}()

		_, err := GetBestSellersList("current", "hardcover-fiction", "test-key")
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

func TestGetBestSellersOverview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lists/overview.json" {
			t.Errorf("Expected path /lists/overview.json, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("api-key") != "test-key" {
			t.Errorf("Expected api-key=test-key, got %s", r.URL.Query().Get("api-key"))
		}
		if r.URL.Query().Get("published_date") != "2024-01-01" {
			t.Errorf("Expected published_date=2024-01-01, got %s", r.URL.Query().Get("published_date"))
		}

		response := OverviewResponse{
			Status: "OK",
			Results: OverviewResults{
				Lists: []OverviewList{
					{
						ListName: "Hardcover Fiction",
						Books: []Book{
							{
								Title: "Test Book",
							},
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	originalURL := BooksBaseURL
	BooksBaseURL = server.URL
	defer func() {
		BooksBaseURL = originalURL
	}()

	result, err := GetBestSellersOverview("2024-01-01", "test-key")
	if err != nil {
		t.Fatalf("GetBestSellersOverview failed: %v", err)
	}

	if result.Status != "OK" {
		t.Errorf("Expected status OK, got %s", result.Status)
	}

	if len(result.Results.Lists) != 1 {
		t.Errorf("Expected 1 list, got %d", len(result.Results.Lists))
	}
}

func TestGetBestSellersList_InvalidParams(t *testing.T) {
	_, err := GetBestSellersList("", "hardcover-fiction", "test-key")
	if err == nil {
		t.Error("Expected error for empty date (should default to current but maybe fail on other validation?)")
	}
	// Note: Empty date is valid (defaults to "current"), so we don't expect validation error there unless other things are wrong.
	// But let's check the other params.

	_, err = GetBestSellersList("current", "", "test-key")
	if err == nil {
		t.Error("Expected error for empty list name")
	} else {
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		} else if valErr.Field != "listName" {
			t.Errorf("Expected error on field 'listName', got '%s'", valErr.Field)
		}
	}

	_, err = GetBestSellersList("current", "hardcover-fiction", "")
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
