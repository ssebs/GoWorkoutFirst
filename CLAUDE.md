# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A Windows-only startup TUI that gates the PC behind a workout check. On configured
workout days, after a cutoff hour, it takes over a fullscreen terminal and powers
the machine off unless the user confirms they worked out. It is an accountability
tool, so the design intent is the opposite of forgiving: escape hatches are
deliberately disabled, and failures must be loud (a silent skip lets the user
dodge the gate).

## Commands

```bash
go test ./...                      # all tests
go test ./... -run TestComputeStreak   # single test (regex match)
go test ./... -v                   # verbose
go vet ./...
gofmt -l .                         # lists unformatted files; empty = clean
go build -o GoWorkoutFirst.exe .   # build the binary
```

Run safely during development (any time of day, no reboot, no log writes):

```bash
GoWorkoutFirst.exe --force --dry-run
```

- `--force` bypasses **only** the `enforce_after_hour` check (other skip
  conditions still apply).
- `--dry-run` suppresses all destructive side effects (reboot, `schtasks`, log
  writes) and prints what it would do; the console close-handler honors it too.

Note: `go get golang.org/x/sys` pinned the toolchain to Go 1.25 (see `go.mod`).

## Architecture

Flat `package main`. The deliberate split is **pure logic vs. side effects**, so
the gate's decisions are unit-tested without a TTY and without rebooting anything.

- **`main.go`** — orchestration only. Parses flags, loads config/log, calls
  `shouldPrompt`, runs the Bubble Tea program, then acts on the returned action.
  Uses `fatal()` (stderr + non-zero exit) for any setup error — failing loudly is
  intentional.
- **Pure, tested core** (no I/O, no globals):
  - `input.go` — `classifyInput` maps typed text → `action` (Continue / Delay /
    PowerOff; anything unrecognized → PowerOff).
  - `prompt_test.go`/`main.go` — `shouldPrompt(now, cfg, entries, force)` encodes
    the skip conditions in one testable place.
  - `log.go` — `computeStreak` (break-on-any-gap, today excluded), `logHasYesOn`,
    CSV read/append.
  - `config.go` — YAML load + default-config writer.
- **Side-effecting edges** (thin, not unit-tested):
  - `ui.go` — Bubble Tea model. Captures the answer and quits; it performs **no**
    I/O. All logging/shutdown happens back in `main` after the program exits.
  - `shutdown.go` — `powerOff` (`shutdown /s /t 60`) and `scheduleDelay`
    (`schtasks` one-time relaunch via `wt.exe --fullscreen`).
  - `winctrl_windows.go` / `winctrl_other.go` — `installConsoleHandler`, the
    close-button defense. Build-split by filename suffix (`_windows.go` /
    `//go:build !windows`); the non-Windows stub is a no-op so the package still
    builds and vets cross-platform.

### The "teeth" — escape prevention (don't weaken without intent)

These exist to make the gate hard to dodge; treat them as load-bearing:

- Bubble Tea runs with `tea.WithoutSignalHandler()`, and `Update` consumes
  `Ctrl+C` (returns `(m, nil)` — does nothing). `esc`/`q` are not quit keys.
- `winctrl_windows.go` registers a Windows console control handler via
  `SetConsoleCtrlHandler` (lazy-bound from kernel32). On `CTRL_CLOSE_EVENT` /
  `LOGOFF` / `SHUTDOWN` it fires the same `powerOff` before the OS kills the
  process — closing the window costs the whole PC.

### Runtime files (not in the repo)

- Config: `~/goworkoutfirst.yml` (home dir, i.e. `%USERPROFILE%`). Written with
  defaults on first run; the app then exits 0.
- Log: CSV at `config.log_path`, default `%USERPROFILE%\workout-log.csv`, header
  `date,day,result`. Only `yes` rows count toward the streak.

## Conventions

- Keep it surgical — small personal tool, no speculative config or abstractions
  for single-use code.
- TDD the pure logic when changing decision behavior (streak, classification,
  skip conditions); the side-effecting edges are verified manually with
  `--force --dry-run`.
- `install.ps1` builds the exe, copies it to `%LOCALAPPDATA%\GoWorkoutFirst\`, and
  creates a `shell:startup` shortcut targeting `wt.exe --fullscreen <exe>`.
