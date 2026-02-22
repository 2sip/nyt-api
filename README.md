<!--
Copyright (C) 2026 2sip <https://github.com/2sip>

This file is part of nyt-api.

nyt-api is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

nyt-api is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with nyt-api. If not, see <https://www.gnu.org/licenses/>.
-->

# NY Times API - Go Client

A comprehensive Go client library for the New York Times API, supporting Article Search, Archive, Books, Most Popular, RSS, Times Wire, and Top Stories APIs.

## Features

- **Broad API Support**:
  - **Article Search**: Search articles from 1851 to present with advanced filtering.
  - **Archive**: Get all NYT article metadata for a given month.
  - **Books**: Get Best Sellers lists and book reviews.
  - **Most Popular**: Get most emailed, shared, and viewed articles.
  - **RSS**: Access NYT RSS feeds.
  - **Times Wire**: Get real-time stream of published articles.
  - **Top Stories**: Get articles currently on the specified section front.
- **Built-in rate limiting** - Automatically respects API limits (10 calls/min, 4000 calls/day).
- **Context support** - Cancellation and timeout support via context.
- **Web interface** - Modern web UI for interacting with all supported APIs.
- **MCP Server** - Model Context Protocol server for AI assistants with caching and tools.
- **Comprehensive error handling** with type-safe response structures.

## Running the Web Interface

The project includes a modern web interface to interact with the API without writing code.

### Option 1: Docker (Recommended)

You can pull and run the pre-built Docker image from the GitHub Container Registry:

```bash
docker pull ghcr.io/2sip/nyt-api-web:latest
docker run -d --rm \
  -p 8080:8080 \
  -e NYT_API_KEY="your-api-key" \
  ghcr.io/2sip/nyt-api-web:latest
```

Then open `http://localhost:8080` in your browser.

### Option 2: Build Locally

Alternatively, you can build and run the server locally:

```bash
cd cmd/web
go run server.go
# Or use the startup script:
./start.sh
```

Then open `http://localhost:8080` in your browser.

**Capabilities:**
- **Search**: Full text search with filters, dates, and sorting.
- **Archive**: Browse articles by year and month.
- **Books**: View Best Sellers lists and overviews.
- **Most Popular**: See trending articles (emailed, shared, viewed).
- **Times Wire**: Real-time feed of latest articles.
- **Top Stories**: Current top stories by section.
- **RSS**: View RSS feeds by section.

See [cmd/web/README.md](cmd/web/README.md) for detailed instructions.

## Installation

```bash
go get github.com/2sip/nyt-api/api
```

## Getting an API Key

1. Visit the [NY Times Developer Portal](https://developer.nytimes.com/)
2. Create an account or sign in
3. Register your application
4. Copy your API key

## MCP Server

A Model Context Protocol (MCP) server is included to provide AI assistants (like Claude) access to NY Times data.

```bash
cd mcp-server
go build -o nyt-mcp-server
```

**Features:**
- **Tools**: 
  - `search_articles`: Search for articles (with LRU caching)
  - `get_archive`: Browse metadata for a specific month and year
  - `get_books_list`: Retrieve structured Best Sellers lists
  - `get_books_overview`: Retrieve Best Sellers overviews
  - `get_most_popular`: See most viewed, shared, and emailed articles
  - `get_rss`: Retrieve recent RSS feeds
  - `get_times_wire`: Stream the latest published news
  - `get_top_stories`: Fetch top stories from particular sections
- **Caching**: Intelligent LRU caching to reduce API calls and improve speed.
- **Rate Limiting**: Built-in protection against API quota exhaustion.
- **Statistics**: Monitor cache hits/misses and server performance.

See [mcp-server/README.md](mcp-server/README.md) for configuration and usage details.

## Library Usage

### Basic Search

```go
package main

import (
    "fmt"
    "log"

    nytapi "github.com/2sip/nyt-api/api"
)

func main() {
    params := nytapi.SearchParams{
        Query:  "climate change",
        APIKey: "your-api-key-here",
        Sort:   "newest",
        Page:   0,
    }

    result, err := nytapi.SearchArticles(params)
    // ...
}
```

### Rate Limiting

The client **automatically handles rate limiting** for you! No need to manually throttle requests.

```go
// Make multiple requests - rate limiter handles throttling automatically
for _, topic := range []string{"sports", "politics", "science"} {
    params := nytapi.SearchParams{
        Query:  topic,
        APIKey: "your-api-key",
    }
    result, err := nytapi.SearchArticles(params)
    // Rate limiter ensures we don't exceed 10 calls/min
}
```

### More Examples

See the [example/main.go](example/main.go) file for complete usage examples of the Article Search API.

For other APIs, the client provides similar easy-to-use functions:
- `nytapi.GetArchive(year, month, apiKey)`
- `nytapi.GetBestSellersList(date, listName, apiKey)`
- `nytapi.GetMostViewed(period, apiKey)`
- `nytapi.GetTopStories(section, apiKey)`
- `nytapi.GetContent(source, section, limit, offset, apiKey)` (Times Wire)

## Documentation

For complete API documentation, visit the [NY Times Developer Portal](https://developer.nytimes.com/docs/articlesearch-product/1/overview).

## Deployment

### Docker

This project includes Dockerfiles for both the MCP Server and the Web Server. Images are automatically built and pushed to the [GitHub Container Registry (GHCR)](https://github.com/2sip/nyt-api/pkgs/container/nyt-api-mcp) on every push to `master`.

#### 1. Pulling Images
```bash
# MCP Server
docker pull ghcr.io/2sip/nyt-api-mcp:latest

# Web Server
docker pull ghcr.io/2sip/nyt-api-web:latest
```

#### 2. Running the MCP Server
```bash
docker run -i --rm \
  -e NYT_API_KEY="your-api-key" \
  ghcr.io/2sip/nyt-api-mcp:latest
```

#### 3. Running the Web Server
```bash
docker run -d --rm \
  -p 8080:8080 \
  -e NYT_API_KEY="your-api-key" \
  ghcr.io/2sip/nyt-api-web:latest
```

## Development

### Pre-commit Hook (Auto-formatting)

To automatically format your code before committing, install the pre-commit hook:

```bash
cp githooks/pre-commit .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

### Post-merge Hook (Dependencies)

To automatically check for dependency updates after a `git pull`, install the post-merge hook:

```bash
cp githooks/post-merge .git/hooks/post-merge
chmod +x .git/hooks/post-merge
```

### Pre-push Hook

To ensure your code passes formatting and tests before pushing, install the pre-push hook:

```bash
cp githooks/pre-push .git/hooks/pre-push
chmod +x .git/hooks/pre-push
```

## License

This is a client library for the NY Times API. Please review the [NY Times API Terms of Service](https://developer.nytimes.com/terms) for usage guidelines.
