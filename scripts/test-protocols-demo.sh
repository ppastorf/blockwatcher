#!/bin/bash

# Test script to demonstrate all protocol types in Blockwatcher

echo " Testing Blockwatcher Protocol Support Demo"
echo "==========================================="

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
echo " Testing All Protocol Types:"
echo "=============================="

# Test 1: Add HTTP node
echo "1. Adding HTTP node..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Ethereum HTTP Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "protocol": "http",
    "rpc_url": "http://localhost:8545",
    "urls": [
      {
        "name": "HTTP Dashboard",
        "url": "http://localhost:3000/http-dashboard",
        "type": "dashboard"
      }
    ]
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
    "rpc_url": "https://mainnet.infura.io/v3/YOUR_PROJECT_ID",
    "urls": [
      {
        "name": "HTTPS Dashboard",
        "url": "https://dashboard.company.com/ethereum",
        "type": "dashboard"
      },
      {
        "name": "SSL Monitor",
        "url": "https://www.ssllabs.com/ssltest/",
        "type": "metrics"
      }
    ]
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
    "rpc_url": "ws://localhost:8546",
    "urls": [
      {
        "name": "WebSocket Monitor",
        "url": "http://localhost:3001/ws-monitor",
        "type": "dashboard"
      },
      {
        "name": "Real-time Metrics",
        "url": "http://localhost:9090/graph?g0.expr=up",
        "type": "metrics"
      }
    ]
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
    "rpc_url": "wss://mainnet.infura.io/ws/v3/YOUR_PROJECT_ID",
    "urls": [
      {
        "name": "Secure WebSocket Monitor",
        "url": "https://monitor.company.com/ethereum-wss",
        "type": "dashboard"
      },
      {
        "name": "Security Runbook",
        "url": "https://docs.company.com/security/websocket-tls",
        "type": "runbook"
      }
    ]
  }' | jq -r '.name + " (" + .protocol + ")"'

echo ""
echo " Current nodes with different protocols:"
echo "=========================================="
curl -s http://localhost:8080/api/nodes | jq -r '.[] | "\(.name): \(.protocol) -> \(.rpc_url)"'

echo ""
echo " Frontend available at: http://localhost:8080"
echo " API available at: http://localhost:8080/api"
echo " WebSocket available at: ws://localhost:8080/ws"

echo ""
echo " Protocol Features:"
echo "-  HTTP: Standard unencrypted connections"
echo "-  HTTPS: Encrypted HTTP connections with TLS"
echo "-  WebSocket (WS): Real-time persistent connections"
echo "-  WebSocket Secure (WSS): Encrypted WebSocket connections"
echo ""
echo " Expandable Links:"
echo "- Click ▼ to expand and see external links"
echo "- Each protocol type has different monitoring resources"
echo "- Links are color-coded by type (dashboard, metrics, runbook, etc.)"

echo ""
echo "Press Ctrl+C to stop the server..."

# Wait for user interrupt
wait $SERVER_PID
