@echo off
echo Building GUI version...
go build -ldflags "-H=windowsgui" -o lanscan-gui.exe .
echo Build complete: lanscan-gui.exe
