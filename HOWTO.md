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

# NY Times Article Search - How To Use

This guide shows you how to use the NY Times Article Search API through three different interfaces: the MCP Server, Web Interface, and Command Line.

## Prerequisites

**Get a NY Times API Key:**

1. Go to https://developer.nytimes.com/
2. Sign up for a free account
3. Create an app and get your API key
4. Free tier: 10 requests/minute, 4000 requests/day

## Option 1: MCP Server (For AI Agents)

The MCP server allows AI agents, including Claude, Gemini, and custom agents, to use the NY Times API to perform structured searches and retrieve exact article metadata.

### Setup

1. **Start the MCP Server:**

   **Method A: Docker (Recommended)**
   ```bash
   docker pull ghcr.io/2sip/nyt-api-mcp:latest
   docker run -d --name nyt-mcp -p SERVER_PORT:SERVER_PORT -e MCP_SERVER_PORT="SERVER_PORT" ghcr.io/2sip/nyt-api-mcp:latest
   ```

   **Method B: Build Locally**
   ```bash
   cd mcp-server
   go build -o nyt-mcp-server
   ./nyt-mcp-server
   ```

2. **Configure Your AI Agent:**

   **For Gemini Desktop:**
   Edit your Gemini MCP configuration file (e.g., `~/.gemini/mcp.json` or by using the `gemini mcp add` command if applicable):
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
         ]
       }
     }
   }
   ```

   **For Claude Desktop:**
   Edit `~/Library/Application Support/Claude/claude_desktop_config.json`:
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
         ]
       }
     }
   }
   ```

3. **Restart your AI Agent** (Claude or Gemini).

### Usage

Simply ask your AI Agent to search for articles:

**Example prompts:**
- "Search NY Times for recent articles about artificial intelligence"
- "Find NY Times articles about climate change from January 2024"
- "Show me the latest technology news from the NY Times"

**What you'll get:**
- ✓ Cache hit indicator (instant results if cached)
- Article headlines, snippets, URLs, and publication dates
- Total number of results
- Formatted, easy-to-read output

**Advanced searches:**
- "Search NY Times for 'machine learning' in the Technology section, sorted by newest"
- "Find articles about 'renewable energy' published between January 1 and January 31, 2024"

**Check cache performance:**
- "Show me the NY Times cache statistics"

### Configuration Options

Environment variables you can set:

| Variable | Default | Description |
|----------|---------|-------------|
| `CACHE_SIZE` | 100 | Maximum cached searches |
| `CACHE_TTL` | 1h | How long to cache results (e.g., "30m", "2h") |
| `MCP_SERVER_PORT` | 8888 | Port the MCP server binds to |

*Note: In the AI Agent configurations above, `SERVER_URL` is `http://localhost` if running locally, and `SERVER_PORT` is `8888` by default.*

### Troubleshooting

**Agent can't find the tool:**
- Restart the desktop app (Claude/Gemini)
- Check the config file syntax and paths

**Server not responding:**
- Check the binary exists and is executable
- Look for error messages in your AI Agent's logs

**"NYT API key is required" Error:**
- Ensure the MCP environment is sending the `Authorization: Bearer <your-api-key>` or `X-NYT-API-Key: <your-api-key>` header with each request. The Global `NYT_API_KEY` environment variable is no longer supported for MCP. 

---

## Option 2: Web Interface

A browser-based interface with a modern, responsive design.

### Setup

1. **Set your API key** (choose one method):

   **Method A: Environment variable**
   ```bash
   export NYT_API_KEY="your-api-key-here"
   ```

   **Method B: Upload via web interface** (no environment variable needed)

2. **Start the server:**
   ```bash
   cd .
   go run cmd/web/server.go
   ```

   Or build and run:
   ```bash
   go build -o nyt-web cmd/web/server.go
   ./nyt-web
   ```

3. **Open your browser:**
   ```
   http://localhost:8080
   ```

### Usage

**Basic Search:**
1. Enter your search query (e.g., "climate change")
2. Click "Search"
3. Browse results with headlines, snippets, and links

**Advanced Search:**
1. Use **Filter Query** for specific sections:
   - `news_desk:("Technology")` - Technology section
   - `section_name:("Business")` - Business section
   - `type_of_material:("News")` - News articles only

2. Set **Date Range**:
   - Format: YYYYMMDD
   - Example: Begin Date: `20240101`, End Date: `20240131`

3. Choose **Sort Order**:
   - Newest - Most recent first
   - Oldest - Oldest first
   - Relevance - Best match first

4. **Pagination**:
   - Use page numbers to navigate results
   - Each page shows up to 10 articles

**Upload API Key:**
1. Click "Upload API Key"
2. Select your text file containing the key
3. The key is stored in memory (not on disk)

### Features

- **Responsive Design**: Works on desktop, tablet, and mobile
- **Dark Mode**: Modern, eye-friendly interface
- **Real-time Search**: Results update as you type (debounced)
- **Formatted Results**: Clean, readable article cards
- **Rate Limiting**: Automatic throttling to respect API limits

### Example Queries

| What You Want | Query | Filters |
|---------------|-------|---------|
| Recent tech news | `technology` | Sort: Newest |
| Business in 2024 | `business` | Begin: 20240101, End: 20241231 |
| Climate articles | `climate change` | Filter: `news_desk:("Science")` |
| Opinion pieces | `politics` | Filter: `type_of_material:("Op-Ed")` |

---

## Option 3: Command Line (Example Program)

A simple Go program for terminal-based searches.

### Setup

Make sure you have your API key set:
```bash
export NYT_API_KEY="your-api-key-here"
```

### Usage

1. **Navigate to example directory:**
   ```bash
   cd example
   ```

2. **Run the program:**
   ```bash
   go run main.go
   ```

3. **Follow the prompts:**
   ```
   Enter search query: artificial intelligence
   Enter begin date (YYYYMMDD, optional):
   Enter end date (YYYYMMDD, optional):
   Enter page number (optional, default 0): 0
   ```

### Example Searches

**Simple search:**
```bash
go run main.go
# Enter: machine learning
# Leave other fields blank
```

**Date-restricted search:**
```bash
go run main.go
# Query: climate change
# Begin: 20240101
# End: 20240131
# Page: 0
```

**Using the program in your own code:**

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    
    nytapi "github.com/2sip/nyt-api/api"
)

func main() {
    params := nytapi.SearchParams{
        Query:  "technology",
        APIKey: os.Getenv("NYT_API_KEY"),
        Sort:   "newest",
        Page:   0,
    }
    
    result, err := nytapi.SearchArticlesWithContext(context.Background(), params)
    if err != nil {
        log.Fatal(err)
    }
    
    for _, article := range result.Resp.Docs {
        if article.Headline != nil {
            fmt.Printf("%s\n%s\n\n", article.Headline.Main, article.WebUrl)
        }
    }
}
```

---

## Comparison: Which Interface Should I Use?

| Interface | Best For | Pros | Cons |
|-----------|----------|------|------|
| **MCP Server** | AI-assisted research, conversational queries | Natural language, cached results, AI integration | Requires Claude or Gemini Desktop |
| **Web Interface** | General browsing, exploring articles | Visual, easy to use, no setup | Need to keep browser open |
| **CLI/Library** | Automation, scripts, integration | Programmable, flexible, no UI needed | Requires coding |

## Advanced Lucene Query Syntax

The NY Times API supports Lucene syntax for advanced filtering:

**Field-specific searches:**
```
news_desk:("Sports" "Business")
section_name:("Technology")
type_of_material:("News" "Blog")
```

**Boolean operators:**
```
climate AND change
renewable OR solar
technology NOT cryptocurrency
```

**Phrase searches:**
```
"artificial intelligence"
"machine learning"
```

**Combining filters:**
```
"climate change" AND news_desk:("Science")
technology NOT section_name:("Opinion")
```

## Rate Limiting

All interfaces automatically handle rate limits:

- **10 requests per minute**
- **4000 requests per day**

**MCP Server**: Uses caching to minimize API calls
- First search: Hits API
- Repeat search within TTL: Instant cache hit
- After TTL expires: Refreshes from API

**Web and CLI**: Use token bucket algorithm
- Requests queue automatically
- No manual throttling needed

## Troubleshooting

### "Invalid API Key" Error

**Problem**: API requests fail with 401 error

**Solutions:**
1. Verify your API key is correct
2. Check the key is active on developer.nytimes.com
3. Ensure environment variable is set correctly:
   ```bash
   echo $NYT_API_KEY  # Should print your key
   ```
4. For web interface, try uploading the key directly

### "Too Many Requests" Error

**Problem**: Hit rate limit

**Solutions:**
1. Wait 60 seconds for per-minute limit to reset
2. Use MCP server (has caching)
3. Reduce frequency of searches
4. Check if you're running multiple instances

### MCP Server Not Working

**Problem**: Your AI Agent can't access NY Times search

**Solutions:**
1. Restart Claude/Gemini Desktop completely
2. Check config file syntax (valid JSON)
3. Try querying the server manually with `curl` to verify it is running and accepts the API key

### Web Server Won't Start

**Problem**: Port 8080 already in use

**Solution**: Kill existing process or use different port:
```bash
# Find process using port 8080
lsof -i :8080

# Kill it
kill -9 <PID>

# Or edit server.go to use different port
```

### No Results Found

**Problem**: Search returns zero results

**Solutions:**
1. Simplify your query (fewer words)
2. Remove date restrictions
3. Try different spelling or synonyms
4. Check if articles actually exist for that topic

## Tips for Better Searches

1. **Start Broad**: Begin with simple queries, then add filters
2. **Use Quotes**: For exact phrases: `"climate change"`
3. **Date Ranges**: Focus on specific time periods
4. **Section Filters**: Target specific news desks
5. **Sort by Relevance**: For best matches to your query
6. **Sort by Newest**: For breaking news and recent stories
7. **Check Cache Stats**: (MCP only) Monitor hit rate to optimize TTL

## Getting Help

- **API Documentation**: https://developer.nytimes.com/docs/articlesearch-product/1/overview
- **Project Design Doc**: [DESIGN.md](DESIGN.md)
- **MCP Server README**: [mcp-server/README.md](mcp-server/README.md)
- **Testing Guide**: [TESTING.md](TESTING.md)

## Quick Reference

**Get API Key**: https://developer.nytimes.com/

**Start Web Server**:
```bash
export NYT_API_KEY="your-key"
cd .
go run cmd/web/server.go
# Open http://localhost:8080
```

**Start MCP Server (Docker)**:
```bash
docker pull ghcr.io/2sip/nyt-api-mcp:latest
docker run -d --name nyt-mcp -p SERVER_PORT:SERVER_PORT -e MCP_SERVER_PORT="SERVER_PORT" ghcr.io/2sip/nyt-api-mcp:latest
```

**Configure Gemini Desktop** (`~/.gemini/mcp.json`):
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
      ]
    }
  }
}
```

**Configure Claude Desktop** (`claude_desktop_config.json`):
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
      ]
    }
  }
}
```
**Run CLI**:
```bash
export NYT_API_KEY="your-key"
cd example
go run main.go
```
