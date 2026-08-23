#!/bin/bash
# Test runner script for Picotador

set -e

echo "🧪 Running Picotador Tests"
echo "=========================="

# Check if Go is available
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    exit 1
fi

echo "📦 Downloading dependencies..."
go mod tidy

echo ""
echo "🧪 Running unit tests..."
go test ./internal/... -v -count=1

echo ""
echo "🧪 Running integration tests (requires PostgreSQL)..."
if command -v pg_isready &> /dev/null; then
    if pg_isready -h localhost -p 5432 -U picotador -d picotador -q 2>/dev/null; then
        go test -v -run TestIntegration -count=1
    else
        echo "⚠️  PostgreSQL not available, skipping integration tests"
    fi
else
    echo "⚠️  pg_isready not found, skipping integration tests"
fi

echo ""
echo "✅ All tests completed!"