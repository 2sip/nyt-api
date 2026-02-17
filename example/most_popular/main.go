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

	fmt.Println("Fetching Most Emailed Articles (last 7 days)...")
	popular, err := nytapi.GetMostEmailedWithContext(ctx, 7, apiKey)
	if err != nil {
		handleError(err)
		return
	}

	for i, article := range popular.Results {
		if article == nil {
			continue
		}
		fmt.Printf("%d. %s\n", i+1, article.Title)
		fmt.Printf("   %s\n", article.URL)
		if i >= 4 {
			break
		}
	}
}

func handleError(err error) {
	var valErr *nytapi.ValidationError
	if errors.As(err, &valErr) {
		log.Printf("Validation error: %s", valErr.Message)
		return
	}

	var apiErr *nytapi.APIError
	if errors.As(err, &apiErr) {
		log.Printf("API returned %d: %s", apiErr.StatusCode, apiErr.Message)
		return
	}

	log.Printf("Error: %v", err)
}
