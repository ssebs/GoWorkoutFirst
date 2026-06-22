package main

import (
	"path/filepath"
	"testing"
)

func TestWriteDefaultConfigRoundTrips(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "goworkoutfirst.yml")

	if err := writeDefaultConfig(path); err != nil {
		t.Fatalf("writeDefaultConfig: %v", err)
	}

	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}

	if cfg.EnforceAfterHour != 17 {
		t.Errorf("EnforceAfterHour = %d, want 17", cfg.EnforceAfterHour)
	}
	if cfg.DelayMinutes != 30 {
		t.Errorf("DelayMinutes = %d, want 30", cfg.DelayMinutes)
	}
	mon, ok := cfg.Days["Monday"]
	if !ok {
		t.Fatalf("default config missing Monday")
	}
	if mon.Label == "" {
		t.Errorf("Monday label is empty")
	}
	if len(mon.Goals) == 0 {
		t.Errorf("Monday has no goals")
	}
}

func TestLoadConfigParsesGoals(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.yml")
	yaml := `enforce_after_hour: 18
delay_minutes: 45
log_path: "C:/tmp/log.csv"
days:
  Tuesday:
    label: "Test day"
    goals: ["a", "b", "c"]
`
	if err := writeFile(path, []byte(yaml)); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.EnforceAfterHour != 18 || cfg.DelayMinutes != 45 {
		t.Errorf("scalars wrong: %+v", cfg)
	}
	if cfg.LogPath != "C:/tmp/log.csv" {
		t.Errorf("LogPath = %q", cfg.LogPath)
	}
	tue := cfg.Days["Tuesday"]
	if tue.Label != "Test day" || len(tue.Goals) != 3 || tue.Goals[2] != "c" {
		t.Errorf("Tuesday parsed wrong: %+v", tue)
	}
}

func TestLoadConfigMalformedFailsLoudly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yml")
	if err := writeFile(path, []byte("enforce_after_hour: [not an int\n")); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	if _, err := loadConfig(path); err == nil {
		t.Errorf("expected error loading malformed config, got nil")
	}
}
