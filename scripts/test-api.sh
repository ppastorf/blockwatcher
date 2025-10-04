#!/bin/bash

# Test script for Blockchain Node Monitor API

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api"

echo " Testing Blockchain Node Monitor API"
echo "======================================"

# Test 1: Get all nodes
echo " Testing GET /api/nodes"
curl -s "$API_URL/nodes" | jq '.' || echo " Failed to get nodes"

echo ""

# Test 2: Add a new node
echo " Testing POST /api/nodes"
curl -s -X POST "$API_URL/nodes" \
	-H "Content-Type: application/json" \
	-d '{
    "name": "Test Ethereum Node",
    "blockchain": "ethereum",
    "network": "mainnet",
    "rpc_url": "http://localhost:8545"
  }' | jq '.' || echo " Failed to add node"

echo ""

# Test 3: Get specific node
echo " Testing GET /api/nodes/ethereum-mainnet"
curl -s "$API_URL/nodes/ethereum-mainnet" | jq '.' || echo " Failed to get specific node"

echo ""

# Test 4: Refresh node
echo " Testing POST /api/nodes/ethereum-mainnet/refresh"
curl -s -X POST "$API_URL/nodes/ethereum-mainnet/refresh" || echo " Failed to refresh node"

echo ""

# Test 5: WebSocket connection test
echo " Testing WebSocket connection"
echo "WebSocket URL: ws://localhost:8080/ws"
echo "Use a WebSocket client to test real-time updates"

echo ""
echo " API tests completed!"
echo " Dashboard: $BASE_URL"
