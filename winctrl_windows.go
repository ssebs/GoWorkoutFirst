package main

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// Windows console control-event codes (from wincon.h). We care about the three
// that signal the window/session is going away — closing the window, logging
// off, or shutting down — because each is an attempt to escape the gate.
const (
	ctrlCEvent        = 0 // Ctrl+C
	ctrlBreakEvent    = 1 // Ctrl+Break
	ctrlCloseEvent    = 2 // the console's X / close button
	ctrlLogoffEvent   = 5 // user logging off
	ctrlShutdownEvent = 6 // system shutting down
)

// procSetConsoleCtrlHandler is kernel32's SetConsoleCtrlHandler. We bind it
// lazily rather than depend on a typed wrapper so the callback signature is
// fully under our control.
var procSetConsoleCtrlHandler = windows.NewLazySystemDLL("kernel32.dll").
	NewProc("SetConsoleCtrlHandler")

// installConsoleHandler registers a console control handler. This is the teeth
// of the close-button defense: Bubble Tea's signal handling and our Update loop
// cover keyboard escapes, but clicking the window's X (or logging off/shutting
// down) bypasses the TUI entirely. Windows delivers those as console control
// events to a registered handler and grants a few seconds before force-killing
// the process — enough time to launch a shutdown. Net effect: closing the
// window to dodge the prompt costs the whole PC.
func installConsoleHandler(dryRun bool) error {
	// syscall.NewCallback wraps a Go function so it can be invoked by the OS as
	// a C callback. The handler receives the control-event code and returns a
	// BOOL (nonzero = handled, which suppresses default processing).
	handler := syscall.NewCallback(func(ctrlType uint32) uintptr {
		switch ctrlType {
		case ctrlCloseEvent, ctrlLogoffEvent, ctrlShutdownEvent:
			if dryRun {
				// In dry-run we don't reboot; the window is closing anyway.
				return 1
			}
			// Fire the same power-off the prompt uses for a non-answer. Errors
			// are unactionable here (the process is about to die), so ignore.
			_ = powerOff()
			return 1 // handled
		default:
			// Let Ctrl+C / Ctrl+Break fall through; the TUI consumes those.
			return 0
		}
	})

	// Second arg TRUE adds the handler to this process's handler list.
	ret, _, err := procSetConsoleCtrlHandler.Call(handler, 1)
	if ret == 0 {
		return err
	}
	return nil
}
