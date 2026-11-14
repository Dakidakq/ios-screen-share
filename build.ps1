# Builds dist\iOSScreenShare.exe (no console window).
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
go vet ./...
go build -trimpath -ldflags "-H windowsgui -s -w" -o dist\iOSScreenShare.exe .
Write-Host "Built dist\iOSScreenShare.exe"
