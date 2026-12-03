@echo off
setlocal
cd /d "%~dp0"
echo OpenCMMC Universal Compliance Concierge.
echo No cloud, subscription, telemetry, CMMC certification or SPRS submission.
echo Keep this window running. Open the private local URL printed below.
".\opencmmc.exe" cmmc ui --data-dir ".\private-assessment" --port 8765 --open-browser --concierge
if errorlevel 1 (
  echo UI could not start. Check if another program is using port 8765.
  pause
  exit /b 1
)
