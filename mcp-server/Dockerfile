# syntax=docker/dockerfile:1

# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy Go module files
COPY go.mod go.sum ./
COPY api/go.mod api/go.sum ./api/
COPY mcp-server/go.mod mcp-server/go.sum ./mcp-server/

# Download dependencies
WORKDIR /app/mcp-server
RUN go mod download

# Copy source code
COPY . /app

# Build the binary
# -ldflags="-w -s" reduces binary size by stripping debug info
# CGO_ENABLED=0 ensures a static binary for distroless compatibility
WORKDIR /app/mcp-server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /go/bin/nyt-mcp-server .

# Runtime Stage
FROM gcr.io/distroless/static-debian11

# Copy the binary from the builder stage
COPY --from=builder /go/bin/nyt-mcp-server /

# Run the binary
ENTRYPOINT ["/nyt-mcp-server"]
