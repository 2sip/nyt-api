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
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidationError(t *testing.T) {
	err := &ValidationError{
		Field:   "apiKey",
		Message: "API key is required",
	}

	expected := "validation error on field 'apiKey': API key is required"
	if err.Error() != expected {
		t.Errorf("Expected '%s', got '%s'", expected, err.Error())
	}
}

func TestValidationErrorFields(t *testing.T) {
	err := &ValidationError{
		Field:   "query",
		Message: "query must not be empty",
	}

	if err.Field != "query" {
		t.Errorf("Expected field 'query', got '%s'", err.Field)
	}

	if err.Message != "query must not be empty" {
		t.Errorf("Expected message 'query must not be empty', got '%s'", err.Message)
	}
}

func TestRateLimitError(t *testing.T) {
	err := &RateLimitError{
		RetryAfter: 5 * time.Second,
	}

	if !strings.Contains(err.Error(), "rate limit exceeded") {
		t.Error("Expected rate limit message")
	}

	if !strings.Contains(err.Error(), "5s") {
		t.Error("Expected retry duration in message")
	}
}

func TestRateLimitErrorDuration(t *testing.T) {
	duration := 10 * time.Second
	err := &RateLimitError{
		RetryAfter: duration,
	}

	if err.RetryAfter != duration {
		t.Errorf("Expected RetryAfter %v, got %v", duration, err.RetryAfter)
	}
}

func TestAPIError(t *testing.T) {
	err := &APIError{
		StatusCode: 401,
		Message:    "Unauthorized",
		Response:   `{"error":"invalid_key"}`,
	}

	if !strings.Contains(err.Error(), "401") {
		t.Error("Expected status code in message")
	}

	if !strings.Contains(err.Error(), "Unauthorized") {
		t.Error("Expected unauthorized message")
	}
}

func TestAPIErrorIsClientError(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   bool
	}{
		{400, true},
		{401, true},
		{404, true},
		{499, true},
		{200, false},
		{300, false},
		{500, false},
		{503, false},
	}

	for _, tt := range tests {
		err := &APIError{StatusCode: tt.statusCode}
		if err.IsClientError() != tt.expected {
			t.Errorf("IsClientError() for status %d: expected %v, got %v",
				tt.statusCode, tt.expected, err.IsClientError())
		}
	}
}

func TestAPIErrorIsServerError(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   bool
	}{
		{500, true},
		{501, true},
		{503, true},
		{599, true},
		{200, false},
		{400, false},
		{404, false},
		{499, false},
	}

	for _, tt := range tests {
		err := &APIError{StatusCode: tt.statusCode}
		if err.IsServerError() != tt.expected {
			t.Errorf("IsServerError() for status %d: expected %v, got %v",
				tt.statusCode, tt.expected, err.IsServerError())
		}
	}
}

func TestNetworkError(t *testing.T) {
	baseErr := errors.New("connection timeout")
	err := &NetworkError{
		Err: baseErr,
		URL: "https://api.nytimes.com/svc/search/v2/articlesearch.json",
	}

	if !strings.Contains(err.Error(), "network error") {
		t.Error("Expected 'network error' in message")
	}

	if !strings.Contains(err.Error(), "api.nytimes.com") {
		t.Error("Expected URL in error message")
	}

	if errors.Unwrap(err) != baseErr {
		t.Error("Unwrap should return base error")
	}
}

func TestNetworkErrorWithoutURL(t *testing.T) {
	baseErr := errors.New("connection refused")
	err := &NetworkError{
		Err: baseErr,
	}

	if !strings.Contains(err.Error(), "network error") {
		t.Error("Expected 'network error' in message")
	}

	// Should still work without URL
	if err.Error() == "" {
		t.Error("Error message should not be empty")
	}
}

func TestNetworkErrorUnwrap(t *testing.T) {
	baseErr := errors.New("timeout")
	err := &NetworkError{Err: baseErr}

	unwrapped := errors.Unwrap(err)
	if unwrapped != baseErr {
		t.Error("errors.Unwrap should return the underlying error")
	}
}

func TestErrorsAsValidationError(t *testing.T) {
	var err error = &ValidationError{
		Field:   "test",
		Message: "test message",
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Error("errors.As should work with ValidationError")
	}

	if validationErr.Field != "test" {
		t.Errorf("Expected field 'test', got '%s'", validationErr.Field)
	}
}

func TestErrorsAsRateLimitError(t *testing.T) {
	var err error = &RateLimitError{
		RetryAfter: 3 * time.Second,
	}

	var rateLimitErr *RateLimitError
	if !errors.As(err, &rateLimitErr) {
		t.Error("errors.As should work with RateLimitError")
	}

	if rateLimitErr.RetryAfter != 3*time.Second {
		t.Errorf("Expected RetryAfter 3s, got %v", rateLimitErr.RetryAfter)
	}
}

func TestErrorsAsAPIError(t *testing.T) {
	var err error = &APIError{
		StatusCode: 404,
		Message:    "Not Found",
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Error("errors.As should work with APIError")
	}

	if apiErr.StatusCode != 404 {
		t.Errorf("Expected status code 404, got %d", apiErr.StatusCode)
	}
}

func TestErrorsAsNetworkError(t *testing.T) {
	baseErr := errors.New("timeout")
	var err error = &NetworkError{
		Err: baseErr,
		URL: "http://example.com",
	}

	var networkErr *NetworkError
	if !errors.As(err, &networkErr) {
		t.Error("errors.As should work with NetworkError")
	}

	if networkErr.URL != "http://example.com" {
		t.Errorf("Expected URL 'http://example.com', got '%s'", networkErr.URL)
	}
}
