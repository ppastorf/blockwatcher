# Ethereum Clients Setup

This document explains how to use the Geth (execution client) and Prysm (consensus client) services included in the docker-compose setup.

## Overview

The docker-compose.yml now includes:

- **Geth**: Ethereum execution client (handles transactions and smart contracts)
- **Prysm Beacon Chain**: Ethereum consensus client (handles proof-of-stake consensus)
- **Prysm Validator**: Optional validator for staking (only runs with validator profile)

## Quick Start

### 1. Start the Ethereum clients

```bash
# Start all services (blockwatcher + geth + prysm)
docker-compose up -d

# Or start only the Ethereum clients
docker-compose up -d geth prysm-beacon
```

### 2. Monitor the services

```bash
# Check service status
docker-compose ps

# View logs
docker-compose logs -f geth
docker-compose logs -f prysm-beacon

# Check health
docker-compose exec geth curl -f http://localhost:8545
docker-compose exec prysm-beacon curl -f http://localhost:3500/eth/v1/node/health
```

## Service Details

### Geth (Execution Client)

- **Container**: `geth`
- **HTTP RPC**: `http://localhost:8545`
- **WebSocket RPC**: `ws://localhost:8546`
- **Network**: Sepolia testnet
- **Data**: Stored in `geth_data` volume

**Key Features**:

- Snap sync mode for faster synchronization
- HTTP and WebSocket APIs enabled
- CORS enabled for web applications
- JWT authentication for engine API

### Prysm Beacon Chain (Consensus Client)

- **Container**: `prysm-beacon`
- **REST API**: `http://localhost:3500`
- **P2P Port**: 4000
- **Network**: Sepolia testnet
- **Data**: Stored in `prysm_data` volume

**Key Features**:

- Checkpoint sync for faster startup
- Connected to Geth via engine API
- REST API for beacon chain data
- Health checks included

### Prysm Validator (Optional)

- **Container**: `prysm-validator`
- **Profile**: Only starts with `--profile validator`
- **Purpose**: For staking and validation

**To start with validator**:

```bash
docker-compose --profile validator up -d
```

## Configuration Files

The blockwatcher will automatically detect and monitor these clients using:

- `config/nodes/geth.json` - Geth execution client configuration
- `config/nodes/prysm.json` - Prysm beacon chain configuration

## Ports

| Service      | Port  | Purpose               |
| ------------ | ----- | --------------------- |
| Geth         | 8545  | HTTP RPC              |
| Geth         | 8546  | WebSocket RPC         |
| Geth         | 8551  | Engine API (internal) |
| Geth         | 30303 | P2P                   |
| Prysm        | 3500  | REST API              |
| Prysm        | 4000  | P2P                   |
| Blockwatcher | 8080  | Web UI                |

## Data Persistence

- **Geth data**: `geth_data` volume (blockchain data, ~100GB+ for mainnet)
- **Prysm data**: `prysm_data` volume (beacon chain data, ~50GB+ for mainnet)

## Network Configuration

Currently configured for **Sepolia testnet**. To switch to mainnet:

1. Change `--sepolia` to `--mainnet` in both services
2. Update checkpoint sync URLs
3. Update network references in config files

## Troubleshooting

### Geth not syncing

```bash
# Check Geth logs
docker-compose logs geth

# Check sync status
curl -X POST http://localhost:8545 \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"eth_syncing","params":[],"id":1}'
```

### Prysm not connecting to Geth

```bash
# Check Prysm logs
docker-compose logs prysm-beacon

# Verify JWT secret exists
docker-compose exec geth ls -la /root/.ethereum/jwt.hex
```

### High resource usage

- Geth and Prysm are resource-intensive
- Consider running on a machine with:
  - 8GB+ RAM
  - 4+ CPU cores
  - 500GB+ storage (for full sync)

## Security Notes

- Services are configured for development/testing
- For production use:
  - Change default ports
  - Implement proper firewall rules
  - Use secure JWT secrets
  - Enable authentication
  - Use HTTPS/TLS

## Useful Commands

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (WARNING: deletes all blockchain data)
docker-compose down -v

# Update to latest images
docker-compose pull
docker-compose up -d

# View resource usage
docker stats

# Access Geth console
docker-compose exec geth geth attach

# Check Prysm beacon status
curl http://localhost:3500/eth/v1/node/syncing
```
