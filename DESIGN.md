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

# NY Times Article Search API - Design Document

## Overview

This document describes the architecture and design decisions for the NY Times Article Search API client and web interface implementation in Go.

## Table of Contents

1. [System Architecture](#system-architecture)
2. [Module Structure](#module-structure)
3. [Component Design](#component-design)
4. [API Client Design](#api-client-design)
5. [Rate Limiter Design](#rate-limiter-design)
6. [MCP Server Design](#mcp-server-design)
7. [Web Interface Design](#web-interface-design)
8. [Data Models](#data-models)
9. [Design Decisions](#design-decisions)
10. [Security Considerations](#security-considerations)
11. [Performance Considerations](#performance-considerations)
12. [Future Enhancements](#future-enhancements)

---

## System Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           User Layer                                    │
├────────────────┬──────────────────┬────────────────┬────────────────────┤
│  Web Browser   │  MCP Client      │ Command Line   │  Go Application    │
│                │  (Claude, etc)   │     (CLI)      │                    │
└───────┬────────┴────────┬─────────┴────────┬───────┴──────────┬─────────┘
        │                 │                  │                  │
        ▼                 ▼                  ▼                  ▼
┌───────────────┐  ┌──────────────┐  ┌──────────────┐  ┌────────────────┐
│ Web Interface │  │ MCP Server   │  │Example Program│  │ Direct API Use │
│  (Port 8080)  │  │  (stdio)     │  │ (example/*)   │  │  (import pkg)  │
└───────┬───────┘  └──────┬───────┘  └──────┬───────┘  └────────┬────────┘
        │                 │                  │                  │
        │          ┌──────┴──────┐          │                  │
        │          │  LRU Cache  │          │                  │
        │          │   + TTL     │          │                  │
        │          └──────┬──────┘          │                  │
        │                 │                  │                  │
        └─────────────────┴──────────────────┴──────────────────┘
                                 ▼
                      ┌─────────────────────┐
                      │  client/ Module     │
                      │ ┌─────────────────┐ │
                      │ │ SearchArticles  │ │
                      │ │   + Context     │ │
                      │ └────────┬────────┘ │
                      │          ▼          │
                      │ ┌─────────────────┐ │
                      │ │  Rate Limiter   │ │
                      │ │ (Token Bucket)  │ │
                      │ └────────┬────────┘ │
                      └──────────┼──────────┘
                                 ▼
                      ┌─────────────────────┐
                      │   NY Times API      │
                      │  api.nytimes.com    │
                      └─────────────────────┘
```

### Component Layers

1. **User Layer**: Multiple interfaces for different use cases (web, MCP, CLI, direct)
2. **Application Layer**: Web server, MCP server, CLI, and library integration  
3. **Cache Layer**: LRU cache with TTL (MCP server only)
4. **API Client Layer**: Core functionality with rate limiting (separate module)
5. **External API Layer**: NY Times Article Search API

---

## Module Structure

The project is organized into **separate Go modules** for modularity and independent versioning:

### 1. Root Module (`tsp/nyt_api`)
- **Purpose**: Web application and example programs
- **Location**: `/Users/tsp/go/src/tsp/nyt_api/`
- **Components**: Web server, example CLI, shared utilities
- **Dependencies**: Uses client module via regular import

### 2. Client Module (`tsp/nyt_api/client`)
- **Purpose**: Reusable NY Times API client library
- **Location**: `/Users/tsp/go/src/tsp/nyt_api/client/`
- **Components**: API client, rate limiter, data models
- **Dependencies**: `golang.org/x/time` for rate limiting
- **Independence**: Can be used standalone in any Go project

### 3. MCP Server Module (`tsp/nyt_api/mcp-server`)
- **Purpose**: Model Context Protocol server for AI integration
- **Location**: `/Users/tsp/go/src/tsp/nyt_api/mcp-server/`
- **Components**: MCP server, LRU cache, configuration
- **Dependencies**: 
  - `github.com/modelcontextprotocol/go-sdk` for MCP protocol
  - `tsp/nyt_api/client` (via replace directive)
- **Distribution**: Standalone binary for MCP hosts

### Module Dependency Graph

```
┌──────────────────┐
│  Root Module     │
│  tsp/nyt_api     │
└────────┬─────────┘
         │ imports
         ▼
┌──────────────────┐     ┌──────────────────────┐
│  Client Module   │◄────│  MCP Server Module   │
│  .../client      │     │  .../mcp-server      │
└──────────────────┘     └──────────────────────┘
         │                        │
         │                        │ replace directive
         └────────────────────────┘
```

---

## Component Design

### 1. Core API Client (`nyt_api.go`)

**Purpose**: Encapsulate all interactions with the NY Times Article Search API

**Key Components**:
- `SearchParams`: Parameter struct for all API options
- `SearchArticles()`: Simple search function
- `SearchArticlesWithContext()`: Context-aware search
- `buildRequestURL()`: URL construction helper
- Response structs: Type-safe API response models

**Dependencies**:
- Standard library: `net/http`, `encoding/json`, `context`
- Rate limiter (internal)

### 2. Rate Limiter (`ratelimiter.go`)

**Purpose**: Ensure compliance with API rate limits

**Key Components**:
- `minuteLimiter`: Token bucket for per-minute limit
- `dayLimiter`: Token bucket for per-day limit
- `waitForRateLimit()`: Blocking wait for available tokens
- `initRateLimiters()`: Thread-safe initialization

**Dependencies**:
- `golang.org/x/time/rate`: Token bucket implementation
- `sync.Once`: Singleton pattern

### 3. Web Server (`web/server.go`)

**Purpose**: Provide HTTP API and serve static web interface

**Key Components**:
- `handleSearch`: Process search requests
- `handleUploadKey`: Handle file uploads
- `handleCheckEnv`: Check environment variable
- Static file server: Serve HTML/CSS/JS

**Dependencies**:
- Standard library: `net/http`, `mime/multipart`
- nytapi package (for searches)

### 4. Web Frontend (`web/static/`)

**Purpose**: User-friendly web interface

**Key Components**:
- `index.html`: Structure and content
- `style.css`: Modern, responsive styling
- `app.js`: Client-side logic and API calls

---

## API Client Design

### Architecture Pattern: Facade

The API client acts as a **facade** to simplify interaction with the NY Times API.

```go
// Simple interface hiding complexity
result, err := nytapi.SearchArticles(params)

// Under the hood:
// 1. Validate parameters
// 2. Wait for rate limit tokens
// 3. Build request URL
// 4. Execute HTTP request
// 5. Parse JSON response
// 6. Handle errors
```

### Request Flow

```
SearchArticles(params)
    │
    ├─> Validate API key
    ├─> waitForRateLimit(ctx)
    │     ├─> initRateLimiters() [once]
    │     ├─> minuteLimiter.Wait(ctx)
    │     └─> dayLimiter.Wait(ctx)
    │
    ├─> buildRequestURL(params)
    │     ├─> Parse base URL
    │     ├─> Add query parameters
    │     └─> Encode URL
    │
    ├─> http.NewRequestWithContext()
    ├─> client.Do(request)
    ├─> Parse JSON response
    └─> Return ArticleSearchResult
```

### Error Handling Strategy

1. **Parameter validation**: Early return with descriptive errors
2. **Rate limit errors**: Propagate context cancellation/timeout
3. **HTTP errors**: Return status code and body
4. **JSON errors**: Wrap with context
5. **Network errors**: Wrap with meaningful message

---

## Rate Limiter Design

### Algorithm: Token Bucket

**Why Token Bucket?**
- Allows bursts up to limit
- Automatically refills over time
- Efficient implementation
- Built-in Go support

### Implementation Details

```go
// Two independent limiters
minuteLimiter = rate.NewLimiter(
    rate.Every(time.Minute/10),  // 6 seconds per token
    10,                           // Burst capacity
)

dayLimiter = rate.NewLimiter(
    rate.Every(24*time.Hour/4000), // ~21.6 seconds per token
    4000,                           // Burst capacity
)
```

### Initialization Pattern: Singleton

```go
var limiterOnce sync.Once

func initRateLimiters() {
    limiterOnce.Do(func() {
        // Initialize only once, thread-safe
        minuteLimiter = rate.NewLimiter(...)
        dayLimiter = rate.NewLimiter(...)
    })
}
```

### Context Integration

Rate limiter respects context for:
- **Cancellation**: User can cancel waiting
- **Timeouts**: Prevent indefinite waiting
- **Deadlines**: Time-bounded operations

---

## MCP Server Design

### Purpose

Provide NY Times Article Search functionality through the **Model Context Protocol (MCP)**, enabling AI applications (like Claude Desktop) to search articles with intelligent caching to minimize API usage.

### Architecture Pattern: Layered with Caching

```
MCP Client (Claude, etc)
        ↓
   MCP Protocol (stdio)
        ↓
    MCP Server
        ↓
   LRU Cache Layer ←─ Cache Hit? → Return Cached
        ↓ Miss
   Rate Limiter
        ↓
   NY Times API
        ↓
   Store in Cache
```

### Key Components

#### 1. LRU Cache with TTL (`cache/lru.go`)

**Purpose**: Intelligent caching to reduce API calls and improve response times

**Implementation**: 
- **Data Structure**: Doubly-linked list + hash map for O(1) operations
- **Thread Safety**: `sync.RWMutex` for concurrent access
- **TTL Support**: Each entry has expiration time
- **Auto-cleanup**: Background goroutine removes expired entries every minute

**Cache Entry**:
```go
type CacheEntry struct {
    Key        string      // SHA-256 hash of search params
    Value      interface{} // Cached API response
    ExpiresAt  time.Time   // TTL expiration
    AccessedAt time.Time   // LRU tracking
}
```

**Cache Operations**:
- `Get(key)`: O(1) lookup, moves to front if found
- `Set(key, value)`: O(1) insert, evicts LRU if full
- `GenerateKey(params)`: SHA-256 hash of search parameters
- `Stats()`: Returns hits, misses, evictions, hit rate

**Eviction Policy**:
1. **TTL-based**: Entry expires after configured duration (default: 1 hour)
2. **LRU-based**: When cache is full, remove least recently used entry
3. **Manual cleanup**: Background goroutine cleans expired entries

**Configuration**:
- `CACHE_SIZE`: Maximum entries (default: 100)
- `CACHE_TTL`: Entry lifetime (default: 1h, supports: "30m", "2h", etc.)

#### 2. MCP Server (`server.go`)

**Purpose**: Implement MCP protocol for AI integration

**MCP Tools**:
- **`search_articles`**: Main search functionality
  - Input: query, filters, dates, sort, page
  - Output: Formatted articles + cache hit indicator
  - Caching: Automatic based on parameter hash

**MCP Resources**:
- **`nytimes://cache/stats`**: Cache statistics (JSON)
  - Size, hits, misses, evictions, hit rate
  - Real-time monitoring of cache performance

**Protocol**:
- **Transport**: Stdio (standard input/output)
- **SDK**: `github.com/modelcontextprotocol/go-sdk` v1.2.0
- **Format**: JSON-RPC 2.0

#### 3. API Client Wrapper (`client.go`)

**Purpose**: Integrate caching with NY Times API calls

**Flow**:
```
SearchArticles(input)
    ↓
GenerateKey(input) → SHA-256 hash
    ↓
Check cache.Get(key)
    ↓
Hit? → Return cached result (instant)
    ↓
Miss → Call nytapi.SearchArticlesWithContext()
         ↓
         Wait for rate limit tokens
         ↓
         HTTP request to NY Times API
         ↓
         cache.Set(key, result)
         ↓
         Return result
```

**Cache Key Generation**:
- Hash includes: query, filter_query, begin_date, end_date, sort, page
- Identical searches get identical keys
- Different parameters get different keys

#### 4. Configuration (`config.go`)

**Environment Variables**:
```bash
export NYT_API_KEY="your-key"      # Required
export CACHE_SIZE=50                # Optional, default: 100
export CACHE_TTL=30m               # Optional, default: 1h
export SERVER_NAME="nyt-server"    # Optional
export SERVER_VERSION="1.0.0"      # Optional
```

**Loading**:
- Reads from environment with sensible defaults
- Validates required values (API key)
- Supports duration parsing for TTL

### Request Flow

#### Tool Call: `search_articles`

```
1. MCP Client sends request via stdio
   ↓
2. MCP Server receives CallToolRequest
   ↓
3. Parse input (SearchArticlesInput)
   ↓
4. Generate cache key from parameters
   ↓
5. Check LRU cache
   │
   ├─ Hit → Return cached result
   │         + "✓ Cache hit" indicator
   │         + Response time: <1ms
   │
   └─ Miss → Call NY Times API
              ├─ Wait for rate limit
              ├─ HTTP GET request
              ├─ Parse JSON response
              ├─ Store in cache
              └─ Return result
                 + "✗ Cache miss" indicator  
                 + Response time: 100-500ms
   ↓
6. Format as MCP TextContent
   ↓
7. Return CallToolResult to client
```

#### Resource Read: `nytimes://cache/stats`

```
1. MCP Client requests resource
   ↓
2. MCP Server receives ReadResourceRequest
   ↓
3. Call cache.Stats()
   ↓
4. Format as JSON:
   {
     "size": 15,
     "max_size": 100,
     "hits": 42,
     "misses": 23,
     "evictions": 5,
     "hit_rate": 0.646
   }
   ↓
5. Return as ResourceContents
```

### Integration with Client Module

The MCP server uses the client module as a dependency:

**go.mod**:
```go
module tsp/nyt_api/mcp-server

require (
    github.com/modelcontextprotocol/go-sdk v1.2.0
    tsp/nyt_api/client v0.0.0
)

replace tsp/nyt_api/client => ../client
```

**Benefits**:
- Reuses battle-tested rate limiter
- Inherits all API client features
- Maintains separation of concerns
- Client module can be updated independently

### Performance Characteristics

**Cache Performance** (from benchmarks):
- Get operation: ~100-200 ns/op
- Set operation: ~300-500 ns/op
- Concurrent access: Scales linearly with cores

**Response Times**:
- Cache hit: <1ms (instant)
- Cache miss: 100-500ms (API latency + rate limiting)
- After TTL expiry: Falls back to cache miss behavior

**Memory Usage**:
- Per entry: ~1-5 KB (depends on article count)
- 100 entries: ~100-500 KB
- Configurable limit prevents unbounded growth

### Error Handling

1. **Cache errors**: Log but don't fail request
2. **API errors**: Return as CallToolResult with IsError=true
3. **Rate limit errors**: Transparent to user (just slower)
4. **Configuration errors**: Fail fast at startup

### Testing

**Cache Tests** (`cache/lru_test.go`):
- ✅ Basic operations (Get/Set/Delete)
- ✅ LRU eviction behavior
- ✅ TTL expiration
- ✅ Concurrent access safety
- ✅ Statistics tracking
- ✅ Key generation consistency

**Integration**:
- Manual testing with MCP Inspector
- Claude Desktop integration
- Cache hit/miss verification

### Deployment

**Standalone Binary**:
```bash
cd mcp-server
go build -o nyt-mcp-server
./nyt-mcp-server
```

**Claude Desktop Integration**:
```json
{
  "mcpServers": {
    "nyt-search": {
      "command": "/path/to/nyt-mcp-server",
      "env": {
        "NYT_API_KEY": "your-key",
        "CACHE_SIZE": "50",
        "CACHE_TTL": "30m"
      }
    }
  }
}
```

### Design Decisions

**Why LRU Cache?**
- Simple and effective for API responses
- O(1) operations for both reads and writes
- Predictable memory usage
- Well-suited for search patterns

**Why TTL?**
- News articles can update (breaking news)
- Balance freshness vs API quota
- Configurable per deployment needs

**Why Separate Module?**
- Independent versioning
- Can distribute as standalone binary
- Simpler dependency management
- Cleaner architecture

**Why Stdio Transport?**
- MCP standard for local servers
- Easy integration with MCP hosts
- No network configuration needed
- Secure (no exposed ports)

---

## Web Interface Design

### Architecture: Single Page Application (SPA)

**Backend**: Go HTTP server (RESTful API)
**Frontend**: Vanilla JavaScript (no frameworks)

### API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/` | Serve web interface |
| POST | `/api/search` | Execute article search |
| POST | `/api/upload-key` | Upload API key file |
| GET | `/api/check-env` | Check environment variable |

### Frontend Architecture

**State Management**:
```javascript
// Global state
let currentAPIKey = '';
let currentKeySource = 'manual'; // manual|file|env
```

**Event Flow**:
```
User Action → Event Handler → API Call → Update UI
    │              │              │           │
    │              │              │           ├─> Show loading
    │              │              │           ├─> Display results
    │              │              │           └─> Handle errors
    │              │              │
    │              │              └─> fetch('/api/search')
    │              │
    │              └─> handleSearch()
    │
    └─> Click "Search" button
```

### UI/UX Design Principles

1. **Progressive Disclosure**: Show options as needed
2. **Immediate Feedback**: Loading states and error messages
3. **Visual Hierarchy**: Important elements prominent
4. **Responsive Design**: Works on all screen sizes
5. **Accessibility**: Semantic HTML, keyboard navigation

---

## Data Models

### Core Structures

```go
// Request parameters
type SearchParams struct {
    Query       string   // Search query
    FilterQuery string   // Lucene filters
    BeginDate   string   // YYYYMMDD
    EndDate     string   // YYYYMMDD
    Page        int      // 0-based
    Sort        string   // newest|oldest|relevance
    FL          []string // Field list
    APIKey      string   // Required
}

// API Response
type ArticleSearchResult struct {
    Status    string    // "OK"
    Copyright string    // Copyright notice
    Resp      *Response // Actual results
}

// Search results
type Response struct {
    Docs     []*ArticleT // Articles
    MetaData *MetaT      // Metadata
}

// Individual article
type ArticleT struct {
    WebUrl       string
    Snippet      string
    Headline     *HeadlineT
    Keywords     []*KeywordT
    PubDate      string
    // ... more fields
}
```

### JSON Mapping

Uses Go struct tags for automatic marshaling/unmarshaling:

```go
type ArticleT struct {
    WebUrl    string `json:"web_url,omitempty"`
    Snippet   string `json:"snippet,omitempty"`
    // Automatic conversion between Go and JSON
}
```

---

## Design Decisions

### 1. Why Go?

**Pros**:
- Built-in HTTP client and server
- Native JSON support
- Excellent concurrency primitives
- Fast compilation and execution
- Simple deployment (single binary)

### 2. Why Separate Rate Limiter File?

**Rationale**:
- **Separation of Concerns**: Rate limiting is distinct functionality
- **Testability**: Easier to test in isolation
- **Reusability**: Could be extracted to separate package
- **Maintainability**: Clear organization

### 3. Why Context Support?

**Use Cases**:
- **Timeouts**: Prevent hanging on slow API
- **Cancellation**: User can abort long operations
- **Request Deadlines**: Server-side timeout management
- **Graceful Shutdown**: Cancel in-flight requests

### 4. Why Three API Key Options?

**Flexibility for Different Use Cases**:

1. **Manual Entry**: Quick testing, demos
2. **File Upload**: Secure storage, sharing
3. **Environment Variable**: Production deployments, CI/CD

### 5. Why Vanilla JavaScript?

**Rationale**:
- **Simplicity**: No build step required
- **Performance**: Fast loading, no framework overhead
- **Learning**: Easy to understand and modify
- **Portability**: Works everywhere

### 6. Why Token Bucket Algorithm?

**Compared to Alternatives**:

| Algorithm | Pros | Cons | Choice |
|-----------|------|------|--------|
| Token Bucket | Allows bursts, efficient | Slightly complex | ✅ Chosen |
| Leaky Bucket | Smooth rate | No bursts | ❌ Too restrictive |
| Fixed Window | Simple | Burst at boundaries | ❌ Not optimal |
| Sliding Window | Accurate | More complex | ❌ Overkill |

---

## Security Considerations

### API Key Handling

1. **Never Log Keys**: Keys not printed in logs
2. **Password Fields**: Hidden by default in web UI
3. **No Client Storage**: Keys not stored in browser
4. **HTTPS Only**: Production should use TLS
5. **Environment Variables**: Secure for server deployment

### Input Validation

```go
// All user inputs validated
if params.APIKey == "" {
    return nil, errors.New("API key is required")
}

// Page bounds checked
if params.Page < 0 || params.Page > 100 {
    // Handle error
}
```

### CORS Policy

```go
// Currently permissive for development
w.Header().Set("Access-Control-Allow-Origin", "*")

// Production should restrict:
// w.Header().Set("Access-Control-Allow-Origin", "https://yourdomain.com")
```

### File Upload Security

```go
// Limited file size
r.ParseMultipartForm(1 << 20) // 1MB max

// File extension validation
ext := filepath.Ext(filename)
if ext != ".txt" && ext != ".key" {
    return error
}

// Content validation
apiKey := strings.TrimSpace(content)
if apiKey == "" {
    return error
}
```

---

## Performance Considerations

### Rate Limiter Performance

**Benchmarks**:
- `BenchmarkWaitForRateLimit`: ~100ns per call (with tokens available)
- `BenchmarkWaitForRateLimitParallel`: Scales linearly with cores

**Memory**: Fixed overhead (~200 bytes per limiter)

### HTTP Client Configuration

```go
client := &http.Client{
    Timeout: 30 * time.Second, // Prevent hanging
}
```

### Caching Strategy

**Current**: No caching (always fresh data)

**Future**: Could implement:
- In-memory cache for repeated queries
- ETag/If-Modified-Since support
- TTL-based invalidation

### Connection Pooling

**Built-in**: Go's `http.Client` automatically pools connections

---

## Future Enhancements

### 1. Caching Layer

```go
type Cache interface {
    Get(key string) (*ArticleSearchResult, bool)
    Set(key string, value *ArticleSearchResult, ttl time.Duration)
}
```

### 2. Retry Logic

```go
// Exponential backoff for transient failures
func SearchWithRetry(params SearchParams, maxRetries int) (*ArticleSearchResult, error) {
    // Implement retry with backoff
}
```

### 3. Batch Operations

```go
// Search multiple queries efficiently
func SearchBatch(queries []SearchParams) ([]*ArticleSearchResult, error) {
    // Parallel execution with rate limiting
}
```

### 4. WebSocket Support

Real-time updates for long-running searches:

```javascript
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onmessage = (event) => {
    // Stream results as they arrive
};
```

### 5. Authentication Layer

For multi-user deployments:

```go
type User struct {
    ID     string
    APIKey string // User's own key
    Quota  RateLimit
}
```

### 6. Metrics and Monitoring

```go
// Prometheus metrics
var (
    searchDuration = prometheus.NewHistogram(...)
    searchErrors   = prometheus.NewCounter(...)
    rateLimitHits  = prometheus.NewCounter(...)
)
```

### 7. Advanced Filtering UI

- Visual query builder
- Saved searches
- Search history
- Export results (CSV, JSON)

### 8. Mobile App

React Native or Flutter app using the web API

---

## Testing Strategy

### Unit Tests

- **Rate Limiter**: Initialization, context handling, concurrency
- **API Client**: Parameter validation, URL building, parsing
- **Web Server**: Endpoint behavior, error handling
- **MCP Server Cache**: LRU eviction, TTL expiration, concurrent access, statistics

### Integration Tests

- **End-to-End**: Full search flow with mock API
- **Rate Limiting**: Actual throttling behavior
- **File Upload**: Complete upload cycle
- **MCP Server**: Tool calls, resource reads, cache integration

### Performance Tests

- **Benchmarks**: Critical path performance
- **Load Tests**: Concurrent user simulation
- **Stress Tests**: Rate limiter under load

### Test Coverage Goal

Target: **>80% code coverage**

---

## Deployment

### Development

```bash
cd web
go run server.go
```

### Production

```bash
# Build binary
go build -o nyt-web web/server.go

# Run with environment variable
export NYT_API_KEY="production-key"
./nyt-web
```

### Docker (Future)

```dockerfile
FROM golang:1.21
WORKDIR /app
COPY . .
RUN go build -o server web/server.go
EXPOSE 8080
CMD ["./server"]
```

### Cloud Deployment

- **Google Cloud Run**: Containerized deployment
- **AWS Lambda**: Serverless with API Gateway
- **Heroku**: Simple buildpack deployment

---

## Conclusion

This design provides:

✅ **Modular Architecture**: Separate modules for client, web, and MCP server  
✅ **Clean Architecture**: Separation of concerns  
✅ **Extensibility**: Easy to add features and new interfaces  
✅ **AI Integration**: MCP protocol support for AI assistants  
✅ **Performance**: Efficient caching, rate limiting, and HTTP handling  
✅ **Maintainability**: Well-documented and tested  
✅ **Security**: Proper input validation and key handling  
✅ **Usability**: Multiple interfaces (web, MCP, CLI, library) for different users  

The implementation balances simplicity with functionality, making it suitable for both learning and production use. The modular structure allows each component to evolve independently while maintaining a cohesive system.
