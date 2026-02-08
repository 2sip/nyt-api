#!/bin/bash

# NY Times Article Search Web Interface - Start Script

echo "🗞️  NY Times Article Search Web Interface"
echo "=========================================="
echo ""

# Check if NYT_API_KEY is set
if [ -z "$NYT_API_KEY" ]; then
    echo "⚠️  NYT_API_KEY environment variable is not set"
    echo "   You can still use the web interface by:"
    echo "   1. Entering your API key directly in the web form"
    echo "   2. Uploading a file containing your API key"
    echo ""
else
    echo "✅ NYT_API_KEY environment variable is set"
    echo ""
fi

echo "Starting web server on http://localhost:8080"
echo ""
echo "Press Ctrl+C to stop the server"
echo ""

cd "$(dirname "$0")"
go run server.go
