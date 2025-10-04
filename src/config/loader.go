package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"blockwatcher/src/models"

	"github.com/sirupsen/logrus"
)

func LoadConfigsfromDir(configDir string) (*[]models.NodeConfig, error) {
	var configs []models.NodeConfig
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("config directory %s does not exist", configDir)
	}

	files, err := os.ReadDir(configDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read config directory %s: %v", configDir, err)
	}

	for _, file := range files {
		// Skip non-JSON files
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".json") {
			continue
		}

		configFile := configDir + "/" + file.Name()
		logrus.Debugf("Processing config file: %s", configFile)

		data, err := os.ReadFile(configFile)
		if err != nil {
			logrus.Warnf("Failed to read config file %s: %v", configFile, err)
			continue
		}

		var config models.NodeConfig
		if err := json.Unmarshal(data, &config); err != nil {
			logrus.Warnf("Failed to parse config file %s: %v", configFile, err)
			continue
		}

		// Validation
		if config.Blockchain == "" {
			logrus.Warnf("Config file %s missing blockchain field, skipping", configFile)
			continue
		}

		configs = append(configs, config)
		logrus.Infof("Loaded configuration for %s from %s", config.Blockchain, file.Name())
	}

	return &configs, nil
}
