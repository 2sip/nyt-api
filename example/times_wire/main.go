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

	fmt.Println("Fetching latest NYT news stream...")
	content, err := nytapi.GetContentWithContext(ctx, "all", "all", 5, 0, apiKey)
	if err != nil {
		handleError(err)
		return
	}

	for _, article := range content.Results {
		if article == nil {
			continue
		}
		fmt.Printf("[%s] %s\n", article.Section, article.Title)
		fmt.Printf("  %s\n", article.URL)
	}
}

func handleError(err error) {
	if nytapi.IsRetryable(err) {
		log.Println("Error is retryable. You should implement a retry loop.")
	}

	var valErr *nytapi.ValidationError
	if errors.As(err, &valErr) {
		log.Printf("Invalid input: %s - %s", valErr.Field, valErr.Message)
		return
	}

	var rateLimitErr *nytapi.RateLimitError
	if errors.As(err, &rateLimitErr) {
		log.Printf("Rate limit exceeded. Wait %v", rateLimitErr.RetryAfter)
		return
	}

	log.Printf("Error: %v", err)
}
