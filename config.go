package main

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// DayPlan is one weekday's workout: a short label and the checklist of goals
// shown at the prompt.
type DayPlan struct {
	Label string   `yaml:"label"`
	Goals []string `yaml:"goals"`
}

// Config is the full parsed goworkoutfirst.yml.
type Config struct {
	EnforceAfterHour int                `yaml:"enforce_after_hour"`
	DelayMinutes     int                `yaml:"delay_minutes"`
	LogPath          string             `yaml:"log_path"`
	Days             map[string]DayPlan `yaml:"days"`
}

// configFileName is the runtime config, kept in the user's home directory.
const configFileName = "goworkoutfirst.yml"

// configPath returns %USERPROFILE%\goworkoutfirst.yml.
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locating home dir: %w", err)
	}
	return filepath.Join(home, configFileName), nil
}

// loadConfig reads and parses the config at path. Parse errors are returned,
// not swallowed — a malformed config must fail loudly rather than let a bad
// file silently disable the gate.
func loadConfig(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("reading config %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parsing config %s: %w", path, err)
	}
	return cfg, nil
}

// writeFile writes data to path, creating parent dirs as needed.
func writeFile(path string, data []byte) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating dir %s: %w", dir, err)
		}
	}
	return os.WriteFile(path, data, 0o644)
}

// defaultConfigYAML is the config shipped when none exists yet. It doubles as
// the documented schema.
const defaultConfigYAML = `enforce_after_hour: 17      # don't lock before 5pm
delay_minutes: 30
log_path: ""                # empty = default to %USERPROFILE%\workout-log.csv
days:
  Monday:
    label: "Lifting — Arms/Abs A"
    goals: ["Pushups 3x10", "Burpees 2x10", "2x30 Situps", "Plank 2x30s"]
  Wednesday:
    label: "Cardio"
    goals: ["Bike ride 20-30 min"]
  Friday:
    label: "Lifting — Arms/Abs B"
    goals: ["Curls 3x10", "Arnold Press 3x10", "2x30s Bicycles", "2x30s Mountain Climbers"]
  Saturday:
    label: "Yoga w/ Carissa"
    goals: ["Yoga session"]
`

// writeDefaultConfig writes the default config to path.
func writeDefaultConfig(path string) error {
	return writeFile(path, []byte(defaultConfigYAML))
}
