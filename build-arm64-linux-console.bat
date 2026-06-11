@echo off
setlocal enabledelayedexpansion

echo ========================================
echo    LAN Scanner - ARM64 Linux Build
echo ========================================
echo.

REM Set Go environment variables
set GOOS=linux
set GOARCH=arm64
set CGO_ENABLED=0

echo Target OS: %GOOS%
echo Target Arch: %GOARCH%
echo CGO Enabled: %CGO_ENABLED%
echo.

REM Clean previous build
if exist lanscan-arm64-linux (
    echo Cleaning previous build...
    del lanscan-arm64-linux
)

REM Start build - exclude main.go which contains systray
echo Starting build...
go build -ldflags "-s -w" -o lanscan-arm64-linux ./main-linux.go

REM Check build result
if %ERRORLEVEL% EQU 0 (
    echo.
    echo ========================================
    echo         BUILD SUCCESSFUL!
    echo ========================================
    echo Output: lanscan-arm64-linux
    
    REM Show file size
    for %%F in (lanscan-arm64-linux) do (
        echo Size: %%~zF bytes
    )
    
    echo.
    echo To run on ARM64 Linux:
    echo   1. Copy lanscan-arm64-linux to target device
    echo   2. chmod +x lanscan-arm64-linux
    echo   3. ./lanscan-arm64-linux
    echo.
    echo Build completed successfully!
) else (
    echo.
    echo ========================================
    echo          BUILD FAILED!
    echo ========================================
    echo Error code: %ERRORLEVEL%
    echo Please check the error messages above.
)

echo.
pause
