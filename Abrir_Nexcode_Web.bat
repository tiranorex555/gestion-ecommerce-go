@echo off
cd /d "%~dp0"
start "Nexcode API" cmd /k go run ./cmd/api
start "Nexcode Web" cmd /k go run ./cmd/web
timeout /t 5 /nobreak >nul
start "" http://127.0.0.1:8081
