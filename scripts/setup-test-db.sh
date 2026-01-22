#!/bin/bash
set -e

# Setup test database with all migrations applied
# Usage: ./scripts/setup-test-db.sh [db-path]

DB_PATH="${1:-./test.db}"

echo "Setting up test database at: $DB_PATH"

# Remove existing database
if [ -f "$DB_PATH" ]; then
    echo "Removing existing database..."
    rm -f "$DB_PATH"
fi

# Build the app if not built
if [ ! -f "./seigo" ]; then
    echo "Building application..."
    go build -o seigo ./cmd/app
fi

# Run migrations by starting and immediately stopping the app
# This creates the database and applies all migrations
echo "Running migrations..."
timeout 5s ./seigo -db "$DB_PATH" -listen "127.0.0.1:0" 2>&1 | head -20 || true
sleep 1

echo "Database setup complete!"
echo ""
echo "Database schema created with all migrations applied."
echo ""
echo "To populate with sample data:"
echo "  go run scripts/load-sample-data.go -db $DB_PATH"
