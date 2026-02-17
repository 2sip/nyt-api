package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	nytapi "nyt_api/api"
)

func main() {
	apiKey := os.Getenv("NYT_API_KEY")
	if apiKey == "" {
		log.Fatal("NYT_API_KEY environment variable is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get Hardcover Fiction list
	fmt.Println("Fetching Hardcover Fiction Best Sellers...")
	list, err := nytapi.GetBestSellersListWithContext(ctx, "current", "hardcover-fiction", apiKey)
	if err != nil {
		handleError(err)
		return
	}

	for i, book := range list.Results.Books {
		fmt.Printf("%d. %s by %s\n", i+1, book.Title, book.Author)
		if i >= 4 {
			break // Show top 5
		}
	}
}

func handleError(err error) {
	var valErr *nytapi.ValidationError
	if errors.As(err, &valErr) {
		log.Printf("Validation error on field '%s': %s", valErr.Field, valErr.Message)
		return
	}

	var rateLimitErr *nytapi.RateLimitError
	if errors.As(err, &rateLimitErr) {
		log.Printf("Rate limit exceeded. Retry after %v", rateLimitErr.RetryAfter)
		return
	}

	var apiErr *nytapi.APIError
	if errors.As(err, &apiErr) {
		log.Printf("API error: %s (Status: %d)", apiErr.Message, apiErr.StatusCode)
		return
	}

	var netErr *nytapi.NetworkError
	if errors.As(err, &netErr) {
		log.Printf("Network error accessing %s: %v", netErr.URL, netErr.Err)
		return
	}

	log.Printf("Unexpected error: %v", err)
}
