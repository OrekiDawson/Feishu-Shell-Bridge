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
$buildNumber = if ($env:GITHUB_RUN_NUMBER -and $env:GITHUB_RUN_NUMBER -match '^\d+$') {
  [int]$env:GITHUB_RUN_NUMBER
} else {
  [int][DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
}
$msiBuild = ($buildNumber % 65535) + 1
if ($Version -match '^(\d+)\.(\d+)\.(\d+)$') {
  $installerVersion = $Version
} elseif ($Version -match '^(\d+)\.(\d+)\.(\d+)') {
  $installerVersion = "$($Matches[1]).$($Matches[2]).$($Matches[3])"
} else {
  $installerVersion = "0.0.$msiBuild"
}
New-Item -ItemType Directory -Force dist, work | Out-Null
$env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = $ext
go build -trimpath -ldflags "-s -w -X main.version=v$Version" -o dist/feishu-shell-bridge.exe .
Compress-Archive -Path dist/feishu-shell-bridge.exe,config.example.yaml -DestinationPath "dist/Feishu-Shell-Bridge-$Version-windows-$ext-portable.zip" -Force
$iscc = Get-Command iscc -ErrorAction SilentlyContinue
if (-not $iscc) { throw 'Inno Setup compiler (iscc) is required to build the Windows EXE installer.' }
$env:FSB_VERSION = $Version
$env:FSB_ARCH = $ext
iscc packaging/windows/feishu-shell-bridge.iss
if ($LASTEXITCODE -ne 0) { throw "iscc failed with exit code $LASTEXITCODE" }
$setupPath = Join-Path (Get-Location) "dist/Feishu-Shell-Bridge-Setup-$ext.exe"
if (-not (Test-Path -LiteralPath $setupPath -PathType Leaf)) { throw "Inno Setup did not produce $setupPath" }

$wix = Get-Command wix -ErrorAction SilentlyContinue
if (-not $wix) { throw 'WiX compiler (wix) is required to build the Windows MSI installer.' }
$msiPath = "dist/Feishu-Shell-Bridge-$Version-windows-$ext.msi"
wix build packaging/windows/feishu-shell-bridge.wxs -d "Version=$installerVersion" -o $msiPath
if ($LASTEXITCODE -ne 0) { throw "wix build failed with exit code $LASTEXITCODE" }
if (-not (Test-Path -LiteralPath $msiPath -PathType Leaf)) { throw "WiX did not produce $msiPath" }
