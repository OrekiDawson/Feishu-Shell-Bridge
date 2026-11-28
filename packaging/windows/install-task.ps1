$ErrorActionPreference = 'Stop'
$dir = Split-Path -Parent $MyInvocation.MyCommand.Path
$exe = Join-Path $dir '..\..\feishu-shell-bridge.exe'
$cfg = Join-Path $env:USERPROFILE '.config\feishu-shell-bridge\config.yaml'
New-Item -ItemType Directory -Force (Split-Path $cfg) | Out-Null
$action = New-ScheduledTaskAction -Execute $exe -WorkingDirectory (Split-Path $exe) -Argument ""
$trigger = New-ScheduledTaskTrigger -AtLogOn
Register-ScheduledTask -TaskName 'Feishu Shell Bridge' -Action $action -Trigger $trigger -Description 'User-level Feishu Shell Bridge' -Force
