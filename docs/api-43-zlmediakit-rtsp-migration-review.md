# VMS/LiveGo/FFmpeg 向 ZLMediaKit 原生 RTSP 迁移审核方案

> 文档日期：2026-08-28  
> 当前状态：仅调查和设计，等待审核，**尚未修改任何业务源码、前端代码、运行配置或 Ubuntu 服务**。  
> 本文只描述真实现状和待修改项，不把计划中的能力写成已经完成。

## 1. 审核结论

当前复现架构不满足“边缘硬件与 AI 均使用原生 RTSP 推拉流”的最终要求：

```text
摄像机 RTSP
  -> VMS 启动 FFmpeg 拉流
  -> FFmpeg 转封装为 RTMP
  -> 复现 live-server（内嵌 LiveGo）
  -> HTTP-FLV/HLS/RTMP
```

问题不在摄像机 RTSP 地址生成，而在媒体接入层：

1. LiveGo 官方不提供原生 RTSP 推流服务器、RTSP 拉流代理或 RTSP 播放出口；
2. 当前 VMS 因此必须为每路视频启动 FFmpeg，把 RTSP 转成 RTMP；
3. AI 如果只接受和发布原生 RTSP，就无法直接与 LiveGo 对接；
4. 多一层 FFmpeg 进程会增加进程管理、故障点和资源占用；
5. 当前 `vms/analysis` 仍建立在原私有 `codec -aimodel` 的壳上，不是真实的新 AI 服务对接。

建议选择 **ZLMediaKit（ZLM）** 作为新的统一媒体服务器，暂不选择 MediaMTX。ZLM 官方明确支持 RTSP 拉流代理、RTSP 推流客户端/服务器、RTSP/RTMP/HLS/HTTP-FLV/WebSocket-FLV、GB28181 PS/RTP、REST API 和 Web Hook，能够同时满足：

- 摄像机原生 RTSP 接入；
- AI 从媒体服务器拉原生 RTSP；
- AI 向媒体服务器推原生 RTSP；
- 前端继续使用现有 HTTP-FLV，不修改 Vue 代码；
- 后续 GB28181/PS/RTP 接入不再更换媒体服务器。

官方依据：

- LiveGo 官方仅列出 RTMP 上行，以及 RTMP、HTTP-FLV、HLS 下行：[LiveGo README](https://github.com/gwuhaolin/livego)
- ZLMediaKit 官方列出 RTSP 推拉、RTSP 代理、HTTP-FLV、HLS、GB28181/PS/RTP、REST API：[ZLMediaKit README](https://github.com/ZLMediaKit/ZLMediaKit)
- ZLM 官方 REST API（包括动态拉流代理和媒体列表）：[ZLMediaKit RESTful API](https://docs.zlmediakit.com/guide/media_server/restful_api.html)
- ZLM 官方播放地址规则：[ZLMediaKit 播放 URL 规则](https://docs.zlmediakit.com/guide/media_server/play_url_rules.html)
- MediaMTX 官方确认 RTSP 推/拉能力，但其官方下行协议列表不含当前前端需要的 HTTP-FLV：[MediaMTX Introduction](https://github.com/bluenviron/mediamtx/blob/main/docs/1-kickoff/1-introduction.md)

## 2. 为什么当前项目会用 LiveGo

复现工作最初目标是兼容旧 `live_server` 的外部行为。旧服务暴露：

| 端口/接口 | 原用途 |
| --- | --- |
| `10000`，复现并行端口 `11000` | RTMP 推流和播放 |
| `10001`，复现并行端口 `11001` | HTTP-FLV |
| `10002`，复现并行端口 `11002` | HLS |
| `10003`，复现并行端口 `11003` | publisher 状态和 RTMP relay 管理 |

因此复现 `live-server` 使用了公开 LiveGo 协议栈，以最小改动恢复旧 RTMP/HTTP-FLV/HLS 行为。这能兼容旧系统，但不等于它适合新的“全链路原生 RTSP + AI”目标。

## 3. LiveGo 在当前代码中的全部使用位置

### 3.1 `live-server`：直接依赖 LiveGo

| 位置 | 当前用途 | 迁移后的处理 |
| --- | --- | --- |
| `live-server/go.mod` | 锁定 `github.com/gwuhaolin/livego` | ZLM 验收前不删；最终不再作为生产媒体依赖 |
| `live-server/livego.yaml` | 关闭 LiveGo channel key 校验 | ZLM 不使用该文件 |
| `live-server/internal/media/server.go` | 启动 LiveGo RTMP、HLS，并挂接 HTTP-FLV、管理服务 | 生产启动链路由外部 ZLM 进程替代 |
| `live-server/internal/httpflvcompat/server.go` | 从 LiveGo 共享流输出 HTTP-FLV | 由 ZLM HTTP-FLV 直接替代 |
| `live-server/internal/httpflvcompat/writer.go` | 自定义 FLV 时间戳兼容输出 | ZLM 验收播放正常后停用 |
| `live-server/internal/manage/server.go` | `/stat/livestat`、RTMP push/pull relay | VMS 改调 ZLM REST API；必要时保留兼容适配器 |
| `live-server/internal/config/config.go` | 配置 RTMP、HTTP-FLV、HLS、管理端口 | 改由 ZLM `config.ini` 管理媒体端口 |
| `live-server/deploy/server.parallel.conf` | 并行端口 `11000~11003` | ZLM 使用独立端口并行验证，不直接覆盖 |
| `live-server/deploy/webmims-live-reproduced.service` | 启动复现 live-server | ZLM 验收后停用，不立即删除 |
| `live-server/deploy/install-parallel.sh` | 安装复现 live-server | 新增独立 ZLM 安装脚本；原脚本保留回滚 |

### 3.2 VMS：没有导入 LiveGo，但协议和接口强耦合

| 位置 | 当前耦合 | 必须怎样改 |
| --- | --- | --- |
| `vms-server/internal/live/service.go` | 生成 RTMP 推流地址，启动外部进程，等待 LiveGo publisher | 改为调用 ZLM `addStreamProxy` 创建 RTSP 拉流代理；不启动 FFmpeg |
| `vms-server/internal/live/runner.go` | 启动 FFmpeg/codec；轮询 `/stat/livestat` | 拆掉命令进程实现，改为 ZLM REST 客户端与 ZLM 媒体就绪检查 |
| `vms-server/internal/live/resolver.go` | 生成海康/大华摄像机 RTSP 源地址 | 保留，这是正确的设备接入逻辑 |
| `vms-server/internal/live/model.go` | `LiveResponse` 只有 `url/httpFlv/hls` | 对前端继续保持原字段；内部增加 RTSP 地址模型供 AI 使用，不强迫前端改动 |
| `vms-server/internal/config/config.go` | `PaaS.Push/Stat` 假设 RTMP + LiveGo 状态；`Codec` 假设外部程序 | 增加 ZLM API、secret、RTSP/HTTP 公网与内网基址；旧项先保留作回滚开关 |
| `vms-server/cmd/vms/main.go` | 装配 `CommandLauncher` 与 `HTTPPublisherVerifier` | 装配 ZLM 媒体代理客户端；由配置选择旧/新媒体后端 |
| `vms-server/config/server.json` | RTMP `10000`、状态 `10003`、codec 路径 | 新增 ZLM 配置；验收完成后再废弃 codec 配置 |
| `vms-server/deploy/start-with-reproduced-live.ps1` | 强制检查 FFmpeg，设置 `VMS_CODEC_BINARY` 和 LiveGo 地址 | 新增 ZLM 启动脚本，不覆盖原脚本，验收后再标记旧脚本停用 |

### 3.3 Nginx：把前端媒体请求转给 LiveGo

| 位置 | 当前行为 | 迁移后的行为 |
| --- | --- | --- |
| `live-server/deploy/nginx-parallel.conf` | `/live/*.flv` -> `11001`；HLS -> `11002`；状态 -> `11003` | 对外 `29088` 和 URL 不变，只把媒体 upstream 改到 ZLM HTTP 端口 |
| `deploy/nginx/webmims-media.conf` | 原端口 `10001~10003` 的同类代理 | 同步调整部署模板，避免两份配置不一致 |

### 3.4 Gin 和前端：不直接依赖 LiveGo 源码

Gin 的 `POST /webMims/video` 调 VMS；Vue 从响应中取 `httpFlv`，再交给 `mpegts.js` 播放：

- `internal/video/logic.go`
- `internal/video/vms_client.go`
- `internal/video/model.go`
- `webconfigurationproject-main/src/components/player/src/player.vue`
- `webconfigurationproject-main/src/components/video-player/src/video-wrap/video-wrap.vue`
- 一屏、双屏、五屏等页面组件

这部分不需要为了 ZLM 修改前端。VMS 继续返回：

```json
{
  "url": "兼容字段，仍可返回媒体服务器 RTMP 地址",
  "httpFlv": "https://媒体域名:29088/live/流名.flv",
  "hls": "https://媒体域名:29088/live/流名.m3u8"
}
```

Gin 继续映射为前端原有的：

```json
{
  "rtmp": "兼容地址",
  "httpFlv": "https://媒体域名:29088/live/流名.flv",
  "hls": "https://媒体域名:29088/live/流名.m3u8"
}
```

AI 使用的 RTSP 地址是 Go 服务间协议中的独立字段，不要求 Vue 读取，也不把 `rtsp://` 错装进名为 `rtmp` 的字段。

### 3.5 不使用 LiveGo 的部分

- `vdm-server` 的实时语音对讲直接调用海康 SDK，不经过 LiveGo；
- `vdm-server` 历史回放目前使用独立 FFmpeg + 自建 HTTP-FLV，不经过 LiveGo；
- `nmm-server` 未发现 LiveGo 依赖；
- 根 Gin 不导入 LiveGo，只通过 HTTP 调用 VMS。

## 4. FFmpeg/codec 在当前代码中的使用位置

### 4.1 VMS 实时视频：可以由 ZLM 原生 RTSP 代理替代

位置：`vms-server/internal/live/runner.go`

当前每路任务执行的大意是：

```text
ffmpeg -rtsp_transport tcp -i {cameraRtsp}
       -vcodec copy
       -acodec aac ...
       -f flv {liveGoRtmp}
```

替换后：

```text
VMS --HTTP REST--> ZLM /index/api/addStreamProxy
                      url={cameraRtsp}
                      app=live
                      stream={原有流名}
                      enable_rtsp=1
                      enable_hls=1
                      enable_rtmp=1（仅兼容旧返回字段时启用）
```

ZLM 自己拉摄像机 RTSP，并为同一个流生成 RTSP、HTTP-FLV、HLS 等出口。VMS 不再创建 FFmpeg 子进程。

### 4.2 VMS `analysis`：不能继续假装是 FFmpeg 功能

当前 `POST /vms/analysis` 会把 `analysis` 映射成本地模型路径，然后向旧 `codec` 命令追加：

```text
-aimodel {modelPath} -uuid {deviceId}
```

标准 FFmpeg 没有这两个参数。这个接口只是根据旧私有二进制字符串证据恢复的兼容壳，不是真实 AI 推理。

迁移时必须拆分为：

1. VMS/ZLM 创建原始 RTSP 媒体流；
2. Go 的 AI 任务编排把 `inputRtspUrl` 和 `outputRtspUrl` 发给 AI；
3. AI 从 ZLM 拉输入 RTSP；
4. AI 推处理后 RTSP 回 ZLM；
5. Go 根据 ZLM 媒体状态和 AI 状态决定是否返回成功。

不能再通过本地 `-aimodel` 命令启动所谓 AI。

### 4.3 VDM 历史录像：不能和 VMS 一起直接删除

位置：

- `vdm-server/internal/playback/service.go`
- `vdm-server/internal/media/server.go`
- `vdm-server/cmd/vdm/main.go`
- `vdm-server/internal/config/config.go`
- `vdm-server/config/server.json`

当前海康历史回放不是摄像机实时 RTSP。流程是：

```text
海康 SDK NET_DVR_PlayBackByTime_V40
  -> SDK 回调系统头和 PS 数据
  -> 写入 FFmpeg stdin
  -> FFmpeg 解复用 PS、视频 copy、音频转 AAC、封装 FLV
  -> VDM 自建 HTTP-FLV 端口 16663
```

因此直接删除 VDM 的 FFmpeg 会让 `/vdm/playback` 立即失效。若要求整个项目完全去掉 FFmpeg，必须二选一并先实机验证：

#### 方案 A（优先验证）：设备/NVR 历史 RTSP 回放 URL

如果现场海康设备或 NVR 支持按起止时间读取历史录像的 RTSP URL，则 VDM 不再接收 SDK PS 回调，而是把历史 RTSP URL交给 ZLM `addStreamProxy`。这是去掉 FFmpeg 后最简单、最容易维护的方案。

不能只根据厂商常见 URL 猜测支持，必须使用现场设备、固件版本、录像位置和时间段实测 DESCRIBE/PLAY/TEARDOWN。

#### 方案 B：保留 SDK 回放，但开发 PS/RTP 接入适配器

如果设备不提供可用的历史 RTSP 回放 URL，则继续由海康 SDK取历史 PS 数据，在 VDM 内完成 PS/RTP 封装并发送到 ZLM 的 RTP/GB28181 接收入口，再由 ZLM 输出 RTSP/HTTP-FLV。

该方案不使用 FFmpeg，但必须新增真实的 PS/RTP 包装、SSRC、时间戳、序号、结束释放和异常恢复代码，工作量明显大于方案 A。ZLM 官方支持 UDP/TCP RTP 的 PS/TS/ES 输入及协议转换，但 SDK 回调的裸 PS 数据不能未经封装就直接当作 RTSP 推流。

**审核前不能承诺 VDM FFmpeg 已可删除。应先完成方案 A 的现场能力验证；失败后才实施方案 B。**

## 5. MediaMTX 与 ZLMediaKit 的选择

| 条件 | MediaMTX | ZLMediaKit | 当前项目结论 |
| --- | --- | --- | --- |
| RTSP 发布与读取 | 支持 | 支持 | 两者都满足 |
| 代理摄像机 RTSP | 支持 | 支持 | 两者都满足 |
| AI 原生 RTSP 拉/推 | 支持 | 支持 | 两者都满足 |
| HTTP-FLV | 官方协议列表未提供 | 原生支持 | ZLM 可保持前端不变 |
| HLS | 支持 | 支持 | 两者都满足 |
| GB28181 PS/RTP | 不是当前项目的一站式完整能力 | 官方明确支持 | ZLM 更适合后续 VMS |
| REST API/Web Hook | 支持 | 完整支持 | 两者都可控制 |
| 当前改造范围 | 需改前端播放器或增加第二转换服务 | 可保持 `httpFlv` 和 Nginx 出口 | ZLM 风险更低 |

结论：**本项目选 ZLMediaKit。** MediaMTX 适合纯 RTSP/RTMP/HLS/WebRTC 场景，但在“不改现有 HTTP-FLV 前端”和“后续 GB28181”两个约束下不是最小风险方案。

## 6. 目标架构

### 6.1 普通摄像机预览

```text
Vue
  -> POST /webMims/video
Gin
  -> POST /vms/video
VMS
  -> 根据真实设备字段生成 cameraRtsp（内部含凭据，不返回前端）
  -> ZLM addStreamProxy(cameraRtsp, app=live, stream=原流名)
ZLM
  -> 从摄像机原生拉 RTSP
  -> 同源输出 RTSP + HTTP-FLV + HLS
VMS
  -> 确认 ZLM 中真实媒体已注册后返回 url/httpFlv/hls
Vue
  -> 继续播放 httpFlv，不修改代码
```

### 6.2 AI 原生 RTSP

建议流名分开，避免 AI 输出覆盖原始流：

```text
原始流：live/source-{deviceId}-{channel}-{subType}
AI输出：live/ai-{jobId}
```

链路：

```text
摄像机
  -> RTSP
ZLM 原始流
  -> rtsp://{mediaHost}:8554/live/source-...
AI
  -> 原生 RTSP 拉流、解码、推理、编码
  -> RTSP ANNOUNCE/RECORD 推流
ZLM AI 流
  -> rtsp://{mediaHost}:8554/live/ai-...
  -> https://{mediaHost}:29088/live/ai-....flv
Vue
  -> 仍播放 HTTP-FLV
```

AI 部门必须确认它实现的是 **RTSP publisher**，而不只是能打开 RTSP URL。向 ZLM 推流需要执行 RTSP 发布流程；“只能拉 RTSP”不等于“能够推 RTSP”。

### 6.3 建议并行端口

为避免改崩当前运行环境，第一次部署不占用 LiveGo 端口：

| 服务 | 建议验证端口 | 说明 |
| --- | --- | --- |
| ZLM RTSP | `8554` | 摄像机代理输出、AI 拉流、AI 推流 |
| ZLM HTTP/API | `18080` | REST API、HTTP-FLV、HLS；仅内网管理 API |
| ZLM RTMP | `11935` | 只用于兼容与诊断，不作为 AI 主链路 |
| 现有 Nginx HTTPS | `29088` | 保持不变，前端地址不变 |
| 现有 LiveGo | `11000~11003` | 验收阶段继续保留，用于一键回滚 |

主机地址不能写死为 `192.168.1.186`。配置应区分：

- `apiBase`：VMS 在 Ubuntu/WSL 内部访问 ZLM 的地址；
- `rtspPublicBase`：AI 节点实际可达的 RTSP 地址；
- `httpPublicBase`：浏览器经 Nginx 实际可达的 HTTPS 地址；
- `rtspLanBase/httpLanBase`：如确实存在内外网双地址再配置。

更换服务器 IP 时只改配置或环境变量并重启服务，不改 Go 源码。

## 7. 保持现有前端不改的接口原则

### 7.1 前端公开接口不变

以下接口路径、请求方法和现有请求体保持不变：

```text
POST   /webMims/video
POST   /vms/video
DELETE /vms/video
```

`POST /webMims/video` 仍返回 `rtmp/httpFlv/hls`。当前页面实际使用 `httpFlv`，所以 Nginx 外部路径保持：

```text
https://{host}:29088/live/{stream}.flv
```

ZLM 内部真实 HTTP-FLV URL 由 Nginx 转发，Vue 无需知道 ZLM 的 `18080`。

### 7.2 AI 服务间字段必须明确为 RTSP

Go 发给 AI 的任务媒体字段应使用不会误解的名字：

```json
{
  "inputProtocol": "rtsp",
  "inputRtspUrl": "rtsp://media-host:8554/live/source-device-channel-sub",
  "outputProtocol": "rtsp",
  "outputRtspUrl": "rtsp://media-host:8554/live/ai-job-id",
  "videoCodec": "h264",
  "transport": "tcp"
}
```

这里的 URL 由 Go 根据 ZLM 配置和任务流名生成。AI 不能自行猜服务器 IP、端口或流名。

## 8. VMS 改造设计（审核后才实施）

### 8.1 新增媒体后端抽象

不要在 `service.go` 中直接散落 ZLM HTTP 请求。建议定义一个小接口：

```go
type MediaProxy interface {
    Open(ctx context.Context, spec ProxySpec) (ProxySession, error)
    WaitReady(ctx context.Context, app, stream string) error
    Close(ctx context.Context, session ProxySession) error
}
```

保留两套实现用于安全迁移：

- `LegacyCodecProxy`：现有 FFmpeg + LiveGo，仅作为临时回滚；
- `ZLMediaKitProxy`：新的默认目标，实现 REST 控制和 RTSP 地址生成。

首次上线由配置 `media.backend=livego|zlmediakit` 切换。ZLM 完整验收后，下一次单独变更才删除旧实现和 FFmpeg 配置，不能在第一次迁移时同时删掉回滚通道。

### 8.2 Go 调用的 ZLM 官方接口

这些是 ZLMediaKit 已有接口，不是要求 AI 部门开发的新接口：

| 调用方向 | ZLM 官方接口 | 用途 |
| --- | --- | --- |
| VMS -> ZLM | `/index/api/addStreamProxy` | 创建摄像机 RTSP 拉流代理，返回代理 key |
| VMS -> ZLM | `/index/api/getMediaList` | 按 vhost/app/stream 查询真实媒体是否已经注册 |
| VMS -> ZLM | `/index/api/delStreamProxy` | 按 key 删除拉流代理并释放连接 |
| ZLM -> Go（第二阶段可选） | Web Hook | 流注册、注销、无人观看等事件 |

`addStreamProxy` 至少传：

```text
secret        = ZLM API 密钥
vhost         = __defaultVhost__（或项目专用 vhost）
app           = live
stream        = 受控生成的流名
url           = 摄像机真实 RTSP URL
enable_rtsp   = 1
enable_hls    = 1
enable_rtmp   = 1（兼容旧 rtmp 字段期间）
enable_mp4    = 0（普通实时预览不自动录像）
rtp_type      = 0/1，按最终确认的 ZLM 版本定义选择 TCP
timeout_sec   = 配置值
retry_count   = 配置值
```

正式编码前必须以部署时锁定的 ZLM 版本官方 API 页面/接口返回为准，不凭记忆硬编码字段枚举值。

### 8.3 会话与并发规则

当前 VMS 保存的是外部进程 `Process`。ZLM 版应保存：

```text
sessionKey
app
stream
proxyKey
sourceFingerprint（不可逆摘要，不保存到日志）
createdAt
referenceCount 或明确的单会话所有权
```

必须处理：

1. 相同设备、通道、主辅码流的重复 `POST` 幂等复用；
2. 多个前端或 AI 同时使用同一原始流时，不能由一个 `DELETE` 提前删掉其他消费者仍在用的代理；
3. `addStreamProxy` 成功不等于视频可用，必须等 `getMediaList` 出现真实流和视频轨道；
4. 超时必须调用 `delStreamProxy` 清理，不能返回假 200；
5. 服务重启后应通过 ZLM 列表重建或清理自己命名空间下的代理，避免孤儿流；
6. 日志禁止记录 `url`、设备密码、ZLM `secret` 和 AI 输出密钥。

### 8.4 `service.go` 的具体变化

当前：

```text
Resolve RTSP -> build RTMP output -> launcher.Start -> WaitPublished -> 保存 Process
```

目标：

```text
Resolve RTSP -> mediaProxy.Open -> mediaProxy.WaitReady
             -> 生成兼容 HTTP-FLV/HLS 和内部 RTSP 地址
             -> 保存 ProxySession
```

`DELETE /vms/video` 从 `Process.Stop()` 改为经过并发/引用判断后调用 `mediaProxy.Close()`。

### 8.5 `runner.go` 的具体变化

该文件不应继续同时承担“命令进程”和“媒体状态 HTTP”两种职责。审核后可以：

- 把通用 `PublisherVerifier` 改成 `MediaReadyVerifier`；
- 新增一个 `zlmediakit_client.go`，集中处理 REST 请求、响应、超时和脱敏；
- 旧 `CommandLauncher/commandProcess` 在迁移阶段移动到 `legacy_codec.go`，不马上删除；
- ZLM 验收且回滚期结束后，再删除 `legacy_codec.go` 和 `os/exec` 依赖。

这样不会一次改崩现有 VMS，文件数量也保持克制。

## 9. `live-server` 与部署层怎样处理

### 9.1 不直接重写 `live-server`

ZLM 是独立 C++ 媒体服务器，不应该把它强行包装进原 Go `live-server` 进程。建议：

1. 新增独立 `media-server/zlmediakit/` 部署目录；
2. 放置锁定版本说明、`config.ini`、systemd unit、安装/启动/停止/状态/回滚脚本；
3. 当前 `live-server` 文件夹保持不动，直到 ZLM 通过验收；
4. 最终生产不启动 `webmims-live-reproduced.service`；
5. 文档明确它是 legacy fallback，后续再单独决定是否删除源码。

### 9.2 Nginx 只换上游，不换前端地址

目标示意：

```nginx
location ~ ^/live/.+\.flv$ {
    proxy_pass http://127.0.0.1:18080;
    proxy_buffering off;
    proxy_request_buffering off;
    proxy_read_timeout 1h;
}

location ~ ^/live/.+\.(m3u8|ts)$ {
    proxy_pass http://127.0.0.1:18080;
    proxy_buffering off;
}
```

正式配置要根据 ZLM 锁定版本的播放 URL 规则验证 `.flv` 与 `.m3u8` 路径后再落地。切换前用单独测试 server/端口验证，不直接覆盖当前 `29088`。

`/stat/livestat` 不再由前端使用。VMS 改成 ZLM API 后，可以停止代理该路径；若旧运维工具仍使用，则另做兼容状态适配器，不能让 Nginx 假造 LiveGo JSON。

## 10. 去除 FFmpeg 的分阶段执行顺序

### 阶段 0：冻结基线

不改代码，先记录当前一台真实相机的：

- `POST /webMims/video` 请求与响应；
- HTTP-FLV 首帧时间、连续播放、停止行为；
- VMS 会话数、LiveGo publisher 数；
- 摄像机编码：H.264/H.265、音频编码、分辨率、帧率；
- VDM 实时对讲与历史回放是否可用。

### 阶段 1：ZLM 并行安装

- 在 Ubuntu 独立目录安装锁定版本 ZLM；
- 使用 `8554/18080/11935` 等无冲突端口；
- 不停止 LiveGo；
- 手工调用 `addStreamProxy` 拉当前真实摄像机 RTSP；
- 分别验证 ZLM RTSP、HTTP-FLV、HLS；
- 验证不依赖 FFmpeg 进程。

阶段 1 不改 Gin、VMS、VDM、前端。

### 阶段 2：VMS 增加可切换的 ZLM 后端

- 新增 ZLM 客户端与配置；
- 保留现有接口请求体和响应体；
- 默认仍可先指向 legacy，测试环境显式切到 ZLM；
- 更新单元测试、并发测试、超时清理测试和日志脱敏测试；
- 实机验证成功后再把测试环境默认切到 ZLM。

### 阶段 3：前端无修改联调

- 用测试 Nginx 把原 `/live/*.flv` 路径转到 ZLM；
- 检查双屏/一屏/五屏所有播放器；
- 检查“一键停止”是否真正触发 VMS 删除或引用释放；
- 检查多窗口同流不会互相误停；
- 检查 HTTP 4xx/5xx 不被包装成假成功。

### 阶段 4：AI 原生 RTSP 联调

- Go 创建原始流后，把 `inputRtspUrl` 与 `outputRtspUrl` 发给 AI；
- AI 从 ZLM 拉原始 RTSP；
- AI 推处理后 RTSP 回 ZLM；
- Go 等待 AI 输出流在 ZLM 真实注册；
- 浏览器仍通过 ZLM HTTP-FLV 查看 AI 输出；
- 停止任务时同时停止 AI 和释放不再使用的 ZLM 原始流。

### 阶段 5：删除 VMS FFmpeg/LiveGo 生产依赖

只有阶段 1~4 全部通过后：

- 停用 `webmims-live-reproduced.service`；
- 删除 VMS 的 `CommandLauncher` 生产装配；
- 删除 `VMS_CODEC_BINARY` 和相关配置校验；
- 删除生产脚本中的 FFmpeg 检查；
- 保留一个明确期限的安装包和回滚文档，而不是当天删除全部旧文件。

### 阶段 6：单独处理 VDM 历史回放 FFmpeg

- 先验证现场设备历史 RTSP 回放 URL；
- 成功：VDM 改调 ZLM RTSP 代理；
- 失败：设计并实现 SDK PS -> RTP/PS -> ZLM 接入适配器；
- 历史回放新链路实机通过后，才删除 `VDM_FFMPEG_PATH`、本地 FLV registry 和 16663 媒体服务。

VDM 实时语音对讲链路不受此次媒体服务器替换影响，不应顺带修改。

## 11. 预计修改文件清单

以下是审核通过后的预计范围，不是已经改动：

### 11.1 新增

```text
media-server/zlmediakit/README.md
media-server/zlmediakit/config.ini
media-server/zlmediakit/webmims-zlmediakit.service
media-server/zlmediakit/install.sh
media-server/zlmediakit/smoke.sh
vms-server/internal/live/zlmediakit_client.go
vms-server/internal/live/zlmediakit_client_test.go
```

### 11.2 修改

```text
vms-server/internal/live/service.go
vms-server/internal/live/runner.go（迁移阶段拆分；不直接删除旧逻辑）
vms-server/internal/live/model.go
vms-server/internal/config/config.go
vms-server/cmd/vms/main.go
vms-server/config/server.json
vms-server/internal/live/*_test.go
vms-server/internal/server/*_test.go
live-server/deploy/nginx-parallel.conf
deploy/nginx/webmims-media.conf
相关启动/重启/回滚文档
```

### 11.3 第一轮明确不改

```text
webconfigurationproject-main/**
internal/video/**（除非实测证明现有字段映射有问题）
vdm-server/internal/device/**
vdm-server/internal/voice/**
nmm-server/**
数据库表结构
现有 LiveGo 源码
```

### 11.4 VDM 去 FFmpeg 时的第二个独立变更

只有历史回放方案确认后才修改：

```text
vdm-server/internal/playback/service.go
vdm-server/internal/media/server.go
vdm-server/cmd/vdm/main.go
vdm-server/internal/config/config.go
vdm-server/config/server.json
vdm-server/deploy/**
```

## 12. 必须先解决的兼容风险

### 12.1 ZLM 是转协议，不是万能转码器

移除 FFmpeg 后，ZLM 默认转发/转换封装，不负责把所有编码转成浏览器喜欢的编码：

- 当前海康相机已确认 H.264，视频链路适合直接代理；
- 若后续摄像机是 H.265，当前浏览器和 MSE 环境不一定都能播放；
- 若摄像机音频是 G.711，去掉 FFmpeg 的 AAC 转码后，HTTP-FLV/浏览器音频兼容性必须实测；
- AI 输出必须按前端可播放的编码约束输出，建议首期明确 H.264，音频 AAC 或无音频。

这不是增加模拟数据能解决的问题，必须写入设备接入规范。

### 12.2 RTSP 网络端口

RTSP 控制通常使用 TCP 端口，但 RTP 可走 TCP interleaved 或 UDP 动态端口。为了 WSL、NAT、防火墙和多机部署稳定，首期建议统一 `transport=tcp`，实测延迟与并发后再决定是否开放 UDP 端口范围。

### 12.3 ZLM API 密钥与摄像机凭据

- ZLM REST API 仅监听可信网络或由防火墙限制；
- `secret` 不返回前端、不写日志；
- 摄像机 RTSP URL 带用户名密码时，VMS 和 ZLM 日志必须脱敏；
- 不允许前端任意传 `sourceUrl` 给 ZLM，防止 SSRF 和内网探测；
- app/stream 只能由 Go 按受控字符生成。

### 12.4 AI 输出不能覆盖原始流

原始流与 AI 输出必须使用不同 stream 名。Go 还要校验一个 job 只能发布自己的输出路径，避免两个 AI 任务互相抢占。

### 12.5 停止语义

当前前端的停止行为曾存在只销毁播放器、不调用 VMS DELETE 的缺口。媒体服务器替换不会自动修好业务生命周期。正式开发前要再次确认页面关闭、一键停止、切换相机分别会不会调用后端停止接口；如果前端不能修改，后端需利用 ZLM 无人观看 Hook/超时回收，但必须设置保守超时，不能误停 AI 正在使用的共享流。

## 13. 验收清单

### 13.1 普通视频

- 当前真实海康相机由 ZLM 直接拉 RTSP；
- 系统中不存在对应 FFmpeg 子进程；
- ZLM `getMediaList` 有真实视频轨；
- AI/VLC 能通过 ZLM RTSP 地址连续读取；
- 原 Vue 页面无需修改即可通过原 `httpFlv` 字段播放；
- 主码流、子码流、IPC、NVR 通道分别验证；
- 连续切换不同 IP 摄像机不改路由脚本、不改源码；
- 错密码、设备离线、RTSP 超时均返回明确失败，不返回假 URL 成功。

### 13.2 AI

- AI 能拉 `inputRtspUrl`；
- AI 能以 RTSP publisher 身份推 `outputRtspUrl`；
- ZLM 中原始流和 AI 流同时可见且名称不冲突；
- Go 只在 AI 状态和媒体状态都成功后标记任务运行；
- 停止、超时、AI 崩溃后流和任务均能释放；
- 前端可通过 HTTP-FLV 查看 AI 输出。

### 13.3 回归

- `/webMims/video` 请求和响应兼容；
- 前端代码零修改；
- VDM `/vdm/playvoice`、WebSocket 语音对讲不受影响；
- WebMims 其他 CRUD/RBAC 不受影响；
- LiveGo 可通过单一配置切回，直到 ZLM 验收结束；
- 文档记录实际端口、安装目录、systemd 名称、启动/停止/状态/日志命令。

## 14. 需要审核确认的开发边界

建议本次确认以下边界后再动源码：

1. 统一媒体服务器选择 ZLMediaKit；
2. 第一批只改“普通实时视频”链路：VMS + ZLM + Nginx，前端不改；
3. VMS 保持 LiveGo/FFmpeg 回滚开关，首轮不物理删除旧实现；
4. AI 输入和输出都使用 ZLM 原生 RTSP；
5. `POST /webMims/video` 与 `POST/DELETE /vms/video` 的现有前端协议不变；
6. VDM 实时语音不动；
7. VDM 历史录像去 FFmpeg 作为第二个独立任务，先验证设备历史 RTSP 能力；
8. GB28181 以后直接接 ZLM 的 PS/RTP 能力，但本批不假装已经实现 SIP 注册和国标信令。

## 15. 本次实际改动

本次只新增本文档：

```text
docs/api-43-zlmediakit-rtsp-migration-review.md
```

没有修改前端、Gin 业务代码、VMS、VDM、NMM、LiveGo、Nginx、数据库或 Ubuntu 运行服务。
