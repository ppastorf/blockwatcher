package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"blockwatcher/src/api"
	"blockwatcher/src/config"
	"blockwatcher/src/monitor"
	"blockwatcher/src/utils"
)

func main() {
	appConfig := &config.ApplicationConfig{}
	appConfig.FromDefaults()

	appConfig = utils.LoadConfigFromEnv(appConfig)
	utils.SetLogLevel(appConfig.LogLevel)

	nm := monitor.NewNodeMonitor()
	nm.SetConfigDir(appConfig.ConfigDir)

	if err := nm.ReloadConfigurations(); err != nil {
		log.Printf("Failed to load some configurations: %v", err)
	}

	nm.StartMonitoring()

	r := mux.NewRouter()

	// API routes
	apiRouter := r.PathPrefix("/api").Subrouter()
	apiRouter.HandleFunc("/nodes", api.HandleGetNodes(nm)).Methods("GET")
	apiRouter.HandleFunc("/nodes", api.HandleAddNode(nm)).Methods("POST")
	apiRouter.HandleFunc("/nodes/{id}", api.HandleGetNode(nm)).Methods("GET")
	apiRouter.HandleFunc("/nodes/{id}/refresh", api.HandleRefreshNode(nm)).Methods("POST")
	apiRouter.HandleFunc("/nodes/{id}", api.HandleDeleteNode(nm)).Methods("DELETE")

	// WebSocket
	r.HandleFunc("/ws", api.HandleWebSocket(nm))

	// Static files with cache-busting headers
	staticHandler := http.FileServer(http.Dir("./frontend/"))
	r.PathPrefix("/").Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add cache-busting headers for HTML, CSS, and JS files
		if r.URL.Path == "/" || r.URL.Path == "/index.html" ||
			r.URL.Path == "/app.js" || r.URL.Path == "/styles.css" {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
		}
		staticHandler.ServeHTTP(w, r)
	}))

	log.Printf("Starting Blockwatcher monitor server on port %s", appConfig.Port)
	log.Fatal(http.ListenAndServe(":"+appConfig.Port, r))
}
