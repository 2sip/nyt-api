#!/bin/bash
#
# Copyright (C) 2026 2sip <https://github.com/2sip>
#
# This file is part of nyt-api.
#
# nyt-api is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# nyt-api is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
# GNU General Public License for more details.
#
# You should have received a copy of the GNU General Public License
# along with nyt-api. If not, see <https://www.gnu.org/licenses/>.

# Open Source NY Times Article Search Web Interface - Start Script

echo "🗞️  Open Source NY Times Article Search Web Interface"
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
