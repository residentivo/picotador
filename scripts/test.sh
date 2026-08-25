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
echo "🧪 Running integration tests (requires MySQL)..."
if command -v mysqladmin &> /dev/null; then
    if mysqladmin ping -h localhost -P 3306 -u picotador -ppicotador_password --silent 2>/dev/null; then
        go test -v -run TestIntegration -count=1
    else
        echo "⚠️  MySQL not available, skipping integration tests"
    fi
else
    echo "⚠️  mysqladmin not found, skipping integration tests"
fi

echo ""
echo "✅ All tests completed!"