# Build stage - use Debian for better go-sqlite3 compatibility
FROM golang:1.21-bookworm AS builder

# Install build dependencies
RUN apt-get update && apt-get install -y \
    gcc \
    sqlite3 \
    libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
ENV CGO_ENABLED=1
RUN go build \
    -ldflags="-s -w" \
    -o seigo ./cmd/app

# Build migration tools
RUN go build \
    -ldflags="-s -w" \
    -o migrate-page-sort ./cmd/migrate-page-sort

RUN go build \
    -ldflags="-s -w" \
    -o migrate-erratum-multifield ./cmd/migrate-erratum-multifield

# Runtime stage - use slim Debian for smaller size
FROM debian:bookworm-slim

# Install runtime dependencies
RUN apt-get update && apt-get install -y \
    ca-certificates \
    sqlite3 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy binaries from builder
COPY --from=builder /app/seigo .
COPY --from=builder /app/migrate-page-sort .
COPY --from=builder /app/migrate-erratum-multifield .

# Copy static files and templates (updated 2025-12-28)
COPY static ./static
COPY internal/templates ./internal/templates

# Copy database migrations
COPY db/migrations ./db/migrations

# Create data directory and covers directory
RUN mkdir -p /data /data/covers

# Expose port
EXPOSE 8080

# Run the application
CMD ["./seigo", "-db", "/data/seigo.db", "-listen", "0.0.0.0:8080"]
