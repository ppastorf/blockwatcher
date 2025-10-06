package parser

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"blockwatcher/src/models"
)

// ParseSyncResponse parses sync status response
func ParseSyncResponse(blockchain string, body []byte) (*models.SyncStatus, error) {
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
		return parseEthereumSyncResponse(body)
	case "bitcoin":
		return parseBitcoinSyncResponse(body)
	}

	return nil, fmt.Errorf("unsupported blockchain: %s", blockchain)
}

// SyncResult represents the union type for eth_syncing response
// It can be either false (synced) or an object with sync details
type SyncResult struct {
	IsSyncing     bool   `json:"-"`
	StartingBlock string `json:"startingBlock,omitempty"`
	CurrentBlock  string `json:"currentBlock,omitempty"`
	HighestBlock  string `json:"highestBlock,omitempty"`
}

// UnmarshalJSON implements custom JSON unmarshaling for the union type
func (sr *SyncResult) UnmarshalJSON(data []byte) error {
	// First try to unmarshal as boolean
	var resultBool bool
	err := json.Unmarshal(data, &resultBool)
	if err == nil {
		sr.IsSyncing = resultBool
		return nil
	}

	// Then try to unmarshal as object
	var obj struct {
		StartingBlock string `json:"startingBlock"`
		CurrentBlock  string `json:"currentBlock"`
		HighestBlock  string `json:"highestBlock"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return fmt.Errorf("failed to parse sync result: %v", err)
	}

	sr.IsSyncing = true
	sr.StartingBlock = obj.StartingBlock
	sr.CurrentBlock = obj.CurrentBlock
	sr.HighestBlock = obj.HighestBlock

	return nil
}

func parseEthereumSyncResponse(body []byte) (*models.SyncStatus, error) {
	var response struct {
		Result SyncResult `json:"result"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse sync response: %v", err)
	}

	// If result indicates synced (false), return synced status
	if !response.Result.IsSyncing {
		return &models.SyncStatus{
			IsSyncing:    false,
			CurrentBlock: 0,
			HighestBlock: 0,
			SyncProgress: 1.0,
			LastUpdate:   time.Now(),
		}, nil
	}

	// Parse sync details
	currentBlock, err := strconv.ParseInt(response.Result.CurrentBlock[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse current block: %v", err)
	}

	highestBlock, err := strconv.ParseInt(response.Result.HighestBlock[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse highest block: %v", err)
	}

	syncProgress := float64(0)
	if highestBlock > 0 {
		syncProgress = float64(currentBlock) / float64(highestBlock)
	}

	return &models.SyncStatus{
		IsSyncing:    syncProgress <= 0.99,
		CurrentBlock: currentBlock,
		HighestBlock: highestBlock,
		SyncProgress: syncProgress,
		LastUpdate:   time.Now(),
	}, nil
}

func parseBitcoinSyncResponse(body []byte) (*models.SyncStatus, error) {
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

	return &models.SyncStatus{
		IsSyncing:    response.Result.VerificationProgress <= 0.99,
		CurrentBlock: response.Result.Blocks,
		HighestBlock: response.Result.Headers,
		SyncProgress: response.Result.VerificationProgress,
		LastUpdate:   time.Now(),
	}, nil
}
