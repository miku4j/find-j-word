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
	paths := configPaths()
	for _, path := range paths {
		cfg, err := loadFile(path)
		if err == nil {
			return cfg, nil
		}
	}
	if len(paths) > 0 {
		return nil, fmt.Errorf("config not found at %s", paths[0])
	}
	return nil, fmt.Errorf("config not found")
}

func configPaths() []string {
	var paths []string
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), "config.json"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "find-j-word", "config.json"))
	}
	return paths
}

func loadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.SessionCookie == "" {
		return nil, fmt.Errorf("session_cookie is required in %s", path)
	}
	if cfg.CountryCode == "" {
		cfg.CountryCode = "ID"
	}
	return &cfg, nil
}
