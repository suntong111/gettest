# ONVIF 摄像机本地接口联调手册

## 1. 适用范围

这份文档用于更换摄像机后，在 Windows PowerShell 中独立验证以下现有接口：

```text
GET  /webMims/login       登录并取得token
GET  /webMims/device      查询摄像机UUID和连接配置
POST /webMims/ptz         控制云台移动、停止或点动
GET  /webMims/preset      查询摄像机中真实保存的预置位
POST /webMims/preset      调用真实预置位（GotoPreset）
```

这些接口由 Gin 直接通过 ONVIF 访问摄像机，不经过 VMS、ZLMediaKit 或 RTSP 拉流服务。RTSP 测试只用于确认视频和账号，不代表 ONVIF PTZ 一定可用。

## 2. 联调前必须确认

### 2.1 摄像机设置

在摄像机管理页面确认：

1. 已启用“开放型网络视频接口/ONVIF”；
2. 已创建具有 PTZ 权限的 ONVIF 管理员或操作员；
3. ONVIF 用户名和密码与设备管理页面保存的一致；
4. 摄像机时区选择正确，中国通常为 `(GMT+08:00)`；
5. 摄像机通过 NTP 或“与计算机时间同步”完成校时；
6. 摄像机和运行 Gin 的电脑网络互通；
7. 如果要测试 GotoPreset，必须先在摄像机页面保存至少一个预置位，仅移动云台不会自动创建预置位。

### 2.2 后端设备字段

`s_mims_device` 中至少需要以下真实字段：

| 字段 | 示例 | 说明 |
| --- | --- | --- |
| `uuid` | 设备UUID | 后续所有接口使用，不是IP |
| `protocolType` | `onvif` | 不是 `rtsp` |
| `manufacturer` | `hk` / `dh` | 海康为 `hk`，大华为 `dh` |
| `ip` | `192.168.100.64` | 摄像机管理IP |
| `port` | `80` | ONVIF端口，不一定是RTSP 554端口 |
| `userName` | ONVIF用户名 | 不一定等于摄像机Web用户 |
| `password` | ONVIF密码 | 日志禁止打印 |

当前数据结构只有一组 `userName/password`。如果 RTSP 与 ONVIF 使用不同账号，不能随意覆盖，否则可能导致视频或 PTZ 其中一项失效；这种情况需要单独设计 ONVIF 凭据字段。

## 3. PowerShell 公共变量

打开 PowerShell，先设置：

```powershell
$ginBase = "http://127.0.0.1:8092"
$webCredential = Get-Credential -UserName "admin" -Message "请输入WebMims登录密码"
$webUser = $webCredential.UserName
$webPassword = $webCredential.GetNetworkCredential().Password
$deviceUUID = "替换为摄像机UUID"
```

不要把摄像机密码、WebMims密码或 JWT token 保存到 md、Git、截图和日志中。

## 4. 检查 Gin 是否运行

```powershell
Invoke-RestMethod "$ginBase/health"
```

正常返回：

```json
{"status":"ok"}
```

如果连接失败，先启动当前 Gin 服务；不要继续判断摄像机故障。

## 5. 登录并取得 token

现有前端使用 `GET /webMims/login` 和 HTTP Basic：

```powershell
$pair = [Convert]::ToBase64String(
  [Text.Encoding]::UTF8.GetBytes("${webUser}:${webPassword}")
)

$login = Invoke-RestMethod `
  -Method GET `
  -Headers @{ Authorization = "Basic $pair" } `
  "$ginBase/webMims/login"

$token = $login.token
$headers = @{ token = $token }
$login | Select-Object userId, username, rolename, rightId
```

不要输出 `$token`。测试 PTZ 和预置位的账号需要拥有 `200`、`800`、`810` 中任意一个权限。

## 6. 查询新摄像机 UUID

### 6.1 查询设备列表

```powershell
$devices = Invoke-RestMethod `
  -Method GET `
  -Headers $headers `
  "$ginBase/webMims/device?page=1&pageSize=100"

$devices.deviceInfoList |
  Select-Object uuid, name, ip, port, protocolType, manufacturer, status
```

按新摄像机 IP 筛选：

```powershell
$cameraIP = "替换为新摄像机IP"
$camera = $devices.deviceInfoList |
  Where-Object { $_.ip -eq $cameraIP } |
  Select-Object -First 1

$deviceUUID = $camera.uuid
$camera | Select-Object uuid, name, ip, port, protocolType, manufacturer, status
```

不要把设备列表完整输出到日志，因为为兼容旧前端，当前响应可能包含设备连接凭据。

### 6.2 必须检查的结果

```powershell
if ($null -eq $camera) { throw "数据库中没有该IP对应的设备" }
if ($camera.protocolType -ne "onvif") { throw "设备协议不是onvif" }
if ([string]::IsNullOrWhiteSpace($deviceUUID)) { throw "设备UUID为空" }
```

数据库中的 `status=offline` 不会阻止实时 ONVIF 调用；接口仍会实际连接摄像机，最终以 ONVIF 响应为准。

## 7. 网络和视频辅助检查

### 7.1 检查 ONVIF 端口

```powershell
Test-NetConnection -ComputerName $camera.ip -Port $camera.port
```

重点看：

```text
TcpTestSucceeded : True
```

### 7.2 可选：使用 ffprobe 检查海康 camera1

以下测试会在当前 PowerShell 内存中使用摄像机密码，不要把命令截图或提交到 Git：

```powershell
$cameraCredential = Get-Credential -UserName "admin" -Message "请输入摄像机账号密码"
$cameraUser = $cameraCredential.UserName
$cameraPassword = $cameraCredential.GetNetworkCredential().Password
$rtsp = "rtsp://${cameraUser}:${cameraPassword}@$($camera.ip):554/Streaming/Channels/101"

ffprobe -v error -rtsp_transport tcp `
  -show_entries stream=index,codec_name,codec_type,width,height `
  -of json $rtsp
```

`101` 通常是海康第一通道主码流，`102` 通常是第一通道子码流。RTSP成功只能证明视频凭据和码流正常，不能代替 ONVIF 权限测试。

## 8. 测试云台移动：POST /webMims/ptz

### 8.1 短距离点动（推荐先测）

向右点动一次：

```powershell
$body = @{
  uuid  = $deviceUUID
  cmd   = "right"
  step  = $true
  speed = 2
  stop  = $false
} | ConvertTo-Json

Invoke-RestMethod `
  -Method POST `
  -Headers $headers `
  -ContentType "application/json" `
  -Body $body `
  "$ginBase/webMims/ptz"
```

成功返回：

```json
{}
```

点动会先发送 `ContinuousMove`，约100毫秒后发送 `Stop`，适合首次联调，避免摄像机持续转动。

### 8.2 按下移动和松开停止

按下向左：

```powershell
$moveBody = @{
  uuid  = $deviceUUID
  cmd   = "left"
  step  = $false
  speed = 2
  stop  = $false
} | ConvertTo-Json

Invoke-RestMethod -Method POST -Headers $headers `
  -ContentType "application/json" -Body $moveBody `
  "$ginBase/webMims/ptz"
```

松开停止：

```powershell
$stopBody = @{
  uuid  = $deviceUUID
  cmd   = "left"
  step  = $false
  speed = 2
  stop  = $true
} | ConvertTo-Json

Invoke-RestMethod -Method POST -Headers $headers `
  -ContentType "application/json" -Body $stopBody `
  "$ginBase/webMims/ptz"
```

支持的命令：

```text
up
down
left
right
zoomIn
zoomOut
```

`speed` 只能是1到7。持续移动测试必须执行停止请求，首次测试优先使用 `step=true`。

## 9. 查询预置位：GET /webMims/preset

```powershell
$presetResult = Invoke-RestMethod `
  -Method GET `
  -Headers $headers `
  "$ginBase/webMims/preset?id=$deviceUUID&channel=1"

$presetResult | ConvertTo-Json -Depth 5
```

有预置位时示例：

```json
{
  "total": 1,
  "presetsList": [
    {
      "index": 1,
      "name": "预置位1",
      "posX": 0.1,
      "posY": 0.2,
      "zoom": 1
    }
  ]
}
```

如果返回：

```json
{"total":0,"presetsList":[]}
```

表示 ONVIF 鉴权和 GetPresets 已经成功，但摄像机当前 Profile 没有保存预置位。仅移动云台不会创建预置位，需要先在摄像机管理页面执行“设置/保存预置位”。

## 10. 调用预置位：POST /webMims/preset

必须使用 GET 接口实际返回的 `index`，不要手工猜测：

```powershell
if ($presetResult.total -lt 1) {
  throw "摄像机没有已保存的预置位，不能测试GotoPreset"
}

$target = $presetResult.presetsList | Select-Object -First 1

$presetBody = @{
  channel = 1
  uuid    = $deviceUUID
  cmd     = "move"
  index   = $target.index
  name    = $target.name
} | ConvertTo-Json

Invoke-RestMethod `
  -Method POST `
  -Headers $headers `
  -ContentType "application/json" `
  -Body $presetBody `
  "$ginBase/webMims/preset"
```

成功返回：

```json
{}
```

同时观察摄像机是否实际转到对应位置。后端会重新读取预置位，把前端数字 `index` 映射回摄像机真实 `PresetToken` 后执行 ONVIF `GotoPreset`。

本接口不会创建或修改摄像机预置位。当前前端只使用 `cmd=move`，没有开放 SetPreset 和 RemovePreset。

## 11. curl.exe 示例

PowerShell 中必须写 `curl.exe`，避免调用 PowerShell 自带的 `curl` 别名。

已有 token 和 UUID 后：

```powershell
curl.exe -sS `
  -H "token: $token" `
  "$ginBase/webMims/preset?id=$deviceUUID&channel=1"
```

```powershell
$ptzJson = @{
  uuid = $deviceUUID
  cmd = "right"
  step = $true
  speed = 2
  stop = $false
} | ConvertTo-Json -Compress

curl.exe -sS -X POST `
  -H "token: $token" `
  -H "Content-Type: application/json" `
  --data $ptzJson `
  "$ginBase/webMims/ptz"
```

```powershell
$presetJson = @{
  channel = 1
  uuid = $deviceUUID
  cmd = "move"
  index = 1
  name = "预置位1"
} | ConvertTo-Json -Compress

curl.exe -sS -X POST `
  -H "token: $token" `
  -H "Content-Type: application/json" `
  --data $presetJson `
  "$ginBase/webMims/preset"
```

最后一条命令中的 `index=1` 只是格式示例，实际测试必须替换成 GET 返回的真实 index。

## 12. 常见错误判断

| HTTP | 常见响应 | 优先检查 |
| --- | --- | --- |
| 400 | 参数不合法 | UUID、cmd、speed、channel、index和JSON格式 |
| 403 | 无权执行此操作 | 登录角色是否包含200/800/810 |
| 404 | 设备不存在 | UUID是否来自当前数据库 |
| 404 | 预置位不存在 | 是否先保存预置位、index是否来自最新GET结果 |
| 409 | 未配置ONVIF协议 | `protocolType`是否为`onvif` |
| 418 | 登录状态失效 | 重新调用login取得token |
| 422 | ONVIF连接信息不完整 | IP、端口、用户名和密码 |
| 502 | ONVIF读取或控制失败 | ONVIF用户权限、摄像机时间、服务端口、Profile/PTZ能力 |
| 504 | ONVIF请求超时 | 网络、防火墙、错误IP或端口 |

### 502 的排查顺序

1. `Test-NetConnection` 检查 ONVIF 端口；
2. 摄像机与电脑校时，建议误差小于30秒；
3. 确认 ONVIF 用户不是只读“视频用户”，PTZ需要管理员或操作员权限；
4. 确认设备表保存的是 ONVIF 凭据；
5. 先调用 GET preset；
6. 查看后端 zap 日志区分 Profile、GetPresets、GotoPreset 或超时错误；
7. 不要通过返回假 `{}` 绕过硬件失败。

## 13. 查看 zap 日志

如果使用当前测试构建启动服务：

```powershell
Get-Content "D:\Go\workspace\gin\.cache\preset-move-server.stderr.log" -Tail 100 |
  Select-String "ptz|preset"
```

关键成功日志：

```text
ptz control succeeded
preset list succeeded
preset move succeeded
```

关键失败日志：

```text
ptz control failed
preset list failed
preset move failed
```

日志中不应出现摄像机密码、JWT、完整 SOAP 请求或真实 PresetToken。

## 14. 推荐完整测试顺序

```text
1. GET /health
2. GET /webMims/login
3. GET /webMims/device
4. 核对UUID、ONVIF协议、IP和端口
5. Test-NetConnection
6. POST /webMims/ptz，使用step=true
7. GET /webMims/preset
8. 如果total=0，在摄像机页面保存预置位
9. 再次GET /webMims/preset
10. POST /webMims/preset
11. 观察摄像机实际动作
12. 检查zap成功日志
```

每换一台摄像机都按上述顺序测试，不要直接从 GotoPreset 开始，这样能快速区分数据库、网络、鉴权、PTZ能力和预置位数据问题。
