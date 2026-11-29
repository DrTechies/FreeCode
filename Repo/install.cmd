@echo off
setlocal
powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1"
if errorlevel 1 (
  echo.
  echo FreeCode installation failed.
  pause
  exit /b 1
)
echo.
echo Open a new terminal and run: freecode
pause
