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

# NY Times Article Search - Web Interface

A modern web interface for searching New York Times articles using the NY Times Article Search API.

## Features

- 🔍 **Full-text search** across NY Times articles from 1851 to present
- 🔑 **Flexible API key input** - Three options:
  1. Enter API key directly
  2. Upload a file containing the key
  3. Use `NYT_API_KEY` environment variable
- 📅 **Date range filtering** - Search within specific time periods
- 🎯 **Advanced filtering** - Use Lucene syntax for precise queries
- 📊 **Sort options** - By relevance, newest, or oldest
- 📄 **Pagination** - Browse through results (up to 1000 articles)
- ⚡ **Automatic rate limiting** - Built-in throttling respects API limits
- 🎨 **Modern UI** - Clean, responsive design

## Quick Start

### 1. Get an API Key

Register for a free API key at [developer.nytimes.com](https://developer.nytimes.com/)

### 2. Start the Server

```bash
cd /Users/tsp/go/src/nyt_api/cmd/web
go run server.go
```

The server will start on `http://localhost:8080`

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

## Usage

1. **Configure API Key** - Choose one of the three methods above
2. **Enter Search Query** - Type keywords to search for
3. **Optional Filters**:
   - Date range (start and end dates)
   - Filter query using Lucene syntax
   - Sort order (relevance, newest, oldest)
4. **Click Search** - Results will appear below
5. **Browse Results** - Use pagination to view more articles

## Advanced Filtering

Use Lucene syntax in the "Filter Query" field for advanced searches:

- **By news desk**: `news_desk:("Technology" "Science")`
- **By location**: `glocations:("NEW YORK CITY")`
- **Combined**: `news_desk:("Sports") AND glocations:("BOSTON")`

## API Endpoints

The web server exposes the following endpoints:

- `GET /` - Serves the web interface
- `POST /api/search` - Performs article search
- `POST /api/upload-key` - Handles API key file uploads
- `GET /api/check-env` - Checks if environment variable is set

## Rate Limiting

The API has the following rate limits:
- **10 requests per minute**
- **4,000 requests per day**

The client automatically handles rate limiting using a token bucket algorithm. You don't need to manually add delays between requests.

## File Structure

```
web/
├── server.go           # Go web server
└── static/
    ├── index.html      # Main HTML page
    ├── style.css       # Styling
    └── app.js          # JavaScript functionality
```

## Development

To modify the web interface:

1. Edit files in `web/static/`
2. Refresh your browser to see changes (no server restart needed)
3. For server changes, restart with `go run server.go`

## Troubleshooting

**"API key is required" error**
- Make sure you've selected an API key option and provided a valid key

**"Environment variable not set" error**
- Set `NYT_API_KEY` before starting the server
- Or use one of the other API key input methods

**"Rate limiter error" message**
- You've exceeded the API rate limits
- Wait a few seconds and try again
- The rate limiter will automatically throttle requests

**No results found**
- Try a different search query
- Remove or adjust filters
- Check date range settings

## License

This web interface uses the NY Times Article Search API. Please review the [NY Times API Terms of Service](https://developer.nytimes.com/terms) for usage guidelines.
