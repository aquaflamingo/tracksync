package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "tracksync.json")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	return path
}

func TestLoadConfig(t *testing.T) {
	json := `{
  "rekordbox_to_music": {
    "input_xml_path": "~/Music/rekordbox.xml",
    "playlist_whitelist": ["Exported"]
  }
}`
	path := writeTestConfig(t, json)
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.RekordboxToMusic.InputXMLPath != filepath.Join(os.Getenv("HOME"), "Music/rekordbox.xml") {
		t.Errorf("unexpected input_xml_path: %s", cfg.RekordboxToMusic.InputXMLPath)
	}
	if len(cfg.RekordboxToMusic.PlaylistWhitelist) != 1 || cfg.RekordboxToMusic.PlaylistWhitelist[0] != "Exported" {
		t.Errorf("unexpected rekordbox_to_music whitelist: %v", cfg.RekordboxToMusic.PlaylistWhitelist)
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/path/tracksync.json")
	if err == nil {
		t.Fatal("expected error for nonexistent config file, got nil")
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	path := writeTestConfig(t, "{invalid json}")
	_, err := LoadConfig(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestLoadConfigEmptyWhitelist(t *testing.T) {
	json := `{
  "rekordbox_to_music": {
    "input_xml_path": "~/input.xml",
    "playlist_whitelist": []
  }
}`
	path := writeTestConfig(t, json)
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if len(cfg.RekordboxToMusic.PlaylistWhitelist) != 0 {
		t.Errorf("expected empty whitelist, got %v", cfg.RekordboxToMusic.PlaylistWhitelist)
	}
}

func TestSaveConfig(t *testing.T) {
	cfg := &Config{
		RekordboxToMusic: RekordboxToMusicConfig{
			InputXMLPath:      "~/Music/input.xml",
			PlaylistWhitelist: []string{},
		},
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "saved.json")
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	reloaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	if reloaded.RekordboxToMusic.InputXMLPath != filepath.Join(os.Getenv("HOME"), "Music/input.xml") {
		t.Errorf("input path mismatch after round-trip: %s", reloaded.RekordboxToMusic.InputXMLPath)
	}
}

func TestSaveConfigCreatesDirectory(t *testing.T) {
	cfg := DefaultConfig()
	dir := t.TempDir()
	path := filepath.Join(dir, "subdir", "nested", "config.json")
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatalf("SaveConfig with nested directories failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("saved config not found at %s: %v", path, err)
	}
}

func TestExpandHome(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		input    string
		expected string
	}{
		{"~/Music/test.xml", filepath.Join(home, "Music/test.xml")},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
		{"~", home},
	}
	for _, tt := range tests {
		got := ExpandHome(tt.input)
		if got != tt.expected {
			t.Errorf("ExpandHome(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.RekordboxToMusic.InputXMLPath != "~/Music/rekordbox.xml" {
		t.Errorf("unexpected default input path: %s", cfg.RekordboxToMusic.InputXMLPath)
	}
	if cfg.RekordboxToMusic.PlaylistWhitelist == nil {
		t.Error("default whitelist should not be nil")
	}
}
