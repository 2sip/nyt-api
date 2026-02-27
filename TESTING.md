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

# Testing Guide

This document describes the test suite for the NY Times API Suite client, MCP server, and web interface.

## Test Files

### 1. Rate Limiter Tests (`ratelimiter_test.go`)

Tests for the rate limiting functionality:

- **TestRateLimiterInitialization** - Verifies rate limiters are initialized correctly
- **TestRateLimiterSingletonPattern** - Ensures initialization happens only once
- **TestWaitForRateLimitSuccess** - Tests successful rate limit waiting
- **TestWaitForRateLimitContextCancellation** - Tests context cancellation handling
- **TestWaitForRateLimitTimeout** - Tests context timeout handling
- **TestRateLimiterConcurrency** - Tests thread-safe concurrent access
- **TestRateLimiterConstants** - Verifies rate limit constants
- **BenchmarkWaitForRateLimit** - Benchmarks rate limiter performance
- **BenchmarkWaitForRateLimitParallel** - Benchmarks concurrent access

### 2. API Client Tests (`nyt_api_test.go`)

Tests for the NY Times API client:

- **TestSearchParamsValidation** - Tests parameter validation
- **TestBuildRequestURL** - Tests URL building with various parameters
- **TestSearchArticlesWithContext** - Tests context timeout and cancellation
- **TestArticleSearchResultParsing** - Tests JSON response parsing
- **TestSearchParamsStructure** - Tests SearchParams struct
- **BenchmarkBuildRequestURL** - Benchmarks URL building performance

### 3. Web Server Tests (`web/server_test.go`)

Tests for the web server endpoints:

#### Search Endpoint Tests
- **TestHandleSearchValidRequest** - Tests valid search requests
- **TestHandleSearchMissingAPIKey** - Tests missing API key error
- **TestHandleSearchInvalidMethod** - Tests invalid HTTP methods
- **TestHandleSearchInvalidJSON** - Tests invalid JSON handling
- **TestHandleSearchEnvNotSet** - Tests environment variable not set

### 4. Error Testing

The test suite now includes specific tests for the structured error types:

- **TestStack** (in various files): Verifies that:
  - `ValidationError` is returned for invalid inputs
  - `RateLimitError` is returned when limits are exceeded
  - `APIError` is returned for non-200 responses
  - `NetworkError` is returned for connection failures

Tests use `errors.As` to assert specific error types and check their fields (e.g., `Field` name in `ValidationError`, `RetryAfter` in `RateLimitError`).

#### File Upload Tests
- **TestHandleUploadKeyValidFile** - Tests valid file upload
- **TestHandleUploadKeyEmptyFile** - Tests empty file handling
- **TestHandleUploadKeyInvalidMethod** - Tests invalid HTTP method
- **TestHandleUploadKeyMissingFile** - Tests missing file error

#### Environment Check Tests
- **TestHandleCheckEnvAvailable** - Tests when env variable is set
- **TestHandleCheckEnvNotAvailable** - Tests when env variable is not set
- **TestHandleCheckEnvInvalidMethod** - Tests invalid HTTP method

#### General Tests
- **TestSendError** - Tests error response helper
- **TestCORSHeaders** - Tests CORS headers
- **TestSearchRequestStructure** - Tests request struct
- **BenchmarkHandleSearch** - Benchmarks search endpoint
- **BenchmarkHandleUploadKey** - Benchmarks file upload

## Running Tests

### Run All Tests

```bash
# From the project root
cd nyt_api

# Run all tests
go test ./...

# Run with verbose output
go test -v ./...
```

### Run Specific Test Files

```bash
# Rate limiter tests
go test -v -run TestRateLimiter

# API client tests
go test -v -run TestSearchParams
go test -v -run TestBuildRequestURL

# Web server tests
cd web
go test -v
```

### Run Specific Tests

```bash
# Run a single test
go test -v -run TestRateLimiterInitialization

# Run tests matching a pattern
go test -v -run TestHandle
```

### Run Benchmarks

```bash
# Run all benchmarks
go test -bench=.

# Run specific benchmark
go test -bench=BenchmarkWaitForRateLimit

# Run benchmarks with memory stats
go test -bench=. -benchmem
```

### Generate Coverage Report

```bash
# Generate coverage profile
go test -coverprofile=coverage.out ./...

# View coverage in terminal
go tool cover -func=coverage.out

# Generate HTML coverage report
go tool cover -html=coverage.out -o coverage.html
```

## Test Coverage

The test suite covers:

- ✅ **Rate Limiter**: Initialization, singleton pattern, context handling, concurrency
- ✅ **API Client**: Error types (`ValidationError`, `RateLimitError`, `APIError`, `NetworkError`), parameter validation, URL building, context support, JSON parsing
- ✅ **Web Server**: All HTTP endpoints, file uploads, environment variables, CORS
- ✅ **Error Handling**: Validates specific error types and fields
- ✅ **Concurrency**: Thread-safe operations
- ✅ **Performance**: Benchmarks for critical paths

## Continuous Integration

To run tests in CI/CD:

```bash
#!/bin/bash
set -e

echo "Running tests..."
go test -v -race -coverprofile=coverage.out ./...

echo "Checking coverage..."
go tool cover -func=coverage.out

echo "Running benchmarks..."
go test -bench=. -benchtime=1s ./...

echo "All tests passed!"
```

## Mocking External Dependencies

For tests that require mocking the NY Times API:

```go
// Create a test server
server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    response := ArticleSearchResult{
        Status: "OK",
        Resp: &Response{
            Docs:     []*ArticleT{},
            MetaData: &MetaT{Hits: 0},
        },
    }
    json.NewEncoder(w).Encode(response)
}))
defer server.Close()
```

## Troubleshooting

### Permission Errors

If you encounter permission errors with Go build cache:

```bash
# Clear Go cache
go clean -cache -testcache

# Or run with different temp directory
TMPDIR=/tmp go test ./...
```

### Rate Limiter Tests

Rate limiter tests may take time due to actual rate limiting. To speed up:

```go
// Temporarily reduce rate limits for testing
const (
    RateLimitPerMinute = 100  // Higher for faster tests
    RateLimitPerDay    = 10000
)
```

### Environment Variables

Some tests require environment variables:

```bash
# Set before running tests
export NYT_API_KEY="your-test-key"
go test ./...
```

## Best Practices

1. **Isolation**: Each test should be independent
2. **Cleanup**: Use `defer` for cleanup operations
3. **Mocking**: Mock external API calls to avoid rate limits
4. **Coverage**: Aim for >80% code coverage
5. **Benchmarks**: Run benchmarks to catch performance regressions
6. **Table-Driven**: Use table-driven tests for multiple scenarios

## Example Test Run

```bash
$ go test -v ./...

=== RUN   TestRateLimiterInitialization
--- PASS: TestRateLimiterInitialization (0.00s)
=== RUN   TestRateLimiterSingletonPattern
--- PASS: TestRateLimiterSingletonPattern (0.00s)
=== RUN   TestWaitForRateLimitSuccess
--- PASS: TestWaitForRateLimitSuccess (0.00s)
...
PASS
ok      nyt_api     2.456s
```
