# 当前复现项目推流、拉流与前端播放链路说明

## 1. 结论

当前普通摄像机视频链路中，**主动从摄像机拉流并向媒体服务器推流的程序不是 LiveGo，而是 VMS 启动的 FFmpeg（原系统对应私有 `codec` 程序）**。

复现版 `live-server` 内部使用公开版 LiveGo 协议栈，主要承担以下职责：

1. 接收 VMS/FFmpeg 推送的 RTMP 流；
2. 将已经接收的流转换并分发为 HTTP-FLV；
3. 生成和分发 HLS 播放列表及 TS 分片；
4. 提供 RTMP 播放和可选的 RTMP Relay 中继；
5. 提供 publisher/player 状态，供 VMS 判断推流是否真正成功。

因此不能把当前系统描述成“LiveGo 从摄像机拉流”。准确描述是：

```text
摄像机/NVR
   │
   │ RTSP over TCP
   ▼
VMS 启动 FFmpeg/原 codec
   │
   │ FLV over RTMP
   ▼
复现版 live-server（内嵌 LiveGo）
   ├── RTMP
   ├── HTTP-FLV
   ├── HLS
   └── publisher/player 状态
   │
   │ HTTP-FLV 或 HLS
   ▼
Nginx HTTPS 媒体出口
   │
   │ 当前前端主要取 HTTP-FLV
   ▼
Vue 前端 mpegts.js/flv.js 播放器
```

## 2. 各服务在视频链路中的职责

| 服务/组件 | 是否主动拉摄像机 | 是否主动推 RTMP | 主要职责 |
|---|---:|---:|---|
| Gin `webMims` | 否 | 否 | 接收前端 `/webMims/video`，查询设备数据库，调用该设备配置的 VMS |
| 复现版 VMS | 是 | 是 | 生成 RTSP 地址，启动 FFmpeg/codec，管理进程和流会话，等待 publisher 上线 |
| FFmpeg | 是 | 是 | RTSP TCP 拉流；普通视频直接复制视频码流；封装 FLV 后推送 RTMP |
| 原系统私有 `codec` | 是 | 是 | 原系统的媒体执行程序；除了普通转推，还包含私有 AI 参数能力 |
| 复现版 `live-server` | 否，普通链路不拉摄像机 | 通常否 | 接收 RTMP，输出 HTTP-FLV/HLS/RTMP，并维护流状态 |
| LiveGo Relay | 可拉远端 RTMP，但不是摄像机 RTSP | 可转推远端 RTMP | `/control/pull`、`/control/push` 可选中继功能，普通点播链路没有调用 |
| Nginx | 否 | 否 | 将 HTTPS 29088 请求转发到 LiveGo 的 FLV、HLS、状态端口 |
| Vue 播放器 | 否 | 否 | 使用 HTTP-FLV 地址拉取并播放；当前主播放器使用 mpegts.js |

## 3. 普通视频从前端点击到画面显示的完整过程

### 3.1 前端请求 Gin

前端调用：

```http
POST /webMims/video
Content-Type: application/json
```

前端主要传递：

```json
{
  "uuid": "设备UUID",
  "subType": "sub",
  "pushModel": "lan"
}
```

字段含义：

| 字段 | 含义 |
|---|---|
| `uuid` | 设备唯一标识，Gin 据此查询设备表 |
| `subType` | `main` 为主码流，`sub` 为辅码流 |
| `pushModel` | `lan` 选择内网推流/播放配置，`wan` 选择外网配置 |

相关代码：

- `webconfigurationproject-main/src/api/video/video.ts`
- `internal/video/handler.go`
- `internal/video/logic.go`
- `internal/video/repository.go`

### 3.2 Gin 查询设备并调用 VMS

Gin 根据 `uuid` 从真实设备表读取以下字段：

- 摄像机 IP、端口、用户名、密码；
- 厂家 `manufacturer`；
- 设备类型 `deviceType`；
- VMS 地址 `vmsUrl`；
- 通道号；
- 如通过 NVR 取流，还会读取 NVR IP、NVR 密码和 NVR 通道。

然后调用该设备配置的：

```http
POST http://{vmsUrl}/vms/video
X-Subject-Saas: webMims
```

当前本地复现节点通常配置为：

```text
127.0.0.1:16634
```

Gin 只负责业务编排，不直接执行 FFmpeg，也不直接把媒体字节转给浏览器。

### 3.3 VMS 生成摄像机 RTSP 地址

海康设备当前规则：

```text
rtsp://用户名:密码@设备IP:554/Streaming/Channels/{channel}{streamIndex}?transportmode=unicast
```

- 海康视频 RTSP 端口固定使用 `554`；
- `01` 表示主码流；
- `02` 表示辅码流；
- 海康 SDK `8000` 是 VDM 语音对讲/厂家 SDK 登录端口，不是视频 RTSP 端口。

大华设备当前规则：

```text
rtsp://用户名:密码@设备IP:端口/cam/realmonitor?channel={channel}&subtype={subtype}
```

- `subtype=0` 表示主码流；
- `subtype=1` 表示辅码流；
- 当前大华规则使用请求/设备传入的端口，后续批量接入前应保证设备表端口语义正确。

地址生成代码位于：

- `vms-server/internal/live/resolver.go`

### 3.4 VMS 启动 FFmpeg/codec

当前复现 VMS 启动脚本设置：

```powershell
$env:VMS_CODEC_BINARY = $FFmpegPath
```

因此目前普通视频实际执行程序是配置路径下的标准 FFmpeg，而不是 LiveGo。

普通视频的核心参数为：

```text
-rtsp_transport tcp
-i {摄像机RTSP地址}
-vcodec copy
-acodec aac
-ar 44100
-strict 2
-ac 1
-f flv
{RTMP输出地址}
```

含义如下：

| 参数 | 用途 |
|---|---|
| `-rtsp_transport tcp` | 使用 TCP 从摄像机读取 RTSP，避免 UDP 丢包造成花屏或中断 |
| `-i` | 摄像机或 NVR 的 RTSP 输入地址 |
| `-vcodec copy` | 普通视频不重新编码，直接复制摄像机视频码流 |
| `-acodec aac` | 将音频输出为 AAC |
| `-ar 44100` | 音频采样率 44100 Hz |
| `-ac 1` | 单声道 |
| `-f flv` | 使用 FLV 容器封装，用 RTMP 协议推送 |

实现位于：

- `vms-server/internal/live/runner.go`
- `vms-server/deploy/start-with-reproduced-live.ps1`

### 3.5 FFmpeg 向 LiveGo 推送 RTMP

当前复现环境使用：

```text
rtmp://{WSL地址}:11000/live/{streamName}
```

其中 `streamName` 由 VMS 根据码流类型、网络模式和设备标识生成。LiveGo 只在 11000 等待并接收这一路 RTMP publisher。

VMS 启动 FFmpeg 后不会立即伪造成功响应，而是查询：

```text
http://{WSL地址}:11003/stat/livestat
```

只有 LiveGo 状态中出现对应 publisher 后，VMS 才向 Gin 返回播放地址。若摄像机登录失败、RTSP 不通、FFmpeg 退出、RTMP 端口不通或 publisher 超时，点播接口应返回失败。

### 3.6 LiveGo 分发媒体

复现版 `live-server` 使用：

```go
github.com/gwuhaolin/livego/protocol/rtmp
github.com/gwuhaolin/livego/protocol/hls
github.com/gwuhaolin/livego/protocol/rtmp/rtmprelay
```

它启动以下服务：

| 端口 | 协议/功能 | 数据来源 |
|---:|---|---|
| `11000` | RTMP 接收与播放 | VMS/FFmpeg 推流 |
| `11001` | HTTP-FLV | 从 LiveGo 已接收的 RTMP 流分发 |
| `11002` | HLS | 从 LiveGo 已接收的 RTMP 流生成 m3u8/TS |
| `11003` | 状态和 RTMP Relay 控制 | publisher/player 注册表 |
| `16670` | live-server 自身管理 HTTP | 独立管理接口，不是媒体播放口 |

配置及实现位于：

- `live-server/deploy/server.parallel.conf`
- `live-server/internal/media/server.go`
- `live-server/internal/manage/server.go`

### 3.7 Nginx 对浏览器提供 HTTPS 地址

Nginx 监听：

```text
https://127.0.0.1:29088
```

转发规则为：

| 浏览器请求 | Nginx 上游 |
|---|---|
| `/live/{name}.flv` | `http://127.0.0.1:11001` |
| `/live/{name}.m3u8`、TS 分片 | `http://127.0.0.1:11002` |
| `/stat/livestat` | `http://127.0.0.1:11003/stat/livestat` |

配置位于：

- `live-server/deploy/nginx-parallel.conf`

### 3.8 Gin 向前端返回三种地址

VMS 返回：

```json
{
  "url": "rtmp://WSL地址:11000/live/流名称",
  "httpFlv": "https://127.0.0.1:29088/live/流名称.flv",
  "hls": "https://127.0.0.1:29088/live/流名称.m3u8"
}
```

Gin 为兼容前端，将 VMS 的 `url` 映射为前端响应中的 `rtmp`：

```json
{
  "rtmp": "rtmp://WSL地址:11000/live/流名称",
  "httpFlv": "https://127.0.0.1:29088/live/流名称.flv",
  "hls": "https://127.0.0.1:29088/live/流名称.m3u8"
}
```

浏览器不能原生直接播放 RTMP。当前页面实际取 `httpFlv`，交给 `mpegts.createPlayer()`；部分旧播放器组件使用 flv.js。HLS 地址虽然返回，但当前主要监控页面不是优先使用 HLS。

前端相关代码：

- `webconfigurationproject-main/src/components/video-player/src/video-wrap/video-wrap.vue`
- `webconfigurationproject-main/src/views/one-screen/cpns/play-1.vue`
- `webconfigurationproject-main/src/views/two-screen/cpns/player.vue`

## 4. LiveGo 的 `/control/push` 和 `/control/pull` 是什么

复现版 LiveGo 保留两个 RTMP 中继控制接口：

### 4.1 `/control/push`

作用：将 LiveGo 本机已经存在的一路 RTMP 流转推到另一台远端 RTMP 服务器。

```text
本机 LiveGo 已有流 -> LiveGo rtmprelay -> 远端 RTMP 服务
```

它不是当前摄像机点播的主动推流入口。普通点播由 VMS/FFmpeg 直接推送到 11000。

### 4.2 `/control/pull`

作用：从另一台 RTMP 服务器拉取一路 RTMP 流，并转入本机 LiveGo。

```text
远端 RTMP 服务 -> LiveGo rtmprelay -> 本机 LiveGo 流
```

它拉的是 RTMP，不是海康/大华摄像机 RTSP。当前 `/webMims/video` 没有使用该接口。

所以，即使代码中存在 `control/push`、`control/pull`，也不能据此认为当前摄像机推流使用的是 LiveGo。

## 5. 当前普通视频、AI 视频和 GB28181 的区别

### 5.1 普通摄像机视频：已具备实现链路

```text
RTSP摄像机 -> VMS/FFmpeg -> RTMP -> LiveGo -> HTTP-FLV -> Nginx -> 浏览器
```

只要设备账号、RTSP 地址、网络、FFmpeg、11000 和 29088 正常，该链路可以工作。

### 5.2 AI 视频：当前只有旧协议外壳，标准 FFmpeg 不能完成真实 AI

VMS 在 `AIModel` 不为空时会生成：

```text
-tune zerolatency
-preset ultrafast
-g 25
-c:v libx264
-aimodel {模型}
-uuid {任务标识}
```

其中 `-aimodel`、`-uuid` 不是标准 FFmpeg 参数，而是原系统私有 `codec` 的扩展能力。当前启动脚本配置的标准 FFmpeg 不识别这些参数，因此：

- 普通视频转推可以使用标准 FFmpeg；
- 真实 AI 分析不能宣称已经由标准 FFmpeg 实现；
- 后续需要拿到原私有 `codec`，或者由新的 AI 程序提供解码、推理、结果上报和可选的转码推流能力；
- LiveGo 只传输 AI 处理后的媒体，不加载模型，也不执行目标检测。

### 5.3 GB28181：当前未形成实际国标收流链路

当前复现配置中保留了 RTP 端口范围等字段，但复现 VMS 尚未完成：

- SIP 注册；
- INVITE/ACK/BYE 信令；
- 设备目录和通道管理；
- RTP/PS 收流；
- PS 解复用和转封装；
- 国标流到 LiveGo 的完整发布流程。

因此目前实际可用的摄像机输入方式是 RTSP，而不是 GB28181。后续如果 AI 部门直接读取摄像机流，当前可向其提供 RTSP 地址；若要求国标输入，还需要单独开发或引入 GB28181 网关。

## 6. 当前复现环境端口总表

| 服务 | 当前复现端口 | 用途 |
|---|---:|---|
| Gin/webMims | `8092` | 前端业务 API |
| VMS | `16634` | 视频会话控制、启动/停止 FFmpeg |
| VDM | `16662` | 语音对讲，与视频推拉流分开 |
| live-server RTMP | `11000` | FFmpeg 推流入口及 RTMP 播放 |
| live-server HTTP-FLV | `11001` | FLV 原始分发端口 |
| live-server HLS | `11002` | HLS 原始分发端口 |
| live-server 状态/Relay | `11003` | publisher/player 状态和中继控制 |
| live-server 管理接口 | `16670` | 独立管理 HTTP |
| Nginx 媒体出口 | `29088` | 浏览器 HTTPS FLV/HLS/状态入口 |

旧版兼容环境曾使用：

| 服务 | 旧版端口 |
|---|---:|
| RTMP | `10000` |
| HTTP-FLV | `10001` |
| HLS | `10002` |
| 状态/Relay | `10003` |
| Nginx HTTPS | `28088` |

复现版当前应统一使用 `11000～11003 + 29088`。不能只把播放地址改成 29088，却仍向旧 10000 推流；也不能把新旧端口混合使用。

## 7. 当前配置来源

VMS 启动脚本会自动读取 WSL 当前地址，并设置：

```text
VMS_SERVER_PORT=16634
VMS_CODEC_BINARY={本机FFmpeg路径}
VMS_PAAS_PUSH={WSL地址}:11000
VMS_PAAS_PUSH_LAN={WSL地址}:11000
VMS_PAAS_PULL=https://127.0.0.1:29088
VMS_PAAS_PULL_LAN=https://127.0.0.1:29088
VMS_PAAS_STAT=http://{WSL地址}:11003/stat/livestat
```

启动文件：

```text
vms-server/deploy/start-with-reproduced-live.ps1
```

WSL 重启导致地址变化时，应重新执行该脚本，让 VMS 获取新地址。摄像机 IP 不是写在该脚本中的，摄像机切换由前端传入的设备 UUID和数据库设备记录决定，不应为每台摄像机修改脚本。

## 8. 播放失败时按链路定位

| 现象 | 优先检查 |
|---|---|
| `/webMims/video` 404 | Gin 是否为最新复现服务、路由是否注册、前端代理是否指向 8092 |
| VMS 返回 RTSP/login 错误 | 设备 IP、用户名、密码、厂家、RTSP 554、通道和主辅码流 |
| VMS 返回 publisher timeout | FFmpeg 是否退出、WSL 地址是否变化、11000 是否可达、11003 是否出现 publisher |
| 接口返回地址但页面一直加载 | 29088 TLS 证书、CORS、HTTP-FLV 是否持续返回字节、浏览器播放器错误 |
| HLS 404 | publisher 是否存在、11002 是否监听、m3u8 是否已生成 |
| AI 命令启动失败并提示未知参数 | 当前使用标准 FFmpeg，不支持私有 `-aimodel` 参数 |
| VDM 对讲失败 | 这是海康 SDK 8000/语音编码/WebSocket 链路问题，不是 RTSP 554 或 LiveGo 视频链路问题 |

验证成功不能只看 `/webMims/video` 返回 200，还应同时确认：

1. FFmpeg 进程持续运行；
2. `11003/stat/livestat` 中存在对应 publisher；
3. `https://127.0.0.1:29088/live/{stream}.flv` 持续返回媒体字节；
4. 浏览器播放器开始解码并显示画面；
5. 停止视频后 FFmpeg 和 publisher 被释放。

## 9. 哪些是当前真实实现，哪些不能当成已完成能力

| 能力 | 当前结论 |
|---|---|
| 海康/大华 RTSP 地址生成 | 已有代码实现 |
| VMS 启动标准 FFmpeg | 已有代码和启动配置 |
| 普通视频 RTSP 拉流 | 真实执行，不是模拟接口 |
| 普通视频 RTMP 推流 | 真实执行，不是模拟接口 |
| LiveGo 接收 RTMP | 真实实现 |
| HTTP-FLV/HLS 输出 | 真实实现 |
| 前端 HTTP-FLV 播放 | 前端真实使用 mpegts.js/flv.js |
| LiveGo RTMP Relay | 已实现控制能力，但不在普通点播主链路使用 |
| AI 模型推理 | 未由当前标准 FFmpeg 实现，不能标记完成 |
| GB28181 拉流 | 未完成 |
| VDM 语音对讲 | 独立链路，不属于 LiveGo 推拉流 |

## 10. 本文核对的关键文件

| 文件 | 核对内容 |
|---|---|
| `internal/video/logic.go` | Gin 查询设备并调用 VMS 的业务流程 |
| `internal/video/vms_client.go` | Gin 请求 `/vms/video` 的协议 |
| `vms-server/internal/live/resolver.go` | 海康、大华 RTSP 地址规则 |
| `vms-server/internal/live/runner.go` | FFmpeg/codec 参数和进程启动方式 |
| `vms-server/internal/live/service.go` | 推流会话、播放地址和 publisher 确认 |
| `vms-server/deploy/start-with-reproduced-live.ps1` | 当前 16634、11000、11003、29088 配置 |
| `live-server/internal/media/server.go` | LiveGo RTMP、HTTP-FLV、HLS 服务装配 |
| `live-server/internal/manage/server.go` | 状态以及 `/control/push`、`/control/pull` |
| `live-server/deploy/server.parallel.conf` | 11000～11003 监听配置 |
| `live-server/deploy/nginx-parallel.conf` | 29088 HTTPS 媒体代理 |
| `webconfigurationproject-main/src/components/video-player/src/video-wrap/video-wrap.vue` | 前端 mpegts.js HTTP-FLV 播放 |

## 11. 最终判断

当前复现项目的媒体技术选型可以概括为：

```text
输入：海康/大华 RTSP
拉流与主动推流：VMS 调用 FFmpeg（原版为私有 codec）
推流协议：RTMP
媒体服务器：复现版 live-server，内部使用公开 LiveGo
浏览器分发：HTTP-FLV 为主，HLS 为备用
HTTPS 出口：Nginx 29088
前端播放器：mpegts.js 为主，旧组件存在 flv.js
AI：当前标准 FFmpeg 未实现真实推理
GB28181：当前复现代码未完成
语音对讲：VDM + 厂家 SDK/WebSocket，和 LiveGo 视频链路无关
```

本文件仅整理现有代码与配置，没有修改前端、Gin、VMS、VDM 或 live-server 业务代码。
