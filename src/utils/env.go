package utils

import (
	"os"

	"blockwatcher/src/config"
)

// LoadConfigFromEnv loads configuration from environment variables
func LoadConfigFromEnv(appConfig *config.ApplicationConfig) *config.ApplicationConfig {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	configDir := os.Getenv("NODES_CONFIG_DIR")
	if configDir == "" {
		configDir = "config/nodes"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	appConfig.Port = port
	appConfig.ConfigDir = configDir
	appConfig.LogLevel = logLevel

	return appConfig
}
