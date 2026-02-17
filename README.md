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

# NY Times Article Search API - Go Client

A Go client library for the New York Times Article Search API.

## Features

- Search NY Times articles from 1851 to present
- **Built-in rate limiting** - Automatically respects API limits (10 calls/min, 4000 calls/day)
- **Context support** - Cancellation and timeout support via context
- **Web interface** - Modern web UI for easy searching
- Support for all API parameters:
  - Keyword search (`q`)
  - Filter queries with Lucene syntax (`fq`)
  - Date range filtering (`begin_date`, `end_date`)
  - Pagination (up to 100 pages)
  - Sorting (newest, oldest, relevance)
  - Field selection (`fl`)
- Comprehensive error handling
- Type-safe response structures

## Installation

```bash
go get nyt_api
```

## Getting an API Key

1. Visit the [NY Times Developer Portal](https://developer.nytimes.com/)
2. Create an account or sign in
3. Register your application
4. Copy your API key

## Usage

### Option 1: Web Interface (Easiest)

The easiest way to use the API is through the web interface:

```bash
cd cmd/web
go run server.go
# Or use the startup script:
./start.sh
```

Then open `http://localhost:8080` in your browser.

The web interface provides three options for your API key:
1. **Enter directly** - Type your API key in the web form
2. **Upload file** - Upload a `.txt` or `.key` file containing your key
3. **Environment variable** - Set `NYT_API_KEY` before starting the server

See [cmd/web/README.md](cmd/web/README.md) for detailed instructions.

### Option 2: Go Library

### Basic Search

```go
package main

import (
    "fmt"
    "log"
    "nyt_api"
)

func main() {
    params := nytapi.SearchParams{
        Query:  "climate change",
        APIKey: "your-api-key-here",
        Sort:   "newest",
        Page:   0,
    }

    result, err := nytapi.SearchArticles(params)
```

### Using Context for Cancellation

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

params := nytapi.SearchParams{
    Query:  "climate change",
    APIKey: "your-api-key",
}

result, err := nytapi.SearchArticlesWithContext(ctx, params)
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
    if err != nil {
        log.Fatal(err)
    }

    for _, article := range result.Resp.Docs {
        if article.Headline != nil {
            fmt.Println(article.Headline.Main)
        }
        fmt.Println(article.WebUrl)
    }
}
```

### Search with Date Range

```go
params := nytapi.SearchParams{
    Query:     "technology",
    BeginDate: "20240101",  // YYYYMMDD format
    EndDate:   "20240131",
    APIKey:    "your-api-key-here",
    Sort:      "newest",
}

result, err := nytapi.SearchArticles(params)
```

### Search with Filters

Use Lucene syntax for advanced filtering:

```go
params := nytapi.SearchParams{
    Query:       "artificial intelligence",
    FilterQuery: `news_desk:("Technology" "Business")`,
    APIKey:      "your-api-key-here",
}

result, err := nytapi.SearchArticles(params)
```

#### Common Filter Examples

- Filter by source: `fq=source:("The New York Times")`
- Filter by news desk: `fq=news_desk:("Sports" "Foreign")`
- Filter by location: `fq=glocations:("NEW YORK CITY")`
- Combine filters: `fq=news_desk:("Sports") AND glocations:("NEW YORK CITY")`

### Pagination

The API returns a maximum of 10 results per request. Use pagination to get more:

```go
// Get results 11-20
params := nytapi.SearchParams{
    Query:  "climate change",
    APIKey: "your-api-key-here",
    Page:   1,  // 0-based, max 100 pages (1000 results total)
}
```

### Select Specific Fields

Reduce response size by requesting only needed fields:

```go
params := nytapi.SearchParams{
    Query:  "technology",
    APIKey: "your-api-key-here",
    FL:     []string{"web_url", "headline", "pub_date", "snippet"},
}
```

## Error Handling

The client uses structured error types to provide detailed information about failures.

### Error Types

- **ValidationError**: Invalid parameters (e.g., missing API key, empty query).
- **RateLimitError**: API rate limit exceeded. Contains `RetryAfter` duration.
- **APIError**: Non-200 response from the API. Contains `StatusCode` and raw `Response`.
- **NetworkError**: Network-level failures (e.g., timeout, connection refused). Contains the `URL` and underlying error.

### Checking Errors

Use `errors.As` or the helper function `IsRetryable` to handle specific errors:

```go
result, err := nytapi.SearchArticles(params)
if err != nil {
    // Check for rate limit error
    var rateLimitErr *nytapi.RateLimitError
    if errors.As(err, &rateLimitErr) {
        log.Printf("Rate limit exceeded. Retry after %v", rateLimitErr.RetryAfter)
        time.Sleep(rateLimitErr.RetryAfter)
        // Retry logic...
        return
    }

    // Check for validation error
    var valErr *nytapi.ValidationError
    if errors.As(err, &valErr) {
        log.Printf("Invalid input: field %s - %s", valErr.Field, valErr.Message)
        return
    }

    // Check for retryable errors (Network errors, Rate limits, 5xx server errors)
    if nytapi.IsRetryable(err) {
        log.Println("Temporary error, retrying...")
        // Retry logic...
    }
}
```

## API Rate Limits

- **10 calls per minute**
- **4,000 calls per day**

**The client automatically handles rate limiting** using a token bucket algorithm. You don't need to manually add delays or track request counts - just make your API calls and the rate limiter will ensure you stay within limits.

If a rate limit error does occur (e.g. if you have multiple instances running), the client returns a `RateLimitError` which allows you to inspect the `RetryAfter` duration.

If you need to cancel a request that's waiting for rate limit tokens, use `SearchArticlesWithContext` with a context that has a timeout or can be cancelled.

## Timeout Strategy

All API clients use a **30-second timeout** by default for HTTP requests. This ensures that your application doesn't hang indefinitely if the NYT API is unresponsive.

To use custom timeouts, use the `WithContext` versions of the API functions:
```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
nytapi.SearchArticlesWithContext(ctx, params)
```

## Response Structure

The API returns an `ArticleSearchResult` containing:

- `Status`: API response status
- `Copyright`: Copyright information
- `Resp.Docs`: Array of articles
- `Resp.MetaData.Hits`: Total number of matching articles
- `Resp.MetaData.Offset`: Current offset
- `Resp.MetaData.Time`: Response time in milliseconds

Each article includes:

- `WebUrl`: Article URL
- `Snippet`: Article excerpt
- `Headline`: Headline information
- `PubDate`: Publication date
- `Byline`: Author information
- `Keywords`: Associated keywords
- `Media`: Multimedia content
- And more...

## Example

See the [example/main.go](example/main.go) file for complete usage examples.

To run the example:

```bash
export NYT_API_KEY="your-api-key-here"
go run example/main.go
```

## Documentation

For complete API documentation, visit the [NY Times Developer Portal](https://developer.nytimes.com/docs/articlesearch-product/1/overview).

## License

This is a client library for the NY Times API. Please review the [NY Times API Terms of Service](https://developer.nytimes.com/terms) for usage guidelines.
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

### CI/CD Pipeline

A GitHub Actions workflow (`.github/workflows/ci-cd.yml`) handles:
- **Testing**: Runs `go test ./...` on every push and PR.
- **Building**: Builds multi-arch Docker images.
- **Publishing**: Pushes images to GHCR (only on `master`).

## Development

### Pre-commit Hook (Auto-formatting)

To automatically format your code before committing, install the pre-commit hook:

```bash
cp githooks/pre-commit .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

This will run `go fmt` on your code. If changes are needed, it will format the files and ask you to stage them.

### Post-merge Hook (Dependencies)

To automatically check for dependency updates after a `git pull`, install the post-merge hook:

```bash
cp githooks/post-merge .git/hooks/post-merge
chmod +x .git/hooks/post-merge
```

This will run `go mod download` if `go.mod` has changed.

### Pre-push Hook

To ensure your code passes formatting and tests before pushing, install the pre-push hook:

```bash
cp githooks/pre-push .git/hooks/pre-push
chmod +x .git/hooks/pre-push
```

This will automatically run `go fmt`, `go vet`, and `go test` before every push.
