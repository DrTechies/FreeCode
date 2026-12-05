@echo off
setlocal EnableExtensions
title FreeCode for Windows installer

echo.
echo  FreeCode - Windows installer
echo  =============================
echo.

where curl.exe >nul 2>nul
if errorlevel 1 (
    echo [freecode] ERROR: curl.exe was not found.
    echo Install Windows updates or use a supported Windows 10/11 system.
    pause
    exit /b 1
)

set "INSTALLER=%TEMP%\freecode-install-%RANDOM%-%RANDOM%.ps1"
echo [freecode] Downloading the latest installer...
curl.exe --fail --location --silent --show-error "https://raw.githubusercontent.com/DrTechies/FreeCode/main/Repo/install.ps1" --output "%INSTALLER%"
if errorlevel 1 (
    echo [freecode] ERROR: Could not download install.ps1.
    del "%INSTALLER%" >nul 2>nul
    pause
    exit /b 1
)

echo.
echo [freecode] Starting PowerShell installer...
powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%INSTALLER%"
set "RESULT=%ERRORLEVEL%"
del "%INSTALLER%" >nul 2>nul

if not "%RESULT%"=="0" (
    echo.
    echo [freecode] Installation failed with exit code %RESULT%.
    pause
    exit /b %RESULT%
)

echo.
echo [freecode] Installation completed.
echo [freecode] Close this window, open a NEW terminal, and run: freecode
echo.
pause
exit /b 0
