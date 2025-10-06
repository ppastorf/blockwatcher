package monitor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"

	"blockwatcher/src/models"
	"blockwatcher/src/parser"
)

// QueryNode queries a blockchain node for information
func (nm *NodeMonitor) QueryNode(node *models.BlockchainNode) error {
	// Query latest block
	blockInfo, err := nm.getLatestBlock(node)
	if err != nil {
		nm.mutex.Lock()
		node.Status = models.StatusOffline
		node.LastError = err.Error()
		node.LastCheck = time.Now()
		nm.mutex.Unlock()
		return err
	}

	// Query sync status
	syncStatus, err := nm.getSyncStatus(node)
	if err != nil {
		logrus.Warnf("Failed to get sync status for node %s: %v", node.ID, err)
		syncStatus = &models.SyncStatus{
			IsSyncing:    false,
			CurrentBlock: blockInfo.Number,
			HighestBlock: blockInfo.Number,
			SyncProgress: 0,
			LastUpdate:   time.Now(),
		}
	}

	// Update node status
	nm.mutex.Lock()
	node.Status = models.StatusOnline
	node.LastError = ""
	node.LastCheck = time.Now()
	node.BlockInfo = blockInfo
	node.SyncStatus = syncStatus

	// Determine if node is syncing
	if syncStatus.IsSyncing && syncStatus.SyncProgress <= 0.99 {
		node.Status = models.StatusSyncing
	}
	nm.mutex.Unlock()

	return nil
}

// getLatestBlock queries the latest block information
func (nm *NodeMonitor) getLatestBlock(node *models.BlockchainNode) (*models.BlockInfo, error) {
	config := node.Config

	// Create RPC request based on blockchain type
	var requestBody []byte
	var err error

	switch config.Blockchain {
	case "ethereum", "polygon", "avalanche", "bsc", "arbitrum":
		requestBody, err = json.Marshal(map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  config.APIMethods["latest_block"],
			"params":  []interface{}{"latest", true},
			"id":      1,
		})
	case "bitcoin":
		// Bitcoin uses different RPC format
		requestBody, err = json.Marshal(map[string]interface{}{
			"method": config.APIMethods["latest_block"],
			"params": []interface{}{},
			"id":     1,
		})
	default:
		return nil, fmt.Errorf("unsupported blockchain: %s", config.Blockchain)
	}

	if err != nil {
		return nil, err
	}

	// Use appropriate protocol
	switch strings.ToLower(node.Protocol) {
	case "ws", "wss":
		return nm.queryViaWebSocket(node, requestBody)
	case "http", "https":
		return nm.queryViaHTTP(node, requestBody)
	default:
		return nm.queryViaHTTP(node, requestBody)
	}
}

// queryViaHTTP makes HTTP/HTTPS requests
func (nm *NodeMonitor) queryViaHTTP(node *models.BlockchainNode, requestBody []byte) (*models.BlockInfo, error) {
	resp, err := nm.client.Post(node.RPCURL, "application/json", bytes.NewReader(requestBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parser.ParseBlockResponse(node.Config.Blockchain, body)
}

// queryViaWebSocket makes WebSocket requests
func (nm *NodeMonitor) queryViaWebSocket(node *models.BlockchainNode, requestBody []byte) (*models.BlockInfo, error) {
	// Get or create WebSocket connection
	conn, err := nm.getWebSocketConnection(node)
	if err != nil {
		return nil, err
	}

	// Send request
	err = conn.WriteMessage(websocket.TextMessage, requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to send WebSocket message: %v", err)
	}

	// Read response
	_, responseBody, err := conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("failed to read WebSocket response: %v", err)
	}

	return parser.ParseBlockResponse(node.Config.Blockchain, responseBody)
}

// getWebSocketConnection gets or creates a WebSocket connection
func (nm *NodeMonitor) getWebSocketConnection(node *models.BlockchainNode) (*websocket.Conn, error) {
	nm.mutex.Lock()
	defer nm.mutex.Unlock()

	// Check if we already have a connection
	if conn, exists := nm.wsClients[node.ID]; exists {
		// Test if connection is still alive
		if err := conn.WriteMessage(websocket.PingMessage, nil); err == nil {
			return conn, nil
		}
		// Connection is dead, remove it
		delete(nm.wsClients, node.ID)
	}

	// Create new connection
	u, err := url.Parse(node.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("invalid WebSocket URL: %v", err)
	}

	// Ensure WebSocket scheme
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to WebSocket: %v", err)
	}

	// Store connection
	nm.wsClients[node.ID] = conn

	return conn, nil
}

// getSyncStatus queries the synchronization status
func (nm *NodeMonitor) getSyncStatus(node *models.BlockchainNode) (*models.SyncStatus, error) {
	config := node.Config

	var requestBody []byte
	var err error

	switch config.Blockchain {
	case "ethereum", "polygon", "avalanche", "bsc", "arbitrum":
		requestBody, err = json.Marshal(map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  config.APIMethods["sync_status"],
			"params":  []interface{}{},
			"id":      2,
		})
	case "bitcoin":
		requestBody, err = json.Marshal(map[string]interface{}{
			"method": config.APIMethods["sync_status"],
			"params": []interface{}{},
			"id":     2,
		})
	default:
		return nil, fmt.Errorf("unsupported blockchain: %s", config.Blockchain)
	}

	if err != nil {
		return nil, err
	}

	// Use appropriate protocol
	switch strings.ToLower(node.Protocol) {
	case "ws", "wss":
		return nm.querySyncViaWebSocket(node, requestBody)
	case "http", "https":
		return nm.querySyncViaHTTP(node, requestBody)
	default:
		return nm.querySyncViaHTTP(node, requestBody)
	}
}

// querySyncViaHTTP makes HTTP/HTTPS requests for sync status
func (nm *NodeMonitor) querySyncViaHTTP(node *models.BlockchainNode, requestBody []byte) (*models.SyncStatus, error) {
	resp, err := nm.client.Post(node.RPCURL, "application/json", bytes.NewReader(requestBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parser.ParseSyncResponse(node.Config.Blockchain, body)
}

// querySyncViaWebSocket makes WebSocket requests for sync status
func (nm *NodeMonitor) querySyncViaWebSocket(node *models.BlockchainNode, requestBody []byte) (*models.SyncStatus, error) {
	// Get or create WebSocket connection
	conn, err := nm.getWebSocketConnection(node)
	if err != nil {
		return nil, err
	}

	// Send request
	err = conn.WriteMessage(websocket.TextMessage, requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to send WebSocket message: %v", err)
	}

	// Read response
	_, responseBody, err := conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("failed to read WebSocket response: %v", err)
	}

	return parser.ParseSyncResponse(node.Config.Blockchain, responseBody)
}
