@echo off
setlocal EnableExtensions
title FreeCode installer

echo.
echo [freecode] Starting the Windows installer...
echo.

where powershell.exe >nul 2>nul
if errorlevel 1 (
    echo [freecode] ERROR: Windows PowerShell was not found.
    pause
    exit /b 1
)

powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1"
set "RESULT=%ERRORLEVEL%"
if not "%RESULT%"=="0" (
    echo.
    echo [freecode] Installation failed with exit code %RESULT%.
    pause
    exit /b %RESULT%
)

echo.
echo [freecode] Installation completed.
echo Open a NEW CMD or PowerShell window and run: freecode
echo.
pause
exit /b 0
