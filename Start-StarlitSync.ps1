[CmdletBinding()]
param([switch]$NoBrowser)
$ErrorActionPreference = 'Stop'
$binaryPath = Join-Path $PSScriptRoot 'starlit-sync.exe'
if (-not (Test-Path -LiteralPath $binaryPath)) { throw 'starlit-sync.exe is missing. Run Build-StarlitSync.ps1 first or extract the complete portable package.' }
# Explicitly keep this launcher separate even if another program set STHOMEDIR.
$stateRoot = if ($env:LOCALAPPDATA) { $env:LOCALAPPDATA } else { $env:APPDATA }
if (-not $stateRoot) { throw 'Windows application data directory is unavailable.' }
$statePath = Join-Path $stateRoot 'StarlitSync'
$launchArgs = @('serve', '--home', $statePath, '--no-upgrade')
if ($NoBrowser) { $launchArgs += '--no-browser' }
& $binaryPath @launchArgs
exit $LASTEXITCODE
