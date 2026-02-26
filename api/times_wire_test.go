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
