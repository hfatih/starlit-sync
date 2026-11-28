[CmdletBinding()]
param([switch]$NoShortcut)
$ErrorActionPreference = 'Stop'
$installRoot = Join-Path $env:LOCALAPPDATA 'Programs\Starlit Sync'
$sourceRoot = [IO.Path]::GetFullPath($PSScriptRoot).TrimEnd('\')
$targetRoot = [IO.Path]::GetFullPath($installRoot).TrimEnd('\')
if (-not (Test-Path -LiteralPath (Join-Path $sourceRoot 'starlit-sync.exe'))) { throw 'Extract the complete Starlit Sync package first.' }
New-Item -ItemType Directory -Path $targetRoot -Force | Out-Null
if (-not $sourceRoot.Equals($targetRoot, [StringComparison]::OrdinalIgnoreCase)) {
    foreach ($name in @('starlit-sync.exe', 'Start-StarlitSync.ps1', 'Install-StarlitSync.ps1', 'Install-StarlitSync.cmd', 'README.md', 'README.tr.md', 'README.upstream.md', 'LICENSE', 'AUTHORS')) {
        $source = Join-Path $sourceRoot $name
        if (Test-Path -LiteralPath $source) { Copy-Item -LiteralPath $source -Destination (Join-Path $targetRoot $name) -Force }
    }
}
if (-not $NoShortcut) {
    $shell = New-Object -ComObject WScript.Shell
    $shortcut = $shell.CreateShortcut((Join-Path ([Environment]::GetFolderPath('Programs')) 'Starlit Sync.lnk'))
    $shortcut.TargetPath = Join-Path $env:SystemRoot 'System32\WindowsPowerShell\v1.0\powershell.exe'
    $shortcut.Arguments = '-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File "' + (Join-Path $targetRoot 'Start-StarlitSync.ps1') + '"'
    $shortcut.WorkingDirectory = $targetRoot
    $shortcut.IconLocation = (Join-Path $targetRoot 'starlit-sync.exe') + ',0'
    $shortcut.Description = 'Starlit Sync — private file synchronization'
    $shortcut.Save()
}
Write-Output ('Installed Starlit Sync: ' + $targetRoot)
Write-Output 'Open Starlit Sync from the Start menu. Settings and data use the separate StarlitSync profile.'
