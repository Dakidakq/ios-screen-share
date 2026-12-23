# Builds dist\iOSScreenShare.exe (no console window).
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

function Assert-Success($step) { if ($LASTEXITCODE -ne 0) { throw "$step failed" } }

go vet ./...
Assert-Success 'go vet'
go test ./...
Assert-Success 'go test'

# go build embeds web\ without parsing it, so check the scripts here.
if (Get-Command node -ErrorAction SilentlyContinue) {
    foreach ($f in Get-ChildItem web\static\*.js) {
        Get-Content -Raw $f | node --input-type=module --check -
        Assert-Success $f.Name
    }
} else {
    Write-Warning 'Node.js not found: web\static\*.js were not checked for syntax errors.'
}

go build -trimpath -ldflags "-H windowsgui -s -w" -o dist\iOSScreenShare.exe .
Assert-Success 'go build'
Write-Host "Built dist\iOSScreenShare.exe"
