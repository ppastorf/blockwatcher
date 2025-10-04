# Deployment Guide

## Quick Start

### 1. Prerequisites

- Go 1.21 or later
- Git

### 2. Installation

```bash
# Clone the repository
git clone <repository-url>
cd go-blocks

# Install dependencies
go mod tidy

# Build the application
go build -o blockchain-monitor main.go

# Run the server
./blockchain-monitor
```

### 3. Access the Dashboard

- **Web Interface**: http://localhost:8080
- **API**: http://localhost:8080/api
- **WebSocket**: ws://localhost:8080/ws

## Production Deployment

### Using Docker

1. **Build Docker image**:

```bash
docker build -t blockchain-monitor .
```

2. **Run container**:

```bash
docker run -d \
  --name blockchain-monitor \
  -p 8080:8080 \
  -v $(pwd)/configs:/app/configs \
  -v $(pwd)/data:/app/data \
  blockchain-monitor
```

### Using Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Using Systemd (Linux)

1. **Create user and directories**:

```bash
sudo useradd -r -s /bin/false blockchain
sudo mkdir -p /opt/blockchain-monitor
sudo chown blockchain:blockchain /opt/blockchain-monitor
```

2. **Copy files**:

```bash
sudo cp blockchain-monitor /opt/blockchain-monitor/
sudo cp -r frontend /opt/blockchain-monitor/
sudo cp -r configs /opt/blockchain-monitor/
sudo chown -R blockchain:blockchain /opt/blockchain-monitor
```

3. **Install service**:

```bash
sudo cp blockchain-monitor.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable blockchain-monitor
sudo systemctl start blockchain-monitor
```

4. **Check status**:

```bash
sudo systemctl status blockchain-monitor
sudo journalctl -u blockchain-monitor -f
```

## Configuration

### Environment Variables

- `PORT`: Server port (default: 8080)
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

### Adding New Blockchains

1. **Create config file** in `configs/newblockchain.json`:

```json
{
  "blockchain": "newblockchain",
  "network": "mainnet",
  "rpc_url": "http://localhost:8548",
  "api_methods": {
    "latest_block": "eth_getBlockByNumber",
    "sync_status": "eth_syncing"
  },
  "block_interval": "2000000000",
  "sync_threshold": 5,
  "query_interval": "30000000000"
}
```

2. **Restart the service**:

```bash
# Docker
docker-compose restart

# Systemd
sudo systemctl restart blockchain-monitor
```

## Monitoring

### Health Checks

- **HTTP**: `curl http://localhost:8080/api/nodes`
- **WebSocket**: Connect to `ws://localhost:8080/ws`

### Logs

```bash
# Docker
docker logs blockchain-monitor

# Systemd
sudo journalctl -u blockchain-monitor -f
```

### Metrics

The application logs monitoring statistics:

- Node status changes
- API query results
- WebSocket connections
- Error rates

## Security

### Firewall

```bash
# Allow only necessary ports
sudo ufw allow 8080/tcp
sudo ufw deny 8545/tcp  # Block direct RPC access
```

### Reverse Proxy (Nginx)

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
    }
}
```

## Troubleshooting

### Common Issues

1. **Port already in use**:

```bash
sudo lsof -i :8080
sudo kill -9 <PID>
```

2. **Permission denied**:

```bash
sudo chown -R blockchain:blockchain /opt/blockchain-monitor
```

3. **Node connection failed**:

- Check RPC URL is correct
- Verify node is running
- Check firewall rules

### Debug Mode

```bash
LOG_LEVEL=debug ./blockchain-monitor
```

## Performance Tuning

### Resource Limits

```yaml
# docker-compose.yml
services:
  blockchain-monitor:
    deploy:
      resources:
        limits:
          memory: 512M
          cpus: '0.5'
```

### Monitoring Intervals

- Default: 30 seconds
- Adjust in config files for different blockchains
- Consider network latency and node performance
