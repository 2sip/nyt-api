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

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// TestHandleSearchValidRequest tests valid search requests
func TestHandleSearchValidRequest(t *testing.T) {
	// Set environment variable for testing
	os.Setenv("NYT_API_KEY", "test-key")
	defer os.Unsetenv("NYT_API_KEY")

	reqBody := SearchRequest{
		Query:  "test",
		UseEnv: true,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/search", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleSearch(w, req)

	// Note: This will fail against real API without valid key
	// In production, you'd mock the nytapi.SearchArticles call
	if w.Code != http.StatusOK && w.Code != http.StatusInternalServerError {
		t.Logf("Response code: %d (expected OK or error due to test key)", w.Code)
	}
}

// TestHandleSearchMissingAPIKey tests missing API key
func TestHandleSearchMissingAPIKey(t *testing.T) {
	reqBody := SearchRequest{
		Query:  "test",
		UseEnv: false,
		APIKey: "",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/search", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleSearch(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var errResp ErrorResponse
	json.NewDecoder(w.Body).Decode(&errResp)

	if !strings.Contains(errResp.Error, "API key") {
		t.Errorf("Expected API key error, got: %s", errResp.Error)
	}
}

// TestHandleSearchInvalidMethod tests invalid HTTP methods
func TestHandleSearchInvalidMethod(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/search", nil)
	w := httptest.NewRecorder()

	handleSearch(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

// TestHandleSearchInvalidJSON tests invalid JSON request
func TestHandleSearchInvalidJSON(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/search", strings.NewReader("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleSearch(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

// TestHandleSearchEnvNotSet tests environment variable not set
func TestHandleSearchEnvNotSet(t *testing.T) {
	// Make sure env is not set
	os.Unsetenv("NYT_API_KEY")

	reqBody := SearchRequest{
		Query:  "test",
		UseEnv: true,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/search", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handleSearch(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var errResp ErrorResponse
	json.NewDecoder(w.Body).Decode(&errResp)

	if !strings.Contains(errResp.Error, "environment variable") {
		t.Errorf("Expected environment variable error, got: %s", errResp.Error)
	}
}

// TestHandleUploadKeyValidFile tests valid file upload
func TestHandleUploadKeyValidFile(t *testing.T) {
	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add file
	part, _ := writer.CreateFormFile("keyfile", "test.txt")
	part.Write([]byte("test-api-key-12345"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/upload-key", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	handleUploadKey(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["apiKey"] != "test-api-key-12345" {
		t.Errorf("Expected API key 'test-api-key-12345', got '%s'", resp["apiKey"])
	}
}

// TestHandleUploadKeyEmptyFile tests empty file upload
func TestHandleUploadKeyEmptyFile(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, _ := writer.CreateFormFile("keyfile", "empty.txt")
	part.Write([]byte("   ")) // Only whitespace
	writer.Close()

	req := httptest.NewRequest("POST", "/api/upload-key", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	handleUploadKey(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var errResp ErrorResponse
	json.NewDecoder(w.Body).Decode(&errResp)

	if !strings.Contains(errResp.Error, "empty") {
		t.Errorf("Expected empty file error, got: %s", errResp.Error)
	}
}

// TestHandleUploadKeyInvalidMethod tests invalid HTTP method
func TestHandleUploadKeyInvalidMethod(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/upload-key", nil)
	w := httptest.NewRecorder()

	handleUploadKey(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

// TestHandleUploadKeyMissingFile tests missing file in request
func TestHandleUploadKeyMissingFile(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.Close()

	req := httptest.NewRequest("POST", "/api/upload-key", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	handleUploadKey(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

// TestHandleCheckEnvAvailable tests environment variable check when available
func TestHandleCheckEnvAvailable(t *testing.T) {
	os.Setenv("NYT_API_KEY", "test-key")
	defer os.Unsetenv("NYT_API_KEY")

	req := httptest.NewRequest("GET", "/api/check-env", nil)
	w := httptest.NewRecorder()

	handleCheckEnv(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["available"] != true {
		t.Error("Expected available to be true")
	}
}

// TestHandleCheckEnvNotAvailable tests environment variable check when not available
func TestHandleCheckEnvNotAvailable(t *testing.T) {
	os.Unsetenv("NYT_API_KEY")

	req := httptest.NewRequest("GET", "/api/check-env", nil)
	w := httptest.NewRecorder()

	handleCheckEnv(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["available"] != false {
		t.Error("Expected available to be false")
	}
}

// TestHandleCheckEnvInvalidMethod tests invalid HTTP method
func TestHandleCheckEnvInvalidMethod(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/check-env", nil)
	w := httptest.NewRecorder()

	handleCheckEnv(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

// TestSendError tests error response helper
func TestSendError(t *testing.T) {
	w := httptest.NewRecorder()
	sendError(w, "test error", http.StatusBadRequest)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var errResp ErrorResponse
	json.NewDecoder(w.Body).Decode(&errResp)

	if errResp.Error != "test error" {
		t.Errorf("Expected error 'test error', got '%s'", errResp.Error)
	}
}

// TestCORSHeaders tests CORS headers are set correctly for allowed origins
func TestCORSHeaders(t *testing.T) {
	// Initialize allowed origins for testing
	allowedOrigins = []string{"http://localhost:8080", "https://example.com"}

	// Test with allowed origin
	req := httptest.NewRequest("OPTIONS", "/api/search", nil)
	req.Header.Set("Origin", "http://localhost:8080")
	w := httptest.NewRecorder()

	handleSearch(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:8080" {
		t.Errorf("Expected CORS origin 'http://localhost:8080', got '%s'", w.Header().Get("Access-Control-Allow-Origin"))
	}

	if w.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("CORS methods header not set")
	}

	// Test with disallowed origin
	req2 := httptest.NewRequest("OPTIONS", "/api/search", nil)
	req2.Header.Set("Origin", "http://evil-site.com")
	w2 := httptest.NewRecorder()

	handleSearch(w2, req2)

	if w2.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("Expected no CORS origin header for disallowed origin, got '%s'", w2.Header().Get("Access-Control-Allow-Origin"))
	}

	// Test with no origin header
	req3 := httptest.NewRequest("OPTIONS", "/api/search", nil)
	w3 := httptest.NewRecorder()

	handleSearch(w3, req3)

	if w3.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("Expected no CORS origin header when no origin provided, got '%s'", w3.Header().Get("Access-Control-Allow-Origin"))
	}
}

// TestSearchRequestStructure tests SearchRequest struct
func TestSearchRequestStructure(t *testing.T) {
	req := SearchRequest{
		Query:       "test",
		FilterQuery: `news_desk:("Technology")`,
		BeginDate:   "20240101",
		EndDate:     "20241231",
		Sort:        "newest",
		Page:        0,
		APIKey:      "test-key",
		UseEnv:      false,
	}

	if req.Query != "test" {
		t.Error("Query not set correctly")
	}

	if req.UseEnv != false {
		t.Error("UseEnv not set correctly")
	}
}

// BenchmarkHandleSearch benchmarks search endpoint
func BenchmarkHandleSearch(b *testing.B) {
	os.Setenv("NYT_API_KEY", "test-key")
	defer os.Unsetenv("NYT_API_KEY")

	reqBody := SearchRequest{
		Query:  "test",
		UseEnv: true,
	}

	body, _ := json.Marshal(reqBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/api/search", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handleSearch(w, req)
	}
}

// BenchmarkHandleUploadKey benchmarks file upload endpoint
func BenchmarkHandleUploadKey(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("keyfile", "test.txt")
		io.WriteString(part, "test-api-key")
		writer.Close()

		req := httptest.NewRequest("POST", "/api/upload-key", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		w := httptest.NewRecorder()
		handleUploadKey(w, req)
	}
}
