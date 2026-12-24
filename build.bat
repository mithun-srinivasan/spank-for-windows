@echo off
setlocal
title Spank installer
cd /d "%~dp0"

set "VERSION=1.1.0"
set "BUILD_ONLY="
if "%~1"=="" goto :check
if /I "%~1"=="--build-only" set "BUILD_ONLY=1" & goto :check
if /I "%~1"=="--help" goto :usage
if /I "%~1"=="-h" goto :usage
echo Unknown option: %~1
call :usage
exit /b 2

:usage
echo Usage: build.bat [--build-only]
echo.
echo   (no option)    Build spank.exe, install it and create shortcuts
echo   --build-only   Only build spank.exe
echo   -h, --help     Show this help
exit /b 0

:check
where go >nul 2>&1 || (
    echo [ERROR] Go not found. Install it from https://go.dev/dl/
    goto :fail
)

rem A 32-bit GCC earlier on PATH can't build this app, so look for a 64-bit one.
call :find_gcc
if errorlevel 1 (
    echo [ERROR] 64-bit GCC not found. Download MinGW-w64 from
    echo         https://github.com/brechtsanders/winlibs_mingw/releases/latest
    echo         Extract it to C:\mingw64 and run this script again.
    goto :fail
)

echo [*] Building. The first build can take several minutes...
set "CGO_ENABLED=1"
go build -p 2 -ldflags="-s -w -H windowsgui -X main.version=%VERSION%" -o spank.exe .
if errorlevel 1 (
    echo [ERROR] Build failed.
    goto :fail
)
echo [OK] Built %~dp0spank.exe
if defined BUILD_ONLY exit /b 0

set "INSTALL=%LOCALAPPDATA%\Spank"
if not exist "%INSTALL%" mkdir "%INSTALL%"
copy /y spank.exe "%INSTALL%\spank.exe" >nul
if errorlevel 1 (
    echo [ERROR] Could not copy to %INSTALL%. Close Spank if it is running.
    goto :fail
)
echo [OK] Installed to %INSTALL%

rem GetFolderPath finds the real Desktop even when OneDrive has moved it.
powershell -NoProfile -Command "$ErrorActionPreference='Stop'; $sh=New-Object -ComObject WScript.Shell; foreach($d in 'Desktop','Programs'){ $s=$sh.CreateShortcut((Join-Path ([Environment]::GetFolderPath($d)) 'Spank.lnk')); $s.TargetPath=Join-Path $env:INSTALL 'spank.exe'; $s.WorkingDirectory=$env:INSTALL; $s.Description='Slap your laptop, it yells back'; $s.Save() }"
if errorlevel 1 (
    echo [ERROR] Installed, but the shortcuts could not be created.
    goto :fail
)
echo [OK] Shortcuts created on the Desktop and Start menu
echo.
echo Spank is installed. Open it from the Desktop or Start menu.
pause
exit /b 0

:find_gcc
call :is_64bit && exit /b 0
for %%d in (C:\mingw64\bin C:\msys64\ucrt64\bin C:\msys64\mingw64\bin) do (
    if exist "%%d\gcc.exe" (
        set "PATH=%%d;%PATH%"
        exit /b 0
    )
)
exit /b 1

:is_64bit
gcc -dumpmachine 2>nul | findstr /b "x86_64" >nul
exit /b %errorlevel%

:fail
if not defined BUILD_ONLY pause
exit /b 1
