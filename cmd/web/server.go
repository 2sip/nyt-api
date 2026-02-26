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
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	nytapi "nyt_api/api"
)

//go:embed static/*
var staticFiles embed.FS

// allowedOrigins holds the list of allowed CORS origins
var allowedOrigins []string

// SearchRequest represents the JSON request from the frontend
type SearchRequest struct {
	Query       string `json:"query"`
	FilterQuery string `json:"filterQuery"`
	BeginDate   string `json:"beginDate"`
	EndDate     string `json:"endDate"`
	Sort        string `json:"sort"`
	Page        int    `json:"page"`
	APIKey      string `json:"apiKey"`
	UseEnv      bool   `json:"useEnv"`
}

type ArchiveRequest struct {
	Year   int    `json:"year"`
	Month  int    `json:"month"`
	APIKey string `json:"apiKey"`
	UseEnv bool   `json:"useEnv"`
}

type BooksListRequest struct {
	Date     string `json:"date"`
	ListName string `json:"listName"`
	APIKey   string `json:"apiKey"`
	UseEnv   bool   `json:"useEnv"`
}

type BooksOverviewRequest struct {
	Date   string `json:"date"`
	APIKey string `json:"apiKey"`
	UseEnv bool   `json:"useEnv"`
}

type MostPopularRequest struct {
	Period    int    `json:"period"`
	ShareType string `json:"shareType"`
	APIKey    string `json:"apiKey"`
	UseEnv    bool   `json:"useEnv"`
}

type RSSRequest struct {
	Section string `json:"section"`
}

type TimesWireRequest struct {
	Source  string `json:"source"`
	Section string `json:"section"`
	Limit   int    `json:"limit"`
	Offset  int    `json:"offset"`
	URL     string `json:"url"`
	APIKey  string `json:"apiKey"`
	UseEnv  bool   `json:"useEnv"`
}

type TopStoriesRequest struct {
	Section string `json:"section"`
	APIKey  string `json:"apiKey"`
	UseEnv  bool   `json:"useEnv"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

func main() {
	// Load allowed CORS origins
	loadAllowedOrigins()

	// Serve static files (HTML, CSS, JS) from embedded FS
	// Access the "static" subdirectory within the embedded FS
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/", http.FileServer(http.FS(staticFS)))

	// API endpoints
	http.HandleFunc("/api/search", handleSearch)
	http.HandleFunc("/api/archive", handleArchive)
	http.HandleFunc("/api/books/list", handleBooksList)
	http.HandleFunc("/api/books/overview", handleBooksOverview)
	http.HandleFunc("/api/mostpopular/emailed", handleMostEmailed)
	http.HandleFunc("/api/mostpopular/shared", handleMostShared)
	http.HandleFunc("/api/mostpopular/viewed", handleMostViewed)
	http.HandleFunc("/api/rss", handleRSS)
	http.HandleFunc("/api/timeswire/content", handleTimesWireContent)
	http.HandleFunc("/api/timeswire/url", handleTimesWireURL)
	http.HandleFunc("/api/topstories", handleTopStories)
	http.HandleFunc("/api/upload-key", handleUploadKey)
	http.HandleFunc("/api/check-env", handleCheckEnv)

	port := "8080"
	fmt.Printf("🚀 Open Source NY Times Article Search Web Interface\n")
	fmt.Printf("📡 Server starting on http://localhost:%s\n", port)
	fmt.Printf("🔑 API Key options:\n")
	fmt.Printf("   1. Enter directly in the web interface\n")
	fmt.Printf("   2. Upload a file containing the key\n")
	fmt.Printf("   3. Use NYT_API_KEY environment variable\n")
	fmt.Printf("\n")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

// handleSearch processes search requests
func handleSearch(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Get API key
	apiKey := req.APIKey
	if req.UseEnv {
		apiKey = os.Getenv("NYT_API_KEY")
		if apiKey == "" {
			sendError(w, "NYT_API_KEY environment variable not set", http.StatusBadRequest)
			return
		}
	}

	if apiKey == "" {
		sendError(w, "API key is required", http.StatusBadRequest)
		return
	}

	// Build search parameters
	params := nytapi.SearchParams{
		Query:       req.Query,
		FilterQuery: req.FilterQuery,
		BeginDate:   req.BeginDate,
		EndDate:     req.EndDate,
		Sort:        req.Sort,
		Page:        req.Page,
		APIKey:      apiKey,
	}

	// Perform search
	result, err := nytapi.SearchArticles(params)
	if err != nil {
		sendError(w, "Search failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Send response
	json.NewEncoder(w).Encode(result)
}

// handleUploadKey processes API key file uploads
func handleUploadKey(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(1 << 20); err != nil { // 1MB max
		sendError(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("keyfile")
	if err != nil {
		sendError(w, "Failed to read file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".txt" && ext != ".key" && ext != "" {
		sendError(w, "Invalid file type. Please upload a .txt or .key file", http.StatusBadRequest)
		return
	}

	// Read file content
	content, err := io.ReadAll(file)
	if err != nil {
		sendError(w, "Failed to read file content: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Extract API key (trim whitespace)
	apiKey := strings.TrimSpace(string(content))
	if apiKey == "" {
		sendError(w, "File is empty", http.StatusBadRequest)
		return
	}

	// Return the API key
	response := map[string]string{
		"apiKey":  apiKey,
		"message": "API key loaded successfully from file",
	}
	json.NewEncoder(w).Encode(response)
}

// handleCheckEnv checks if the environment variable is set
func handleCheckEnv(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	apiKey := os.Getenv("NYT_API_KEY")
	response := map[string]interface{}{
		"available": apiKey != "",
		"message": func() string {
			if apiKey != "" {
				return "Environment variable NYT_API_KEY is set"
			}
			return "Environment variable NYT_API_KEY is not set"
		}(),
	}
	json.NewEncoder(w).Encode(response)
}

// sendError sends a JSON error response
func sendError(w http.ResponseWriter, message string, statusCode int) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

// handleArchive processes archive requests
func handleArchive(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ArchiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetArchive(req.Year, req.Month, apiKey)
	if err != nil {
		sendError(w, "Archive request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleBooksList processes books list requests
func handleBooksList(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BooksListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetBestSellersList(req.Date, req.ListName, apiKey)
	if err != nil {
		sendError(w, "Books list request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleBooksOverview processes books overview requests
func handleBooksOverview(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BooksOverviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetBestSellersOverview(req.Date, apiKey)
	if err != nil {
		sendError(w, "Books overview request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleMostEmailed processes most emailed requests
func handleMostEmailed(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MostPopularRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetMostEmailed(req.Period, apiKey)
	if err != nil {
		sendError(w, "Most emailed request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleMostShared processes most shared requests
func handleMostShared(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MostPopularRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetMostShared(req.Period, req.ShareType, apiKey)
	if err != nil {
		sendError(w, "Most shared request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleMostViewed processes most viewed requests
func handleMostViewed(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MostPopularRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetMostViewed(req.Period, apiKey)
	if err != nil {
		sendError(w, "Most viewed request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleRSS processes RSS requests
func handleRSS(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RSSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, err := nytapi.GetRSSFeed(req.Section)
	if err != nil {
		sendError(w, "RSS request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleTimesWireContent processes Times Wire content requests
func handleTimesWireContent(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TimesWireRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetContent(req.Source, req.Section, req.Limit, req.Offset, apiKey)
	if err != nil {
		sendError(w, "Times Wire content request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleTimesWireURL processes Times Wire URL requests
func handleTimesWireURL(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TimesWireRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetContentByURL(req.URL, apiKey)
	if err != nil {
		sendError(w, "Times Wire URL request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// handleTopStories processes Top Stories requests
func handleTopStories(w http.ResponseWriter, r *http.Request) {
	setupCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TopStoriesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	apiKey := getAPIKey(req.APIKey, req.UseEnv, w)
	if apiKey == "" {
		return
	}

	result, err := nytapi.GetTopStories(req.Section, apiKey)
	if err != nil {
		sendError(w, "Top Stories request failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(result)
}

// setupCORS sets up common CORS headers
func setupCORS(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if isOriginAllowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
}

// getAPIKey helper to retrieve API key from request or env
func getAPIKey(keyFromReq string, useEnv bool, w http.ResponseWriter) string {
	apiKey := keyFromReq
	if useEnv {
		apiKey = os.Getenv("NYT_API_KEY")
		if apiKey == "" {
			sendError(w, "NYT_API_KEY environment variable not set", http.StatusBadRequest)
			return ""
		}
	}

	if apiKey == "" {
		sendError(w, "API key is required", http.StatusBadRequest)
		return ""
	}
	return apiKey
}

// loadAllowedOrigins loads allowed CORS origins from file or environment variable
func loadAllowedOrigins() {
	// Check if environment variable is set (takes precedence)
	envOrigins := os.Getenv("ALLOWED_ORIGINS")
	if envOrigins != "" {
		for _, origin := range strings.Split(envOrigins, ",") {
			origin = strings.TrimSpace(origin)
			if origin != "" {
				allowedOrigins = append(allowedOrigins, origin)
			}
		}
		log.Printf("Loaded %d allowed CORS origins from ALLOWED_ORIGINS environment variable", len(allowedOrigins))
		return
	}

	// Try to load from file
	data, err := os.ReadFile("cmd/web/allowedOrigins.txt")
	if err != nil {
		// If file doesn't exist, use safe default
		log.Printf("Warning: Could not load allowedOrigins.txt (%v), using default: http://localhost:8080", err)
		allowedOrigins = []string{"http://localhost:8080"}
		return
	}

	// Parse file (one origin per line, ignore lines starting with #)
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			allowedOrigins = append(allowedOrigins, line)
		}
	}

	if len(allowedOrigins) == 0 {
		log.Printf("Warning: No origins found in allowedOrigins.txt, using default: http://localhost:8080")
		allowedOrigins = []string{"http://localhost:8080"}
	} else {
		log.Printf("Loaded %d allowed CORS origins from allowedOrigins.txt", len(allowedOrigins))
	}
}

// isOriginAllowed checks if an origin is in the allowed list
func isOriginAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	for _, allowed := range allowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}
