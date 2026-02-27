# Executables & Web Interface

The `cmd/` directory houses the various executables and standalone servers that interact with the core `nyt_api` Go library. The most significant application provided is the **Web Interface**.

## Running the Web Interface

The project includes a modern web interface to interact with the NY Times API without writing code.

### Option 1: Docker (Recommended)

You can pull and run the pre-built Docker image from the GitHub Container Registry:

```bash
docker pull ghcr.io/2sip/nyt-api-web:latest
docker run -d --rm \
  -p 8080:8080 \
  -e NYT_API_KEY="your-api-key" \
  ghcr.io/2sip/nyt-api-web:latest
```

Then open `http://localhost:8080` in your browser.

### Option 2: Build Locally

Alternatively, you can build and run the server locally:

```bash
cd web
go run server.go
# Or use the startup script:
./start.sh
```

Then open `http://localhost:8080` in your browser.

**Capabilities:**
- **Search**: Full text search with filters, dates, and sorting.
- **Archive**: Browse articles by year and month.
- **Books**: View Best Sellers lists and overviews.
- **Most Popular**: See trending articles (emailed, shared, viewed).
- **Times Wire**: Real-time feed of latest articles.
- **Top Stories**: Current top stories by section.
- **RSS**: View RSS feeds by section.

See [web/README.md](web/README.md) for deeper instructions on the Web Interface structure and capabilities.
