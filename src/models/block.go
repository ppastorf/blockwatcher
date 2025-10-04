package models

import "time"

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
