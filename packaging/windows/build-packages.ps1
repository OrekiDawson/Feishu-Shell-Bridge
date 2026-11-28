param([string]$Version = '0.1.0', [string]$Arch = 'amd64')
$ErrorActionPreference = 'Stop'
$ext = if ($Arch -eq 'arm64') { 'arm64' } else { 'amd64' }
New-Item -ItemType Directory -Force dist, work | Out-Null
$env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = $ext
go build -trimpath -ldflags "-s -w -X main.version=v$Version" -o dist/feishu-shell-bridge.exe .
Compress-Archive -Path dist/feishu-shell-bridge.exe,config.example.yaml -DestinationPath "dist/Feishu-Shell-Bridge-$Version-windows-$ext-portable.zip" -Force
if (Get-Command iscc -ErrorAction SilentlyContinue) { iscc packaging/windows/feishu-shell-bridge.iss }
if (Get-Command wix -ErrorAction SilentlyContinue) { wix build packaging/windows/feishu-shell-bridge.wxs -o "dist/Feishu-Shell-Bridge-$Version-windows-$ext.msi" }
