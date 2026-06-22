package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// dateLayout is the canonical date format stored in the log.
const dateLayout = "2006-01-02"

// logFileName is the default log file name in the user's home directory.
const logFileName = "workout-log.csv"

// logHeader is the CSV header written when the log is first created.
var logHeader = []string{"date", "day", "result"}

// LogEntry is one answered day.
type LogEntry struct {
	Date   string // YYYY-MM-DD
	Day    string // weekday name
	Result string // "yes" or "skipped"
}

// defaultLogPath returns %USERPROFILE%\workout-log.csv.
func defaultLogPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locating home dir: %w", err)
	}
	return filepath.Join(home, logFileName), nil
}

// readLog reads all entries from the CSV at path. A missing file is treated as
// an empty log (not an error) — the gate hasn't been answered yet. Any other
// read or parse failure is returned so a corrupt log fails loudly rather than
// silently disabling the streak/skip logic.
func readLog(path string) ([]LogEntry, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("opening log %s: %w", path, err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parsing log %s: %w", path, err)
	}

	var entries []LogEntry
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		if row[0] == "date" && row[1] == "day" { // header
			continue
		}
		entries = append(entries, LogEntry{Date: row[0], Day: row[1], Result: row[2]})
	}
	return entries, nil
}

// appendLog appends one entry to the CSV at path, creating the file with a
// header row if it does not yet exist.
func appendLog(path string, e LogEntry) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating dir %s: %w", dir, err)
		}
	}

	_, statErr := os.Stat(path)
	needHeader := os.IsNotExist(statErr)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("opening log %s: %w", path, err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if needHeader {
		if err := w.Write(logHeader); err != nil {
			return fmt.Errorf("writing log header: %w", err)
		}
	}
	if err := w.Write([]string{e.Date, e.Day, e.Result}); err != nil {
		return fmt.Errorf("writing log row: %w", err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return fmt.Errorf("flushing log: %w", err)
	}
	return nil
}

// logHasYesOn reports whether the log contains a "yes" entry for the given date.
func logHasYesOn(entries []LogEntry, date string) bool {
	for _, e := range entries {
		if e.Date == date && strings.EqualFold(e.Result, "yes") {
			return true
		}
	}
	return false
}

// computeStreak counts consecutive configured workout days, walking backward
// from yesterday, that have a "yes" entry. The first configured workout day
// without a "yes" breaks the streak (break-on-any-gap). Today is excluded, so
// this is the streak you carry into the prompt and stand to lose.
func computeStreak(today time.Time, days map[string]DayPlan, entries []LogEntry) int {
	yes := make(map[string]bool)
	for _, e := range entries {
		if strings.EqualFold(e.Result, "yes") {
			yes[e.Date] = true
		}
	}

	streak := 0
	d := today.AddDate(0, 0, -1)
	// Bound the walk so a fully-populated log can't loop forever; a real gap
	// breaks long before this.
	for i := 0; i < 366*10; i++ {
		if _, isWorkoutDay := days[d.Weekday().String()]; isWorkoutDay {
			if yes[d.Format(dateLayout)] {
				streak++
			} else {
				break
			}
		}
		d = d.AddDate(0, 0, -1)
	}
	return streak
}
