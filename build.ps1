$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '..')
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    New-Item -ItemType Directory -Force dist | Out-Null
    go build -trimpath -ldflags='-s -w -H windowsgui' -o dist/Intersoft-Universal-Flash-ID.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed' }
    Get-FileHash dist/Intersoft-Universal-Flash-ID.exe -Algorithm SHA256
} finally { Pop-Location }
