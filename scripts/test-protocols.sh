#!/bin/bash

# Test script to demonstrate multi-protocol support in Blockwatcher

echo " Testing Blockwatcher Multi-Protocol Support"
echo "========================================"

# Build the application
echo " Building Blockwatcher..."
go build -o blockwatcher main.go
if [ $? -ne 0 ]; then
	echo " Build failed"
	exit 1
fi
echo " Build successful!"

# Start the server in background
echo " Starting Blockwatcher server..."
./blockwatcher &
SERVER_PID=$!

# Wait for server to start
sleep 3

echo ""
echo " Testing Protocol Support:"
echo "============================="

# Test 1: Add HTTP node
echo "1. Adding HTTP node..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Ethereum HTTP Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "protocol": "http",
    "rpc_url": "http://localhost:8545"
  }' | jq -r '.name + " (" + .protocol + ")"'

# Test 2: Add HTTPS node
echo "2. Adding HTTPS node..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Ethereum HTTPS Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "protocol": "https",
    "rpc_url": "https://mainnet.infura.io/v3/YOUR_PROJECT_ID"
  }' | jq -r '.name + " (" + .protocol + ")"'

# Test 3: Add WebSocket node
echo "3. Adding WebSocket node..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Ethereum WebSocket Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "protocol": "ws",
    "rpc_url": "ws://localhost:8546"
  }' | jq -r '.name + " (" + .protocol + ")"'

# Test 4: Add WSS node
echo "4. Adding WebSocket Secure node..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Ethereum WSS Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "protocol": "wss",
    "rpc_url": "wss://mainnet.infura.io/ws/v3/YOUR_PROJECT_ID"
  }' | jq -r '.name + " (" + .protocol + ")"'

echo ""
echo " Current nodes with protocols:"
echo "==============================="
curl -s http://localhost:8080/api/nodes | jq -r '.[] | "\(.name): \(.protocol) -> \(.rpc_url)"'

echo ""
echo " Frontend available at: http://localhost:8080"
echo " API available at: http://localhost:8080/api"
echo " WebSocket available at: ws://localhost:8080/ws"

echo ""
echo "Press Ctrl+C to stop the server..."

# Wait for user interrupt
wait $SERVER_PID
