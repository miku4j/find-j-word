package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	SessionCookie string   `json:"session_cookie"`
	DeviceID      string   `json:"device_id"`
	TrackingID    string   `json:"glints_tracking_id"`
	CountryCode   string   `json:"country_code"`
	LocationIDs   []string `json:"location_ids"`
}

func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("home dir: %w", err)
	}
	path := filepath.Join(home, ".config", "find-j-word", "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.SessionCookie == "" {
		return nil, fmt.Errorf("session_cookie is required in %s", path)
	}
	if cfg.CountryCode == "" {
		cfg.CountryCode = "ID"
	}
	return &cfg, nil
}
