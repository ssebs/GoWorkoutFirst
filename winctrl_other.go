//go:build !windows

package main

// installConsoleHandler is a no-op off Windows; the console control-event API
// it guards only exists there. This stub keeps the package building and
// vettable on other platforms.
func installConsoleHandler(dryRun bool) error { return nil }
