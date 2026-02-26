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

# Open-Source NY Times API Web Interface

A modern, comprehensive open-source web interface for interacting with the New York Times API. It provides a user-friendly way to explore various NY Times datasets without writing code.

*Note: This is an independent, open-source project and is not officially affiliated with or endorsed by The New York Times.*

## Features

The web interface is organized into tabs, each dedicated to a specific API:

- **🔍 Article Search**: Full-text search with advanced filtering (dates, news desk, glocations), sorting, and pagination.
- **🔥 Top Stories**: Browse current top stories by section (World, U.S., Politics, etc.).
- **📈 Most Popular**: View trending articles based on views, emails, or shares over different time periods (1, 7, 30 days).
- **📨 Times Wire**: A real-time stream of the latest published articles.
- **📚 Books**: Explore Best Sellers lists and book overviews.
- **🗄️ Archive**: Access metadata for all articles published in a specific month and year (back to 1851).
- **📡 RSS Feeds**: Read RSS feeds for various sections.

## General Features

- **🔑 Flexible API Key Management**:
  1. Enter API key directly in the UI.
  2. Upload a file containing the key.
  3. Use `NYT_API_KEY` environment variable.
- **⚡ Automatic Rate Limiting**: Built-in throttling respects API limits (10 calls/min).
- **🎨 Modern UI**: Clean, responsive design with result visualization.

## Quick Start

### 1. Get an API Key

Register for a free API key at [developer.nytimes.com](https://developer.nytimes.com/).

### 2. Start the Server

```bash
cd cmd/web
go run server.go
# Or use the startup script:
./start.sh
```

The server will start on `http://localhost:8080`.

### 3. Open in Browser

Navigate to `http://localhost:8080` in your web browser.

## API Key Options

### Option 1: Enter Directly
- Select "Enter API Key"
- Type or paste your API key in the text field
- Click the eye icon to show/hide the key

### Option 2: Upload File
- Select "Upload Key File"
- Click to choose a `.txt` or `.key` file containing your API key
- The key will be loaded automatically

### Option 3: Use Environment Variable
- Set the environment variable before starting the server:
  ```bash
  export NYT_API_KEY="your-api-key-here"
  go run server.go
  ```
- Select "Use Environment Variable" in the web interface
- The server will use the environment variable automatically

## API Endpoints

The web server exposes the following JSON endpoints that power the UI:

- `POST /api/search` - Article Search
- `POST /api/topstories` - Top Stories
- `POST /api/mostpopular/viewed` - Most Viewed Articles
- `POST /api/mostpopular/emailed` - Most Emailed Articles
- `POST /api/mostpopular/shared` - Most Shared Articles
- `POST /api/timeswire/content` - Times Wire Content
- `POST /api/books/list` - Best Sellers List
- `POST /api/books/overview` - Best Sellers Overview
- `POST /api/archive` - Archive Metadata
- `POST /api/rss` - RSS Feeds
- `POST /api/upload-key` - API Key Upload
- `GET /api/check-env` - Check Environment Variable Status

## File Structure

```
web/
├── server.go           # Go web server handling API requests
├── allowedOrigins.txt  # CORS configuration
└── static/
    ├── index.html      # Main Single Page Application (SPA)
    ├── style.css       # Styling
    └── app.js          # Frontend logic and API client
```

## Development

To modify the web interface:

1. Edit files in `web/static/`
2. Refresh your browser to see changes (no server restart needed)
3. For server changes, restart with `go run server.go`

## License

This open-source web interface uses the public NY Times API. Please review the [NY Times API Terms of Service](https://developer.nytimes.com/terms) for usage guidelines.
