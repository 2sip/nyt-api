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

# Download dependencies for the root module (where web server lives)
WORKDIR /app
RUN go mod download

# Copy source code
COPY . /app

# Build the binary
WORKDIR /app/cmd/web
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /go/bin/web-server .

# Runtime Stage
FROM gcr.io/distroless/static-debian11

WORKDIR /app

# Copy the binary
COPY --from=builder /go/bin/web-server /app/web-server

# Copy static assets (must be relative to working directory)
COPY --from=builder /app/cmd/web/static /app/static

# Expose the port
EXPOSE 8080

# Run the binary
ENTRYPOINT ["/app/web-server"]
