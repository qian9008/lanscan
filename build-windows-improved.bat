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

REM Check if lanscan.exe is running and kill it
echo Checking for running lanscan processes...
tasklist | findstr lanscan.exe >nul
if %ERRORLEVEL% EQU 0 (
    echo Stopping running lanscan.exe process...
    taskkill /f /im lanscan.exe >nul 2>&1
    timeout /t 2 /nobreak >nul
)

REM Clean previous build file
if exist %OUTPUT_FILE% (
    echo Cleaning previous build...
    del %OUTPUT_FILE% >nul 2>&1
)

REM Move test files to avoid main function conflicts
if exist test_route.go (
    echo Moving test files to test directory...
    if not exist test mkdir test
    move test_route.go test\ >nul 2>&1
)

if exist test_stability.go (
    if not exist test mkdir test
    move test_stability.go test\ >nul 2>&1
)

REM Build Windows version
echo Building...
go build -ldflags "-s -w" -o %OUTPUT_FILE%

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ========================================
    echo          Build Successful!
    echo ========================================
    echo Output: %OUTPUT_FILE%
    echo Platform: Windows %GOARCH%
    echo Size: 
    dir %OUTPUT_FILE% | findstr %OUTPUT_FILE%
    echo.
    echo You can now run: %OUTPUT_FILE%
) else (
    echo.
    echo ========================================
    echo          Build Failed!
    echo ========================================
    echo Please check the error messages above.
    echo.
    echo Common issues:
    echo - Multiple main functions (move test files to test directory)
    echo - lanscan.exe is currently running
    echo - Missing dependencies (run: go mod tidy)
    exit /b 1
)

echo.
pause
