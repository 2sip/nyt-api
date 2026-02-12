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

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

func main() {
	// Serve static files (HTML, CSS, JS) from embedded FS
	// Access the "static" subdirectory within the embedded FS
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/", http.FileServer(http.FS(staticFS)))

	// API endpoints
	http.HandleFunc("/api/search", handleSearch)
	http.HandleFunc("/api/upload-key", handleUploadKey)
	http.HandleFunc("/api/check-env", handleCheckEnv)

	port := "8080"
	fmt.Printf("🚀 NY Times Article Search Web Interface\n")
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
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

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
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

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
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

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
