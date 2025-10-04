package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"blockwatcher/src/models"
	"blockwatcher/src/monitor"
)

// HandleGetNodes returns all nodes
func HandleGetNodes(nm *monitor.NodeMonitor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nodes := nm.GetAllNodes()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nodes)
	}
}

// HandleGetNode returns a specific node by ID
func HandleGetNode(nm *monitor.NodeMonitor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
}

// HandleAddNode adds a new node
func HandleAddNode(nm *monitor.NodeMonitor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var requestData struct {
			Name       string           `json:"name"`
			Blockchain string           `json:"blockchain"`
			Network    string           `json:"network"`
			Protocol   string           `json:"protocol"`
			RPCURL     string           `json:"rpc_url"`
			URLs       []models.NodeURL `json:"urls,omitempty"`
			Tags       []string         `json:"tags,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Find the blockchain config
		config, exists := nm.GetConfig(requestData.Blockchain)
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
		node := &models.BlockchainNode{
			ID:         fmt.Sprintf("node-%d", time.Now().Unix()),
			Name:       requestData.Name,
			Network:    requestData.Network,
			Blockchain: requestData.Blockchain,
			Status:     models.StatusOffline,
			RPCURL:     requestData.RPCURL,
			Protocol:   protocol,
			URLs:       requestData.URLs,
			Tags:       requestData.Tags,
			FromConfig: false,
			Config:     *config,
		}

		nm.AddNode(node)

		// Start monitoring this node immediately
		go nm.QueryNode(node)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(node)
	}
}

// HandleRefreshNode refreshes a specific node
func HandleRefreshNode(nm *monitor.NodeMonitor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
}

// HandleDeleteNode deletes a specific node
func HandleDeleteNode(nm *monitor.NodeMonitor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		if !nm.DeleteNode(id) {
			http.NotFound(w, r)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
