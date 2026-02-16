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

	nytapi "nyt_api/api"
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
	CacheHit  bool                        `json:"cache_hit"`
	TotalHits int                         `json:"total_hits"`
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

	result, err := nytapi.SearchArticlesWithContext(ctx, params)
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

// ArchiveInput represents input for archive API
type ArchiveInput struct {
	Year  int `json:"year" jsonschema:"description=Year (e.g. 2024)"`
	Month int `json:"month" jsonschema:"description=Month (1-12)"`
}

// ArchiveOutput represents output for archive API
type ArchiveOutput struct {
	Result   *nytapi.ArticleSearchResult `json:"result"`
	CacheHit bool                        `json:"cache_hit"`
}

// GetArchive retrieves archive data
func (c *NYTClient) GetArchive(ctx context.Context, input ArchiveInput) (*ArchiveOutput, error) {
	cacheKey := cache.GenerateKey(input)
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.ArticleSearchResult); ok {
			return &ArchiveOutput{Result: result, CacheHit: true}, nil
		}
	}

	result, err := nytapi.GetArchiveWithContext(ctx, input.Year, input.Month, c.apiKey)
	if err != nil {
		return nil, err
	}

	c.cache.Set(cacheKey, result)
	return &ArchiveOutput{Result: result, CacheHit: false}, nil
}

// BooksListInput represents input for books list API
type BooksListInput struct {
	Date     string `json:"date" jsonschema:"description=Date (YYYY-MM-DD or current)"`
	ListName string `json:"list_name" jsonschema:"description=List name (e.g. hardcover-fiction)"`
}

// BooksListOutput represents output for books list API
type BooksListOutput struct {
	Result   *nytapi.ListResponse `json:"result"`
	CacheHit bool                 `json:"cache_hit"`
}

// GetBooksList retrieves books list
func (c *NYTClient) GetBooksList(ctx context.Context, input BooksListInput) (*BooksListOutput, error) {
	cacheKey := cache.GenerateKey(input)
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.ListResponse); ok {
			return &BooksListOutput{Result: result, CacheHit: true}, nil
		}
	}

	result, err := nytapi.GetBestSellersListWithContext(ctx, input.Date, input.ListName, c.apiKey)
	if err != nil {
		return nil, err
	}

	c.cache.Set(cacheKey, result)
	return &BooksListOutput{Result: result, CacheHit: false}, nil
}

// BooksOverviewInput represents input for books overview API
type BooksOverviewInput struct {
	Date string `json:"date" jsonschema:"description=Date (YYYY-MM-DD),omitempty"`
}

// BooksOverviewOutput represents output for books overview API
type BooksOverviewOutput struct {
	Result   *nytapi.OverviewResponse `json:"result"`
	CacheHit bool                     `json:"cache_hit"`
}

// GetBooksOverview retrieves books overview
func (c *NYTClient) GetBooksOverview(ctx context.Context, input BooksOverviewInput) (*BooksOverviewOutput, error) {
	cacheKey := cache.GenerateKey(input)
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.OverviewResponse); ok {
			return &BooksOverviewOutput{Result: result, CacheHit: true}, nil
		}
	}

	result, err := nytapi.GetBestSellersOverviewWithContext(ctx, input.Date, c.apiKey)
	if err != nil {
		return nil, err
	}

	c.cache.Set(cacheKey, result)
	return &BooksOverviewOutput{Result: result, CacheHit: false}, nil
}

// MostPopularInput represents input for most popular API
type MostPopularInput struct {
	Type      string `json:"type" jsonschema:"description=Type (emailed, shared, viewed),enum=emailed,enum=shared,enum=viewed"`
	Period    int    `json:"period" jsonschema:"description=Period (1, 7, 30),enum=1,enum=7,enum=30"`
	ShareType string `json:"share_type,omitempty" jsonschema:"description=Share type (e.g. facebook), only for shared type"`
}

// MostPopularOutput represents output for most popular API
type MostPopularOutput struct {
	Result   *nytapi.PopularResponse `json:"result"`
	CacheHit bool                    `json:"cache_hit"`
}

// GetMostPopular retrieves most popular articles
func (c *NYTClient) GetMostPopular(ctx context.Context, input MostPopularInput) (*MostPopularOutput, error) {
	cacheKey := cache.GenerateKey(input)
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.PopularResponse); ok {
			return &MostPopularOutput{Result: result, CacheHit: true}, nil
		}
	}

	var result *nytapi.PopularResponse
	var err error

	switch input.Type {
	case "emailed":
		result, err = nytapi.GetMostEmailedWithContext(ctx, input.Period, c.apiKey)
	case "shared":
		result, err = nytapi.GetMostSharedWithContext(ctx, input.Period, input.ShareType, c.apiKey)
	case "viewed":
		result, err = nytapi.GetMostViewedWithContext(ctx, input.Period, c.apiKey)
	default:
		return nil, fmt.Errorf("invalid type: %s", input.Type)
	}

	if err != nil {
		return nil, err
	}

	c.cache.Set(cacheKey, result)
	return &MostPopularOutput{Result: result, CacheHit: false}, nil
}

// RSSInput represents input for RSS API
type RSSInput struct {
	Section string `json:"section" jsonschema:"description=Section name (e.g. Technology)"`
}

// RSSOutput represents output for RSS API
type RSSOutput struct {
	Result   *nytapi.RSSFeed `json:"result"`
	CacheHit bool            `json:"cache_hit"`
}

// GetRSS retrieves RSS feed
func (c *NYTClient) GetRSS(ctx context.Context, input RSSInput) (*RSSOutput, error) {
	// RSS feeds update frequently, maybe cache for shorter time or use separate cache
	// For now using same cache
	cacheKey := cache.GenerateKey(input)
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.RSSFeed); ok {
			return &RSSOutput{Result: result, CacheHit: true}, nil
		}
	}

	result, err := nytapi.GetRSSFeedWithContext(ctx, input.Section)
	if err != nil {
		return nil, err
	}

	c.cache.Set(cacheKey, result)
	return &RSSOutput{Result: result, CacheHit: false}, nil
}

// TimesWireInput represents input for Times Wire API
type TimesWireInput struct {
	Source  string `json:"source,omitempty" jsonschema:"description=Source (all, nyt, inyt), default=all"`
	Section string `json:"section,omitempty" jsonschema:"description=Section (all or name), default=all"`
	Limit   int    `json:"limit,omitempty" jsonschema:"description=Limit (default 20)"`
	URL     string `json:"url,omitempty" jsonschema:"description=Article URL (if set, other params ignored)"`
}

// TimesWireOutput represents output for Times Wire API
type TimesWireOutput struct {
	Result   *nytapi.WireResponse `json:"result"`
	CacheHit bool                 `json:"cache_hit"`
}

// GetTimesWire retrieves Times Wire content
func (c *NYTClient) GetTimesWire(ctx context.Context, input TimesWireInput) (*TimesWireOutput, error) {
	cacheKey := cache.GenerateKey(input)
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.WireResponse); ok {
			return &TimesWireOutput{Result: result, CacheHit: true}, nil
		}
	}

	var result *nytapi.WireResponse
	var err error

	if input.URL != "" {
		result, err = nytapi.GetContentByURLWithContext(ctx, input.URL, c.apiKey)
	} else {
		result, err = nytapi.GetContentWithContext(ctx, input.Source, input.Section, input.Limit, 0, c.apiKey)
	}

	if err != nil {
		return nil, err
	}

	c.cache.Set(cacheKey, result)
	return &TimesWireOutput{Result: result, CacheHit: false}, nil
}

// TopStoriesInput represents input for Top Stories API
type TopStoriesInput struct {
	Section string `json:"section" jsonschema:"description=Section (e.g. home, arts)"`
}

// TopStoriesOutput represents output for Top Stories API
type TopStoriesOutput struct {
	Result   *nytapi.TopStoriesResponse `json:"result"`
	CacheHit bool                       `json:"cache_hit"`
}

// GetTopStories retrieves Top Stories
func (c *NYTClient) GetTopStories(ctx context.Context, input TopStoriesInput) (*TopStoriesOutput, error) {
	cacheKey := cache.GenerateKey(input)
	if cached, found := c.cache.Get(cacheKey); found {
		if result, ok := cached.(*nytapi.TopStoriesResponse); ok {
			return &TopStoriesOutput{Result: result, CacheHit: true}, nil
		}
	}

	result, err := nytapi.GetTopStoriesWithContext(ctx, input.Section, c.apiKey)
	if err != nil {
		return nil, err
	}

	c.cache.Set(cacheKey, result)
	return &TopStoriesOutput{Result: result, CacheHit: false}, nil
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
