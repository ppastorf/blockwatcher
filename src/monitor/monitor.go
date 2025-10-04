package monitor

import (
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"

	"blockwatcher/src/config"
	"blockwatcher/src/models"
	"blockwatcher/src/protocol"
)

// NodeMonitor manages blockchain node monitoring
type NodeMonitor struct {
	nodes     map[string]*models.BlockchainNode
	configs   map[string]*models.NodeConfig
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
		nodes:     make(map[string]*models.BlockchainNode),
		configs:   make(map[string]*models.NodeConfig),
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

// ReloadConfigurations reloads configurations from the config directory
func (nm *NodeMonitor) ReloadConfigurations() error {
	configs, err := config.LoadConfigsfromDir(nm.configDir)
	if err != nil {
		return fmt.Errorf("failed to load configurations from directory %s: %v", nm.configDir, err)
	}

	for _, config := range *configs {
		nm.configs[config.Blockchain] = &config

		for _, nodeDef := range config.Nodes {
			// Extract protocol from RPC URL
			extractedProtocol, err := protocol.ExtractProtocolFromURL(nodeDef.RPCURL)
			if err != nil {
				logrus.Errorf("Failed to extract protocol from RPC URL %s for node %s: %v",
					nodeDef.RPCURL, nodeDef.Name, err)
				continue
			}

			// Use extracted protocol (it takes precedence over config)
			protocol := extractedProtocol

			node := &models.BlockchainNode{
				ID:         nodeDef.ID,
				Name:       nodeDef.Name,
				Network:    config.Network,
				Blockchain: config.Blockchain,
				Status:     models.StatusOffline,
				RPCURL:     nodeDef.RPCURL,
				Protocol:   protocol,
				URLs:       nodeDef.URLs,
				Tags:       nodeDef.Tags,
				FromConfig: true, // Mark as loaded from config file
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
func (nm *NodeMonitor) AddNode(node *models.BlockchainNode) {
	nm.mutex.Lock()
	defer nm.mutex.Unlock()

	// Load blockchain-specific config
	if config, exists := nm.configs[node.Blockchain]; exists {
		node.Config = *config
	}

	nm.nodes[node.ID] = node
}

// GetNode retrieves a node by ID
func (nm *NodeMonitor) GetNode(id string) (*models.BlockchainNode, bool) {
	nm.mutex.RLock()
	defer nm.mutex.RUnlock()
	node, exists := nm.nodes[id]
	return node, exists
}

// GetAllNodes returns all nodes in consistent order
func (nm *NodeMonitor) GetAllNodes() []*models.BlockchainNode {
	nm.mutex.RLock()
	defer nm.mutex.RUnlock()
	nodes := make([]*models.BlockchainNode, 0, len(nm.nodes))
	for _, node := range nm.nodes {
		nodes = append(nodes, node)
	}

	// Sort nodes to maintain consistent order in dashboard
	sort.Slice(nodes, func(i, j int) bool {
		// First sort by blockchain
		if nodes[i].Blockchain != nodes[j].Blockchain {
			return nodes[i].Blockchain < nodes[j].Blockchain
		}
		// Then sort by network
		if nodes[i].Network != nodes[j].Network {
			return nodes[i].Network < nodes[j].Network
		}
		// Finally sort by node name
		return nodes[i].Name < nodes[j].Name
	})

	return nodes
}

// SetConfigDir sets the configuration directory
func (nm *NodeMonitor) SetConfigDir(configDir string) {
	nm.configDir = configDir
}

// GetConfig retrieves a blockchain config by name
func (nm *NodeMonitor) GetConfig(blockchain string) (*models.NodeConfig, bool) {
	nm.mutex.RLock()
	defer nm.mutex.RUnlock()
	config, exists := nm.configs[blockchain]
	return config, exists
}

// DeleteNode deletes a node by ID
func (nm *NodeMonitor) DeleteNode(id string) bool {
	nm.mutex.Lock()
	defer nm.mutex.Unlock()

	if _, exists := nm.nodes[id]; !exists {
		return false
	}

	delete(nm.nodes, id)
	return true
}

// GetUpgrader returns the WebSocket upgrader
func (nm *NodeMonitor) GetUpgrader() *websocket.Upgrader {
	return &nm.upgrader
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
	// Use the same consistent ordering as GetAllNodes
	nodes := nm.GetAllNodes()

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
