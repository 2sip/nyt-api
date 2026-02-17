package main

import (
	"context"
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

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second) // Archive API can be slow
	defer cancel()

	year, month := 2024, 1
	fmt.Printf("Fetching Archive for %d-%02d...\n", year, month)

	archive, err := nytapi.GetArchiveWithContext(ctx, year, month, apiKey)
	if err != nil {
		handleError(err)
		return
	}

	fmt.Printf("Found %d articles in archive.\n", len(archive.Resp.Docs))
	for i, doc := range archive.Resp.Docs {
		if doc.Headline != nil {
			fmt.Printf("- %s\n", doc.Headline.Main)
		}
		if i >= 4 {
			break
		}
	}
}

func handleError(err error) {
	if nytapi.IsRetryable(err) {
		log.Println("Temporary error detected.")
	}
	log.Printf("Error: %v", err)
}
