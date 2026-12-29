$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")
wails build -platform windows/amd64 -nsis -clean
if ($LASTEXITCODE -ne 0) { throw "Windows packaging failed." }
