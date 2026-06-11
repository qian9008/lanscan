@echo off
echo ========================================
echo    LAN Scanner Windows Build Script
echo ========================================
echo.

REM Set build parameters
set GOOS=windows
set GOARCH=amd64
set OUTPUT_FILE=lanscan.exe

echo Building for Windows AMD64...
echo.

REM Clean previous build file
if exist %OUTPUT_FILE% (
    echo Cleaning previous build...
    del %OUTPUT_FILE%
)

REM Build Windows version
go build -ldflags "-s -w" -o %OUTPUT_FILE%

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ========================================
    echo          Build Successful!
    echo ========================================
    echo Output: %OUTPUT_FILE%
    echo Platform: Windows %GOARCH%
    echo.
    echo You can now run: %OUTPUT_FILE%
) else (
    echo.
    echo ========================================
    echo          Build Failed!
    echo ========================================
    echo Please check the error messages above.
    exit /b 1
)

echo.
pause
