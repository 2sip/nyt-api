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
	nytapi "nyt_api/api"
	"os"
	"time"
)

func main() {
	apiKey := os.Getenv("NYT_API_KEY")
	if apiKey == "" {
		fmt.Println("Please set NYT_API_KEY environment variable")
		os.Exit(1)
	}

	fmt.Println("Verifying NYT API Client...")

	params := nytapi.SearchParams{
		Query:  "technology",
		APIKey: apiKey,
	}

	start := time.Now()
	result, err := nytapi.SearchArticles(params)
	if err != nil {
		fmt.Printf("Error searching articles: %v\n", err)
		os.Exit(1)
	}
	duration := time.Since(start)

	fmt.Printf("Success! Request took %v\n", duration)
	fmt.Printf("Status: %s\n", result.Status)

	if result.Resp != nil {
		if result.Resp.MetaData != nil {
			fmt.Printf("Hits: %d\n", result.Resp.MetaData.Hits)
		} else {
			fmt.Println("MetaData is nil")
		}
		fmt.Printf("Docs returned: %d\n", len(result.Resp.Docs))

		if len(result.Resp.Docs) > 0 {
			doc := result.Resp.Docs[0]
			fmt.Printf("First Article:\n")
			if doc.Headline != nil {
				fmt.Printf("  Headline: %s\n", doc.Headline.Main)
			} else {
				fmt.Println("  Headline is nil")
			}
			fmt.Printf("  URL: %s\n", doc.WebUrl)
			fmt.Printf("  Keywords: %d\n", len(doc.Keywords))
			if len(doc.Keywords) > 0 {
				if doc.Keywords[0] != nil {
					fmt.Printf("  First Keyword Rank: %d (Type: %T)\n", doc.Keywords[0].Rank, doc.Keywords[0].Rank)
				} else {
					fmt.Println("  First Keyword is nil")
				}
			}

			// Check WordCount type implicitly by printing it (if it was wrong type, earlier Unmarshal would fail, but let's see value)
			// Wait, WordCount is in ArticleT. Let's see if we can print it.
			// fmt.Printf("  WordCount: %d\n", doc.WordCount) // assuming it's int in struct

			if len(doc.Media) > 0 && doc.Media[0] != nil {
				fmt.Printf("  Multimedia Caption: %s\n", doc.Media[0].Caption)
				if doc.Media[0].Thumbnail != nil {
					fmt.Printf("  Thumbnail URL: %s\n", doc.Media[0].Thumbnail.URL)
				} else {
					fmt.Println("  Thumbnail is nil")
				}
			} else {
				fmt.Println("  Multimedia is empty/nil")
			}
		}
	} else {
		fmt.Println("Response body is nil")
	}
}
