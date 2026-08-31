param(
    [string]$WSLAddress = "",
    [string]$ControlAddress = "127.0.0.1",
    [string]$WSLDistribution = "Ubuntu-24.04",
    [string]$VMSBinary = "",
    [int]$VMSPort = 16634,
    [int]$ControlPort = 19003,
    [int]$RTMPPort = 11935,
    [int]$BrowserPort = 39088
)

$ErrorActionPreference = "Stop"

# 启动正式ZLMediaKit VMS，不修改Gin、Vue或数据库。
$deployDir = $PSScriptRoot
if ([string]::IsNullOrWhiteSpace($deployDir)) {
    $deployDir = Split-Path -Parent $MyInvocation.MyCommand.Path
}
$projectDir = Split-Path -Parent $deployDir
if ([string]::IsNullOrWhiteSpace($VMSBinary)) {
    $VMSBinary = Join-Path $projectDir "vms-zlmediakit.exe"
}
if (-not (Test-Path -LiteralPath $VMSBinary)) {
    throw "VMS ZLMediaKit binary does not exist: $VMSBinary"
}

$listener = netstat -ano | Select-String ":$VMSPort\s+.*LISTENING" | Select-Object -First 1
if ($listener) {
    throw "Port $VMSPort is already listening"
}

# systemd 服务本身不会阻止 WSL 在最后一个 Windows 客户端退出后关机。
# 保持一个隐藏的阻塞进程，确保 ZLM 在并行 VMS 整个运行期间持续在线。
$keepAliveArguments = @{
    FilePath = "wsl.exe"
    ArgumentList = @("-d", $WSLDistribution, "--exec", "sleep", "infinity")
    WindowStyle = "Hidden"
    PassThru = $true
}
$wslKeepAlive = Start-Process @keepAliveArguments

if ([string]::IsNullOrWhiteSpace($WSLAddress)) {
    $defaultRoute = Get-NetRoute -AddressFamily IPv4 -DestinationPrefix "0.0.0.0/0" -ErrorAction SilentlyContinue |
        Where-Object { $_.NextHop -ne "0.0.0.0" } |
        Sort-Object RouteMetric, InterfaceMetric |
        Select-Object -First 1
    if ($defaultRoute) {
        $WSLAddress = Get-NetIPAddress -AddressFamily IPv4 -InterfaceIndex $defaultRoute.InterfaceIndex -ErrorAction SilentlyContinue |
            Where-Object { $_.AddressState -eq "Preferred" -and $_.IPAddress -notlike "169.254.*" } |
            Select-Object -ExpandProperty IPAddress -First 1
    }
    if ([string]::IsNullOrWhiteSpace($WSLAddress)) {
        $addresses = (& wsl.exe -d $WSLDistribution -- hostname -I).Trim() -split "\s+"
        $WSLAddress = $addresses | Where-Object { $_ -match "^\d{1,3}(\.\d{1,3}){3}$" } | Select-Object -First 1
    }
}
if ([string]::IsNullOrWhiteSpace($WSLAddress)) {
    Stop-Process -Id $wslKeepAlive.Id -Force -ErrorAction SilentlyContinue
    throw "Unable to resolve the current WSL IPv4 address"
}

& wsl.exe -d $WSLDistribution -u root -- /opt/webmims/live-server1/bin/repair_mirrored_routes
if ($LASTEXITCODE -ne 0) {
    Stop-Process -Id $wslKeepAlive.Id -Force -ErrorAction SilentlyContinue
    throw "Unable to repair WSL mirrored network routes"
}

& wsl.exe -d $WSLDistribution -u root -- /opt/webmims/live-server1/bin/set_public_host $WSLAddress
if ($LASTEXITCODE -ne 0) {
    Stop-Process -Id $wslKeepAlive.Id -Force -ErrorAction SilentlyContinue
    throw "Unable to synchronize live-server1 public media address"
}

$controlReady = $false
for ($attempt = 1; $attempt -le 15; $attempt++) {
    try {
        Invoke-RestMethod -NoProxy -Uri "http://$ControlAddress`:$ControlPort/stat/livestat" -TimeoutSec 2 | Out-Null
        $controlReady = $true
        break
    }
    catch {
        Start-Sleep -Seconds 1
    }
}
if (-not $controlReady) {
    Stop-Process -Id $wslKeepAlive.Id -Force -ErrorAction SilentlyContinue
    throw "live-server1 control endpoint is unavailable: http://$ControlAddress`:$ControlPort"
}

$logDir = Join-Path $projectDir "logs"
New-Item -ItemType Directory -Force -Path $logDir | Out-Null

$env:VMS_SERVER_PORT = "$VMSPort"
$env:VMS_MEDIA_CONTROL_BASE = "http://$ControlAddress`:$ControlPort"
$env:VMS_PAAS_PUSH = "$WSLAddress`:$RTMPPort"
$env:VMS_PAAS_PUSH_LAN = "$WSLAddress`:$RTMPPort"
$env:VMS_PAAS_PULL = "https://127.0.0.1:$BrowserPort"
$env:VMS_PAAS_PULL_LAN = "https://127.0.0.1:$BrowserPort"

try {
    $vmsArguments = @{
        FilePath = $VMSBinary
        WorkingDirectory = $projectDir
        RedirectStandardOutput = (Join-Path $logDir "vms-zlmediakit.stdout.log")
        RedirectStandardError = (Join-Path $logDir "vms-zlmediakit.stderr.log")
        WindowStyle = "Hidden"
        PassThru = $true
    }
    $process = Start-Process @vmsArguments
}
catch {
    Stop-Process -Id $wslKeepAlive.Id -Force -ErrorAction SilentlyContinue
    throw
}

Write-Host "VMS ZLMediaKit backend started"
Write-Host "PID: $($process.Id)"
Write-Host "WSL keep-alive PID: $($wslKeepAlive.Id)"
Write-Host "VMS: http://127.0.0.1:$VMSPort"
Write-Host "Media control: $env:VMS_MEDIA_CONTROL_BASE"
Write-Host "RTMP compatibility output: $env:VMS_PAAS_PUSH"
Write-Host "Browser media: $env:VMS_PAAS_PULL"
