package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// fatal prints to stderr and exits non-zero. Used for unrecoverable setup
// errors: failing loudly is deliberate, since a silent exit would let a broken
// config or unreadable log quietly disable the gate.
func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "GoWorkoutFirst: "+format+"\n", args...)
	os.Exit(1)
}

// shouldPrompt reports whether the gate should show the prompt today, and the
// day's plan when it should. It encodes the skip conditions: only on a
// configured workout day, only if no "yes" is already logged for today, and
// only at/after enforce_after_hour — unless force bypasses the hour check.
func shouldPrompt(now time.Time, cfg Config, entries []LogEntry, force bool) (DayPlan, bool) {
	plan, isWorkoutDay := cfg.Days[now.Weekday().String()]
	if !isWorkoutDay {
		return DayPlan{}, false
	}
	if logHasYesOn(entries, now.Format(dateLayout)) {
		return DayPlan{}, false
	}
	if !force && now.Hour() < cfg.EnforceAfterHour {
		return DayPlan{}, false
	}
	return plan, true
}

func main() {
	dryRun := flag.Bool("dry-run", false, "don't reboot, schedule, or write the log — just print what would happen")
	force := flag.Bool("force", false, "ignore enforce_after_hour and prompt regardless of the current time")
	flag.Parse()

	exePath, err := os.Executable()
	if err != nil {
		fatal("locating executable: %v", err)
	}

	cfgPath, err := configPath()
	if err != nil {
		fatal("%v", err)
	}

	// First run: no config yet. Write a sensible default next to the user and
	// exit cleanly so the machine isn't gated before there's anything to check.
	if _, statErr := os.Stat(cfgPath); os.IsNotExist(statErr) {
		if err := writeDefaultConfig(cfgPath); err != nil {
			fatal("writing default config: %v", err)
		}
		fmt.Printf("Wrote default config to %s — edit it to set your workout days.\n", cfgPath)
		os.Exit(0)
	}

	cfg, err := loadConfig(cfgPath)
	if err != nil {
		fatal("%v", err)
	}

	logPath := cfg.LogPath
	if logPath == "" {
		logPath, err = defaultLogPath()
		if err != nil {
			fatal("%v", err)
		}
	}

	entries, err := readLog(logPath)
	if err != nil {
		fatal("%v", err)
	}

	now := time.Now()
	weekday := now.Weekday().String()
	today := now.Format(dateLayout)

	// Skip conditions — exit 0 silently, no UI.
	plan, prompt := shouldPrompt(now, cfg, entries, *force)
	if !prompt {
		os.Exit(0)
	}

	// Register the console close-button defense before showing the prompt.
	if err := installConsoleHandler(*dryRun); err != nil {
		fatal("installing console handler: %v", err)
	}

	streak := computeStreak(now, cfg.Days, entries)

	// WithoutSignalHandler stops Bubble Tea from installing its own SIGINT
	// handler; combined with consuming Ctrl+C in Update, the prompt can't be
	// escaped from the keyboard.
	p := tea.NewProgram(
		newModel(weekday, plan, streak, cfg.DelayMinutes),
		tea.WithAltScreen(),
		tea.WithoutSignalHandler(),
	)
	final, err := p.Run()
	if err != nil {
		fatal("running prompt: %v", err)
	}
	m := final.(model)

	switch m.result {
	case actionContinue:
		if *dryRun {
			fmt.Println("[dry-run] would log 'yes' and release the PC")
			os.Exit(0)
		}
		if err := appendLog(logPath, LogEntry{Date: today, Day: weekday, Result: "yes"}); err != nil {
			fatal("%v", err)
		}
		os.Exit(0)

	case actionDelay:
		if *dryRun {
			fmt.Printf("[dry-run] would reschedule in %d minutes via schtasks\n", cfg.DelayMinutes)
			os.Exit(0)
		}
		if err := scheduleDelay(exePath, cfg.DelayMinutes); err != nil {
			fatal("%v", err)
		}
		os.Exit(0)

	default: // actionPowerOff
		if *dryRun {
			fmt.Println("[dry-run] would log 'skipped' and power off in 60s")
			os.Exit(0)
		}
		if err := appendLog(logPath, LogEntry{Date: today, Day: weekday, Result: "skipped"}); err != nil {
			fatal("%v", err)
		}
		if err := powerOff(); err != nil {
			fatal("%v", err)
		}
		os.Exit(0)
	}
}
