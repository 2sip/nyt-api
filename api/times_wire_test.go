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

func TestGetContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/content/all/all.json" {
			t.Errorf("Expected path /content/all/all.json, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("api-key") != "test-key" {
			t.Errorf("Expected api-key=test-key, got %s", r.URL.Query().Get("api-key"))
		}
		if r.URL.Query().Get("limit") != "20" {
			t.Errorf("Expected limit=20, got %s", r.URL.Query().Get("limit"))
		}

		response := WireResponse{
			Status: "OK",
			Results: []*WireArticle{
				{
					Title: "Test Wire Article",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	originalURL := TimesWireBaseURL
	TimesWireBaseURL = server.URL
	defer func() {
		TimesWireBaseURL = originalURL
	}()

	result, err := GetContent("all", "all", 20, 0, "test-key")
	if err != nil {
		t.Fatalf("GetContent failed: %v", err)
	}

	if result.Status != "OK" {
		t.Errorf("Expected status OK, got %s", result.Status)
	}

	if len(result.Results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(result.Results))
	}

	if result.Results[0].Title != "Test Wire Article" {
		t.Errorf("Expected title 'Test Wire Article', got %s", result.Results[0].Title)
	}
	// Test API Error
	t.Run("API Error", func(t *testing.T) {
		server500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal Server Error"))
		}))
		defer server500.Close()

		originalURL := TimesWireBaseURL
		TimesWireBaseURL = server500.URL
		defer func() {
			TimesWireBaseURL = originalURL
		}()

		_, err := GetContent("all", "all", 20, 0, "test-key")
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
		originalURL := TimesWireBaseURL
		TimesWireBaseURL = "http://invalid-url-that-does-not-exist"
		defer func() {
			TimesWireBaseURL = originalURL
		}()

		_, err := GetContent("all", "all", 20, 0, "test-key")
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

func TestGetContentByURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/content.json" {
			t.Errorf("Expected path /content.json, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("url") != "https://www.nytimes.com/test" {
			t.Errorf("Expected url parameter, got %s", r.URL.Query().Get("url"))
		}

		response := WireResponse{
			Status: "OK",
			Results: []*WireArticle{
				{
					Title: "Test URL Article",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	originalURL := TimesWireBaseURL
	TimesWireBaseURL = server.URL
	defer func() {
		TimesWireBaseURL = originalURL
	}()

	result, err := GetContentByURL("https://www.nytimes.com/test", "test-key")
	if err != nil {
		t.Fatalf("GetContentByURL failed: %v", err)
	}

	if result.Results[0].Title != "Test URL Article" {
		t.Errorf("Expected title 'Test URL Article', got %s", result.Results[0].Title)
	}
}

func TestGetContent_InvalidParams(t *testing.T) {
	_, err := GetContent("all", "all", 0, 0, "")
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

	_, err = GetContentByURL("", "test-key")
	if err == nil {
		t.Error("Expected error for empty URL")
	} else {
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		} else if valErr.Field != "url" {
			t.Errorf("Expected error on field 'url', got '%s'", valErr.Field)
		}
	}
}
