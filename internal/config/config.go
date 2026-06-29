// Package config persists the user's non-secret settings (selected provider and
// model) under the OS config directory. API keys live in the keychain, not here.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Config holds the user's selected provider and model.
type Config struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// Dir returns the ffmpai config directory (e.g. ~/.config/ffmpai on Linux,
// ~/Library/Application Support/ffmpai on macOS).
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "ffmpai"), nil
}

func path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// ErrNotConfigured is returned by Load when no config has been written yet.
var ErrNotConfigured = errors.New("ffmpai is not set up yet — run `ffmpai setup`")

// Load reads the saved config, returning ErrNotConfigured if setup hasn't run.
func Load() (*Config, error) {
	p, err := path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotConfigured
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	if c.Provider == "" {
		return nil, ErrNotConfigured
	}
	return &c, nil
}

// Save writes the config to disk, creating the directory if needed.
func Save(c *Config) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	p := filepath.Join(dir, "config.json")
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}
