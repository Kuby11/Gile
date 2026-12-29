// Package config keeps the user's settings in a JSON file.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type Config struct {
	Unused    Unused    `json:"unused"`
	AutoClean AutoClean `json:"autoClean"`
}

type Unused struct {
	Days      int `json:"days"`      // not used for this long
	MinSizeMB int `json:"minSizeMB"` // and at least this large
}

type AutoClean struct {
	Enabled bool     `json:"enabled"`
	Every   string   `json:"every"`  // Daily, or a day of the week for weekly
	Time    string   `json:"time"`   // as 15:04
	Caches  []string `json:"caches"` // names of the caches to clear
	Rules   []Rule   `json:"rules"`
}

// Daily is the value of AutoClean.Every for a cleaner that runs every day.
const Daily = "Every day"

// Rule moves the files of a folder that were not used for some days to the
// trash.
type Rule struct {
	Folder string `json:"folder"`
	Days   int    `json:"days"`
}

// Default returns the settings of a new user. The automatic cleaner is off.
func Default() Config {
	return Config{
		Unused: Unused{
			Days:      180,
			MinSizeMB: 10,
		},
		AutoClean: AutoClean{
			Every:  "Sunday",
			Time:   "12:00",
			Caches: []string{"Temporary files"},
		},
	}
}

func Dir() (string, error) {
	dir, err := os.UserConfigDir()

	return filepath.Join(dir, "Gile"), err
}

// Load reads the settings, or returns the default ones if none were saved yet.
func Load() (Config, error) {
	dir, err := Dir()
	if err != nil {
		return Default(), err
	}

	adoptOldSettings(dir)

	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}

	if err != nil {
		return Default(), err
	}

	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), err
	}

	return cfg, nil
}

func Save(cfg Config) error {
	dir, err := Dir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "config.json"), data, 0o644)
}

// adoptOldSettings renames the folder from when the app was called Space
// Analyzer, unless there is a new one already.
func adoptOldSettings(dir string) {
	oldDir := filepath.Join(filepath.Dir(dir), "SpaceAnalyzer")

	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		_ = os.Rename(oldDir, dir) // it fails when there is no old one
	}
}
