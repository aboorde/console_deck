package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Button struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type Config map[string]Button

// Path returns the config file path.
// Priority: DECK_CONFIG env var > ./config.json > ~/consoledeck/config.json
func Path() string {
	if p := os.Getenv("DECK_CONFIG"); p != "" {
		return p
	}
	// Check current directory first
	if _, err := os.Stat("config.json"); err == nil {
		return "config.json"
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "consoledeck", "config.json")
}

func Load() (Config, error) {
	data, err := os.ReadFile(Path())
	if err != nil {
		return defaultConfig(), nil
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return cfg, nil
}

func Save(cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path(), data, 0644)
}

func defaultConfig() Config {
	cfg := make(Config)
	for i := 1; i <= 9; i++ {
		cfg[fmt.Sprintf("BUTTON_%d", i)] = Button{Type: "none", Value: ""}
	}
	return cfg
}
