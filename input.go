package main

import "strings"

// action is the decision derived from the user's typed answer at the prompt.
type action int

const (
	// actionPowerOff is the default for anything that isn't an explicit
	// confirmation or delay request — typing garbage costs you the PC.
	actionPowerOff action = iota
	// actionContinue releases the machine ("yes" / "just did").
	actionContinue
	// actionDelay reschedules the prompt for later ("delay").
	actionDelay
)

// classifyInput maps a raw input line to an action. Matching is
// case-insensitive and ignores surrounding whitespace. Anything that is not an
// exact confirmation or delay keyword falls through to actionPowerOff.
func classifyInput(s string) action {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yes", "just did":
		return actionContinue
	case "delay":
		return actionDelay
	default:
		return actionPowerOff
	}
}
