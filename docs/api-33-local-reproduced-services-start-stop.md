# API 33：本地前端、Gin、VMS、VDM、Live 复现服务链路与启停手册

核对日期：2026-08-27（Asia/Shanghai）

## 1. 结论：不是所有服务都部署在 Ubuntu

当前实际运行方式如下：

| 组件 | 是否复现版 | 当前运行位置 | 当前程序/安装目录 | 端口 | 前端是否直接请求 |
| --- | --- | --- | --- | --- | --- |
| Vue 前端 | 当前本地源码 | Windows | `D:\Go\workspace\gin\webconfigurationproject-main` | 8080 | 浏览器入口 |
| WebMims Gin | 当前复现后持续开发的 Gin（含 API34） | Windows | `D:\Go\workspace\gin\.cache\webmims-server-api34-final.exe` | 8092 | 是，`/webMims/*` 和 `/ws` |
| VDM | 复现版 | Ubuntu-24.04/WSL | `/opt/webmims/vdm-server-reproduced` | 16662 | 是，`/vdm/*` 和对讲 `/ws` |
| VMS | 复现版 | Windows | `D:\Go\workspace\gin\vms-server\vms-reproduced-next.exe` | 16634 | 否，由 Gin 调用 |
| Live | 复现版 | Ubuntu-24.04/WSL | `/opt/webmims/live-server-reproduced` | 11000～11003 | 否，由 VMS 推流、轮询，浏览器经 Nginx 读取 |
| Nginx媒体出口 | 系统软件及复现版代理配置 | Ubuntu-24.04/WSL | `/etc/nginx/sites-enabled/webmims-media-reproduced.conf` | 29088 | 是，播放地址指向它 |

所以“VMS、VDM、Live 都是本地 Gin 开发后放入 Ubuntu”这个说法不准确：

- 它们是几个独立 Go 项目，不是主 Gin 内的三个模块；
- VDM、Live 已部署到 Ubuntu；
- VMS 当前仍是 Windows 可执行文件，没有放进 Ubuntu；
- 主 WebMims Gin 当前也在 Windows，没有安装为 Ubuntu systemd 服务；
- 前端不直接请求 VMS HTTP 端口和 Live 管理端口。

## 2. 当前前端真实请求链路

### 2.1 普通 WebMims 接口

`webconfigurationproject-main/vue.config.js` 当前配置：

```text
浏览器 localhost:8080/webMims/*
  -> Vue开发代理 http://127.0.0.1:8092/webMims/*
  -> Windows Gin复现开发版
```

当前8092进程已核对：

```text
PID 18592
D:\Go\workspace\gin\.cache\webmims-server-api34-final.exe
GET /health -> 200 {"status":"ok"}
```

### 2.2 VDM语音接口和PCM WebSocket

开发环境当前链路：

```text
HTTP  localhost:8080/vdm/*
  -> Vue代理 http://127.0.0.1:16662/vdm/*
  -> WSL端口转发
  -> Ubuntu复现版 VDM

PCM WebSocket ws://127.0.0.1:16662/ws
  -> WSL端口转发
  -> Ubuntu复现版 VDM
```

已核对：

- Ubuntu进程是 `/opt/webmims/vdm-server-reproduced/bin/vdm-server`；
- systemd单元是 `webmims-vdm-reproduced.service`，状态 active/enabled；
- `GET http://127.0.0.1:16662/vdm/voicefile` 返回HTTP 200；
- 无有效参数请求 `/vdm/playvoice` 返回复现版稳定错误 JSON，而不是404；
- 未先建立对讲会话直接连接 `/ws` 返回409，说明请求已到达复现版，但不代表硬件对讲会话已经建立。

生产构建下对讲 WebSocket 使用同站点 `/voice/ws`，需要部署环境的 Nginx 再代理到 VDM 16662。

### 2.3 视频播放的 VMS 和 Live 链路

前端不会直接请求 `/vms/video`。真实调用过程是：

```text
浏览器 POST localhost:8080/webMims/video
  -> Windows Gin :8092
  -> 查询 s_mims_device.vmsUrl
  -> Windows复现版 VMS :16634 /vms/video
  -> FFmpeg读取摄像机RTSP
  -> Ubuntu复现版 Live :11000 RTMP
  -> Live :11001 HTTP-FLV / :11002 HLS / :11003状态
  -> Ubuntu Nginx :29088 HTTPS
  -> 浏览器按Gin返回的httpFlv/hls地址播放
```

当前VMS身份已核对：

```text
PID 26640
D:\Go\workspace\gin\vms-server\vms-reproduced-next.exe
GET /vms/status + X-Subject-Saas:webMims -> HTTP 200
```

当前Live身份已核对：

```text
/opt/webmims/live-server-reproduced/bin/live-server
webmims-live-reproduced.service = active/enabled
11000、11001、11002、11003均监听
GET http://127.0.0.1:11003/stat/livestat -> HTTP 200
GET https://127.0.0.1:29088/stat/livestat -> HTTP 200
```

当前没有活动流，因此Live和VMS状态列表为空。这是真实空状态，不是模拟成功。

### 2.4 并非所有设备都使用复现VMS

当前数据库有12台设备：

| `s_mims_device.vmsUrl` | 设备数 | 当前含义 |
| --- | ---: | --- |
| `127.0.0.1:16634` | 2 | 使用Windows复现VMS |
| `127.0.0.1:6633` | 10 | 仍指向旧VMS地址；6633当前没有在本手册中确认是复现服务 |

已绑定16634的两台设备是：

- `haikang`，IP `192.168.100.120`；
- `173-2`，IP `192.168.100.64`。

因此只能确认这两台的 `/webMims/video` 会进入复现VMS。其余设备必须在设备管理页面明确选择 `127.0.0.1:16634` 并保存后，才会进入复现链路。本次只审计，没有批量修改数据库。

### 2.5 另一个普通业务WebSocket仍不是本地复现版

`src/utils/socket.ts` 在开发环境仍连接：

```text
ws://192.168.1.186:81/ws
```

它用于报警和采煤机位置JSON消息，不是VDM PCM WebSocket，也不是当前本地Gin `/ws`。当前Gin尚未实现普通业务 `/ws`，所以不能说前端所有Socket都已切到本地复现服务。

## 3. 推荐启动顺序

完整视频和语音环境建议按以下顺序启动：

1. 启动WSL/Ubuntu；
2. 启动Live复现服务；
3. 启动Ubuntu Nginx媒体出口；
4. 启动VDM复现服务；
5. 启动Windows VMS复现服务；
6. 启动Windows WebMims Gin；
7. 启动Windows Vue前端。

原因是VMS启动脚本需要读取当前WSL IP，并把推流和状态地址指向Live 11000/11003。WSL重启后地址可能变化，VMS必须使用启动脚本重新启动，不能直接双击EXE。

## 4. Live复现服务：Ubuntu启动、停止和检查

安装目录：

```text
/opt/webmims/live-server-reproduced
```

关键文件：

```text
/opt/webmims/live-server-reproduced/bin/live-server
/opt/webmims/live-server-reproduced/config/server.conf
/etc/systemd/system/webmims-live-reproduced.service
```

在Ubuntu内部执行：

```bash
sudo systemctl start webmims-live-reproduced.service
sudo systemctl stop webmims-live-reproduced.service
sudo systemctl restart webmims-live-reproduced.service
sudo systemctl status webmims-live-reproduced.service --no-pager
sudo journalctl -u webmims-live-reproduced.service -n 100 --no-pager
```

从Windows执行等价命令：

```powershell
wsl.exe -d Ubuntu-24.04 -u root -- systemctl start webmims-live-reproduced.service
wsl.exe -d Ubuntu-24.04 -u root -- systemctl stop webmims-live-reproduced.service
wsl.exe -d Ubuntu-24.04 -u root -- systemctl restart webmims-live-reproduced.service
wsl.exe -d Ubuntu-24.04 -u root -- systemctl status webmims-live-reproduced.service --no-pager
```

检查端口和状态：

```bash
ss -lntp | grep -E ':(11000|11001|11002|11003)'
curl --noproxy '*' http://127.0.0.1:11003/stat/livestat
```

若Ubuntu设置了HTTP代理，检查localhost时必须使用 `--noproxy '*'`，否则代理可能返回假的502。

## 5. Nginx媒体出口：Ubuntu启动、停止和检查

配置文件：

```text
/etc/nginx/sites-enabled/webmims-media-reproduced.conf
```

端口29088把FLV、HLS和状态请求转发到复现Live的11001、11002、11003。

```bash
sudo nginx -t
sudo systemctl start nginx
sudo systemctl stop nginx
sudo systemctl restart nginx
sudo systemctl status nginx --no-pager
curl --noproxy '*' -k https://127.0.0.1:29088/stat/livestat
```

停止Nginx会同时影响旧28088和新29088媒体出口，操作前应确认没有用户正在播放。

## 6. VDM复现服务：Ubuntu启动、停止和检查

安装目录：

```text
/opt/webmims/vdm-server-reproduced
```

关键文件：

```text
/opt/webmims/vdm-server-reproduced/bin/vdm-server
/opt/webmims/vdm-server-reproduced/config/server.json
/opt/webmims/vdm-server-reproduced/lib/hikvision/
/etc/systemd/system/webmims-vdm-reproduced.service
```

在Ubuntu内部执行：

```bash
sudo systemctl start webmims-vdm-reproduced.service
sudo systemctl stop webmims-vdm-reproduced.service
sudo systemctl restart webmims-vdm-reproduced.service
sudo systemctl status webmims-vdm-reproduced.service --no-pager
sudo journalctl -u webmims-vdm-reproduced.service -n 100 --no-pager
```

从Windows执行：

```powershell
wsl.exe -d Ubuntu-24.04 -u root -- systemctl start webmims-vdm-reproduced.service
wsl.exe -d Ubuntu-24.04 -u root -- systemctl stop webmims-vdm-reproduced.service
wsl.exe -d Ubuntu-24.04 -u root -- systemctl restart webmims-vdm-reproduced.service
wsl.exe -d Ubuntu-24.04 -u root -- systemctl status webmims-vdm-reproduced.service --no-pager
```

无副作用检查：

```bash
ss -lntp | grep ':16662'
curl --noproxy '*' http://127.0.0.1:16662/vdm/voicefile
```

不要用空请求的 `/vdm/playvoice` 当健康检查，因为它应返回参数错误；也不要仅用WebSocket连接判断硬件成功，实际对讲还要求先通过 `/vdm/playvoice` 建立设备会话。

## 7. VMS复现服务：Windows启动、停止和检查

VMS当前不在Ubuntu。目录：

```text
D:\Go\workspace\gin\vms-server
```

程序及推荐启动脚本：

```text
D:\Go\workspace\gin\vms-server\vms-reproduced-next.exe
D:\Go\workspace\gin\vms-server\deploy\start-with-reproduced-live.ps1
```

启动前先确认Live和Nginx正常，再在PowerShell执行：

```powershell
Set-Location 'D:\Go\workspace\gin'
& '.\vms-server\deploy\start-with-reproduced-live.ps1'
```

脚本会：

- 自动读取当前WSL IPv4；
- 让VMS监听16634；
- 把RTMP推流指向WSL复现Live 11000；
- 把publisher状态指向复现Live 11003；
- 把浏览器地址设置为 `https://127.0.0.1:29088`；
- 如果16634已被占用则拒绝重复启动。

检查：

```powershell
Get-NetTCPConnection -LocalPort 16634 -State Listen
Invoke-RestMethod `
  -Uri 'http://127.0.0.1:16634/vms/status' `
  -Headers @{'X-Subject-Saas'='webMims'}
```

停止前必须先关闭播放页面，并确认状态接口的 `total=0`。然后核对程序路径再停止：

```powershell
$vmsProcessId = (Get-NetTCPConnection -LocalPort 16634 -State Listen).OwningProcess
$vmsProcess = Get-Process -Id $vmsProcessId
$vmsProcess | Select-Object Id,Path
if ($vmsProcess.Path -ne 'D:\Go\workspace\gin\vms-server\vms-reproduced-next.exe') {
  throw '16634不是预期的复现VMS，停止操作已取消'
}
Stop-Process -Id $vmsProcessId
```

VMS不是systemd服务，Windows重启后需要重新运行启动脚本。当前日志中存在历史和近期 `media publisher timeout`，因此“16634是复现程序且状态接口可访问”不等于“此刻摄像机一定能够成功推流”；播放失败还要继续检查摄像机RTSP、WSL地址、FFmpeg和Live publisher。

## 8. WebMims Gin：Windows启动、停止和检查

主Gin当前不在Ubuntu。源码目录：

```text
D:\Go\workspace\gin
```

当前已构建程序：

```text
D:\Go\workspace\gin\.cache\webmims-server-api34-final.exe
```

本地默认数据库配置可用时，启动当前构建：

```powershell
Set-Location 'D:\Go\workspace\gin'
Start-Process `
  -FilePath 'D:\Go\workspace\gin\.cache\webmims-server-api34-final.exe' `
  -WorkingDirectory 'D:\Go\workspace\gin' `
  -RedirectStandardOutput 'D:\Go\workspace\gin\.cache\webmims-server-api34-final.stdout.log' `
  -RedirectStandardError 'D:\Go\workspace\gin\.cache\webmims-server-api34-final.stderr.log' `
  -WindowStyle Hidden
```

其他机器必须先通过 `MYSQL_HOST/MYSQL_PORT/MYSQL_USER/MYSQL_PASSWORD/MYSQL_DATABASE/AUTH_SIGNING_KEY` 提供自己的环境配置；不要把真实密码写进脚本或Markdown。

停止时先核对路径：

```powershell
$ginProcessId = (Get-NetTCPConnection -LocalPort 8092 -State Listen).OwningProcess
$ginProcess = Get-Process -Id $ginProcessId
$ginProcess | Select-Object Id,Path
if ($ginProcess.Path -notlike 'D:\Go\workspace\gin\.cache\webmims-server-*.exe') {
  throw '8092不是预期的本地Gin，停止操作已取消'
}
Stop-Process -Id $ginProcessId
```

检查：

```powershell
Invoke-RestMethod http://127.0.0.1:8092/health
```

如果以后把Gin安装到Ubuntu，应单独建立 `webmims-gin-reproduced.service`。当前Ubuntu不存在这个服务，不能执行一个并不存在的systemd重启命令，也不能把旧 `WEBMIMS-Manager.service` 当成本Gin。

## 9. Vue前端：Windows启动和停止

目录：

```text
D:\Go\workspace\gin\webconfigurationproject-main
```

启动：

```powershell
Set-Location 'D:\Go\workspace\gin\webconfigurationproject-main'
npm run serve
```

浏览器入口：

```text
http://localhost:8080/
```

开发服务器当前代理必须保持：

```text
/webMims -> http://127.0.0.1:8092
/vdm     -> http://127.0.0.1:16662
```

停止前台启动的Vue时，在对应终端按 `Ctrl+C`。当前前端进程是Windows Node进程，不在Ubuntu。

## 10. 一次性检查清单

Windows PowerShell：

```powershell
Invoke-RestMethod http://127.0.0.1:8092/health
Invoke-RestMethod http://127.0.0.1:16662/vdm/voicefile
Invoke-RestMethod `
  -Uri 'http://127.0.0.1:16634/vms/status' `
  -Headers @{'X-Subject-Saas'='webMims'}
Get-NetTCPConnection -LocalPort 8080,8092,16634 -State Listen
```

Ubuntu/WSL：

```bash
systemctl is-active webmims-live-reproduced.service
systemctl is-active webmims-vdm-reproduced.service
systemctl is-active nginx
ss -lntp | grep -E ':(11000|11001|11002|11003|16662|29088)'
curl --noproxy '*' http://127.0.0.1:11003/stat/livestat
curl --noproxy '*' -k https://127.0.0.1:29088/stat/livestat
```

判定规则：

- 端口能访问只能证明服务在线；
- VMS状态为空、Live publisher为空表示当前没有活动视频，不是假数据；
- `/vdm/voicefile` 200只能证明VDM HTTP服务在线，不代表海康登录和对讲句柄成功；
- 真正播放成功还必须看到 `/webMims/video` 200、Live publisher出现、29088媒体持续返回数据；
- 真正对讲成功还必须看到 `/vdm/playvoice` 成功、WebSocket 101并且设备实际出声。

## 11. 当前服务状态快照

截至2026-08-27本次核对：

- Windows Gin 8092：运行，复现开发版；
- Windows VMS 16634：运行，复现版，当前会话0；
- Ubuntu Live 11000～11003：active/enabled，复现版，当前publisher/player均0；
- Ubuntu VDM 16662：active/enabled，复现版；
- Ubuntu Nginx 29088：监听，状态代理HTTP 200；
- Vue 8080：Windows Node进程运行；
- 普通JSON WebSocket仍访问 `192.168.1.186:81/ws`，未切换为本地复现接口；
- 12台设备中2台使用复现VMS 16634，10台仍使用旧地址6633。

本次只做运行链路审计和文档，没有修改前端、后端代码、数据库或服务状态。
