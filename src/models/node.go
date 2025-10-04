package models

import "time"

// NodeStatus represents the status of a blockchain node
type NodeStatus string

const (
	StatusOnline  NodeStatus = "online"
	StatusOffline NodeStatus = "offline"
	StatusSyncing NodeStatus = "syncing"
	StatusError   NodeStatus = "error"
)

// NodeURL represents a URL associated with a node
type NodeURL struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Type string `json:"type"` // dashboard, runbook, docs, etc.
}

// NodeDefinition represents a single node definition in config
type NodeDefinition struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	RPCURL   string    `json:"rpc_url"`
	Protocol string    `json:"protocol,omitempty"` // http, https, ws, wss
	URLs     []NodeURL `json:"urls,omitempty"`
	Tags     []string  `json:"tags,omitempty"` // Tags for categorization and filtering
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
	Tags       []string    `json:"tags,omitempty"` // Tags for categorization and filtering
	FromConfig bool        `json:"from_config"`    // True if loaded from config file
	LastError  string      `json:"last_error,omitempty"`
	LastCheck  time.Time   `json:"last_check"`
	BlockInfo  *BlockInfo  `json:"block_info,omitempty"`
	SyncStatus *SyncStatus `json:"sync_status,omitempty"`
	Config     NodeConfig  `json:"config"`
}
