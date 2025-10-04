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

func parseEthereumSyncResponse(body []byte) (*models.SyncStatus, error) {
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
		return &models.SyncStatus{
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

	return &models.SyncStatus{
		IsSynced:     syncProgress >= 0.99,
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
		IsSynced:     response.Result.VerificationProgress >= 0.99,
		CurrentBlock: response.Result.Blocks,
		HighestBlock: response.Result.Headers,
		SyncProgress: response.Result.VerificationProgress,
		LastUpdate:   time.Now(),
	}, nil
}
