param(
    [string]$WSLAddress = "",
    [string]$FFmpegPath = "D:\App\ffmpeg-7.1.1-essentials_build\bin\ffmpeg.exe",
    [int]$VMSPort = 16634
)

$ErrorActionPreference = "Stop"

# 本脚本只负责启动VMS并把媒体地址切到复现版live-server，不修改数据库或前端。
$projectDir = Split-Path -Parent $PSScriptRoot
$vmsBinary = Join-Path $projectDir "vms-reproduced-next.exe"
$logDir = Join-Path $projectDir "logs"

if (-not (Test-Path -LiteralPath $vmsBinary)) {
    throw "VMS binary does not exist: $vmsBinary"
}
if (-not (Test-Path -LiteralPath $FFmpegPath)) {
    throw "FFmpeg binary does not exist: $FFmpegPath"
}

# 未手动指定时读取当前WSL IPv4；WSL重启后地址可能变化，因此不能长期写死旧IP。
if ([string]::IsNullOrWhiteSpace($WSLAddress)) {
    $addresses = (& wsl.exe -e sh -lc "hostname -I").Trim() -split "\s+"
    $WSLAddress = $addresses | Where-Object { $_ -match "^\d{1,3}(\.\d{1,3}){3}$" } | Select-Object -First 1
}
if ([string]::IsNullOrWhiteSpace($WSLAddress)) {
    throw "Unable to resolve the current WSL IPv4 address"
}

# 拒绝覆盖已经监听的VMS，避免强行中断正在播放的流。
$listener = netstat -ano | Select-String ":$VMSPort\s+.*LISTENING" | Select-Object -First 1
if ($listener) {
    throw "Port $VMSPort is already listening. Stop the existing VMS after closing active streams, then run this script again."
}

New-Item -ItemType Directory -Force -Path $logDir | Out-Null

$env:VMS_SERVER_PORT = "$VMSPort"
$env:VMS_CODEC_BINARY = $FFmpegPath
$env:VMS_PAAS_PUSH = "$WSLAddress`:11000"
$env:VMS_PAAS_PUSH_LAN = "$WSLAddress`:11000"
$env:VMS_PAAS_PULL = "https://127.0.0.1:29088"
$env:VMS_PAAS_PULL_LAN = "https://127.0.0.1:29088"
$env:VMS_PAAS_STAT = "http://$WSLAddress`:11003/stat/livestat"

# 隐藏窗口启动，stdout/stderr单独落盘，业务zap仍写入VMS自己的日志文件。
$process = Start-Process `
    -FilePath $vmsBinary `
    -WorkingDirectory $projectDir `
    -RedirectStandardOutput (Join-Path $logDir "vms-reproduced-live.stdout.log") `
    -RedirectStandardError (Join-Path $logDir "vms-reproduced-live.stderr.log") `
    -WindowStyle Hidden `
    -PassThru

Write-Host "VMS started successfully"
Write-Host "PID: $($process.Id)"
Write-Host "VMS: http://127.0.0.1:$VMSPort"
Write-Host "RTMP push: $env:VMS_PAAS_PUSH"
Write-Host "Publisher stat: $env:VMS_PAAS_STAT"
Write-Host "Browser media: $env:VMS_PAAS_PULL"
