package parser

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"blockwatcher/src/models"
)

// ParseBlockResponse parses block response based on blockchain type
func ParseBlockResponse(blockchain string, body []byte) (*models.BlockInfo, error) {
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
		return parseEthereumBlockResponse(body)
	case "bitcoin":
		return parseBitcoinBlockResponse(body)
	}

	return nil, fmt.Errorf("unsupported blockchain: %s", blockchain)
}

func parseEthereumBlockResponse(body []byte) (*models.BlockInfo, error) {
	var response struct {
		Result struct {
			Number       string        `json:"number"`
			Hash         string        `json:"hash"`
			Timestamp    string        `json:"timestamp"`
			Transactions []interface{} `json:"transactions"`
			GasUsed      string        `json:"gasUsed"`
			Difficulty   string        `json:"difficulty"`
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

	return &models.BlockInfo{
		Number:     number,
		Hash:       response.Result.Hash,
		Timestamp:  time.Unix(timestamp, 0),
		TxCount:    len(response.Result.Transactions),
		GasUsed:    gasUsed,
		Difficulty: response.Result.Difficulty,
	}, nil
}

func parseBitcoinBlockResponse(body []byte) (*models.BlockInfo, error) {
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

	return &models.BlockInfo{
		Number:     response.Result.Height,
		Hash:       response.Result.Hash,
		Timestamp:  time.Unix(response.Result.Time, 0),
		TxCount:    response.Result.TxCount,
		Difficulty: fmt.Sprintf("%.2f", response.Result.Difficulty),
	}, nil
}
