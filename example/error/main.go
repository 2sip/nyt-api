package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	nytapi "nyt_api/api" // Assuming package name is nytapi
)

func main() {
	apiKey := "YOUR_API_KEY"

	// Example 1: Robust Error Handling
	fmt.Println("--- Example 1: Robust Error Handling ---")
	params := nytapi.SearchParams{
		Query:  "technology",
		APIKey: apiKey,
	}

	result, err := nytapi.SearchArticles(params)
	if err != nil {
		// Handle different error types
		var valErr *nytapi.ValidationError
		if errors.As(err, &valErr) {
			log.Printf("Validation failed on field '%s': %s", valErr.Field, valErr.Message)
			return
		}

		var rateLimitErr *nytapi.RateLimitError
		if errors.As(err, &rateLimitErr) {
			log.Printf("Rate limit exceeded. Please retry after %v", rateLimitErr.RetryAfter)
			// You could implement a retry loop here
			return
		}

		var apiErr *nytapi.APIError
		if errors.As(err, &apiErr) {
			if apiErr.IsClientError() {
				log.Printf("Client error (%d): %s", apiErr.StatusCode, apiErr.Message)
			} else if apiErr.IsServerError() {
				log.Printf("Server error (%d): %s", apiErr.StatusCode, apiErr.Message)
			}
			return
		}

		var netErr *nytapi.NetworkError
		if errors.As(err, &netErr) {
			log.Printf("Network error accessing %s: %v", netErr.URL, netErr.Err)
			if nytapi.IsRetryable(err) {
				log.Println("This error is retryable, retrying...")
				// Retry logic...
			}
			return
		}

		log.Printf("Unknown error: %v", err)
		return
	}

	fmt.Printf("Found %d articles\n", result.Resp.MetaData.Hits)

	// Example 2: Using Helper Functions for Retries
	fmt.Println("\n--- Example 2: Retry Logic ---")
	ctx := context.Background()
	err = fetchWithRetry(ctx, params)
	if err != nil {
		log.Printf("Failed after retries: %v", err)
	}
}

func fetchWithRetry(ctx context.Context, params nytapi.SearchParams) error {
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		_, err := nytapi.SearchArticlesWithContext(ctx, params)
		if err == nil {
			fmt.Println("Success!")
			return nil
		}

		if !nytapi.IsRetryable(err) {
			return err // Fatal error, don't retry
		}

		// Calculate backoff
		delay := 2 * time.Second
		var rateLimitErr *nytapi.RateLimitError
		if errors.As(err, &rateLimitErr) {
			delay = rateLimitErr.RetryAfter
		}

		fmt.Printf("Attempt %d failed, retrying in %v...\n", i+1, delay)

		select {
		case <-time.After(delay):
			continue
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return fmt.Errorf("max retries exceeded")
}
