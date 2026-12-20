param(
  [string]$GoArch = 'amd64'
)

$ErrorActionPreference = 'Stop'
$deployDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$kreportDir = Split-Path -Parent $deployDir
$frontendDir = Join-Path $kreportDir 'frontend'
$backendDir = Join-Path $kreportDir 'backend'
$outDir = Join-Path $deployDir 'build'

if (Test-Path $outDir) {
  Remove-Item -Path $outDir -Recurse -Force
}
New-Item -ItemType Directory -Path (Join-Path $outDir 'frontend') -Force | Out-Null

Write-Host "1. Building KReport React frontend..."
Push-Location $frontendDir
try {
  npm.cmd run build
  Copy-Item -Path (Join-Path $frontendDir 'dist') -Destination (Join-Path $outDir 'frontend\dist') -Recurse -Force
} finally {
  Pop-Location
}

Write-Host "2. Running Go unit/router tests..."
Push-Location $backendDir
try {
  go test -count=1 ./...
  Write-Host "3. Cross-compiling pure-Go static Linux binary ($GoArch)..."
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'linux'
  $env:GOARCH = $GoArch
  $binPath = Join-Path $outDir 'kreport-server'
  go build -ldflags="-s -w" -o $binPath ./cmd/server
} finally {
  Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
  Remove-Item Env:GOOS -ErrorAction SilentlyContinue
  Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
  Pop-Location
}

Write-Host ""
Write-Host "Linux production bundle ready in: $outDir"
Write-Host "  - Binary: $outDir\kreport-server"
Write-Host "  - Static UI: $outDir\frontend\dist"
