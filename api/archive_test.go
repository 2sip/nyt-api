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

// TestGetArchive tests the GetArchive function
func TestGetArchive(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2024/1.json" {
			t.Errorf("Expected path /2024/1.json, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("api-key") != "test-key" {
			t.Errorf("Expected api-key=test-key, got %s", r.URL.Query().Get("api-key"))
		}

		response := ArticleSearchResult{
			Status: "OK",
			Resp: &Response{
				Docs: []*ArticleT{
					{
						WebUrl: "https://www.nytimes.com/test",
						Headline: &HeadlineT{
							Main: "Test Headline",
						},
					},
				},
				MetaData: &MetaT{
					Hits: 1,
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Override base URL
	originalURL := ArchiveBaseURL
	ArchiveBaseURL = server.URL
	defer func() {
		ArchiveBaseURL = originalURL
	}()

	result, err := GetArchive(2024, 1, "test-key")
	if err != nil {
		t.Fatalf("GetArchive failed: %v", err)
	}

	if result.Status != "OK" {
		t.Errorf("Expected status OK, got %s", result.Status)
	}

	if len(result.Resp.Docs) != 1 {
		t.Errorf("Expected 1 document, got %d", len(result.Resp.Docs))
		// Test API Error
		t.Run("API Error", func(t *testing.T) {
			server500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Internal Server Error"))
			}))
			defer server500.Close()

			originalURL := ArchiveBaseURL
			ArchiveBaseURL = server500.URL
			defer func() {
				ArchiveBaseURL = originalURL
			}()

			_, err := GetArchive(2024, 1, "test-key")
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
			originalURL := ArchiveBaseURL
			ArchiveBaseURL = "http://invalid-url-that-does-not-exist"
			defer func() {
				ArchiveBaseURL = originalURL
			}()

			_, err := GetArchive(2024, 1, "test-key")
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
}

func TestGetArchive_InvalidParams(t *testing.T) {
	_, err := GetArchive(2024, 13, "test-key")
	if err == nil {
		t.Error("Expected error for invalid month, got nil")
	} else {
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		} else if valErr.Field != "month" {
			t.Errorf("Expected error on field 'month', got '%s'", valErr.Field)
		}
	}

	_, err = GetArchive(1800, 1, "test-key")
	if err == nil {
		t.Error("Expected error for invalid year, got nil")
	} else {
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		} else if valErr.Field != "year" {
			t.Errorf("Expected error on field 'year', got '%s'", valErr.Field)
		}
	}

	_, err = GetArchive(2024, 1, "")
	if err == nil {
		t.Error("Expected error for empty API key, got nil")
	} else {
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Errorf("Expected ValidationError, got %T: %v", err, err)
		} else if valErr.Field != "apiKey" {
			t.Errorf("Expected error on field 'apiKey', got '%s'", valErr.Field)
		}
	}
}
