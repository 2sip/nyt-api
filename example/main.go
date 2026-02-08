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
	"fmt"
	"log"
	"os"
	"time"

	nytapi "nyt_api/client"
)

func main() {
	// Get API key from environment variable
	apiKey := os.Getenv("NYT_API_KEY")
	if apiKey == "" {
		log.Fatal("Please set NYT_API_KEY environment variable")
	}

	// Example 1: Simple keyword search
	fmt.Println("=== Example 1: Simple keyword search ===")
	params := nytapi.SearchParams{
		Query:  "climate change",
		APIKey: apiKey,
		Sort:   "newest",
		Page:   0,
	}

	result, err := nytapi.SearchArticles(params)
	if err != nil {
		log.Fatalf("Error searching articles: %v", err)
	}

	fmt.Printf("Status: %s\n", result.Status)
	fmt.Printf("Total hits: %d\n", result.Resp.MetaData.Hits)
	fmt.Printf("Articles returned: %d\n\n", len(result.Resp.Docs))

	// Print first 3 articles
	for i, article := range result.Resp.Docs {
		if i >= 3 {
			break
		}
		fmt.Printf("Article %d:\n", i+1)
		if article.Headline != nil {
			fmt.Printf("  Headline: %s\n", article.Headline.Main)
		}
		fmt.Printf("  URL: %s\n", article.WebUrl)
		fmt.Printf("  Published: %s\n", article.PubDate)
		fmt.Printf("  Snippet: %s\n\n", article.Snippet)
	}

	// Example 2: Search with date range and filter
	fmt.Println("=== Example 2: Search with date range and filter ===")
	params2 := nytapi.SearchParams{
		Query:       "technology",
		FilterQuery: `news_desk:("Technology" "Business")`,
		BeginDate:   "20240101",
		EndDate:     "20240131",
		APIKey:      apiKey,
		Sort:        "newest",
		Page:        0,
	}

	result2, err := nytapi.SearchArticles(params2)
	if err != nil {
		log.Fatalf("Error searching articles: %v", err)
	}

	fmt.Printf("Total hits for January 2024 technology articles: %d\n", result2.Resp.MetaData.Hits)

	// Example 3: Search with specific fields returned
	fmt.Println("\n=== Example 3: Search with specific fields ===")
	params3 := nytapi.SearchParams{
		Query:  "artificial intelligence",
		APIKey: apiKey,
		FL:     []string{"web_url", "headline", "pub_date", "snippet"},
		Page:   0,
	}

	result3, err := nytapi.SearchArticles(params3)
	if err != nil {
		log.Fatalf("Error searching articles: %v", err)
	}

	fmt.Printf("Total AI articles: %d\n", result3.Resp.MetaData.Hits)

	// Example 4: Rate limiter demonstration
	// The rate limiter automatically throttles requests to respect API limits
	fmt.Println("\n=== Example 4: Rate limiter demonstration ===")
	fmt.Println("Making 5 rapid requests - rate limiter will automatically throttle...")

	topics := []string{"sports", "politics", "science", "business", "arts"}
	for i, topic := range topics {
		fmt.Printf("\nRequest %d: Searching for '%s'...\n", i+1, topic)
		start := time.Now()

		params := nytapi.SearchParams{
			Query:  topic,
			APIKey: apiKey,
			Page:   0,
		}

		result, err := nytapi.SearchArticles(params)
		if err != nil {
			log.Printf("Error searching for %s: %v", topic, err)
			continue
		}

		elapsed := time.Since(start)
		fmt.Printf("  Found %d articles in %v\n", result.Resp.MetaData.Hits, elapsed)
	}

	fmt.Println("\nNote: The rate limiter ensures we don't exceed 10 requests/minute")
}

