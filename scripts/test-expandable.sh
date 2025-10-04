#!/bin/bash

# Test script to demonstrate expandable links functionality in Blockwatcher

echo " Testing Blockwatcher Expandable Links"
echo "======================================"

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
echo " Testing Expandable Links:"
echo "============================"

# Test 1: Add node with multiple URLs
echo "1. Adding node with multiple URLs..."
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
      }
    ]
  }' | jq -r '.name + " with " + (.urls | length | tostring) + " links"'

# Test 2: Add node without URLs
echo "2. Adding node without URLs..."
curl -s -X POST http://localhost:8080/api/nodes \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Simple Bitcoin Node",
    "blockchain": "bitcoin",
    "network": "mainnet",
    "protocol": "http",
    "rpc_url": "http://localhost:8332"
  }' | jq -r '.name + " (no links)"'

echo ""
echo " Current nodes:"
echo "================"
curl -s http://localhost:8080/api/nodes | jq -r '.[] | "\(.name): \(.urls | length) links"'

echo ""
echo " Frontend available at: http://localhost:8080"
echo " API available at: http://localhost:8080/api"

echo ""
echo " Expandable Links Features:"
echo "- Links are hidden by default"
echo "- Click the ▼ button to expand and see links"
echo "- Click the ▲ button to collapse"
echo "- Only nodes with links show the expand button"
echo "- Links are displayed in a clean, organized layout"

echo ""
echo "Press Ctrl+C to stop the server..."

# Wait for user interrupt
wait $SERVER_PID
