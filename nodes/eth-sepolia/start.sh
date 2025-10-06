#!/bin/bash

# Ethereum Sepolia Testnet Setup Script
# This script helps start and troubleshoot Geth + Prysm setup

set -e

echo "🚀 Starting Ethereum Sepolia Testnet Setup..."

# Create data directories
echo "📁 Creating data directories..."
mkdir -p data/geth_data
mkdir -p data/prysm_data

# Check if JWT secret exists, create if not
if [ ! -f "data/prysm_data/jwt.hex" ]; then
	echo "🔐 Generating JWT secret..."
	openssl rand -hex 32 >data/prysm_data/jwt.hex
	echo "✅ JWT secret generated"
else
	echo "✅ JWT secret already exists"
fi

# Start services
echo "🐳 Starting Docker services..."
docker-compose up -d

# Wait for services to start
echo "⏳ Waiting for services to initialize..."
sleep 10

# Check service status
echo "🔍 Checking service status..."
docker-compose ps

# Check Geth logs
echo "📋 Geth logs (last 20 lines):"
docker-compose logs --tail=20 geth

# Check Prysm logs
echo "📋 Prysm logs (last 20 lines):"
docker-compose logs --tail=20 prysm-beacon

# Check if services are healthy
echo "🏥 Checking service health..."

# Check Geth
if curl -f http://localhost:8545 >/dev/null 2>&1; then
	echo "✅ Geth is responding on port 8545"
else
	echo "❌ Geth is not responding on port 8545"
fi

# Check Prysm
if curl -f http://localhost:3500/eth/v1/node/health >/dev/null 2>&1; then
	echo "✅ Prysm is responding on port 3500"
else
	echo "❌ Prysm is not responding on port 3500"
fi

echo ""
echo "🎉 Setup complete!"
echo ""
echo "📊 Service URLs:"
echo "  - Geth HTTP RPC: http://localhost:8545"
echo "  - Geth WebSocket: ws://localhost:8546"
echo "  - Prysm REST API: http://localhost:3500"
echo ""
echo "🔧 Useful commands:"
echo "  - View logs: docker-compose logs -f [service]"
echo "  - Stop services: docker-compose down"
echo "  - Restart services: docker-compose restart"
echo "  - Check sync status: curl http://localhost:8545 -X POST -H 'Content-Type: application/json' -d '{\"jsonrpc\":\"2.0\",\"method\":\"eth_syncing\",\"params\":[],\"id\":1}'"
echo ""
echo "🐛 If you see 'no consensus updates' error:"
echo "  1. Check Prysm logs: docker-compose logs -f prysm-beacon"
echo "  2. Ensure Geth is fully synced first"
echo "  3. Check network connectivity and firewall settings"
echo "  4. Verify JWT secret is shared between services"
