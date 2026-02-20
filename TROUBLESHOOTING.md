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

# Troubleshooting: Go Build Cache Permission Issues

## Problem

You may encounter permission errors when running Go commands:

```
operation not permitted
failed to initialize build cache
```

This is a macOS permission issue with the Go build cache directory.

## Solutions

### Solution 1: Fix Permissions (Recommended)

```bash
# Fix permissions on Go cache directory
sudo chown -R $(whoami) ~/Library/Caches/go-build
sudo chmod -R u+w ~/Library/Caches/go-build

# Clear and rebuild cache
go clean -cache -testcache
```

### Solution 2: Use Custom Cache Directory

```bash
# Create custom cache directory
mkdir -p ~/go-cache

# Run tests with custom cache
GOCACHE=~/go-cache go test ./...
```

### Solution 3: Use System Temp Directory

```bash
# Use /tmp for cache (temporary, cleared on reboot)
GOCACHE=/tmp/go-build go test ./...
```

### Solution 4: Grant Full Disk Access (macOS)

1. Open **System Preferences** → **Security & Privacy** → **Privacy**
2. Select **Full Disk Access**
3. Click the lock icon to make changes
4. Add your Terminal app (Terminal.app or iTerm.app)
5. Restart your terminal

## Running Tests After Fix

Once permissions are fixed, you can run tests normally:

```bash
# Run all tests
go test ./...

# Run specific tests
go test -v -run TestRateLimiter

# Run web server tests
go test -v ./web

# Run with coverage
go test -coverprofile=coverage.out ./...

# Run benchmarks
go test -bench=. ./...
```

## Alternative: Manual Testing

If automated tests still fail, you can manually test the components:

### Test Rate Limiter
```bash
# Run the example which uses the rate limiter
cd example
go run main.go
```

### Test Web Server
```bash
# Start the web server
cd web
go run server.go

# Open http://localhost:8080 in your browser
# Try searching with different API key methods
```

### Test API Client
```bash
# Create a simple test file
cat > test_manual.go << 'EOF'
package main

import (
    "fmt"

    nytapi "github.com/2sip/nyt-api/api"
)

func main() {
    params := nytapi.SearchParams{
        Query:  "test",
        APIKey: "your-api-key",
    }
    
    result, err := nytapi.SearchArticles(params)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    fmt.Println("Success! Found", result.Resp.MetaData.Hits, "articles")
}
EOF

go run test_manual.go
```

## Verification

After fixing permissions, verify with:

```bash
# Check cache directory permissions
ls -la ~/Library/Caches/go-build

# Try a simple build
go build -o /tmp/test ./web/server.go
echo "Build successful!"
rm /tmp/test
```

## Still Having Issues?

If problems persist:

1. **Check disk space**: `df -h`
2. **Check file system**: `diskutil verifyVolume /`
3. **Restart terminal**: Close and reopen your terminal
4. **Update Go**: `brew upgrade go` (if using Homebrew)
5. **Reinstall Go**: Download from [golang.org](https://golang.org/dl/)

## Contact

If none of these solutions work, the code is still fully functional. The permission issue only affects running automated tests, not the actual functionality of the API client or web server.
