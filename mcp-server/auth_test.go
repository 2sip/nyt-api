package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthMiddleware(t *testing.T) {
	// Create a dummy handler that echoes back the context value
	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := getAPIKey(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		w.Write([]byte(apiKey))
	})

	// Wrap with middleware
	handler := AuthMiddleware(dummyHandler)

	tests := []struct {
		name           string
		setupRequest   func(*http.Request)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "Valid X-NYT-API-Key Header",
			setupRequest: func(r *http.Request) {
				r.Header.Set("X-NYT-API-Key", "test-key-1")
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "test-key-1",
		},
		{
			name: "Valid Authorization Bearer Header",
			setupRequest: func(r *http.Request) {
				r.Header.Set("Authorization", "Bearer test-key-2")
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "test-key-2",
		},
		{
			name: "Missing Headers",
			setupRequest: func(r *http.Request) {
				// Do not set anything
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "NYT API key is required. Please provide it via the 'Authorization: Bearer <key>' or 'X-NYT-API-Key' header\n",
		},
		{
			name: "Invalid Authorization Header Format",
			setupRequest: func(r *http.Request) {
				r.Header.Set("Authorization", "Basic user:pass")
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "NYT API key is required. Please provide it via the 'Authorization: Bearer <key>' or 'X-NYT-API-Key' header\n",
		},
		{
			name: "X-NYT-API-Key takes precedence over Authorization",
			setupRequest: func(r *http.Request) {
				r.Header.Set("X-NYT-API-Key", "primary-key")
				r.Header.Set("Authorization", "Bearer secondary-key")
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "primary-key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			tt.setupRequest(req)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if status := rec.Code; status != tt.expectedStatus {
				t.Errorf("expected status %v, got %v", tt.expectedStatus, status)
			}
			if body := rec.Body.String(); body != tt.expectedBody {
				t.Errorf("expected body %q, got %q", tt.expectedBody, body)
			}
		})
	}
}

func TestGetAPIKeyFromContext(t *testing.T) {
	// Test valid context
	ctx := context.WithValue(context.Background(), apiKeyContextKey, "valid-key")
	key, err := getAPIKey(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if key != "valid-key" {
		t.Errorf("Expected 'valid-key', got '%s'", key)
	}

	// Test missing key in context
	ctxEmpty := context.Background()
	_, errEmpty := getAPIKey(ctxEmpty)
	if errEmpty == nil {
		t.Error("Expected error for missing key, got nil")
	}

	// Test wrong type in context
	ctxWrongType := context.WithValue(context.Background(), apiKeyContextKey, 123)
	_, errWrongType := getAPIKey(ctxWrongType)
	if errWrongType == nil {
		t.Error("Expected error for wrong type in context, got nil")
	}
}
