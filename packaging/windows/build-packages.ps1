param([string]$Version = '', [string]$Arch = 'amd64')
$ErrorActionPreference = 'Stop'
# Match scripts/version.sh precedence; CI also passes its resolved version explicitly.
if (-not $Version -and $env:VERSION) {
  $Version = $env:VERSION
}
if (-not $Version -and $env:GITHUB_REF_TYPE -eq 'tag' -and $env:GITHUB_REF_NAME) {
  $Version = $env:GITHUB_REF_NAME
}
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
$Version = $Version -creplace '^v',''
if ($Arch -notin @('amd64', 'arm64')) { throw "Unsupported Windows architecture: $Arch" }
$ext = $Arch
$wixArch = if ($Arch -eq 'amd64') { 'x64' } else { 'arm64' }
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
if ($LASTEXITCODE -ne 0) { throw "Go build failed: $LASTEXITCODE" }
# Verify the payload PE machine type, independent of the installer filename.
$bytes = [IO.File]::ReadAllBytes((Join-Path (Get-Location) 'dist/feishu-shell-bridge.exe'))
$offset = [BitConverter]::ToInt32($bytes, 0x3c)
$machine = [BitConverter]::ToUInt16($bytes, $offset + 4)
$expectedMachine = if ($ext -eq 'arm64') { 0xaa64 } else { 0x8664 }
if ($machine -ne $expectedMachine) { throw "PE machine mismatch: $machine" }
Compress-Archive -Path dist/feishu-shell-bridge.exe,config.example.yaml -DestinationPath "dist/feishu-shell-bridge-$Version-windows-$ext-portable-unsigned.zip" -Force
$iscc = Get-Command iscc -ErrorAction SilentlyContinue
if (-not $iscc) { throw 'Inno Setup compiler (iscc) is required to build the Windows EXE installer.' }
$env:FSB_VERSION = $Version
$env:FSB_ARCH = $ext
iscc packaging/windows/feishu-shell-bridge.iss
if ($LASTEXITCODE -ne 0) { throw "iscc failed with exit code $LASTEXITCODE" }
$setupPath = Join-Path (Get-Location) "dist/feishu-shell-bridge-$Version-windows-$ext-setup-unsigned.exe"
if (-not (Test-Path -LiteralPath $setupPath -PathType Leaf)) { throw "Inno Setup did not produce $setupPath" }

$wix = Get-Command wix -ErrorAction SilentlyContinue
if (-not $wix) { throw 'WiX compiler (wix) is required to build the Windows MSI installer.' }
$msiPath = "dist/feishu-shell-bridge-$Version-windows-$ext-unsigned.msi"
wix build packaging/windows/feishu-shell-bridge.wxs -arch $wixArch -d "Version=$installerVersion" -o $msiPath
if ($LASTEXITCODE -ne 0) { throw "wix build failed with exit code $LASTEXITCODE" }
if (-not (Test-Path -LiteralPath $msiPath -PathType Leaf)) { throw "WiX did not produce $msiPath" }
