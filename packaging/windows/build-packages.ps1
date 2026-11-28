param([string]$Version = '', [string]$Arch = 'amd64')
$ErrorActionPreference = 'Stop'
if (-not $Version) {
  $git = Get-Command git -ErrorAction SilentlyContinue
  if ($git) {
    try {
      $Version = (& $git.Source describe --tags --exact-match 2>$null) -replace '^v',''
    } catch {
      $Version = ''
    }
  }
  if (-not $Version) {
    $sha = if ($env:GITHUB_SHA) { $env:GITHUB_SHA.Substring(0, [Math]::Min(12, $env:GITHUB_SHA.Length)) } else { 'local' }
    $Version = "0.0.0-dev.$sha"
  }
}
$ext = if ($Arch -eq 'arm64') { 'arm64' } else { 'amd64' }
$installerVersion = if ($Version -match '^\d+\.\d+\.\d+$') { $Version } else { '0.0.0' }
New-Item -ItemType Directory -Force dist, work | Out-Null
$env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = $ext
go build -trimpath -ldflags "-s -w -X main.version=v$Version" -o dist/feishu-shell-bridge.exe .
Compress-Archive -Path dist/feishu-shell-bridge.exe,config.example.yaml -DestinationPath "dist/Feishu-Shell-Bridge-$Version-windows-$ext-portable.zip" -Force
if (Get-Command iscc -ErrorAction SilentlyContinue) { iscc "/DMyAppVersion=$Version" packaging/windows/feishu-shell-bridge.iss }
if (Get-Command wix -ErrorAction SilentlyContinue) { wix build packaging/windows/feishu-shell-bridge.wxs -d Version=$installerVersion -o "dist/Feishu-Shell-Bridge-$Version-windows-$ext.msi" }
