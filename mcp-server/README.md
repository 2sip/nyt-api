<!--
Copyright (C) 2026 2sip <https://github.com/2sip>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
-->

# NY Times MCP Server

An open-source Model Context Protocol (MCP) server that provides access to the NY Times Article Search API with intelligent caching and rate limiting.

*Note: This is an independent, open-source project and is not officially affiliated with or endorsed by The New York Times. It relies on the public NYT API.*

## Features

- **🔍 Article Search**: Search NY Times articles using the MCP `search_articles` tool
- **🗄️ Full API Access**: Tools available for `get_archive`, `get_books_list`, `get_books_overview`, `get_most_popular`, `get_rss`, `get_times_wire`, and `get_top_stories`
- **⚡ LRU Cache**: Configurable cache with TTL to reduce API calls and improve performance
- **🚦 Rate Limiting**: Built-in rate limiting (10 req/min, 4000 req/day) to respect API quotas
- **🎯 Multi-threaded**: Worker pool with 10 concurrent workers for efficient request processing
- **📊 Dual Statistics**: Monitor both cache performance and server metrics
- **🔒 Thread-safe**: All components use proper synchronization (RWMutex, mutexes, semaphores)
- **🔌 Streaming HTTP Transport**: Uses `StreamableHTTPHandler` for robust JSON streaming over standard HTTP

## Architecture

```
MCP Client (e.g., Claude Desktop)
        ↓
   MCP Protocol (Streaming HTTP)
        ↓
    MCP Server (Port: 8888)
        ↓
   Cache Layer (LRU + TTL)
        ↓
   Rate Limiter (Token Bucket)
        ↓
   NY Times API
```

## Installation

### Running via Docker (Recommended)

You can pull and run the pre-built Docker image from the GitHub Container Registry. Since the server runs on Streamable HTTP, simply map the port and provide your NYT API key:

```bash
docker pull ghcr.io/2sip/nyt-api-mcp:latest
docker run -d --rm \
  -p SERVER_PORT:SERVER_PORT \
  -e MCP_SERVER_PORT="SERVER_PORT" \
  ghcr.io/2sip/nyt-api-mcp:latest
```

### Running Locally

```bash
cd mcp-server
go build -o nyt-mcp-server
```

## Configuration

Configure the server using environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `CACHE_SIZE` | Maximum number of cached entries | 100 |
| `CACHE_TTL` | Cache entry time-to-live | 1h |
| `MCP_SERVER_NAME` | Server name | nyt-mcp-server |
| `MCP_SERVER_VERSION` | Server version | 1.0.0 |
| `MCP_SERVER_PORT` | HTTP Server port | 8888 |

### Example Configuration

```bash
export CACHE_SIZE=50
export CACHE_TTL=30m
export MCP_SERVER_PORT=9090
```

## Usage

### Running the Server

```bash
cd mcp-server
./nyt-mcp-server
```

### MCP Tools

#### `search_articles`

Search for NY Times articles with optional filters.

**Input Parameters:**
```json
{
  "query": "climate change",           // Required: search query
  "filter_query": "news_desk:(\"Technology\")",  // Optional: Lucene filter
  "begin_date": "20240101",            // Optional: YYYYMMDD format
  "end_date": "20240131",              // Optional: YYYYMMDD format
  "sort": "newest",                    // Optional: newest|oldest|relevance
  "page": 0                            // Optional: page number (0-based)
}
```

**Output:**
- Formatted article results with headlines, snippets, URLs, and publish dates
- Cache hit/miss indicator
- Total number of results

#### Additional Tools
The server exposes corresponding endpoints for all major NYT APIs:
- `get_archive` (Requires `year` and `month`)
- `get_books_list` (Requires `date` and `list_name`)
- `get_books_overview` (Requires `date`)
- `get_most_popular` (Requires `period`, `type`, and optionally `share_type`)
- `get_rss` (Requires `section`)
- `get_times_wire` (Requires `source`, `section`, `limit`, and `offset`)
- `get_top_stories` (Requires `section`)

### MCP Resources

#### `nytimes://cache/stats`

Returns current cache statistics in JSON format.

**Example Output:**
```json
{
  "size": 15,
  "max_size": 100,
  "hits": 42,
  "misses": 23,
  "evictions": 5,
  "hit_rate": 0.646
}
```

#### `nytimes://server/stats`

Returns server request statistics in JSON format.

**Example Output:**
```json
{
  "total_requests": 150,
  "successful_requests": 145,
  "failed_requests": 5,
  "cache_hits": 90,
  "cache_misses": 55,
  "success_rate": 0.97,
  "cache_hit_rate": 0.62
}
```

## MCP Client Configuration

### Gemini Desktop

Add to your Gemini MCP configuration file (e.g., `~/.gemini/mcp.json` or by using the `gemini mcp add` command if applicable):

```json
{
  "mcpServers": {
    "nyt-search": {
      "command": "curl",
      "args": [
        "-X", "POST",
        "-H", "Content-Type: application/json",
        "-H", "Authorization: Bearer YOUR_NYT_API_KEY_HERE",
        "http://SERVER_URL:SERVER_PORT/mcp"
      ],
      "env": {}
    }
  }
}
```

### Claude Desktop

Add to your Claude Desktop configuration (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "nyt-search": {
      "command": "curl",
      "args": [
        "-X", "POST",
        "-H", "Content-Type: application/json",
        "-H", "Authorization: Bearer YOUR_NYT_API_KEY_HERE",
        "http://SERVER_URL:SERVER_PORT/message"
      ],
      "env": {}
    }
  }
}
```

*Note: Since the server now uses `StreamableHTTPHandler`, it's recommended to connect via an HTTP client or an MCP bridge that supports streaming HTTP rather than `stdio`.*

## Development

### Running Tests

```bash
# Test LRU cache
cd mcp-server
go test -v ./cache/

# Run benchmarks
go test -bench=. -benchmem ./cache/
```

### Project Structure

```
mcp-server/
├── main.go              # Entry point
├── server.go            # MCP server implementation
├── config.go            # Configuration management
├── nyt_api_client.go    # NY Times API client wrapper
├── cache/
│   ├── lru.go           # LRU cache implementation
│   └── lru_test.go      # Cache tests
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
└── README.md            # This file
```

## Cache Behavior

### Cache Key Generation

Cache keys are generated by hashing the search parameters (query, filters, dates, sort, page). Identical searches will use the same cache entry.

### TTL (Time To Live)

- Cache entries expire after the configured TTL (default: 1 hour)
- Expired entries are automatically cleaned up every minute
- Accessing an expired entry returns a cache miss

### Eviction Policy

- When cache reaches max size, the least recently used (LRU) entry is evicted
- Cache hits update the access time, keeping frequently used entries in cache
- Eviction statistics are tracked and available via `nytimes://cache/stats`

## Rate Limiting

The server integrates with the existing rate limiter from the `api/` package:

- **Per-minute limit**: 10 requests
- **Per-day limit**: 4000 requests
- **Algorithm**: Token bucket with automatic refill
- **Behavior**: Requests block until tokens are available

Caching significantly reduces actual API calls, allowing you to make more queries within rate limits.

## Performance

### Concurrency

- **Worker Pool**: 10 concurrent workers handle simultaneous requests
- **Thread-safe Components**:
  - LRU Cache: `sync.RWMutex` for concurrent read/write access
  - Rate Limiter: Thread-safe token bucket implementation
  - Stats Tracker: `sync.RWMutex` for atomic counter updates
  - Worker Pool: Channel-based semaphore for resource limiting

### Cache Performance

From benchmark tests on Apple M1 Pro:

- **Get operation**: ~100-200 ns/op
- **Set operation**: ~300-500 ns/op
- **Concurrent access**: Scales linearly with cores

### API Response Times

- **Cache hit**: < 1ms
- **Cache miss**: 100-500ms (depends on API response time + rate limiting)

### Concurrency Characteristics

- **Maximum concurrent requests**: 10 (configurable via worker pool)
- **Context-aware**: Respects cancellation and timeouts
- **Graceful degradation**: Queues requests when all workers busy
- **No lock contention**: Lock-free cache reads when possible

## Troubleshooting

### "NYT API key is required"

The server no longer uses the `NYT_API_KEY` environment variable. Ensure your MCP Client passes the key via an HTTP Header when connecting to the server:
- `Authorization: Bearer <your-key>`
- `X-NYT-API-Key: <your-key>`

### Server not responding

- Check that the server is running with `ps aux | grep nyt-mcp-server`
- Check logs for error messages
- Verify MCP client configuration is correct

### Cache not working

- Monitor cache statistics using `nytimes://cache/stats` resource
- Verify hit rate is increasing for repeated queries
- Check that TTL is not too short

## License

This MCP server is part of the open-source NYT API client project.

## Related Documentation

- [NY Times Article Search API Documentation](https://developer.nytimes.com/docs/articlesearch-product/1/overview)
- [Model Context Protocol Specification](https://modelcontextprotocol.io)
- [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
