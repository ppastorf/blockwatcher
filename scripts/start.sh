#!/bin/bash

# Blockwatcher Monitor Startup Script

echo " Starting Blockwatcher Monitor..."

# Check if Go is installed
if ! command -v go &>/dev/null; then
	echo " Go is not installed. Please install Go 1.21 or later."
	exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
	echo " Go version $GO_VERSION is too old. Please install Go 1.21 or later."
	exit 1
fi

# Create necessary directories
mkdir -p data configs

# Download dependencies
echo " Downloading dependencies..."
go mod tidy

# Build the application
echo " Building application..."
go build -o blockwatcher main.go

if [ $? -ne 0 ]; then
	echo " Build failed!"
	exit 1
fi

# Set port (default 8080)
PORT=${PORT:-8080}

echo " Build successful!"
echo " Starting server on port $PORT..."
echo " Dashboard: http://localhost:$PORT"
echo " WebSocket: ws://localhost:$PORT/ws"
echo " API: http://localhost:$PORT/api"
echo ""
echo "Press Ctrl+C to stop the server"

# Start the server
./blockwatcher
