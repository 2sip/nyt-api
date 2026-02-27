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

# NY Times MCP Server & Go Library

An open-source Model Context Protocol (MCP) server designed to supercharge your AI agents (like Claude, Gemini, or bespoke custom agents you build) with direct access to New York Times APIs. Under the hood, this repository also doubles as a standalone Go client library and provides a comprehensive web interface.

*Note: This is an independent, open-source project and is not officially affiliated with or endorsed by The New York Times. It relies on the public NYT API.*

## Features

- **MCP First**: Plugs directly into your favorite AI agents providing semantic search over articles.
- **Broad API Support**: Enables AI tools to search articles, fetch archives, retrieve Best Seller lists, and explore the Times Wire, RSS feeds, Most Popular, and Top Stories.
- **Intelligent Caching (LRU)**: Built-in LRU cache reduces quota consumption and drastically speeds up repeat queries.
- **Rate limiting**: Both the MCP server and Go library automatically respect the NY Times API limits (10 calls/min, 4000 calls/day).
- **HTTP Streamable**: The MCP server operates efficiently over `StreamableHTTP` using standard HTTP POST requests.
- **Web Interface**: A beautiful web application interface is provided to interact with the API visually.

## Getting an API Key

You will need a free API key from the NY Times Developer Portal.
1. Visit the [NY Times Developer Portal](https://developer.nytimes.com/)
2. Create an account or sign in.
3. Register your application.
4. Copy your API key.

## MCP Server Quick Start

The fastest way to use the NYT MCP Server with an AI agent like Claude, Gemini, or your own bespoke custom AI agent is to use the provided Docker image.

### 1. Run the MCP Server Docker Container
```bash
docker pull ghcr.io/2sip/nyt-api-mcp:latest
docker run -d --rm \
  --name nyt-mcp \
  -p SERVER_PORT:SERVER_PORT \
  -e MCP_SERVER_PORT="SERVER_PORT" \
  ghcr.io/2sip/nyt-api-mcp:latest
```

### 2. Configure Your AI Agent

Since the MCP server runs via HTTP, you must provide your NYT API key via the `Authorization: Bearer` or `X-NYT-API-Key` HTTP headers in your desktop configuration JSON file.

**For Gemini Desktop:** (`~/.gemini/mcp.json`)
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

**For Claude Desktop:** (`claude_desktop_config.json`)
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

*Note: In the AI Agent configurations above, `SERVER_URL` should be `http://localhost` if running the container locally, and `SERVER_PORT` defaults to `8888` depending on your `-e MCP_SERVER_PORT` environment variable.*

**For Custom / Bespoke Agents:**
Integrate the MCP server with your own AI agents using any standard MCP client library (e.g., Python SDK, Typescript SDK, etc.), keeping in mind that your client must connect to the URL where your container is hosted (e.g., `http://SERVER_URL:SERVER_PORT/mcp` or `https://nyt-mcp.yourdomain.com/mcp`) and inject the HTTP header `Authorization: Bearer YOUR_NYT_API_KEY_HERE`.

Restart your agent and ask it to "Find the latest technology news from the NY Times"!

> For more detailed instructions, troubleshooting, and local compilation methods, see [HOWTO.md](HOWTO.md) and [mcp-server/README.md](mcp-server/README.md)

---

## Alternative Usages

While the MCP server is the primary intended utility, the underlying code offers additional ways to access and parse the NY Times datasets:

### Web Interface

A modern web UI is available for interacting with all of the configured APIs interactively.
To run the Web Interface via Docker or natively, see [cmd/README.md](cmd/README.md).

### Go Library Usage

The API Wrapper can be integrated independently into any Go application:

```bash
go get github.com/2sip/nyt-api/api
```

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
    // The library automatically throttles requests to prevent API quota exhaustion!
    // ...
}
```

## Development

### Pre-commit Hooks

To ensure consistency in formatting before committing:

```bash
cp githooks/pre-commit .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

## License

This project is open-source. Please review the [NY Times API Terms of Service](https://developer.nytimes.com/terms) for data usage guidelines before creating a production product.
