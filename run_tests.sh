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

# Test Runner Script
# Workaround for Go build cache permission issues

echo "🧪 NY Times API Test Suite"
echo "=========================="
echo ""

# Set alternative temp directory
export TMPDIR="${HOME}/.cache/go-tmp"
mkdir -p "$TMPDIR"

# Set alternative build cache
export GOCACHE="${HOME}/.cache/go-build"
mkdir -p "$GOCACHE"

echo "Using custom cache directories:"
echo "  TMPDIR: $TMPDIR"
echo "  GOCACHE: $GOCACHE"
echo ""

# Change to project directory
cd "$(dirname "$0")"

# Run tests based on argument
case "${1:-all}" in
    "ratelimiter")
        echo "Running rate limiter tests..."
        go test -v -run TestRateLimiter
        ;;
    "api")
        echo "Running API client tests..."
        go test -v -run TestSearchParams
        go test -v -run TestBuildRequestURL
        go test -v -run TestArticleSearchResult
        ;;
    "web")
        echo "Running web server tests..."
        go test -v ./web
        ;;
    "bench")
        echo "Running benchmarks..."
        go test -bench=. -benchtime=1s ./...
        ;;
    "coverage")
        echo "Generating coverage report..."
        go test -coverprofile=coverage.out ./...
        echo ""
        echo "Coverage summary:"
        go tool cover -func=coverage.out | tail -1
        echo ""
        echo "Generate HTML report with: go tool cover -html=coverage.out"
        ;;
    "all")
        echo "Running all tests..."
        go test -v ./...
        ;;
    *)
        echo "Usage: $0 [ratelimiter|api|web|bench|coverage|all]"
        echo ""
        echo "Examples:"
        echo "  $0              # Run all tests"
        echo "  $0 ratelimiter  # Run rate limiter tests only"
        echo "  $0 api          # Run API client tests only"
        echo "  $0 web          # Run web server tests only"
        echo "  $0 bench        # Run benchmarks"
        echo "  $0 coverage     # Generate coverage report"
        exit 1
        ;;
esac

exit_code=$?

echo ""
if [ $exit_code -eq 0 ]; then
    echo "✅ Tests passed!"
else
    echo "❌ Tests failed with exit code $exit_code"
fi

exit $exit_code
