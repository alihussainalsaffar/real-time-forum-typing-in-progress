#!/bin/bash

# Ensure script stops on error
set -e

echo "Checking dependencies..."
go mod tidy

# Set CGO_ENABLED for SQLite3 support
export CGO_ENABLED=1

echo "Starting Real-Time Forum Server..."
echo "Access the app at: http://localhost:8080"
go run .
