# Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$ReleaseRoot,
    [Parameter(Mandatory)][string]$Executable,
    [string[]]$ServerArguments = @()
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

function Get-StarlitItem([string]$Path, [bool]$Directory) {
    $item = Get-Item -Force -LiteralPath $Path
    if ($item.PSProvider.Name -ne 'FileSystem' -or $item.PSIsContainer -ne $Directory -or
        ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw "Unsafe path $Path" }
    return $item.FullName
}

# The executable and arguments always come from the local operator.
$base = Get-StarlitItem $ReleaseRoot $true
$exe = Get-StarlitItem $Executable $false
if ([IO.Path]::GetExtension($exe) -ne '.exe' -or $exe.StartsWith($base.TrimEnd('\') + '\', [StringComparison]::OrdinalIgnoreCase)) {
    throw 'Choose a trusted executable installed outside the release directory.'
}
$pointer = Get-StarlitItem (Join-Path $base 'current.json') $false
$selection = [IO.File]::ReadAllText($pointer)
$current = ConvertFrom-Json -InputObject $selection
if ($current.directory -cnotmatch '^v-[a-f0-9]{64}$' -or $current.directory -cne ('v-' + $current.digest)) {
    throw 'Invalid release selection.'
}
$version = Get-StarlitItem (Join-Path $base $current.directory) $true
$tree = Get-StarlitItem (Join-Path $version 'files') $true
$list = Get-StarlitItem (Join-Path $version 'manifest.json') $false
$bytes = [IO.File]::ReadAllBytes($list)
$sha = [Security.Cryptography.SHA256]::Create()
try { $digest = [BitConverter]::ToString($sha.ComputeHash($bytes)).Replace('-', '') } finally { $sha.Dispose() }
if ($digest -ne $current.digest) { throw 'Release manifest changed.' }
$manifest = ConvertFrom-Json -InputObject ([Text.Encoding]::UTF8.GetString($bytes))
if ($manifest.project -cne $current.project -or $manifest.generation -ne $current.generation -or
    $manifest.release -cne $current.release -or $manifest.files.Count -lt 1) { throw 'Release does not match the selection.' }

# Enumerate the tree without following junctions. Only open files found
# beneath the pinned directory, never a path supplied by the manifest.
$expected = [Collections.Generic.Dictionary[string,object]]::new([StringComparer]::Ordinal)
foreach ($file in $manifest.files) { $expected.Add($file.path, $file) }
$dirs = [Collections.Generic.Stack[string]]::new()
$dirs.Push($tree)
while ($dirs.Count) {
    $dir = $dirs.Pop()
    foreach ($item in (Get-ChildItem -Force -LiteralPath $dir)) {
        if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Unexpected link $($item.FullName)" }
        if ($item.PSIsContainer) { $dirs.Push($item.FullName); continue }
        $name = $item.FullName.Substring($tree.Length + 1).Replace('\', '/')
        if (-not $expected.ContainsKey($name)) { throw "Unexpected file $name" }
        $file = $expected[$name]
        if ($item.Length -ne $file.size -or (Get-FileHash -LiteralPath $item.FullName -Algorithm SHA256).Hash -ne $file.sha256) {
            throw "Release file changed $name"
        }
        $null = $expected.Remove($name)
    }
}
if ($expected.Count) { throw "Release incomplete ($($expected.Count) missing files)." }
if ([IO.File]::ReadAllText($pointer) -cne $selection) { throw 'Release changed during verification. Launch again.' }
Push-Location -LiteralPath $tree
try {
    & $exe @ServerArguments
    $code = $LASTEXITCODE
} finally {
    Pop-Location
}
exit $code
