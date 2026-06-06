package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

type RekordboxToMusicConfig struct {
	InputXMLPath      string   `json:"input_xml_path"`
	PlaylistWhitelist []string `json:"playlist_whitelist"`
}

type Config struct {
	RekordboxToMusic RekordboxToMusicConfig `json:"rekordbox_to_music"`
}

// ExpandHome resolves the leading ~ to the user's home directory.
func ExpandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return home
	}
	return path
}

// LoadConfig reads and parses the tracksync.json configuration.
func LoadConfig(filename string) (*Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Expand paths
	cfg.RekordboxToMusic.InputXMLPath = ExpandHome(cfg.RekordboxToMusic.InputXMLPath)

	return &cfg, nil
}

// SaveConfig writes the configuration to tracksync.json.
func SaveConfig(filename string, cfg *Config) error {
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(filename, data, 0644)
}

// DefaultConfig returns the default configurations.
func DefaultConfig() *Config {
	return &Config{
		RekordboxToMusic: RekordboxToMusicConfig{
			InputXMLPath:      "~/Music/rekordbox.xml",
			PlaylistWhitelist: []string{},
		},
	}
}
