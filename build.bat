@echo off
cd /d "%~dp0src"
go build -trimpath -ldflags "-s -w" -o ..\ApexConfig.exe . || (pause & exit /b 1)
echo Built ApexConfig.exe
pause
