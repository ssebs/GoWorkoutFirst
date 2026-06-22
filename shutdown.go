package main

import (
	"fmt"
	"os/exec"
	"time"
)

// shutdownGraceSeconds is how long Windows warns before powering off, giving
// time to save work.
const shutdownGraceSeconds = 60

// delayTaskName is the scheduled-task name used for the one-time relaunch.
const delayTaskName = "GoWorkoutFirst_Delay"

// powerOff schedules a Windows shutdown with a grace period and a warning
// message. It does not block; the OS counts down on its own.
func powerOff() error {
	cmd := exec.Command(
		"shutdown", "/s",
		"/t", fmt.Sprintf("%d", shutdownGraceSeconds),
		"/c", "No workout logged — save your work, powering off in 60s.",
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("running shutdown: %w", err)
	}
	return nil
}

// scheduleDelay creates a one-time scheduled task that relaunches the prompt
// fullscreen after delayMinutes. exePath must be the absolute path to this
// binary. The task reuses the startup launch command (wt.exe --fullscreen) so
// it re-grabs a fullscreen terminal. /f overwrites any existing delay task.
//
// Note: the relaunch time is HH:MM today. If delayMinutes pushes the time past
// midnight this would schedule in the past; with the evening enforce window
// and a 30-minute default that does not happen in practice.
func scheduleDelay(exePath string, delayMinutes int) error {
	when := time.Now().Add(time.Duration(delayMinutes) * time.Minute)
	st := when.Format("15:04")

	// The action Task Scheduler will run: launch Windows Terminal fullscreen
	// pointing at this binary. The exe path is quoted in case it contains
	// spaces.
	runCmd := fmt.Sprintf(`wt.exe --fullscreen "%s"`, exePath)

	cmd := exec.Command(
		"schtasks", "/create",
		"/tn", delayTaskName,
		"/sc", "once",
		"/st", st,
		"/tr", runCmd,
		"/f",
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("creating delay task: %w", err)
	}
	return nil
}
