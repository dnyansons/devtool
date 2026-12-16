$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$backendDir = Join-Path $root 'backend'
$frontendDir = Join-Path $root 'frontend'

Write-Host "Starting DnyansonsDesk Salon Backend on http://localhost:8090 ..."
$backend = Start-Process -FilePath 'go' -ArgumentList 'run', './cmd/server' -WorkingDirectory $backendDir -PassThru

Write-Host "Starting DnyansonsDesk Salon Frontend on http://localhost:5174 ..."
$frontend = Start-Process -FilePath 'npm.cmd' -ArgumentList 'run', 'dev' -WorkingDirectory $frontendDir -PassThru

Write-Host ""
Write-Host "DnyansonsDesk is running locally:"
Write-Host "  Frontend (Vite Dev): http://localhost:5174"
Write-Host "  Backend + Built App: http://localhost:8090"
Write-Host ""
Write-Host "Press Enter to stop both servers..."
Read-Host | Out-Null

Stop-Process -Id $backend.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $frontend.Id -Force -ErrorAction SilentlyContinue
