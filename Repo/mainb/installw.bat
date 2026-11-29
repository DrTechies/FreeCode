@echo off
setlocal
title FreeCode installer

echo installing requirements for freecode...
set "INSTALLER=%TEMP%\freecode-install-%RANDOM%-%RANDOM%.ps1"

where curl.exe >nul 2>nul
if errorlevel 1 (
  echo [freecode] curl.exe is required. It is included with supported Windows 10/11 versions.
  exit /b 1
)

curl.exe -fL "https://raw.githubusercontent.com/DrTechies/FreeCode/main/Repo/install.ps1" -o "%INSTALLER%"
if errorlevel 1 (
  echo [freecode] Could not download the installer.
  del "%INSTALLER%" >nul 2>nul
  exit /b 1
)

powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%INSTALLER%"
set "RESULT=%ERRORLEVEL%"
del "%INSTALLER%" >nul 2>nul
if not "%RESULT%"=="0" (
  echo.
  echo [freecode] Installation failed.
  exit /b %RESULT%
)
echo.
echo [freecode] Done. Open a new terminal and run: freecode
