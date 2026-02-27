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

# NY Times Article Search API - Design Document

## Overview

This document describes the architecture and design decisions for the NY Times API client, web interface, and MCP server implementation in Go. It covers support for multiple NY Times APIs including Article Search, Archive, Books, Most Popular, RSS, Times Wire, and Top Stories.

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
                      │  api/ Module        │
                      │ ┌─────────────────┐ │
                      │ │ Article Search  │ │
                      │ │ Archive         │ │
                      │ │ Books           │ │
                      │ │ Most Popular    │ │
                      │ │ RSS             │ │
                      │ │ Times Wire      │ │
                      │ │ Top Stories     │ │
                      │ └────────┬────────┘ │
                      │          ▼          │
                      │ ┌─────────────────┐ │
                      │ │  Rate Limiter   │ │
                      │ │ (Token Bucket)  │ │
                      │ └────────┬────────┘ │
                      └──────────┼──────────┘
                                 ▼
                      ┌─────────────────────┐
                      │   NY Times APIs     │
                      │  api.nytimes.com    │
                      └─────────────────────┘
```

### Component Layers

1. **User Layer**: Multiple interfaces for different use cases (web, MCP, CLI, direct)
2. **Application Layer**: Web server, MCP server, CLI, and library integration  
3. **Cache Layer**: LRU cache with TTL (MCP server only)
4. **API Client Layer**: Core functionality with rate limiting (separate module)
5. **External API Layer**: NY Times REST APIs

---

## Module Structure

The project is organized into **separate Go modules** for modularity and independent versioning:

### 1. Root Module (`nyt_api`)
- **Purpose**: Web application and example programs
- **Location**: `./`
- **Components**: Web server, example CLI, shared utilities
- **Dependencies**: Uses client module via regular import

### 2. API Module (`nyt_api/api`)
- **Purpose**: Reusable NY Times API client library
- **Location**: `./api/`
- **Components**: API clients for each service, rate limiter, data models
- **Dependencies**: `golang.org/x/time` for rate limiting
- **Independence**: Can be used standalone in any Go project

### 3. MCP Server Module (`nyt_api/mcp-server`)
- **Purpose**: Model Context Protocol server for AI integration
- **Location**: `./mcp-server/`
- **Components**: MCP server, LRU cache, configuration
- **Dependencies**: 
  - `github.com/modelcontextprotocol/go-sdk` for MCP protocol
  - `nyt_api/api` (via replace directive)
- **Distribution**: Standalone binary for MCP hosts

---

## Component Design

### 1. Core API Client (`api/`)

**Purpose**: Encapsulate all interactions with the NY Times APIs

**Files**:
- `article_search.go`: Article Search API implementation
- `archive.go`: Archive API implementation
- `books.go`: Books API implementation
- `most_popular.go`: Most Popular API implementation
- `rss.go`: RSS API implementation
- `times_wire.go`: Times Newswire API implementation
- `top_stories.go`: Top Stories API implementation
- `common.go`: Shared types and utilities
- `ratelimiter.go`: Global rate limiter

**Dependencies**:
- Standard library: `net/http`, `encoding/json`, `encoding/xml`, `context`
- Rate limiter (internal)

### 2. Rate Limiter (`api/ratelimiter.go`)

**Purpose**: Ensure compliance with API rate limits (10 req/min, 4000 req/day)

**Key Components**:
- `minuteLimiter`: Token bucket for per-minute limit
- `dayLimiter`: Token bucket for per-day limit
- `waitForRateLimit()`: Blocking wait for available tokens
- `initRateLimiters()`: Thread-safe initialization
- `DisableRateLimit`: Flag for testing

### 3. Web Server (`cmd/web/server.go`)

**Purpose**: Provide HTTP API and serve static web interface

**Endpoints**:
- `/api/search`: Article Search
- `/api/archive`: Archive
- `/api/books/list`, `/api/books/overview`: Books
- `/api/mostpopular/*`: Most Popular
- `/api/rss`: RSS
- `/api/timeswire/*`: Times Wire
- `/api/topstories`: Top Stories

### 4. MCP Server (`mcp-server/server.go`)

**Purpose**: Provide NY Times API functionality through MCP tools

**Tools**:
- `search_articles`
- `get_archive`
- `get_books_list`
- `get_books_overview`
- `get_most_popular`
- `get_rss`
- `get_times_wire`
- **Authentication**: Extracts API keys per-request via `Authorization: Bearer` or `X-NYT-API-Key` HTTP headers.
- **HTTP Streaming**: Starts an HTTP server over port 8888 by default instead of standard MCP `stdio` transport.

---

## API Client Design

### Architecture Pattern: Facade

The API client acts as a **facade** to simplify interaction with the NY Times API.

```go
// Simple interface hiding complexity
result, err := nytapi.SearchArticles(params)
```

### Request Flow

```
API Function (e.g., GetTopStories)
    │
    ├─> Validate parameters
    ├─> waitForRateLimit(ctx)
    │     ├─> initRateLimiters() [once]
    │     ├─> minuteLimiter.Wait(ctx)
    │     └─> dayLimiter.Wait(ctx)
    │
    ├─> buildRequestURL(params)
    │
    ├─> http.NewRequestWithContext()
    ├─> client.Do(request)
    ├─> Parse JSON/XML response
    └─> Return typed Result
```

### Error Handling Design

The client uses a **structured error handling** strategy with specific types for different failure modes:

1. **Classification**: Errors are classified into `ValidationError` (client), `RateLimitError` (throttling), `APIError` (server), and `NetworkError` (transport).
2. **Hybrid Approach**: Errors are simple structs with public fields for easy inspection, supplemented by helper methods (`IsRetryable`, `IsClientError`) for common checks.
3. **Retry Logic**: The `IsRetryable` helper encapsulates logic to identify transient failures (network issues, rate limits, 5xx errors) suitable for exponential backoff retries.

---

## Web Interface Design

### Architecture: Single Page Application (SPA)

**Backend**: Go HTTP server (RESTful API)
**Frontend**: Vanilla JavaScript (no frameworks)

### Features
- Unified interface for searching articles
- (Note: Frontend UI currently focuses on Article Search, but backend supports all endpoints)

---

## Data Models

### Shared Types (`api/common.go`)

- `ArticleT`: Common article structure
- `MultiMediaT`: Common media structure
- `ArticleSearchResult`: Standard response envelope

### Specific Types

Each API file defines its specific request/response structures (e.g., `Book`, `ListResponse`, `RSSFeed`).

---

## Testing Strategy

### Unit Tests

- **API Package**: Extensive tests for all APIs in `api/`
  - Uses `httptest` to mock NY Times servers
  - Overrides base URLs via variables for testing
  - Disables rate limiting during tests for speed
  - Coverage: ~79%

### Integration Tests

- **Web Server**: Verifies HTTP endpoints
- **MCP Server**: Verifies tool registration and execution

### Performance Tests

- **Benchmarks**: URL building, rate limiter performance

---

## Deployment

### Web Server

```bash
go build -o web-server cmd/web/server.go
export NYT_API_KEY="your-key"
./web-server
```

### MCP Server

```bash
cd mcp-server
go build -o nyt-mcp-server
# Configure in Claude Desktop or other MCP host
```

---

## Conclusion

This updated design supports a comprehensive set of NY Times APIs while maintaining a modular and testable architecture. The separation of the core API client allows it to be reused across the web server, MCP server, and other potential applications.
