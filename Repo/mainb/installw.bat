@echo off
setlocal enabledelayedexpansion
title freecode installer

echo [freecode] before you run this: see Repo\mainb\warning.md
echo.

set "DEST=%LOCALAPPDATA%\Freecode"
set "WORK=%TEMP%\freecode-install-%RANDOM%"

where git >nul 2>nul
if errorlevel 1 (
    echo [freecode] git not found. Install Git for Windows first: https://git-scm.com/download/win
    exit /b 1
)

where go >nul 2>nul
if errorlevel 1 (
    echo [freecode] Go not found. Install it first: https://go.dev/dl/
    echo             ^(or: winget install GoLang.Go^)
    exit /b 1
)

echo [freecode] fetching freecode...
mkdir "%WORK%" >nul 2>nul
git clone --depth 1 https://github.com/DrTechies/FreeCode "%WORK%\src" >nul 2>nul
if errorlevel 1 (
    echo [freecode] clone failed.
    exit /b 1
)
cd /d "%WORK%\src\Repo"

echo [freecode] building...
go build -o freecode.exe .
if errorlevel 1 (
    echo [freecode] build failed.
    exit /b 1
)

echo [freecode] installing to %DEST%...
mkdir "%DEST%" >nul 2>nul
mkdir "%DEST%\agent" >nul 2>nul
mkdir "%DEST%\dist" >nul 2>nul
copy /y freecode.exe "%DEST%\freecode.exe" >nul
xcopy /y /e /i agent "%DEST%\agent" >nul
copy /y Scripts\voice.py "%DEST%\voice.py" >nul
copy /y Scripts\dist\menu.js "%DEST%\dist\menu.js" >nul

echo [freecode] adding %DEST% to your user PATH...
setx PATH "%PATH%;%DEST%" >nul

echo.
where bash >nul 2>nul
if errorlevel 1 (
    echo [freecode] IMPORTANT: freecode uses raw-mode terminal handling ^(stty^)
    echo             that plain cmd.exe / PowerShell cannot provide. It is
    echo             installed, but you need Git Bash, MSYS2, or WSL to run it.
    echo             Open one of those, start a NEW terminal, and type: freecode
) else (
    echo [freecode] installed. Open a NEW terminal ^(Git Bash recommended^) and type: freecode
)

cd /d "%TEMP%"
rmdir /s /q "%WORK%" >nul 2>nul
