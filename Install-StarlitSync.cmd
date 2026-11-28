@echo off
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Install-StarlitSync.ps1" %*
set "starlit_exit=%errorlevel%"
pause
exit /b %starlit_exit%
