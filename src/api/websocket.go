package api

import (
	"log"
	"net/http"
	"time"

	"blockwatcher/src/monitor"
)

// HandleWebSocket handles WebSocket connections for real-time updates
func HandleWebSocket(nm *monitor.NodeMonitor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := nm.GetUpgrader().Upgrade(w, r, nil)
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
}
