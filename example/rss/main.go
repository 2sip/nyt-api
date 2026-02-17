package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	nytapi "nyt_api/api"
)

func main() {
	// RSS API does not require an API key
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	section := "Technology"
	fmt.Printf("Fetching RSS Feed for %s...\n", section)

	feed, err := nytapi.GetRSSFeedWithContext(ctx, section)
	if err != nil {
		handleError(err)
		return
	}

	fmt.Printf("Feed Title: %s\n", feed.Channel.Title)
	fmt.Printf("Description: %s\n\n", feed.Channel.Description)

	for i, item := range feed.Channel.Items {
		fmt.Printf("- %s\n  Link: %s\n", item.Title, item.Link)
		if i >= 4 {
			break
		}
	}
}

func handleError(err error) {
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

	if nytapi.IsRetryable(err) {
		log.Println("Temporary error, please retry.")
		return
	}

	log.Printf("Unexpected error: %v", err)
}
