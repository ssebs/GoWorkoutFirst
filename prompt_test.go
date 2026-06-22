package main

import (
	"testing"
	"time"
)

func TestShouldPrompt(t *testing.T) {
	cfg := Config{
		EnforceAfterHour: 17,
		Days: map[string]DayPlan{
			"Monday": {Label: "Mon"},
		},
	}
	monMorning := time.Date(2026, 6, 22, 9, 0, 0, 0, time.Local)  // workout day, before cutoff
	monEvening := time.Date(2026, 6, 22, 19, 0, 0, 0, time.Local) // workout day, after cutoff
	tueEvening := time.Date(2026, 6, 23, 19, 0, 0, 0, time.Local) // not a workout day

	yesToday := []LogEntry{{Date: "2026-06-22", Day: "Monday", Result: "yes"}}

	cases := []struct {
		name    string
		now     time.Time
		entries []LogEntry
		force   bool
		want    bool
	}{
		{"workout day after cutoff", monEvening, nil, false, true},
		{"before cutoff skips", monMorning, nil, false, false},
		{"before cutoff but forced", monMorning, nil, true, true},
		{"not a workout day", tueEvening, nil, false, false},
		{"not a workout day even forced", tueEvening, nil, true, false},
		{"already logged yes", monEvening, yesToday, false, false},
		{"already logged yes even forced", monEvening, yesToday, true, false},
	}
	for _, c := range cases {
		_, got := shouldPrompt(c.now, cfg, c.entries, c.force)
		if got != c.want {
			t.Errorf("%s: shouldPrompt = %v, want %v", c.name, got, c.want)
		}
	}
}
