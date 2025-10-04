package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

type ApplicationConfig struct {
	Port      string `json:"port"`
	ConfigDir string `json:"config_dir"`
	LogLevel  string `json:"log_level"`
}

func (ac *ApplicationConfig) FromDefaults() *ApplicationConfig {
	ac = &ApplicationConfig{
		Port:      "8080",
		ConfigDir: "config/nodes",
		LogLevel:  "debug",
	}
	return ac
}

// NodeStatus represents the status of a blockchain node
type NodeStatus string

const (
	StatusOnline  NodeStatus = "online"
	StatusOffline NodeStatus = "offline"
	StatusSyncing NodeStatus = "syncing"
	StatusError   NodeStatus = "error"
)

// BlockInfo represents blockchain block information
type BlockInfo struct {
	Number     int64     `json:"number"`
	Hash       string    `json:"hash"`
	Timestamp  time.Time `json:"timestamp"`
	TxCount    int       `json:"tx_count,omitempty"`
	GasUsed    int64     `json:"gas_used,omitempty"`
	Difficulty string    `json:"difficulty,omitempty"`
}

// SyncStatus represents the synchronization status
type SyncStatus struct {
	IsSynced     bool      `json:"is_synced"`
	CurrentBlock int64     `json:"current_block"`
	HighestBlock int64     `json:"highest_block"`
	SyncProgress float64   `json:"sync_progress"`
	LastUpdate   time.Time `json:"last_update"`
}

// NodeURL represents a URL associated with a node
type NodeURL struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Type string `json:"type"` // dashboard, runbook, docs, etc.
}

// BlockchainNode represents a monitored blockchain node
type BlockchainNode struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Network    string      `json:"network"`
	Blockchain string      `json:"blockchain"`
	Status     NodeStatus  `json:"status"`
	RPCURL     string      `json:"rpc_url"`
	Protocol   string      `json:"protocol"`
	URLs       []NodeURL   `json:"urls,omitempty"`
	LastError  string      `json:"last_error,omitempty"`
	LastCheck  time.Time   `json:"last_check"`
	BlockInfo  *BlockInfo  `json:"block_info,omitempty"`
	SyncStatus *SyncStatus `json:"sync_status,omitempty"`
	Config     NodeConfig  `json:"config"`
}

// NodeDefinition represents a single node definition in config
type NodeDefinition struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	RPCURL   string    `json:"rpc_url"`
	Protocol string    `json:"protocol,omitempty"` // http, https, ws, wss
	URLs     []NodeURL `json:"urls,omitempty"`
}

// NodeConfig represents blockchain-specific configuration
type NodeConfig struct {
	Blockchain    string            `json:"blockchain"`
	Network       string            `json:"network"`
	RPCURL        string            `json:"rpc_url"`
	Protocol      string            `json:"protocol,omitempty"` // Default protocol for this blockchain
	APIMethods    map[string]string `json:"api_methods"`
	BlockInterval string            `json:"block_interval"`
	SyncThreshold int64             `json:"sync_threshold"`
	QueryInterval string            `json:"query_interval"`
	Nodes         []NodeDefinition  `json:"nodes"`
}

// NodeMonitor manages blockchain node monitoring
type NodeMonitor struct {
	nodes     map[string]*BlockchainNode
	configs   map[string]*NodeConfig
	configDir string
	mutex     sync.RWMutex
	upgrader  websocket.Upgrader
	client    *http.Client
	wsClients map[string]*websocket.Conn
	stopChan  chan bool
}

// NewNodeMonitor creates a new node monitor
func NewNodeMonitor() *NodeMonitor {
	return &NodeMonitor{
		nodes:     make(map[string]*BlockchainNode),
		configs:   make(map[string]*NodeConfig),
		configDir: "config/nodes",
		wsClients: make(map[string]*websocket.Conn),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		stopChan: make(chan bool),
	}
}

func loadConfigsfromDir(configDir string) (*[]NodeConfig, error) {
	var configs []NodeConfig
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("config directory %s does not exist", configDir)
	}

	files, err := os.ReadDir(configDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read config directory %s: %v", configDir, err)
	}

	for _, file := range files {
		// Skip non-JSON files
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".json") {
			continue
		}

		configFile := configDir + "/" + file.Name()
		logrus.Debugf("Processing config file: %s", configFile)

		data, err := os.ReadFile(configFile)
		if err != nil {
			logrus.Warnf("Failed to read config file %s: %v", configFile, err)
			continue
		}

		var config NodeConfig
		if err := json.Unmarshal(data, &config); err != nil {
			logrus.Warnf("Failed to parse config file %s: %v", configFile, err)
			continue
		}

		// Validation
		if config.Blockchain == "" {
			logrus.Warnf("Config file %s missing blockchain field, skipping", configFile)
			continue
		}

		configs = append(configs, config)
		logrus.Infof("Loaded configuration for %s from %s", config.Blockchain, file.Name())
	}

	return &configs, nil
}

// extractProtocolFromURL extracts the protocol from an RPC URL
func extractProtocolFromURL(rpcURL string) (string, error) {
	parsedURL, err := url.Parse(rpcURL)
	if err != nil {
		return "", fmt.Errorf("invalid RPC URL: %v", err)
	}

	protocol := strings.ToLower(parsedURL.Scheme)
	if protocol == "" {
		return "", fmt.Errorf("missing protocol in RPC URL: %s", rpcURL)
	}

	var supportedProtocols = map[string]bool{
		"http":  true,
		"https": true,
		"ws":    true,
		"wss":   true,
	}

	if !supportedProtocols[protocol] {
		return "", fmt.Errorf(
			"unsupported protocol '%s'. Supported protocols: %v",
			protocol, supportedProtocols)
	}

	return protocol, nil
}

func (nm *NodeMonitor) ReloadConfigurations() error {
	configs, err := loadConfigsfromDir(nm.configDir)
	if err != nil {
		return fmt.Errorf("failed to load configurations from directory %s: %v", nm.configDir, err)
	}

	for _, config := range *configs {
		nm.configs[config.Blockchain] = &config

		for _, nodeDef := range config.Nodes {
			// Extract protocol from RPC URL
			extractedProtocol, err := extractProtocolFromURL(nodeDef.RPCURL)
			if err != nil {
				logrus.Errorf("Failed to extract protocol from RPC URL %s for node %s: %v",
					nodeDef.RPCURL, nodeDef.Name, err)
				continue
			}

			// Use extracted protocol (it takes precedence over config)
			protocol := extractedProtocol

			node := &BlockchainNode{
				ID:         nodeDef.ID,
				Name:       nodeDef.Name,
				Network:    config.Network,
				Blockchain: config.Blockchain,
				Status:     StatusOffline,
				RPCURL:     nodeDef.RPCURL,
				Protocol:   protocol,
				URLs:       nodeDef.URLs,
				Config:     config,
			}
			nm.AddNode(node)
			logrus.Infof("Created node %s (%s) with protocol %s", nodeDef.Name, config.Blockchain, protocol)
		}
	}

	logrus.Infof("Loaded %d blockchain configurations from %s", len(nm.configs), nm.configDir)
	return nil
}

// AddNode adds a new node to monitor
func (nm *NodeMonitor) AddNode(node *BlockchainNode) {
	nm.mutex.Lock()
	defer nm.mutex.Unlock()

	// Load blockchain-specific config
	if config, exists := nm.configs[node.Blockchain]; exists {
		node.Config = *config
	}

	nm.nodes[node.ID] = node
}

// GetNode retrieves a node by ID
func (nm *NodeMonitor) GetNode(id string) (*BlockchainNode, bool) {
	nm.mutex.RLock()
	defer nm.mutex.RUnlock()
	node, exists := nm.nodes[id]
	return node, exists
}

// GetAllNodes returns all nodes
func (nm *NodeMonitor) GetAllNodes() []*BlockchainNode {
	nm.mutex.RLock()
	defer nm.mutex.RUnlock()
	nodes := make([]*BlockchainNode, 0, len(nm.nodes))
	for _, node := range nm.nodes {
		nodes = append(nodes, node)
	}
	return nodes
}

// QueryNode queries a blockchain node for information
func (nm *NodeMonitor) QueryNode(node *BlockchainNode) error {
	// Query latest block
	blockInfo, err := nm.getLatestBlock(node)
	if err != nil {
		nm.mutex.Lock()
		node.Status = StatusOffline
		node.LastError = err.Error()
		node.LastCheck = time.Now()
		nm.mutex.Unlock()
		return err
	}

	// Query sync status
	syncStatus, err := nm.getSyncStatus(node)
	if err != nil {
		logrus.Warnf("Failed to get sync status for node %s: %v", node.ID, err)
		syncStatus = &SyncStatus{
			IsSynced:     false,
			CurrentBlock: blockInfo.Number,
			HighestBlock: blockInfo.Number,
			SyncProgress: 0,
			LastUpdate:   time.Now(),
		}
	}

	// Update node status
	nm.mutex.Lock()
	node.Status = StatusOnline
	node.LastError = ""
	node.LastCheck = time.Now()
	node.BlockInfo = blockInfo
	node.SyncStatus = syncStatus

	// Determine if node is syncing
	if !syncStatus.IsSynced && syncStatus.SyncProgress < 0.99 {
		node.Status = StatusSyncing
	}
	nm.mutex.Unlock()

	return nil
}

// getLatestBlock queries the latest block information
func (nm *NodeMonitor) getLatestBlock(node *BlockchainNode) (*BlockInfo, error) {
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
func (nm *NodeMonitor) queryViaHTTP(node *BlockchainNode, requestBody []byte) (*BlockInfo, error) {
	resp, err := nm.client.Post(node.RPCURL, "application/json", bytes.NewReader(requestBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return nm.parseBlockResponse(node.Config.Blockchain, body)
}

// queryViaWebSocket makes WebSocket requests
func (nm *NodeMonitor) queryViaWebSocket(node *BlockchainNode, requestBody []byte) (*BlockInfo, error) {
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

	return nm.parseBlockResponse(node.Config.Blockchain, responseBody)
}

// getWebSocketConnection gets or creates a WebSocket connection
func (nm *NodeMonitor) getWebSocketConnection(node *BlockchainNode) (*websocket.Conn, error) {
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
func (nm *NodeMonitor) getSyncStatus(node *BlockchainNode) (*SyncStatus, error) {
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
func (nm *NodeMonitor) querySyncViaHTTP(node *BlockchainNode, requestBody []byte) (*SyncStatus, error) {
	resp, err := nm.client.Post(node.RPCURL, "application/json", bytes.NewReader(requestBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return nm.parseSyncResponse(node.Config.Blockchain, body)
}

// querySyncViaWebSocket makes WebSocket requests for sync status
func (nm *NodeMonitor) querySyncViaWebSocket(node *BlockchainNode, requestBody []byte) (*SyncStatus, error) {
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

	return nm.parseSyncResponse(node.Config.Blockchain, responseBody)
}

// parseBlockResponse parses block response based on blockchain type
func (nm *NodeMonitor) parseBlockResponse(blockchain string, body []byte) (*BlockInfo, error) {
	// Check for RPC error response
	var errorResponse struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &errorResponse); err == nil && errorResponse.Error.Code != 0 {
		return nil, fmt.Errorf("RPC error: %s", errorResponse.Error.Message)
	}

	switch blockchain {
	case "ethereum", "polygon", "avalanche", "bsc", "arbitrum":
		var response struct {
			Result struct {
				Number     string `json:"number"`
				Hash       string `json:"hash"`
				Timestamp  string `json:"timestamp"`
				TxCount    int    `json:"transactions"`
				GasUsed    string `json:"gasUsed"`
				Difficulty string `json:"difficulty"`
			} `json:"result"`
		}

		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to parse response: %v", err)
		}

		// Handle empty or null result
		if response.Result.Number == "" || response.Result.Number == "0x" {
			return nil, fmt.Errorf("no block data available")
		}

		// Parse hex values safely
		number, err := strconv.ParseInt(response.Result.Number[2:], 16, 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse block number: %v", err)
		}

		timestamp, err := strconv.ParseInt(response.Result.Timestamp[2:], 16, 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse timestamp: %v", err)
		}

		var gasUsed int64
		if response.Result.GasUsed != "" && response.Result.GasUsed != "0x" {
			gasUsed, _ = strconv.ParseInt(response.Result.GasUsed[2:], 16, 64)
		}

		return &BlockInfo{
			Number:     number,
			Hash:       response.Result.Hash,
			Timestamp:  time.Unix(timestamp, 0),
			TxCount:    response.Result.TxCount,
			GasUsed:    gasUsed,
			Difficulty: response.Result.Difficulty,
		}, nil

	case "bitcoin":
		var response struct {
			Result struct {
				Height     int64   `json:"height"`
				Hash       string  `json:"hash"`
				Time       int64   `json:"time"`
				TxCount    int     `json:"nTx"`
				Difficulty float64 `json:"difficulty"`
			} `json:"result"`
		}

		if err := json.Unmarshal(body, &response); err != nil {
			return nil, err
		}

		return &BlockInfo{
			Number:     response.Result.Height,
			Hash:       response.Result.Hash,
			Timestamp:  time.Unix(response.Result.Time, 0),
			TxCount:    response.Result.TxCount,
			Difficulty: fmt.Sprintf("%.2f", response.Result.Difficulty),
		}, nil
	}

	return nil, fmt.Errorf("unsupported blockchain: %s", blockchain)
}

// parseSyncResponse parses sync status response
func (nm *NodeMonitor) parseSyncResponse(blockchain string, body []byte) (*SyncStatus, error) {
	// Check for RPC error response
	var errorResponse struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &errorResponse); err == nil && errorResponse.Error.Code != 0 {
		return nil, fmt.Errorf("RPC error: %s", errorResponse.Error.Message)
	}

	switch blockchain {
	case "ethereum", "polygon", "avalanche", "bsc", "arbitrum":
		var response struct {
			Result struct {
				StartingBlock string `json:"startingBlock"`
				CurrentBlock  string `json:"currentBlock"`
				HighestBlock  string `json:"highestBlock"`
			} `json:"result"`
		}

		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to parse sync response: %v", err)
		}

		// If result is false, node is synced
		if response.Result.CurrentBlock == "" && response.Result.HighestBlock == "" {
			return &SyncStatus{
				IsSynced:     true,
				CurrentBlock: 0,
				HighestBlock: 0,
				SyncProgress: 1.0,
				LastUpdate:   time.Now(),
			}, nil
		}

		currentBlock, _ := strconv.ParseInt(response.Result.CurrentBlock[2:], 16, 64)
		highestBlock, _ := strconv.ParseInt(response.Result.HighestBlock[2:], 16, 64)

		syncProgress := float64(0)
		if highestBlock > 0 {
			syncProgress = float64(currentBlock) / float64(highestBlock)
		}

		return &SyncStatus{
			IsSynced:     syncProgress >= 0.99,
			CurrentBlock: currentBlock,
			HighestBlock: highestBlock,
			SyncProgress: syncProgress,
			LastUpdate:   time.Now(),
		}, nil

	case "bitcoin":
		var response struct {
			Result struct {
				Blocks               int64   `json:"blocks"`
				Headers              int64   `json:"headers"`
				VerificationProgress float64 `json:"verificationprogress"`
			} `json:"result"`
		}

		if err := json.Unmarshal(body, &response); err != nil {
			return nil, err
		}

		return &SyncStatus{
			IsSynced:     response.Result.VerificationProgress >= 0.99,
			CurrentBlock: response.Result.Blocks,
			HighestBlock: response.Result.Headers,
			SyncProgress: response.Result.VerificationProgress,
			LastUpdate:   time.Now(),
		}, nil
	}

	return nil, fmt.Errorf("unsupported blockchain: %s", blockchain)
}

// StartMonitoring starts the monitoring loop
func (nm *NodeMonitor) StartMonitoring() {
	go func() {
		ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				nm.monitorAllNodes()
			case <-nm.stopChan:
				return
			}
		}
	}()
}

// monitorAllNodes monitors all configured nodes
func (nm *NodeMonitor) monitorAllNodes() {
	nm.mutex.RLock()
	nodes := make([]*BlockchainNode, 0, len(nm.nodes))
	for _, node := range nm.nodes {
		nodes = append(nodes, node)
	}
	nm.mutex.RUnlock()

	for _, node := range nodes {
		go nm.QueryNode(node)
	}
}

// StopMonitoring stops the monitoring loop
func (nm *NodeMonitor) StopMonitoring() {
	// Close all WebSocket connections
	nm.mutex.Lock()
	for nodeID, conn := range nm.wsClients {
		conn.Close()
		logrus.Debugf("Closed WebSocket connection for node %s", nodeID)
	}
	nm.wsClients = make(map[string]*websocket.Conn)
	nm.mutex.Unlock()

	close(nm.stopChan)
}

// API handlers
func (nm *NodeMonitor) handleGetNodes(w http.ResponseWriter, r *http.Request) {
	nodes := nm.GetAllNodes()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(nodes)
}

func (nm *NodeMonitor) handleGetNode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	node, exists := nm.GetNode(id)
	if !exists {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(node)
}

func (nm *NodeMonitor) handleAddNode(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Name       string    `json:"name"`
		Blockchain string    `json:"blockchain"`
		Network    string    `json:"network"`
		Protocol   string    `json:"protocol"`
		RPCURL     string    `json:"rpc_url"`
		URLs       []NodeURL `json:"urls,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Find the blockchain config
	config, exists := nm.configs[requestData.Blockchain]
	if !exists {
		http.Error(w, "Unsupported blockchain", http.StatusBadRequest)
		return
	}

	// Set default protocol if not provided
	protocol := requestData.Protocol
	if protocol == "" {
		protocol = config.Protocol
	}
	if protocol == "" {
		protocol = "http" // Default to HTTP
	}

	// Create the node
	node := &BlockchainNode{
		ID:         fmt.Sprintf("node-%d", time.Now().Unix()),
		Name:       requestData.Name,
		Network:    requestData.Network,
		Blockchain: requestData.Blockchain,
		Status:     StatusOffline,
		RPCURL:     requestData.RPCURL,
		Protocol:   protocol,
		URLs:       requestData.URLs,
		Config:     *config,
	}

	nm.AddNode(node)

	// Start monitoring this node immediately
	go nm.QueryNode(node)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(node)
}

func (nm *NodeMonitor) handleRefreshNode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	node, exists := nm.GetNode(id)
	if !exists {
		http.NotFound(w, r)
		return
	}

	go nm.QueryNode(node)
	w.WriteHeader(http.StatusOK)
}

func (nm *NodeMonitor) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	nm.mutex.Lock()
	defer nm.mutex.Unlock()

	if _, exists := nm.nodes[id]; !exists {
		http.NotFound(w, r)
		return
	}

	delete(nm.nodes, id)
	w.WriteHeader(http.StatusOK)
}

func (nm *NodeMonitor) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := nm.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Send initial state
	nodes := nm.GetAllNodes()
	conn.WriteJSON(map[string]interface{}{
		"type":  "initial_state",
		"nodes": nodes,
	})

	// Keep connection alive and send periodic updates
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		nodes := nm.GetAllNodes()
		conn.WriteJSON(map[string]interface{}{
			"type":  "update",
			"nodes": nodes,
		})
	}
}

func loadConfigFromEnv(appConfig *ApplicationConfig) *ApplicationConfig {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	configDir := os.Getenv("NODES_CONFIG_DIR")
	if configDir == "" {
		configDir = "config/nodes"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	appConfig.Port = port
	appConfig.ConfigDir = configDir
	appConfig.LogLevel = logLevel

	return appConfig
}

func setLogLevel(level string) {
	switch strings.ToLower(level) {
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "warn", "warning":
		logrus.SetLevel(logrus.WarnLevel)
	case "error":
		logrus.SetLevel(logrus.ErrorLevel)
	case "fatal":
		logrus.SetLevel(logrus.FatalLevel)
	case "panic":
		logrus.SetLevel(logrus.PanicLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
		logrus.Warnf("Unknown log level '%s', defaulting to 'info'", level)
	}
}

func main() {
	appConfig := &ApplicationConfig{}
	appConfig.FromDefaults()

	appConfig = loadConfigFromEnv(appConfig)
	setLogLevel(appConfig.LogLevel)
	nm := NewNodeMonitor()

	if err := nm.ReloadConfigurations(); err != nil {
		logrus.Warnf("Failed to load some configurations: %v", err)
	}

	nm.StartMonitoring()

	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/nodes", nm.handleGetNodes).Methods("GET")
	api.HandleFunc("/nodes", nm.handleAddNode).Methods("POST")
	api.HandleFunc("/nodes/{id}", nm.handleGetNode).Methods("GET")
	api.HandleFunc("/nodes/{id}/refresh", nm.handleRefreshNode).Methods("POST")
	api.HandleFunc("/nodes/{id}", nm.handleDeleteNode).Methods("DELETE")

	// WebSocket
	r.HandleFunc("/ws", nm.handleWebSocket)

	// Static files
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./frontend/")))

	logrus.Infof("Starting Blockwatcher monitor server on port %s", appConfig.Port)
	log.Fatal(http.ListenAndServe(":"+appConfig.Port, r))
}
