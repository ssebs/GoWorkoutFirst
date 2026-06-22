package main

import (
	"path/filepath"
	"testing"
	"time"
)

var testDays = map[string]DayPlan{
	"Monday":    {Label: "M"},
	"Wednesday": {Label: "W"},
	"Friday":    {Label: "F"},
	"Saturday":  {Label: "S"},
}

// today is Monday 2026-06-22. Prior workout days walking back:
// Sat 06-20, Fri 06-19, Wed 06-17, Mon 06-15, Sat 06-13, ...
var refToday = time.Date(2026, 6, 22, 9, 0, 0, 0, time.Local)

func TestComputeStreakEmptyLog(t *testing.T) {
	if got := computeStreak(refToday, testDays, nil); got != 0 {
		t.Errorf("streak = %d, want 0", got)
	}
}

func TestComputeStreakConsecutiveYes(t *testing.T) {
	entries := []LogEntry{
		{Date: "2026-06-15", Day: "Monday", Result: "yes"},
		{Date: "2026-06-17", Day: "Wednesday", Result: "yes"},
		{Date: "2026-06-19", Day: "Friday", Result: "yes"},
		{Date: "2026-06-20", Day: "Saturday", Result: "yes"},
	}
	// 6-13 (Sat) has no entry, so the chain stops at 4.
	if got := computeStreak(refToday, testDays, entries); got != 4 {
		t.Errorf("streak = %d, want 4", got)
	}
}

func TestComputeStreakBreaksOnGap(t *testing.T) {
	entries := []LogEntry{
		{Date: "2026-06-19", Day: "Friday", Result: "skipped"},
		{Date: "2026-06-20", Day: "Saturday", Result: "yes"},
	}
	// Sat 6-20 yes (1), then Fri 6-19 is skipped -> break.
	if got := computeStreak(refToday, testDays, entries); got != 1 {
		t.Errorf("streak = %d, want 1", got)
	}
}

func TestComputeStreakIgnoresToday(t *testing.T) {
	// A yes logged for today must not be counted by the carried-in streak.
	entries := []LogEntry{
		{Date: "2026-06-22", Day: "Monday", Result: "yes"},
	}
	if got := computeStreak(refToday, testDays, entries); got != 0 {
		t.Errorf("streak = %d, want 0 (today excluded)", got)
	}
}

func TestAppendLogCreatesHeaderAndRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.csv")

	if err := appendLog(path, LogEntry{Date: "2026-06-22", Day: "Monday", Result: "yes"}); err != nil {
		t.Fatalf("appendLog: %v", err)
	}
	if err := appendLog(path, LogEntry{Date: "2026-06-24", Day: "Wednesday", Result: "skipped"}); err != nil {
		t.Fatalf("appendLog: %v", err)
	}

	entries, err := readLog(path)
	if err != nil {
		t.Fatalf("readLog: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(entries), entries)
	}
	if entries[0] != (LogEntry{Date: "2026-06-22", Day: "Monday", Result: "yes"}) {
		t.Errorf("entry[0] = %+v", entries[0])
	}
	if entries[1].Result != "skipped" {
		t.Errorf("entry[1].Result = %q", entries[1].Result)
	}
}

func TestReadLogMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.csv")
	entries, err := readLog(path)
	if err != nil {
		t.Fatalf("readLog on missing file should not error: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected empty, got %+v", entries)
	}
}

func TestLogHasYesOn(t *testing.T) {
	entries := []LogEntry{
		{Date: "2026-06-22", Day: "Monday", Result: "skipped"},
		{Date: "2026-06-24", Day: "Wednesday", Result: "yes"},
	}
	if logHasYesOn(entries, "2026-06-22") {
		t.Errorf("6-22 was skipped, should not count as yes")
	}
	if !logHasYesOn(entries, "2026-06-24") {
		t.Errorf("6-24 was yes")
	}
	if logHasYesOn(entries, "2026-06-23") {
		t.Errorf("no entry for 6-23")
	}
}
