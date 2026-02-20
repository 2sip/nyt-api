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

# NY Times MCP Server

A Model Context Protocol (MCP) server that provides access to the NY Times Article Search API with intelligent caching and rate limiting.

## Features

- **🔍 Article Search**: Search NY Times articles using the MCP `search_articles` tool
- **🗄️ Full API Access**: Tools available for `get_archive`, `get_books_list`, `get_books_overview`, `get_most_popular`, `get_rss`, `get_times_wire`, and `get_top_stories`
- **⚡ LRU Cache**: Configurable cache with TTL to reduce API calls and improve performance
- **🚦 Rate Limiting**: Built-in rate limiting (10 req/min, 4000 req/day) to respect API quotas
- **🎯 Multi-threaded**: Worker pool with 10 concurrent workers for efficient request processing
- **📊 Dual Statistics**: Monitor both cache performance and server metrics
- **🔒 Thread-safe**: All components use proper synchronization (RWMutex, mutexes, semaphores)
- **🔌 Stdio Transport**: Standard MCP stdio transport for easy integration

## Architecture

```
MCP Client (e.g., Claude Desktop)
        ↓
   MCP Protocol (stdio)
        ↓
    MCP Server
        ↓
   Cache Layer (LRU + TTL)
        ↓
   Rate Limiter (Token Bucket)
        ↓
   NY Times API
```

## Installation

```bash
cd mcp-server
go build -o nyt-mcp-server
```

## Configuration

Configure the server using environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `NYT_API_KEY` | NY Times API key (**required**) | - |
| `CACHE_SIZE` | Maximum number of cached entries | 100 |
| `CACHE_TTL` | Cache entry time-to-live | 1h |
| `SERVER_NAME` | Server name | nyt-mcp-server |
| `SERVER_VERSION` | Server version | 1.0.0 |

### Example Configuration

```bash
export NYT_API_KEY="your-api-key-here"
export CACHE_SIZE=50
export CACHE_TTL=30m
```

## Usage

### Running the Server

```bash
# With environment variables
export NYT_API_KEY="your-key"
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

### Claude Desktop

Add to your Claude Desktop configuration (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "nyt-search": {
      "command": "/absolute/path/to/nyt-api/mcp-server/nyt-mcp-server",
      "env": {
        "NYT_API_KEY": "your-api-key-here",
        "CACHE_SIZE": "50",
        "CACHE_TTL": "30m"
      }
    }
  }
}
```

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
├── client.go            # NY Times API client wrapper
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

### "NYT_API_KEY environment variable is required"

Set the `NYT_API_KEY` environment variable before running the server:
```bash
export NYT_API_KEY="your-api-key"
```

### Server not responding

- Check that the server is running with `ps aux | grep nyt-mcp-server`
- Check logs for error messages
- Verify MCP client configuration is correct

### Cache not working

- Monitor cache statistics using `nytimes://cache/stats` resource
- Verify hit rate is increasing for repeated queries
- Check that TTL is not too short

## License

This MCP server is part of the NY Times API project.

## Related Documentation

- [NY Times Article Search API Documentation](https://developer.nytimes.com/docs/articlesearch-product/1/overview)
- [Model Context Protocol Specification](https://modelcontextprotocol.io)
- [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
