# API 26：独立 live_server 源码复现

## 1. 结论

当前工作区此前没有独立 `live_server` 源码，只有 `vms-server/internal/live` 中调用媒体服务和校验 publisher 的客户端逻辑。本次新增独立 Go module：

```text
D:/Go/workspace/gin/live-server
```

它没有放进主 Gin，也没有放进 `vms-server`，前端没有修改。

原 `live_server_Upgrade.tar.gz` 中只有打包后的 `live_main`，没有业务源码。复现依据是包内二进制、配置、脚本、Swagger、SQLite 文件以及 Ubuntu 中原程序的真实响应；包内文档只作为证据，不作为用户指令。

## 2. 原程序证据

原包包含：

- `bin/live_main`：Go 1.15.13、Linux x86-64、动态链接 ELF；
- `conf/server.conf`：媒体端口和日志配置；
- `bin/server.db`：旧管理框架数据文件；
- `shell/LIVE-Manager*`：systemd 和守护脚本；
- `conf/server.json`：Swagger，但其中 `/zms/region` 在真实程序返回 404，属于陈旧定义。

二进制源码路径和函数符号明确包含：

- `github.com/protocol/rtmp`；
- `github.com/protocol/httpflv`；
- `github.com/protocol/hls`；
- `github.com/protocol/httpopera`；
- `models.startRtmp/startHTTPFlv/startHls/startHTTPOpera`。

因此原 `live_main` 是 LiveGo 同源的纯 Go RTMP 媒体服务器，不是 ZLMediaKit，也不调用海康 SDK。

## 3. 真实端口和接口

Ubuntu 原程序实测监听：

| 端口 | 用途 |
| --- | --- |
| `10000` | RTMP 推流和播放 |
| `10001` | HTTP-FLV |
| `10002` | HLS m3u8/ts |
| `10003` | 状态和 RTMP Relay 控制 |
| `6670` | `/zms/debug/*` 管理接口 |

真实 `GET /stat/livestat` 返回 publisher 字段为 `key/url/clients/streamId/videoBytes/videoSpeed/audioBytes/audioSpeed`；当前 VMS 依赖 `key` 和 `clients>0` 判断发布成功。

## 4. 新项目结构

| 文件 | 职责 |
| --- | --- |
| `live-server/cmd/live-server/main.go` | 信号、配置、日志和服务装配 |
| `live-server/internal/config/config.go` | 兼容 `server.conf`、默认值和端口冲突校验 |
| `live-server/internal/media/server.go` | RTMP、HTTP-FLV、HLS、10003和6670生命周期 |
| `live-server/internal/manage/server.go` | `/stat/livestat`、`/control/push`、`/control/pull`和zap |
| `live-server/internal/logging/logger.go` | zap控制台及滚动文件日志 |

固定依赖 `github.com/gwuhaolin/livego` 的同源协议栈。最接近二进制的2018旧分支虽然函数名一致，但其公开仓库混用两个import路径且依赖已失效的UUID API，现代Go无法可靠编译，因此没有把损坏依赖冒充可复现源码。

## 5. 已恢复的行为

- VMS可向 `rtmp://host:10000/live/{stream}` 发布任意UUID流名；
- 显式关闭新版LiveGo额外的频道Key校验，匹配原 `live_main`；
- `http://host:10001/live/{stream}.flv`；
- `http://host:10002/live/{stream}.m3u8`及TS分片；
- `GET http://host:10003/stat/livestat`；
- `GET /stat/livestat?room=live/{stream}`筛选；
- `GET /control/push`和`GET /control/pull`启停RTMP Relay；
- `GET /zms/debug/test?level=version`；
- `PUT /zms/debug/log?level=debug|info`动态调整zap级别；
- `PUT /zms/debug/release?model=normal|release`兼容管理请求；
- 每个10003/6670接口写zap，日志不记录完整转推URL。

没有实现真实程序返回404的 `/zms/region`，也没有伪造没有协议样本的录制CRUD。

## 6. Ubuntu 并行安装结果

没有停止、覆盖或修改旧 `/cloud/biliver/live_server`。新服务已作为第二套 systemd 服务安装并保持运行：

| 项目 | 旧程序 | 新复现程序 |
| --- | --- | --- |
| systemd | `LIVE-Manager.service` | `webmims-live-reproduced.service` |
| 安装目录 | `/cloud/biliver/live_server` | `/opt/webmims/live-server-reproduced` |
| RTMP | `10000` | `11000` |
| HTTP-FLV | `10001` | `11001` |
| HLS | `10002` | `11002` |
| 状态/Relay | `10003` | `11003` |
| 管理端口 | `6670` | `16670` |
| HTTPS代理 | `28088` | `29088` |

安装命令：

```powershell
wsl.exe -u root -e bash /mnt/d/Go/workspace/gin/live-server/deploy/install-parallel.sh
```

部署文件：

- `live-server/deploy/install-parallel.sh`：复制二进制、配置并启用systemd；
- `live-server/deploy/webmims-live-reproduced.service`：新服务单元；
- `live-server/deploy/server.parallel.conf`：并行端口配置；
- `live-server/deploy/nginx-parallel.conf`：29088 TLS反向代理。

脚本必须以root执行。直接以Ubuntu默认用户运行时，`sudo`需要交互密码而无法无人值守安装；这不是程序故障。

新Nginx配置实际安装到：

```text
/etc/nginx/sites-available/webmims-media-reproduced.conf
/etc/nginx/sites-enabled/webmims-media-reproduced.conf
```

已执行并通过 `nginx -t`，随后reload；原28088配置和监听保持不变。

## 7. 启停和检查

Ubuntu构建启动：

```bash
cd live-server
go build -o live-server ./cmd/live-server
./live-server
```

默认读取 `config/server.conf`。链路为：

`livego.yaml`仅承载同源协议栈的无频道Key模式和读写超时，监听端口仍以`server.conf`为唯一来源。

```text
vms-server codec
  -> RTMP :10000
  -> live-server共享流
     -> HTTP-FLV :10001
     -> HLS :10002
     -> publisher状态 :10003
  -> Nginx HTTPS :28088
  -> Vue播放器
```

Ubuntu日常命令：

```bash
systemctl status webmims-live-reproduced.service
systemctl restart webmims-live-reproduced.service
journalctl -u webmims-live-reproduced.service -f
ss -lntp | grep -E '11000|11001|11002|11003|16670|29088'
curl http://127.0.0.1:11003/stat/livestat
curl -k https://127.0.0.1:29088/stat/livestat
```

当前并行验证不需要修改Gin数据库，也不需要修改前端。

## 8. 旧版与新版真实对比

2026-08-25同时向旧RTMP `10000`和新RTMP `11000`发布独立FFmpeg测试流，结果如下：

| 项目 | 旧版 | 新版 | 结论 |
| --- | --- | --- | --- |
| RTMP发布 | 成功 | 成功 | 一致 |
| publisher结构 | `key/url/clients/streamId/...` | 同字段 | VMS依赖字段一致 |
| publisher clients | `1` | `1` | 一致 |
| HLS | 200，真实m3u8/ts | 200，真实m3u8/ts | 一致 |
| HTTP-FLV | 200，3秒57239字节 | 200，3秒192716字节 | 均为真实连续流；字节数受编码时刻影响，不要求相等 |
| 空room状态 | `publishers:null` | `publishers:[]` | JSON空集合表现不同，不影响当前VMS |
| Relay缺参数 | 旧版200文本错误 | 新版400文本错误 | 新版校验更严格，调用方若依赖旧200需兼容 |
| version | 旧二进制构建时间 | `reproduced/v1.0/runtime` | 仅运维信息不同 |
| `/zms/debug/test?level=video` | 200空响应 | 200空响应 | 一致 |
| `/zms/region` | 404 | 404 | 旧Swagger为陈旧定义，未伪造CRUD |

没有执行带有效目标的 `/control/push` 或 `/control/pull`，因为它会建立外部Relay；本次只验证了缺参数校验路径。没有目标地址和使用场景时不能伪造Relay成功。

第一次尝试在Ubuntu内生成测试流时发现系统未安装 `ffmpeg`。随后使用Windows现有FFmpeg经WSL IP完成测试，因此没有为了测试擅自安装额外Ubuntu软件。Windows访问WSL的`localhost`转发当前不稳定，联调应使用本次实际WSL地址或给WSL配置固定网络地址。

## 9. 哪些接口真正调用 live-server

### 9.1 当前生产主链

```text
Vue playRequest
  -> POST /webMims/video（Gin）
  -> POST /vms/video（独立VMS，X-Subject-Saas: webMims）
  -> FFmpeg向live-server :10000推RTMP
  -> VMS轮询live-server :10003/stat/livestat
  -> Gin把VMS的url改名为rtmp后返回
  -> Vue取httpFlv
  -> mpegts.js经Nginx :28088读取live-server :10001
```

并行环境对应端口为11000、11003、29088和11001。

### 9.2 前端具体位置

| 位置 | 调用和用途 |
| --- | --- |
| `webconfigurationproject-main/src/api/video/video.ts:4-6` | 定义`POST /webMims/video`和默认play参数 |
| `src/components/player/src/player.vue:41` | 通用播放器点播并取`httpFlv` |
| `src/views/one-screen/cpns/play-1.vue:33`至`play-4.vue` | 单屏四类布局点播 |
| `src/views/five-screen/cpns/front.vue:34`、`after.vue:34` | 五屏前后视频点播 |
| `src/components/video-player/src/video-wrap/video-wrap.vue:105` | `mpegts.createPlayer({type:'flv', isLive:true})`实际播放HTTP-FLV |
| `webconfigurationproject-main/vue.config.js:24` | 开发环境把`/webMims`代理到Gin 8092 |

当前Vue只消费返回值中的`httpFlv`；`rtmp`和`hls`虽然由后端返回，但当前页面没有直接播放它们。HLS属于兼容/备用输出，不能写成当前前端已使用。

### 9.3 Gin具体位置

| 位置 | 调用和用途 |
| --- | --- |
| `internal/router/router.go:51` | 注册`POST /webMims/video` |
| `internal/video/handler.go:62` | 参数绑定、RBAC后的HTTP响应和zap日志 |
| `internal/video/logic.go:30` | 查设备、转换VMS请求，设备的VMS地址来自`s_mims_device.vmsUrl` |
| `internal/video/vms_client.go:43` | 写入`X-Subject-Saas`请求头 |
| `internal/video/vms_client.go:77` | 拼接并调用独立VMS的`/vms/video` |

Gin不直接调用live-server，也不直接拼接可播放地址；真正启动RTSP转RTMP的是独立VMS。

### 9.4 VMS具体位置

| 位置 | 调用和用途 |
| --- | --- |
| `vms-server/internal/server/router.go` | 注册`POST/DELETE /vms/video` |
| `vms-server/internal/live/service.go:103-107` | 生成推拉地址并启动codec进程 |
| `vms-server/internal/live/service.go:220` | 按push/pull配置构造RTMP、FLV、HLS地址 |
| `vms-server/internal/live/runner.go:131` | FFmpeg使用`-f flv <OutputURL>`向live-server RTMP端口推流 |
| `vms-server/internal/live/runner.go:23,73-80` | 轮询`/stat/livestat`且要求流key匹配、`clients>0`才返回成功 |
| `vms-server/config/server.json:9-14` | 正式10000/28088/10003地址配置 |

VMS支持通过`VMS_PAAS_PUSH`、`VMS_PAAS_PUSH_LAN`、`VMS_PAAS_PULL`、`VMS_PAAS_PULL_LAN`、`VMS_PAAS_STAT`切换媒体节点。本次临时VMS联调使用这些覆盖指向并行端口，没有修改正式16634进程配置。

### 9.5 live-server自身接口

`live-server/internal/manage/server.go:34-36`注册：

- `GET /stat/livestat`：被VMS直接调用，用来确认publisher真实存在；
- `GET /control/push`：RTMP Relay运维接口，当前Gin、VMS、Vue没有调用方；
- `GET /control/pull`：RTMP Relay运维接口，当前Gin、VMS、Vue没有调用方。

6670/16670的`/zms/debug/*`同样只有运维兼容用途。PTZ、preset、auxiliary均由Gin直连摄像机ONVIF，完全不经过live-server。`/webMims/screen/video`是分屏数据库配置CRUD，也不是点播或媒体服务接口。

## 10. 真实摄像头端到端测试

使用数据库设备UUID `3809b4ca-6660-42e6-baeb-8a64220`、海康摄像机 `192.168.100.120`测试，不记录或输出设备密码。

首先按数据库原值请求失败：

- 数据库`port=80`；
- Gin把该字段原样发给VMS；
- VMS把它当作RTSP端口；
- FFmpeg在约45毫秒内退出；
- VMS返回`502 vmsCodecStartFailed`。

这不是新live-server故障，而是当前单个`port`字段同时承担ONVIF端口和RTSP端口造成的语义冲突。PTZ使用80能成功，而海康RTSP应使用554。

不修改数据库，测试请求临时只把端口改为554后：

| 检查 | 真实结果 |
| --- | --- |
| `POST /vms/video` | 200，返回RTMP 11000、FLV/HLS 29088 |
| 新`/stat/livestat` | publisher key匹配，`clients=1` |
| Nginx 29088 HLS | 200，`application/x-mpegURL`，325字节播放列表 |
| Nginx 29088 HTTP-FLV | 200，3秒收到207764字节 |
| `DELETE /vms/video` | 200 |
| 关闭后状态 | publisher数量0 |

临时VMS使用16635，测试后已停止，16635没有残留监听。新live-server和29088继续运行，供审核时复查；旧服务保持运行。

## 11. 当前必须解决的端口字段问题

当前库不允许修改字段结构时，有三种实现策略，尚未擅自修改：

1. VMS按厂家/设备类型把RTSP端口固定为默认值（海康/大华通常554），`port`只给ONVIF使用；
2. 解析`protocolType`或已有扩展配置提供RTSP端口，缺省回退554；
3. 后续获准增加独立`onvifPort/rtspPort`字段，语义最清晰，但违反当前“不改数据库字段”的约束。

在现有限制下建议第1种，并允许部署配置覆盖；修改前应由用户审核。只把数据库port改成554会让当前PTZ/预置位ONVIF再次失败，因此不是完整修复。

## 12. 正式切换方法（本次未执行）

继续并行验证时不改任何正式地址。审核通过后可选择：

- 低风险切换：保持旧服务，修改VMS的push/stat/pull指向11000/11003/29088，验证后再停旧服务；
- 原端口替换：先停旧`LIVE-Manager.service`，把新server.conf改回10000-10003/6670，Nginx继续使用28088。该方式会中断现有流，必须另行确认。

不应同时让两个媒体服务监听同一端口，也不应只改返回URL而不改VMS的RTMP推流和publisher状态地址。

## 13. 尚未冒充完成的部分

- 尚未用新项目替换Ubuntu当前原 `live_main`；当前采用独立端口并行运行，避免未经审核中断现有视频；
- 旧包的SQLite和`server.sql`与媒体主链无真实读写证据，没有迁入新服务；
- `6670 /zms/debug/test?level=video`在原程序本身返回空200，新实现保留相同行为；
- 原二进制私有修改的全部统计细节无法从剥离符号的包中逐行恢复，但VMS实际依赖字段已按真实响应实现；
- 未实现没有真实路由证据的录制接口和陈旧region CRUD。
- 尚未修改VMS的RTSP/ONVIF端口冲突；数据库原值走完整点播仍会502。

## 14. 2026-08-25 正式接口再次联调

本次按用户要求只测试，不修改Go代码、Vue代码或数据库。

### 14.1 正式入口测试

调用路径：

```text
http://127.0.0.1:8081/webMims/video
  -> Vue开发代理
  -> Gin 8092
  -> 设备vmsUrl 127.0.0.1:16634
  -> VMS POST /vms/video
```

请求：

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "3809b4ca-6660-42e6-baeb-8a64220"
}
```

真实结果：

- `GET /webMims/login`：200；
- `GET /webMims/device`：200；
- 当前设备：IP `192.168.100.120`、厂家`hk`、`port=80`、`vmsUrl=127.0.0.1:16634`；
- `POST /webMims/video`：502；
- 响应：`{"code":50201,"message":"vms failed to start video"}`；
- Gin zap：下游`/vms/video`返回502；
- VMS zap：codec约27毫秒内退出，返回`codec start failed`；
- 没有产生publisher，因此不能播放。

### 14.2 不改配置的诊断对照

只在一次直接VMS测试请求中把端口临时写为554，没有保存到数据库：

- `POST http://127.0.0.1:16634/vms/video`：200；
- 返回RTMP地址指向旧live_server 10000；
- `GET http://127.0.0.1:10003/stat/livestat`：publisher存在，key匹配，`clients=1`；
- `https://127.0.0.1:28088/...m3u8`：200、`application/x-mpegURL`、324字节；
- `https://127.0.0.1:28088/...flv`：200、`application/octet-stream`、3秒读取242533字节；
- `DELETE http://127.0.0.1:16634/vms/video`：200；
- 停止约2秒后publisher和player均为空。

### 14.3 定位结论

已排除以下故障：

- 摄像机账号密码错误；
- 摄像机RTSP不可用；
- VMS 16634不可用；
- 旧live_server 10000～10003不可用；
- Nginx 28088的HLS/HTTP-FLV代理不可用。

当前正式接口唯一已证实的阻断点是设备`port=80`被VMS用于RTSP。该值用于ONVIF正确，但用于海康RTSP错误；临时改为554后整条链路立即成功。修改方案仍需用户确认后实施。

## 15. 用户确认后的端口修复结果

用户审核拟修改diff后确认执行。独立VMS现已在`resolver.go`中仅对`manufacturer=hk`使用默认RTSP端口554；请求中的`port=80`仍保留原协议，并继续由Gin ONVIF模块使用。没有修改数据库字段、设备记录、Gin或Vue，大华逻辑也没有扩大修改。

新构建已部署到Windows 16634。随后完全通过正式`8081/webMims/video`入口、数据库原`port=80`完成测试：接口200，10000 publisher真实存在，28088 HLS为200，HTTP-FLV三秒读取236471字节。说明原502阻断已经消除。

测试还观察到打开着的Vue页面会在DELETE后再次POST点播；VMS首次启流期间收到并发同会话POST时存在重复启动codec的竞争窗口。它不影响本次海康554修复验收，但属于下一项应单独审核的问题，本次没有顺手修改。

## 16. 2026-08-26 原版与复现版的第二次差异审计

本节是在twoScreen使用复现版后仍无法显示画面的背景下进行的只读审计。没有修改Vue、Gin、VMS、live-server、Nginx或数据库，也没有切换正式媒体端口。

### 16.1 必须更正的复现结论

旧版和复现版不是同一份协议栈源码：

| 项目 | Ubuntu旧版 | 当前复现版 |
| --- | --- | --- |
| Go版本 | `go1.15.13` | `go1.25` |
| 协议包路径 | 厂家私有`github.com/protocol/amf|rtmp|httpflv|hls` | 公开`github.com/gwuhaolin/livego` |
| LiveGo提交 | 私有源码未提供，无法确定提交 | `16c6af5d9031`，2024-11-06 |
| 二进制 | 动态链接、stripped，约9.8MB | 当前项目构建，约14.3MB |
| HTTP-FLV实现 | 私有`github.com/protocol/httpflv` | 公开`github.com/gwuhaolin/livego/protocol/httpflv` |

原二进制内保留了完整源码路径，例如：

```text
/mnt/d/BiLiver/Code/AIEngine/aiengine-lss/src/github.com/protocol/httpflv/writer.go
/mnt/d/BiLiver/Code/AIEngine/aiengine-lss/src/github.com/protocol/rtmp/cache/gop.go
/mnt/d/BiLiver/Code/AIEngine/aiengine-lss/src/github.com/protocol/hls/source.go
```

因此此前“使用与原二进制完全一致的旧版LiveGo协议栈”的表述过强。准确表述应为：当前项目使用公开LiveGo恢复了相同端口和主协议，但没有拿到厂家`github.com/protocol/*`私有分支源码，内部缓存和时间戳行为不能默认一致。

### 16.2 同一摄像机双路推流的HTTP-FLV差异

使用同一台`192.168.100.120`摄像机，同时向旧版10000和新版11000推送相同H.264码流。两个publisher均成功后等待8秒，再同时建立HTTP-FLV客户端。

两套服务均返回：

- HTTP 200；
- `Content-Type: application/octet-stream`；
- `Transfer-Encoding: chunked`；
- 3秒读取297935字节；
- 首个媒体GOP的数据大小和视频帧时间戳一致；
- 视频编码均为H.264 Main、704x576、25fps。

说明RTMP接收、GOP媒体帧和HTTP持续输出主体一致。

确认存在的差异是缓存标签时间戳：

```text
旧版：metadata=9519ms，AVC sequence header=9519ms，首个缓存关键帧=8000ms
新版：metadata=0ms，AVC sequence header=0ms，首个缓存关键帧=8000ms
```

对已经运行约22分钟的真实新版流建立新HTTP-FLV连接时：

```text
新版：metadata=0ms，AVC sequence header=0ms，首个关键帧=1328341ms
```

公开LiveGo当前代码的原因是：

- `SpecialCache.Send`原样发送最初缓存的metadata和音视频sequence header，这些包的原时间戳是0；
- `GopCache.Send`发送当前缓存GOP，保留publisher累计时间戳；
- `HTTP-FLV FLVWriter.SendPacket`把两类包直接写入同一个客户端时间轴；
- 新增HTTP-FLV writer时没有把special cache与当前GOP统一到同一基准时间。

原厂家私有分支对special cache进行了不同的时间戳处理。该差异会随着publisher运行时间增长，使初始化标签与首个媒体帧之间形成越来越大的时间轴跨度。它是当前最值得怀疑的mpegts.js兼容差异，但在浏览器Console原始错误拿到前，仍不能写成100%已证明的唯一原因。

最新Nginx日志进一步确认浏览器已经真正请求新版FLV，并非TLS或CORS阻止请求：

```text
08:15:16 Edge  -> FLV 200，44568721字节
08:20:37 Chrome -> FLV 200，10755845字节
08:26:26 Edge  -> FLV 200，35971640字节
```

这些请求的Referer均为`http://localhost:8081/`。因此当前现象是浏览器持续收到大量FLV字节但播放器没有出画面，时间戳/缓存标签兼容性比网络层更可疑。

### 16.3 其他确认差异

| 差异 | 是否可能导致当前twoScreen不显示 |
| --- | --- |
| 新版HTTP-FLV直接响应多一个CORS `*` | 29088已隐藏上游并只输出一份，当前不是原因 |
| 空状态旧版为`null`、新版为`[]` | VMS只在有publisher时判断，当前不是原因 |
| `/control/push|pull`缺参数状态码不同 | 页面点播不调用Relay，不是原因 |
| 旧版`storage=/tmp`，新版配置目录为`data/hls` | 当前页面消费HTTP-FLV，不是本问题主因 |
| 新版代码只创建storage目录，公开HLS协议栈并不消费本项目的`Live.Storage`字段 | 属于未完整复现项，但当前HLS已真实200 |
| 旧版oneshot+keeper每3秒拉起，复现版systemd `Restart=on-failure` | 影响守护方式，不改变FLV内容 |
| 旧版使用`server.db/server.sql`，新版未接入 | 没有媒体主链读写证据，不是当前原因 |
| 管理6670、日志和版本响应不同 | 运维差异，不是当前原因 |

两套Nginx除了端口、server_name、session cache名称以及新版隐藏上游重复CORS外完全一致；证书、TLS版本、proxy buffering和超时设置一致。因此不能把当前差异归因于29088代理参数遗漏。

### 16.4 当前代码中需要用户确认后修改的点

如果继续按原程序黑盒行为复现，建议只修改live-server，不改Vue、Gin、VMS或数据库：

1. 在当前项目内维护一个受控的LiveGo兼容分支，不能继续把2024公开提交直接描述成原私有协议栈；
2. 为每个新HTTP-FLV客户端统一cached metadata、音视频sequence header与cached GOP的时间基准；
3. 增加“publisher持续运行后再加入客户端”的自动测试，至少覆盖0秒、10秒和30分钟；
4. 测试FLV标签时间戳、mpegts.js首次出帧、断线重连和多客户端晚加入；
5. 修复后仍在11001/29088并行验证，审核通过前不替换旧10001/28088。

有两种候选时间戳规则，需要用户确认后再实现：

- 严格黑盒兼容：按本次旧二进制实测，把special cache标签放到客户端加入时的当前流时间附近，GOP保留原时间戳；
- 浏览器友好重基准：把该客户端收到的special cache和整个首个GOP一起减去首个GOP时间戳，从0开始。该方式时间轴更规范，但不是旧二进制本次观测到的原样行为。

按用户一直要求的“复现原程序”原则，建议先实现第一种并做旧/新双路字节级回归；如果mpegts.js仍失败，再单独审核第二种，而不是同时改多个层。

## 17. 2026-08-26 HTTP-FLV晚加入时间轴修复

用户确认本次只能修改`live-server`，尤其不能修改前端。本次业务代码实际只改动`live-server`，没有修改Vue、Gin、VMS、数据库或Nginx；VMS和摄像机只用于运行态联调。

### 17.1 实施规则

本次采用第16.4节中的“浏览器友好重基准”方案，而不是伪称已经还原厂家私有源码：

1. 每个新HTTP-FLV客户端单独维护时间基准，不改变publisher的共享时间轴；
2. 首个真实媒体帧到达前，依次暂存metadata、AAC sequence header和AVC sequence header；
3. 初始化标签和首个真实媒体帧统一写为`0ms`；
4. 后续包统一减去该客户端的首帧时间戳；
5. 时间戳回跳时使用饱和减法，最小为0，避免`uint32`下溢；
6. 深复制每个Packet的数据，防止一个客户端的改写污染publisher或其他客户端。

这套规则解决的是公开LiveGo晚加入客户端收到`0ms`初始化标签、却收到publisher累计时间关键帧的问题。它是浏览器兼容层，不等同于缺失的厂家`github.com/protocol/httpflv`私有实现。

### 17.2 代码修改

| 文件 | 修改内容 |
| --- | --- |
| `live-server/internal/media/server.go` | HTTP-FLV端口改用本项目兼容Server；RTMP、HLS、管理端口和Admin逻辑不变 |
| `live-server/internal/httpflvcompat/server.go` | 新增`.flv`路由、publisher真实性校验、`/streams`兼容查询、CORS/Content-Type及zap客户端结束日志 |
| `live-server/internal/httpflvcompat/writer.go` | 新增每客户端Packet深复制、初始化标签暂存、时间戳归一化和FLV Tag封装 |
| `live-server/internal/httpflvcompat/writer_test.go` | 新增晚加入、初始化顺序、回跳、深复制和最终FLV字节时间戳测试 |

全部新增方法均有中文注释。没有新增数据库字段、写死设备数据或伪造publisher。

### 17.3 静态测试和构建

为避免Windows沙箱默认Go缓存权限影响，测试缓存显式放在`live-server/.cache/go-build`。真实结果：

- `gofmt`：通过；
- `go test ./...`：通过；
- `go vet ./...`：通过；
- `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build`：通过；
- Linux二进制魔数：`7F 45 4C 46`（ELF）；
- 部署文件SHA256：`836eaf423964272c6ee7de442bd5c2aa5f802b20d102e285157af2eeec4bc903`；
- 二进制大小：14328760字节。

单元测试覆盖的关键样本是publisher时间戳`1328341ms`：新客户端最终输出初始化标签`0ms`、关键帧`0ms`、下一帧`40ms`。

### 17.4 Ubuntu部署范围

只替换：

```text
/opt/webmims/live-server-reproduced/bin/live-server
```

只重启：

```text
webmims-live-reproduced.service
```

部署前SHA256为`75434423725ecafdbaf85f0511894638efd1f91d1167a9966080cedff72227d0`，部署后与本地构建一致。服务启动后11000、11001、11002、11003均正常监听。旧`LIVE-Manager.service`及10000～10003没有替换或重启；29088 Nginx配置没有修改。

### 17.5 海康真实链路测试

使用数据库已有设备UUID`3809b4ca-6660-42e6-baeb-8a64220`和设备`192.168.100.120`联调。摄像机密码只从数据库读取，未打印或写入文档。

真实结果：

- VMS `POST /vms/video`：200，返回RTMP 11000、FLV/HLS 29088；
- VMS `/vms/status`：1个真实活动会话；
- live-server `/stat/livestat`：publisher存在且视频字节持续增长；
- 流运行数分钟后才建立HTTP-FLV连接，5秒收到413545字节；
- FLV前12个标签时间戳为`0, 0, 0, 40, 80, 120, 160, 200, 240, 280, 320, 360ms`；
- 其中前3项依次是metadata、AVC sequence header和首个H.264关键帧；
- HLS 11002：200，返回持续更新的m3u8和真实TS分片；
- Ubuntu经29088 HTTPS访问HLS：200；
- 抓取的FLV经`ffprobe`识别为H.264、704x576、25fps。

这证明本次修改已消除“晚加入客户端首关键帧仍使用publisher累计时间”的差异。测试截断FLV文件末尾时`ffprobe`会报告末尾NAL不完整，这是5秒强制停止抓流造成的尾包截断，不是源流编码错误。

### 17.6 页面验证边界

自动浏览器访问`http://localhost:8081/#/twoScreen`时被重定向到登录页。为遵守不读取浏览器本地存储、不绕过登录且不改前端，本次没有冒充已完成登录态页面出画验收。

服务端媒体链路和时间轴已真实通过。当前保留摄像头活动会话，用户可在已登录浏览器刷新`twoScreen`直接复核；如果仍无画面，需要提供F12 Console中mpegts.js的原始错误，本次不继续猜测或修改其他层。

## 18. 2026-08-26 登录页面后的最终根因与修复

用户提供并确认使用本地系统账号后，实际登录`http://localhost:8081/#/twoScreen`复现。浏览器证据表明第17节的时间戳修复是必要但不充分，页面仍无法出画的最终阻断是FLV文件头轨道标志错误。

### 18.1 浏览器原始状态

修复前页面已经完成：

- `/webMims/video`返回200；
- FLV请求返回200并持续接收数据；
- mpegts.js解析`onMetaData`；
- mpegts.js解析AVC Decoder Configuration Record；
- MSE收到`video/mp4;codecs=avc1.4d001e`初始化段。

但视频元素始终是：

```text
paused=false
readyState=0
currentTime=0
buffered=[]
videoWidth=0
videoHeight=0
decodedFrames=0
```

说明`play()`已经执行，网络和AVC配置也正常，但mpegts没有向SourceBuffer提交可播放媒体片段。

### 18.2 根因

原复现Writer沿用了公开LiveGo的固定FLV头：

```text
46 4c 56 01 05 ...
             ^ 0x05 = audio + video
```

真实摄像头流只有H.264视频，没有AAC音频标签。前端mpegts.js 1.7.3在`probe`中按FLV头把`0x04`解析为音轨、`0x01`解析为视频轨；当两种轨道均声明存在时，`_isInitialMetadataDispatched()`要求音频和视频初始化元数据全部完成。由于音频永远不存在，条件永远为false，已收到的视频样本不会进入`onDataAvailable`。

对应前端只读证据位置：

- `mpegts.js:2306-2320`：从FLV头解析`hasAudioTrack/hasVideoTrack`；
- `mpegts.js:2429-2436`：音视频同时声明时等待两个轨道初始化完成；
- `mpegts.js:2502-2505`：条件完成后才提交音视频样本。

这能完整解释“持续下载大量FLV、AVC配置已解析、没有报编码错误，但buffered永远为空”。

### 18.3 只修改live-server的处理

修改`live-server/internal/httpflvcompat/writer.go`：

1. `NewWriter`不再立即写死`0x05`文件头；
2. 等待metadata、AAC/AVC初始化标签和首个真实媒体包组成首批输出；
3. 根据首批真实Packet计算轨道标志；
4. 只有视频写`0x01`；
5. 只有音频写`0x04`；
6. 音视频都有写`0x05`；
7. 如果没有任何媒体轨道则返回错误，不伪造FLV。

`writer_test.go`同步增加video-only和audio+video文件头断言。没有修改Vue、Gin、VMS、数据库或Nginx。

### 18.4 构建与部署

- `go test ./...`：通过；
- `go vet ./...`：通过；
- Linux amd64构建：通过；
- 新二进制SHA256：`f6abc604fefd538ae0cdd19f8e4db392f0120944a086e0d6434985e28c915db4`；
- 新二进制大小：14290255字节；
- 只替换`/opt/webmims/live-server-reproduced/bin/live-server`；
- 只重启`webmims-live-reproduced.service`；
- 11000～11003恢复监听；
- 旧10000系列、VMS、Gin、Vue、数据库和Nginx配置未修改。

### 18.5 页面最终验收

部署后刷新同一个已登录`twoScreen`页面，通过正式`/webMims/video`重新启流，视频元素真实状态变成：

```text
readyState=4
duration=Infinity
paused=false
currentTime=12.65568（持续增长）
buffered=[9.999, 13.959]
videoWidth=704
videoHeight=576
error=null
```

页面已真实显示摄像机画面。直接抓取新版11001进一步确认：

```text
FLV flags=0x01
metadata=0ms
AVC sequence header=0ms
首关键帧=0ms
后续帧=40ms、80ms
```

因此本次页面无画面的根因已经闭环：固定`0x05`错误声明不存在的音轨，导致mpegts.js等待音频初始化；动态轨道标志修复后页面立即出画。

### 18.6 同时发现但未顺手修改的问题

以下问题与本次视频出画无直接关系，遵守范围未修改：

- `GET /webMims/behaviorJobDevice?id=3809...`返回404，页面产生独立`AxiosError`，影响规则框查询，不阻止视频播放；
- WebSocket持续重连，属于报警/位置实时通道，不阻止视频播放；
- `s_mims_screen_video`仍绑定旧设备UUID`3809...`，而设备管理`analysisType=2`列表中的同IP记录是`93c2...`；旧记录仍存在，所以当前点播能成功，但后续应单独审核是否迁移分屏关联。

为A/B验证建立的临时诊断HTML、临时HTTP服务和临时旧版FFmpeg推流均已删除或停止，没有残留测试服务；正式新版视频会话保留供用户继续审核。
