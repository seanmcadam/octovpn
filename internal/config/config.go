package config

import (
	"encoding/json"
	"fmt"
	"io"
	"octovpn/internal/flags"
	"octovpn/internal/layers/router"
	"os"
)

type Config struct {
	Router *router.RouterConfig `json:"router"`
}

func GetConfig() (*Config, error) {
	configFile := flags.GetConfigFilePath()
	if configFile == nil || *configFile == "" {
		return nil, fmt.Errorf("config file not specified")
	}

	// Read the config file
	file, err := os.Open(*configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file %s: %w", *configFile, err)
	}
	defer file.Close()

	// Read file contents
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", *configFile, err)
	}

	cfg := &Config{}

	// Parse JSON
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", *configFile, err)
	}

	// Validate config
	if cfg.Router == nil {
		return nil, fmt.Errorf("router configuration is required")
	}

	return cfg, nil
}

func PrintRouterConfig(cfg *router.RouterConfig) {
	jsonData, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling config: %v\n", err)
		return
	}
	fmt.Println(string(jsonData))
	fmt.Println()
}