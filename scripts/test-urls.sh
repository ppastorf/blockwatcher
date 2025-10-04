#!/bin/bash

# Test script to demonstrate URL support in Blockwatcher

echo " Testing Blockwatcher URL Support"
echo "============================="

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
echo " Testing URL Support:"
echo "======================="

# Test 1: Add node with multiple URLs
echo "1. Adding node with Grafana dashboard, runbook, and logs..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Ethereum Production Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "protocol": "http",
    "rpc_url": "http://localhost:8545",
    "urls": [
      {
        "name": "Grafana Dashboard",
        "url": "http://localhost:3000/d/ethereum/production",
        "type": "dashboard"
      },
      {
        "name": "Incident Runbook",
        "url": "https://docs.company.com/runbooks/ethereum-node-failure",
        "type": "runbook"
      },
      {
        "name": "Node Logs",
        "url": "http://localhost:5601/app/logs/stream",
        "type": "logs"
      },
      {
        "name": "Prometheus Metrics",
        "url": "http://localhost:9090/graph?g0.expr=up",
        "type": "metrics"
      }
    ]
  }' | jq -r '.name + " with " + (.urls | length | tostring) + " links"'

# Test 2: Add node with documentation links
echo "2. Adding node with documentation links..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Bitcoin Testnet Node",
    "blockchain": "bitcoin",
    "network": "testnet",
    "protocol": "http",
    "rpc_url": "http://localhost:18332",
    "urls": [
      {
        "name": "Bitcoin Explorer",
        "url": "https://blockstream.info/testnet/",
        "type": "dashboard"
      },
      {
        "name": "Bitcoin Core Docs",
        "url": "https://developer.bitcoin.org/reference/rpc/",
        "type": "docs"
      }
    ]
  }' | jq -r '.name + " with " + (.urls | length | tostring) + " links"'

# Test 3: Add node without URLs
echo "3. Adding node without URLs..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Simple Ethereum Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "protocol": "http",
    "rpc_url": "http://localhost:8546"
  }' | jq -r '.name + " (no links)"'

echo ""
echo " Current nodes with their links:"
echo "=================================="
curl -s http://localhost:8080/api/nodes | jq -r '.[] | "\(.name): \(.urls | length) links - \(.urls | map(.name) | join(", "))"'

echo ""
echo " Frontend available at: http://localhost:8080"
echo " API available at: http://localhost:8080/api"
echo " WebSocket available at: ws://localhost:8080/ws"

echo ""
echo " Features to test in the frontend:"
echo "- Click on the 'Add Node' button"
echo "- Add multiple URLs with different types"
echo "- See color-coded links in the Links column"
echo "- Click on links to open them in new tabs"

echo ""
echo "Press Ctrl+C to stop the server..."

# Wait for user interrupt
wait $SERVER_PID
