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
