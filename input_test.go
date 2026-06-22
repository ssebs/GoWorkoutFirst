package main

import "testing"

func TestClassifyInput(t *testing.T) {
	cases := []struct {
		in   string
		want action
	}{
		{"yes", actionContinue},
		{"YES", actionContinue},
		{"  yes  ", actionContinue},
		{"just did", actionContinue},
		{"Just Did", actionContinue},
		{"  JUST DID ", actionContinue},
		{"delay", actionDelay},
		{"DELAY", actionDelay},
		{" delay ", actionDelay},
		{"no", actionPowerOff},
		{"", actionPowerOff},
		{"   ", actionPowerOff},
		{"yess", actionPowerOff},
		{"yes i did", actionPowerOff},
		{"justdid", actionPowerOff},
	}
	for _, c := range cases {
		if got := classifyInput(c.in); got != c.want {
			t.Errorf("classifyInput(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
