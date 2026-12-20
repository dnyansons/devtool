$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$backendDir = Join-Path $root 'backend'
$frontendDir = Join-Path $root 'frontend'

Write-Host "Starting KReport Backend on http://localhost:8091 ..."
$backend = Start-Process -FilePath 'go' -ArgumentList 'run', './cmd/server' -WorkingDirectory $backendDir -PassThru

Write-Host "Starting KReport Frontend on http://localhost:5175 ..."
$frontend = Start-Process -FilePath 'npm.cmd' -ArgumentList 'run', 'dev' -WorkingDirectory $frontendDir -PassThru

Write-Host ""
Write-Host "KReport is running locally:"
Write-Host "  Frontend (Vite Dev): http://localhost:5175"
Write-Host "  Backend + Built App: http://localhost:8091"
Write-Host ""
Write-Host "Press Enter to stop both servers..."
Read-Host | Out-Null

Stop-Process -Id $backend.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $frontend.Id -Force -ErrorAction SilentlyContinue
