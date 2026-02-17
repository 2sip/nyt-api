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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	section := "world"
	fmt.Printf("Fetching Top Stories for '%s'...\n", section)

	stories, err := nytapi.GetTopStoriesWithContext(ctx, section, apiKey)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	for i, story := range stories.Results {
		if story == nil {
			continue
		}
		fmt.Printf("%d. %s\n", i+1, story.Title)
		if i >= 4 {
			break
		}
	}
}
