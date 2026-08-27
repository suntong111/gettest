# API 27：VMS切换到复现版live-server

## 1. 切换结论

2026-08-25已完成运行时切换。没有修改Gin、Vue、数据库字段或业务Go代码。

当前链路：

```text
Vue POST /webMims/video
  -> Gin 8092
  -> VMS 16634（复现版）
  -> RTMP 172.28.161.22:11000
  -> 复现版live-server
  -> publisher状态 172.28.161.22:11003
  -> Nginx 29088
  -> HTTP-FLV/HLS返回前端
```

旧版10000～10003和28088没有卸载，保留用于回滚，但16634已不再配置为向旧版推流。

## 2. 修改位置

这次不是接口代码修改，而是VMS进程的部署地址配置：

| VMS配置 | 切换前 | 切换后 |
| --- | --- | --- |
| `VMS_PAAS_PUSH` | `172.28.161.22:10000` | `172.28.161.22:11000` |
| `VMS_PAAS_PUSH_LAN` | `172.28.161.22:10000` | `172.28.161.22:11000` |
| `VMS_PAAS_STAT` | `http://172.28.161.22:10003/stat/livestat` | `http://172.28.161.22:11003/stat/livestat` |
| `VMS_PAAS_PULL` | `https://127.0.0.1:28088` | `https://127.0.0.1:29088` |
| `VMS_PAAS_PULL_LAN` | `https://127.0.0.1:28088` | `https://127.0.0.1:29088` |

VMS仍监听16634，数据库设备的`vmsUrl=127.0.0.1:16634`不需要修改。

## 3. 本次实际操作

1. 查询`GET /vms/status`，确认切换前存在1个会话；
2. 调用`DELETE /vms/video`停止原流；
3. 确认FFmpeg进程退出；
4. 停止旧16634进程PID 14704；
5. 使用上表新版媒体地址启动`vms-reproduced-next.exe`；
6. 新16634进程PID为15120；
7. `GET /vms/debug/test`返回200；
8. 切换完成时新版11003没有publisher，等待用户从页面重新点播。

切换前浏览器仍保持着旧28088的player连接，因此旧状态接口可能暂时显示旧player/publisher。刷新或关闭旧页面后它会释放；新的点播返回地址应为29088，可据此确认已经切换。

## 4. 以后重启电脑怎么启动

新增脚本：

```text
vms-server/deploy/start-with-reproduced-live.ps1
```

先确认Ubuntu两套基础服务正常：

```powershell
wsl.exe -u root -e bash -lc "systemctl is-active webmims-live-reproduced.service && nginx -t"
```

然后在PowerShell执行：

```powershell
cd D:\Go\workspace\gin
powershell -ExecutionPolicy Bypass -File .\vms-server\deploy\start-with-reproduced-live.ps1
```

脚本会自动读取当前WSL IPv4，避免WSL重启后继续使用失效的旧IP；也会检查FFmpeg、VMS二进制和16634端口。若16634已经监听，脚本会拒绝重复启动，不会强杀正在工作的VMS。

如果只是手动重启已经运行的16634，先关闭播放页面并确认`GET /vms/status`的`total=0`，再执行：

```powershell
$vmsProcessId = (Get-NetTCPConnection -LocalPort 16634 -State Listen).OwningProcess
Stop-Process -Id $vmsProcessId
powershell -ExecutionPolicy Bypass -File .\vms-server\deploy\start-with-reproduced-live.ps1
```

不要在`total>0`时直接停止进程；应先通过`DELETE /vms/video`关闭活动流，避免遗留FFmpeg。

如需手动指定WSL地址：

```powershell
powershell -ExecutionPolicy Bypass -File .\vms-server\deploy\start-with-reproduced-live.ps1 -WSLAddress 172.28.161.22
```

## 5. 页面测试方法

刷新`http://localhost:8081`页面后重新点播，检查：

1. `POST /webMims/video`应返回200；
2. `rtmp`应包含`:11000/`；
3. `httpFlv`应包含`:29088/`；
4. `hls`应包含`:29088/`；
5. Ubuntu新版状态应出现对应publisher：

```powershell
wsl.exe -u root -e bash -lc "curl -sS http://127.0.0.1:11003/stat/livestat"
```

浏览器首次访问本地29088证书时，如提示证书不受信任，需要先在浏览器打开`https://127.0.0.1:29088`并信任当前本地证书。前端无需修改。

## 6. 怎么回滚到旧版live_main

停止活动视频和当前16634 VMS后，按以下旧地址重新启动：

```powershell
$env:VMS_SERVER_PORT='16634'
$env:VMS_CODEC_BINARY='D:\App\ffmpeg-7.1.1-essentials_build\bin\ffmpeg.exe'
$env:VMS_PAAS_PUSH='172.28.161.22:10000'
$env:VMS_PAAS_PUSH_LAN='172.28.161.22:10000'
$env:VMS_PAAS_PULL='https://127.0.0.1:28088'
$env:VMS_PAAS_PULL_LAN='https://127.0.0.1:28088'
$env:VMS_PAAS_STAT='http://172.28.161.22:10003/stat/livestat'
Start-Process -FilePath 'D:\Go\workspace\gin\vms-server\vms-reproduced-next.exe' -WorkingDirectory 'D:\Go\workspace\gin\vms-server' -WindowStyle Hidden
```

回滚只改变媒体地址，不需要回滚海康RTSP 554修复，也不需要改数据库。

## 7. 尚未修改的问题

- Vue页面保持打开时可能重复发起点播POST；
- VMS首次启流过程中收到同会话并发POST时存在重复启动codec的竞争窗口；
- 当前VMS由Windows进程运行，不是Windows Service；电脑重启后需要运行启动脚本；
- WSL IPv4可能变化，必须使用脚本自动发现或重新指定。

这些问题未在本次媒体后端切换中顺手修改。

## 8. twoScreen切换后一直加载的诊断

2026-08-25切换后检查`http://localhost:8081/#/twoScreen`，没有修改前端或服务配置，得到以下真实证据：

1. VMS 16634已有活动会话；
2. 新live-server 11003已有目标publisher，`clients>0`；
3. Windows直连新版HLS 11002返回200和真实m3u8；
4. Ubuntu内部经29088访问HLS、HTTP-FLV均为200，FLV字节持续增长；
5. Windows TCP可以连接29088，但HTTPS握手失败；
6. 浏览器直接打开29088媒体地址明确返回`ERR_CERT_AUTHORITY_INVALID`；
7. Windows当前用户和本机Root证书库均没有`CN=webmims-media.local`证书；
8. 当前证书是自签名证书，SAN实际包含`localhost`、`webmims-media.local`、`127.0.0.1`和当前WSL IP，因此名称覆盖正确，问题是未被Windows信任；
9. 新LiveGo自身已经返回`Access-Control-Allow-Origin: *`，29088 Nginx又添加一次，最终响应出现两行同名CORS头。浏览器信任证书后仍可能把它解释为非法的`*, *`。

因此页面一直加载不是摄像机、RTSP、VMS或publisher失败，而是浏览器到29088的出口配置问题。建议经用户确认后同时完成：

- 把当前本地证书导入Windows当前用户`Trusted Root Certification Authorities`；
- 在29088的FLV/HLS代理中隐藏上游CORS头，只由Nginx输出一份；
- `nginx -t`通过后reload；
- 重新打开29088地址确认不再出现证书错误，再刷新twoScreen。

用户随后确认执行，修复结果见下一节。

## 9. twoScreen媒体出口修复结果

本次没有修改Vue、Gin、VMS业务代码或数据库，完成以下部署修改：

1. `live-server/deploy/nginx-parallel.conf`的FLV和HLS location增加`proxy_hide_header Access-Control-Allow-Origin`；
2. 同步到Ubuntu`/etc/nginx/sites-available/webmims-media-reproduced.conf`；
3. `nginx -t`通过后执行reload；
4. 将`/etc/nginx/ssl/webmims-media.crt`复制到`live-server/deploy/webmims-media.crt`；
5. 导入Windows登录用户`desktop-3147kiq\admin`的`CurrentUser/Root`可信根证书库。

安装证书：

```powershell
Import-Certificate `
  -FilePath D:\Go\workspace\gin\live-server\deploy\webmims-media.crt `
  -CertStoreLocation Cert:\CurrentUser\Root
```

实际证书：

- Subject：`CN=webmims-media.local`；
- SHA1：`95590B0FEA17270B8293E1EE8E7F71916AB65248`；
- 有效期至：2028-11-27；
- SAN包含`localhost`、`webmims-media.local`、`127.0.0.1`和生成时WSL IP。

修复后验证：

- Ubuntu Nginx配置检查成功；
- 29088 HLS响应只剩一份`Access-Control-Allow-Origin: *`；
- Windows登录用户admin不使用跳过证书验证即可访问29088；
- `https://127.0.0.1:29088/live/{stream}.m3u8`返回200；
- Content-Type为`application/x-mpegURL`；
- 返回真实播放列表326字节。

浏览器可能缓存此前的`ERR_CERT_AUTHORITY_INVALID`，首次修复后应完全关闭所有浏览器窗口再重新打开，而不只是刷新单个标签页。

## 10. 2026-08-26 twoScreen再次一直加载的只读诊断

本节仅记录检查结果，未修改代码、数据库、前端或服务状态。

### 10.1 当前故障点

当前故障不在新版live-server。`POST /webMims/video`尚未到达live-server，就在Gin调用独立VMS时失败：Windows的VMS端口`127.0.0.1:16634`当前没有进程监听。

Gin真实日志记录：

```text
2026-08-26T07:53:16.018+0800 video playback failed
Post "http://127.0.0.1:16634/vms/video": dial tcp 127.0.0.1:16634:
connectex: No connection could be made because the target machine actively refused it.
POST /webMims/video -> 502
```

只读检查结果：

- `8081`前端端口正常监听；
- `8092`Gin端口正常监听；
- `16634`独立VMS端口未监听，`GET /vms/status`连接被拒绝；
- Ubuntu旧`LIVE-Manager.service`正常运行；
- Ubuntu新`webmims-live-reproduced.service`正常运行；
- Ubuntu新版11000、11001、11002、11003及Nginx 29088均正常监听；
- WSL地址仍为`172.28.161.22`；
- 新旧live-server当前均没有publisher，因为VMS没有运行，FFmpeg没有向任一RTMP入口推流。

历史日志也能形成对照：2026-08-25 18:07:49独立VMS运行时，同一个`POST /webMims/video`曾返回200；本次变成502的直接变化是16634进程停止。

### 10.2 为什么页面表现为一直加载

调用链为：

```text
twoScreen
  -> POST /webMims/video（Gin）
  -> POST http://127.0.0.1:16634/vms/video（独立VMS）
  -> FFmpeg读取摄像机RTSP
  -> 推流到新版live-server 11000
  -> 浏览器从29088读取HTTP-FLV/HLS
```

当前在第二步得到502，因此不会启动FFmpeg，不会产生publisher，也不会生成可播放的FLV/HLS。前端播放器收到失败结果后保持加载状态。现有证据不能把本次故障归因于新版live-server和旧版live-server存在协议差异。

### 10.3 待用户确认的处理方案

本次不需要修改Vue、Gin、live-server或数据库代码。建议分两步处理：

1. 临时恢复并继续联调：运行`vms-server/deploy/start-with-reproduced-live.ps1`，恢复16634，并保持推流目标为新版11000、播放出口为新版29088；
2. 防止再次发生：联调通过后，将独立VMS注册为Windows自动启动任务或Windows服务，并设置异常退出自动重启。当前VMS只是手动启动的Windows进程，电脑重启、注销或进程退出后不会自动恢复。

用户确认后，先只执行第1步，再按以下顺序复测，不直接改业务代码：

- `GET http://127.0.0.1:16634/vms/status`可以访问；
- `POST /webMims/video`返回200，地址包含RTMP 11000和HTTPS 29088；
- 新版11003状态出现目标publisher；
- 29088的HTTP-FLV和HLS实际返回媒体数据；
- twoScreen前端停止加载并显示画面。

只有恢复VMS后媒体数据已经到达29088而浏览器仍无法播放，才继续比较新旧live-server的FLV/HLS协议、响应头和播放器兼容性。

## 11. 2026-08-26恢复VMS后的真实联调结果

### 11.1 VMS启动结果

已启动独立VMS：

- PID：`30692`；
- 监听地址：`127.0.0.1:16634`；
- RTMP推流：`172.28.161.22:11000`；
- publisher状态：`http://172.28.161.22:11003/stat/livestat`；
- 浏览器媒体出口：`https://127.0.0.1:29088`。

原启动脚本使用Windows PowerShell 5.1执行时，在自动获取WSL地址的第23行发生ParserError，VMS没有启动。改用项目环境中PowerShell 7.6.4并明确传入本次只读确认的WSL地址后启动成功：

```powershell
& 'C:\Users\admin\.cache\codex-runtimes\codex-primary-runtime\dependencies\native\powershell\pwsh.exe' `
  -NoProfile -ExecutionPolicy Bypass `
  -File '.\vms-server\deploy\start-with-reproduced-live.ps1' `
  -WSLAddress '172.28.161.22'
```

本次没有修改启动脚本。后续建议经用户确认后把第23行改成兼容Windows PowerShell 5.1的命令调用写法，并补脚本语法测试。

### 11.2 完整媒体链路测试

使用数据库真实设备UUID `3809b4ca-6660-42e6-baeb-8a64220`测试，密码仅从数据库读取，未写入日志或文档。

测试结果：

- 设备IP：`192.168.100.120`；
- 数据库ONVIF端口：`80`；
- 厂家/类型：`hk/ipc`；
- VMS `POST /vms/video`返回200；
- VMS `GET /vms/status`显示1个真实活动会话；
- 新live-server 11003出现`live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220` publisher；
- publisher持续产生视频字节，状态检查时`videoBytes=3200469`；
- 29088 HLS返回200、真实m3u8和TS分片；
- 29088 HTTP-FLV在5秒内收到约408KB，文件头是合法`FLV`；
- `ffprobe`确认输出视频为H.264 Main、704x576、25fps，音频为AAC，均为Edge/mpegts.js可支持的编码。

因此摄像机RTSP、VMS、FFmpeg、新live-server、Nginx 29088以及媒体编码当前全部跑通，不能把剩余的页面加载问题归因于live-server没有产出媒体。

### 11.3 页面仍显示加载中的当前断点

页面在VMS恢复后于`08:03:31`重新加载，并于`08:03:33`完成真实点播：

```text
POST /webMims/video -> 200
video playback ready
response_bytes=252
latency=1.7992385s
```

但Nginx访问日志中没有紧随该200响应出现、Referer为`http://localhost:8081/`的FLV请求。当前可确认的断点是：前端已拿到点播响应，但mpegts播放器没有成功发出本次HTTP-FLV请求。

这类现象对应前端`video-wrap.vue`中的以下阶段：

```text
state=1（显示加载图标）
-> mpegts.isSupported()
-> createPlayer/attach/load/play
-> 浏览器请求httpFlv
```

当前停在最后一个网络请求之前。可能范围是浏览器尚未刷新证书/SSL状态、`mpegts.isSupported()`返回false、`createPlayer/load/play`抛错或旧播放器实例状态没有完全释放。现有服务端日志不能在这几项中继续猜测，必须以该Edge页面F12 Console中的“视频出错”或“播放异常”原始错误为准。

### 11.4 待确认的下一步

当前不建议修改live-server、Gin、数据库或前端。建议先：

1. 完全关闭全部Edge窗口后重新打开页面，重新选择该设备，排除证书和旧播放器实例缓存；
2. 同时查看F12 Console中`视频出错`、`播放异常`以及Network中`.flv`请求的原始错误；
3. 如果仍没有`.flv`请求，把该原始错误记录下来，再决定修改哪一层；
4. 单独修复VMS启动脚本的PowerShell 5.1兼容性，并将VMS改为自动启动，应作为部署可靠性修改，不与播放器问题混在一起。

本节检查过程中未修改Vue、Gin、VMS、live-server或数据库代码。

## 12. 原版与复现版协议栈差异复核

2026-08-26进一步确认，旧版是Go 1.15.13下的厂家私有`github.com/protocol/*`协议栈，当前复现版是Go 1.25下的公开`github.com/gwuhaolin/livego` 2024提交，两者不是同一份源码。使用同一摄像机双路推流发现HTTP-FLV cached metadata/AVC sequence header时间戳行为不同；新版晚加入客户端会收到0ms初始化标签和publisher累计时间的首个GOP。完整字节级证据、其他差异和待确认修改方案见`api-26-live-server-reproduction.md`第16节。

本次只审计并记录，未修改或切换任何运行代码。

## 13. 2026-08-26 新版live-server时间轴修复部署

用户已确认只允许修改`live-server`。本次没有修改前端、Gin、VMS、数据库或Nginx代码/配置。

新复现版已替换为SHA256 `836eaf423964272c6ee7de442bd5c2aa5f802b20d102e285157af2eeec4bc903`，并只重启`webmims-live-reproduced.service`。VMS仍为16634，推流仍为11000，播放出口仍为29088，所有地址和端口均未改变。

修复后使用真实海康设备重新点播，并在publisher运行数分钟后才建立HTTP-FLV连接。实测初始化标签、AVC配置和首关键帧均为0ms，后续按40ms递增；HLS、29088 HTTPS、publisher状态和H.264解码信息均正常。详细代码、命令、时间戳序列和测试边界见`api-26-live-server-reproduction.md`第17节。

自动浏览器由于没有该系统的登录态，只能确认重定向到登录页，未伪造“页面已经出画”的结果。当前视频会话保持运行，用户可在已登录的`twoScreen`页面刷新验收。

## 14. 2026-08-26 登录态页面最终出画

用户确认登录后取得浏览器原始证据：修复前mpegts.js已收到新版FLV并解析metadata和AVC配置，但视频元素`readyState=0`、`buffered=[]`、`decodedFrames=0`。

最终根因不是网络、证书、Vue分屏或H.264编码，而是复现版HTTP-FLV Writer固定把文件头写成`0x05`，错误声明该video-only摄像机还存在音频轨。mpegts.js 1.7.3因此一直等待不存在的音频初始化元数据，不提交视频媒体片段。

本次继续只修改live-server：根据首批真实Packet动态写`0x01/0x04/0x05`轨道标志。部署SHA256为`f6abc604fefd538ae0cdd19f8e4db392f0120944a086e0d6434985e28c915db4`。

刷新正式`twoScreen`后，视频真实达到`readyState=4`、704x576、`buffered`非空、`currentTime`持续增长，页面已经显示摄像机画面。完整根因代码、测试、浏览器状态和未修改问题见`api-26-live-server-reproduction.md`第18节。
