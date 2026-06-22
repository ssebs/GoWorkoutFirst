# GoWorkoutFirst
Go TUI that runs on startup for Windows that asks if you've worked out before allowing you to use your PC


## Install
```powershell
powershell -ExecutionPolicy Bypass -File .\install.ps1
```
Builds the binary (if Go is installed), copies it to `%LOCALAPPDATA%\GoWorkoutFirst\`,
and adds a `shell:startup` shortcut that launches it fullscreen via `wt.exe`.

## Config
On first run the app writes a default `goworkoutfirst.yml` to your home directory
(`%USERPROFILE%`). Edit it to set your workout days, goals, enforce hour, and
delay. The CSV log defaults to `%USERPROFILE%\workout-log.csv`.

## Behavior
On launch it checks today's weekday/hour and exits silently unless it's a
configured workout day, after `enforce_after_hour`, with no `yes` logged yet.
Otherwise it takes over fullscreen and asks if you worked out:
- `yes` / `just did` → logs it and releases the PC
- `delay` → reschedules itself in `delay_minutes` (via `schtasks`)
- anything else (or closing the window) → logs `skipped` and powers off in 60s

## TODO

## Done
- [x] Create app
- [x] Define config
- [x] Create startup script / installer script

## LICENSE
[Apache 2.0](./LICENSE)
