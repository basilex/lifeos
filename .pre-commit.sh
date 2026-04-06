#!/bin/bash
# LifeOS Pre-Commit Hook
# Runs linting, vetting, and tests before allowing commits

set -e

echo "🔍 Running pre-commit checks..."

# Check if we're in a git repository
if ! git rev-parse --git-dir > /dev/null 2>&1; then
    echo "❌ Error: Not a git repository"
    exit 1
fi

# Run go vet
echo "🔍 Running go vet..."
go vet ./... || {
    echo "❌ go vet failed!"
    exit 1
}

# Check formatting
echo "🔍 Checking code formatting..."
unformatted=$(go fmt ./...)
if [ -n "$unformatted" ]; then
    echo "⚠️  The following files are not formatted:"
    echo "$unformatted"
    echo "💡 Run 'make fmt' to fix them"
fi

# Run linter (optional, skip if not installed)
echo "🔍 Running golangci-lint..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint run || {
        echo "❌ golangci-lint failed!"
        exit 1
    }
else
    echo "⚠️  golangci-lint not installed, skipping..."
fi

# Run quick tests (optional, skip for large test suites)
echo "🔍 Running quick tests..."
if command -v go &> /dev/null; then
    go test ./... -short || {
        echo "❌ Tests failed!"
        exit 1
    }
else
    echo "⚠️  Go not found, skipping tests"
fi

echo "✅ All pre-commit checks passed!"
