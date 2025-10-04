# Blockwatcher Multi-Protocol Support

Blockwatcher now supports multiple connection protocols for blockchain node monitoring:

## Supported Protocols

### 1. HTTP (Default)

- **Protocol**: `http`
- **Use case**: Standard HTTP RPC connections
- **Example URL**: `http://localhost:8545`
- **Security**: No encryption

### 2. HTTPS

- **Protocol**: `https`
- **Use case**: Encrypted HTTP RPC connections
- **Example URL**: `https://mainnet.infura.io/v3/YOUR_PROJECT_ID`
- **Security**: TLS encryption

### 3. WebSocket (ws)

- **Protocol**: `ws`
- **Use case**: Real-time WebSocket RPC connections
- **Example URL**: `ws://localhost:8546`
- **Security**: No encryption
- **Benefits**: Persistent connection, lower latency

### 4. WebSocket Secure (wss)

- **Protocol**: `wss`
- **Use case**: Encrypted WebSocket RPC connections
- **Example URL**: `wss://mainnet.infura.io/ws/v3/YOUR_PROJECT_ID`
- **Security**: TLS encryption
- **Benefits**: Persistent connection, lower latency, encrypted

## Configuration

### Backend Configuration

Each blockchain configuration file can specify a default protocol:

```json
{
  "blockchain": "ethereum",
  "network": "mainnet",
  "rpc_url": "http://localhost:8545",
  "protocol": "http",
  "api_methods": {
    "latest_block": "eth_getBlockByNumber",
    "sync_status": "eth_syncing"
  },
  "block_interval": "12000000000",
  "sync_threshold": 5,
  "query_interval": "30000000000",
  "nodes": []
}
```

### Frontend Usage

When adding a new node, you can select the protocol:

1. Open the "Add Node" modal
2. Select the desired protocol from the dropdown
3. Enter the appropriate RPC URL for that protocol
4. Click "Add Node"

## Protocol Selection Logic

1. **Node-specific protocol**: If specified in the node definition, use that
2. **Blockchain default protocol**: If not specified in node, use blockchain config default
3. **HTTP fallback**: If neither is specified, default to HTTP

## WebSocket Connection Management

- **Connection pooling**: WebSocket connections are reused when possible
- **Health checks**: Connections are tested with ping messages
- **Automatic reconnection**: Dead connections are automatically recreated
- **Cleanup**: All connections are properly closed when the server stops

## Example Configurations

### Ethereum with different protocols:

```json
{
  "name": "Ethereum HTTP",
  "blockchain": "ethereum",
  "protocol": "http",
  "rpc_url": "http://localhost:8545"
}

{
  "name": "Ethereum HTTPS",
  "blockchain": "ethereum",
  "protocol": "https",
  "rpc_url": "https://mainnet.infura.io/v3/YOUR_PROJECT_ID"
}

{
  "name": "Ethereum WebSocket",
  "blockchain": "ethereum",
  "protocol": "ws",
  "rpc_url": "ws://localhost:8546"
}

{
  "name": "Ethereum WSS",
  "blockchain": "ethereum",
  "protocol": "wss",
  "rpc_url": "wss://mainnet.infura.io/ws/v3/YOUR_PROJECT_ID"
}
```

## Benefits

1. **Flexibility**: Support for various node configurations
2. **Performance**: WebSocket connections provide lower latency
3. **Security**: HTTPS/WSS support for encrypted connections
4. **Compatibility**: Works with existing HTTP-based nodes
5. **Real-time**: WebSocket connections enable real-time monitoring

## Testing

Use the provided test script to verify protocol support:

```bash
./test-protocols.sh
```

This script will:

1. Build Blockwatcher
2. Start the server
3. Add nodes with different protocols
4. Display the results
5. Show the frontend URL

## Frontend Display

The frontend now includes a "Protocol" column showing the connection protocol for each node with color-coded badges:

- **HTTP** (Blue)
- **HTTPS** (Green)
- **WS** (Red)
- **WSS** (Yellow)
