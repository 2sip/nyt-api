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
	"context"
	"encoding/json"
	"fmt"

	nytapi "nyt_api/client"
	"nyt_api/mcp-server/cache"
)

// NYTClient wraps the NY Times API client with caching and rate limiting
type NYTClient struct {
	apiKey string
	cache  *cache.LRUCache
}

// NewNYTClient creates a new NY Times API client wrapper
func NewNYTClient(apiKey string, cacheInst *cache.LRUCache) *NYTClient {
	return &NYTClient{
		apiKey: apiKey,
		cache:  cacheInst,
	}
}

// SearchArticlesInput represents the input parameters for article search
type SearchArticlesInput struct {
	Query       string `json:"query" jsonschema:"description=Search query"`
	FilterQuery string `json:"filter_query,omitempty" jsonschema:"description=Filters for narrowing results (Lucene syntax)"`
	BeginDate   string `json:"begin_date,omitempty" jsonschema:"description=Begin date in YYYYMMDD format"`
	EndDate     string `json:"end_date,omitempty" jsonschema:"description=End date in YYYYMMDD format"`
	Sort        string `json:"sort,omitempty" jsonschema:"description=Sort order (newest, oldest, or relevance),enum=newest,enum=oldest,enum=relevance"`
	Page        int    `json:"page,omitempty" jsonschema:"description=Page number for pagination (0-based)"`
}

// SearchArticlesOutput represents the output from article search
type SearchArticlesOutput struct {
	Result    *nytapi.ArticleSearchResult `json:"result"`
	CacheHit  bool                         `json:"cache_hit"`
	TotalHits int                          `json:"total_hits"`
}

// SearchArticles searches for articles with caching
func (c *NYTClient) SearchArticles(ctx context.Context, input SearchArticlesInput) (*SearchArticlesOutput, error) {
	// Generate cache key
	cacheKey := cache.GenerateKey(input)

	// Check cache first
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.ArticleSearchResult); ok {
			return &SearchArticlesOutput{
				Result:    result,
				CacheHit:  true,
				TotalHits: result.Resp.MetaData.Hits,
			}, nil
		}
	}

	// Cache miss - call API
	params := nytapi.SearchParams{
		Query:       input.Query,
		FilterQuery: input.FilterQuery,
		BeginDate:   input.BeginDate,
		EndDate:     input.EndDate,
		Sort:        input.Sort,
		Page:        input.Page,
		APIKey:      c.apiKey,
	}

	result,  err := nytapi.SearchArticlesWithContext(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("NY Times API error: %w", err)
	}

	// Store in cache
	c.cache.Set(cacheKey, result)

	return &SearchArticlesOutput{
		Result:    result,
		CacheHit:  false,
		TotalHits: result.Resp.MetaData.Hits,
	}, nil
}

// GetCacheStats returns cache statistics
func (c *NYTClient) GetCacheStats() cache.CacheStats {
	return c.cache.Stats()
}

// FormatArticles formats articles as text content
func FormatArticles(articles []*nytapi.ArticleT) string {
	if len(articles) == 0 {
		return "No articles found."
	}

	var result string
	for i, article := range articles {
		result += fmt.Sprintf("### Article %d\n\n", i+1)
		
		if article.Headline != nil {
			result += fmt.Sprintf("**Headline:** %s\n\n", article.Headline.Main)
		}
		
		if article.Snippet != "" {
			result += fmt.Sprintf("**Snippet:** %s\n\n", article.Snippet)
		}
		
		if article.WebUrl != "" {
			result += fmt.Sprintf("**URL:** %s\n\n", article.WebUrl)
		}
		
		if article.PubDate != "" {
			result += fmt.Sprintf("**Published:** %s\n\n", article.PubDate)
		}
		
		result += "---\n\n"
	}
	
	return result
}

// FormatCacheStats formats cache statistics as JSON
func FormatCacheStats(stats cache.CacheStats) string {
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return fmt.Sprintf("Error formatting stats: %v", err)
	}
	return string(data)
}
