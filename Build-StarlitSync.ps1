[CmdletBinding()]
param([string]$Version = 'v2.2.0-starlit.11')
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    & go run build.go -no-upgrade -version $Version build syncthing
    if ($LASTEXITCODE -ne 0) { throw 'Starlit Sync build failed.' }
    Write-Host 'Built starlit-sync.exe with upstream binary upgrades disabled.'
} finally { Pop-Location }
