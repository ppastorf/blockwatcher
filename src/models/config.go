package models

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
