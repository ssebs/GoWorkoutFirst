# install.ps1 — installs GoWorkoutFirst to run fullscreen at Windows startup.
#
# What it does:
#   1. Builds GoWorkoutFirst.exe (if Go is on PATH) or uses an existing one.
#   2. Copies it to %LOCALAPPDATA%\GoWorkoutFirst\.
#   3. Creates a shell:startup shortcut that launches it fullscreen via wt.exe.
#
# The config (goworkoutfirst.yml) is created in your home directory the first
# time the app runs; edit it there to set your workout days.
#
# Usage:  powershell -ExecutionPolicy Bypass -File .\install.ps1
#         (optional)  -ExePath C:\path\to\GoWorkoutFirst.exe   to skip building

param(
    [string]$ExePath
)

$ErrorActionPreference = 'Stop'
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path

# 1. Resolve the source executable.
if (-not $ExePath) {
    $built = Join-Path $scriptDir 'GoWorkoutFirst.exe'
    if (Get-Command go -ErrorAction SilentlyContinue) {
        Write-Host 'Building GoWorkoutFirst.exe...'
        Push-Location $scriptDir
        try { & go build -o $built . } finally { Pop-Location }
    }
    if (-not (Test-Path $built)) {
        throw "No GoWorkoutFirst.exe found and Go is not available to build it. Pass -ExePath."
    }
    $ExePath = $built
}
$ExePath = (Resolve-Path $ExePath).Path

# 2. Copy to a stable install location.
$installDir = Join-Path $env:LOCALAPPDATA 'GoWorkoutFirst'
New-Item -ItemType Directory -Force -Path $installDir | Out-Null
$installedExe = Join-Path $installDir 'GoWorkoutFirst.exe'
Copy-Item -Path $ExePath -Destination $installedExe -Force
Write-Host "Installed to $installedExe"

# 3. Create the startup shortcut: wt.exe --fullscreen "<installedExe>".
# We target wt.exe so the app takes over a fullscreen Windows Terminal, matching
# how it's meant to gate the machine at boot.
$startup = [Environment]::GetFolderPath('Startup')
$lnkPath = Join-Path $startup 'GoWorkoutFirst.lnk'

$shell = New-Object -ComObject WScript.Shell
$shortcut = $shell.CreateShortcut($lnkPath)
$shortcut.TargetPath = 'wt.exe'
$shortcut.Arguments = "--fullscreen `"$installedExe`""
$shortcut.WorkingDirectory = $installDir
$shortcut.Description = 'GoWorkoutFirst — workout gate at startup'
$shortcut.Save()

Write-Host "Startup shortcut created: $lnkPath"
Write-Host ''
Write-Host 'Done. On next login it will run after your enforce_after_hour on configured workout days.'
Write-Host "Edit your config at: $([Environment]::GetFolderPath('UserProfile'))\goworkoutfirst.yml"
