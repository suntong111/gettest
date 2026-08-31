# ZLM 视频 404 与失活会话诊断记录

## 1. 本次边界

排查时间：2026-08-29。

本次只检查浏览器、Gin、VMS、`live-server1`、ZLMediaKit 和 Nginx 的实际状态及日志；没有修改前端、Gin、VMS、`live-server1`、ZLM、Nginx、数据库或 Ubuntu 服务，也没有重启或清理现有媒体会话。

用户现场错误：

```text
GET https://127.0.0.1:39088/live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220.flv
404 Not Found
```

## 2. 结论

这次视频出不来不是辅助控制代码造成的，也不是前端地址拼错或 Nginx 39088 路由丢失。

直接原因是：

1. 173-2 的 RTSP 拉流在 `2026-08-29 15:18:04` 出现 `receive rtp timeout`；
2. ZLM 随后注销该流的 HLS、TS、RTMP、FMP4 和 RTSP 全部媒体源；
3. `live-server1` 当前配置为 `retryCount: 0`，本次断流后没有恢复出新的 publisher；
4. VMS 内存中仍保留该会话，后续 `/webMims/video` 直接返回缓存中的旧 FLV 地址，没有再次调用 `live-server1` 创建拉流；
5. 浏览器访问 39088 时，Nginx 可以收到请求，但 ZLM 中已经没有对应媒体，所以最终是 404。

这是“ZLM 真实流已经消失，但 VMS 仍认为会话存在”的状态不一致问题。

## 3. 浏览器现场证据

实际打开：

```text
http://localhost:8080/#/twoScreen
```

页面存在一个 video 元素，但状态为：

```text
readyState=0
videoWidth=0
videoHeight=0
currentTime=0
```

mpegts.js 实际日志：

```text
[IOController] Loader error, code = 404, msg = Not Found
[TransmuxingController] IOException: HttpStatusCodeInvalid, code = 404
视频出错 NetworkError
```

说明页面确实拿到了播放 URL 并启动播放器，但媒体 URL 没有实际内容。

## 4. 三层状态对照

### 4.1 VMS 状态

`GET http://127.0.0.1:16634/vms/status` 返回：

```json
{
  "total": 1,
  "list": [{
    "uuid": "3809b4ca-6660-42e6-baeb-8a64220",
    "streamId": "sub-lan--3809b4ca-6660-42e6-baeb-8a64220",
    "subType": "sub",
    "pushModel": "lan"
  }]
}
```

VMS 认为会话仍存在。

### 4.2 live-server1/ZLM 状态

`GET http://127.0.0.1:19003/stat/livestat` 返回：

```json
{"publishers":[],"players":[]}
```

ZLM 中没有任何 publisher，特别是没有：

```text
live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220
```

所以 VMS 的 1 个会话与 ZLM 的 0 个流已经不一致。

### 4.3 服务状态

检查时：

- `vms-zlmediakit.exe` 正常运行，PID 32652，监听 16634；
- `webmims-live-server1-zlm.service` 为 active/running；
- `webmims-live-server1.service` 为 active/running；
- 两个 Ubuntu 服务自 14:29:54 起没有重启。

因此不是服务进程退出或本次 Gin 重启带走 ZLM。

## 5. 精确断流时间线

ZLM 日志表明，该 RTSP 流在断流前持续向摄像机发送 `GET_PARAMETER` 保活请求：

```text
rtsp://192.168.100.120:554/Streaming/Channels/002/?transportmode=unicast
```

关键日志：

```text
2026-08-29 15:18:04 RtspPlayer.cpp onPlayResult_l | 2 receive rtp timeout
2026-08-29 15:18:04 媒体注销:hls://__defaultVhost__/live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220
2026-08-29 15:18:04 媒体注销:ts://__defaultVhost__/live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220
2026-08-29 15:18:04 媒体注销:rtmp://__defaultVhost__/live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220
2026-08-29 15:18:04 媒体注销:fmp4://__defaultVhost__/live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220
2026-08-29 15:18:04 live secs 2945
2026-08-29 15:18:04 TEARDOWN rtsp://192.168.100.120:554/Streaming/Channels/002/
2026-08-29 15:18:04 媒体注销:rtsp://__defaultVhost__/live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220
```

`live secs 2945` 表示该代理此前已正常运行约 49 分钟。日志能确认的最深层原因是“超过超时时间未收到摄像机 RTP 数据”；本次只读证据无法继续判断是摄像机瞬时停止发流、554 连接抖动，还是 WSL 到摄像机网段短时中断。

## 6. 为什么页面刷新也不能恢复

存在两层失活会话缓存。

### 6.1 VMS 层

`vms-server/internal/live/service.go:85-93`：

```go
existing := s.sessions[key]
if existing != nil {
    return existing.Response, nil
}
```

只要内存 map 中存在会话，VMS 就直接返回旧 URL，不检查 ZLM 中对应流是否仍存在。

`controllerProcess.Done()` 目前只在显式 `Stop()` 后结束；ZLM 内部的 RTSP 代理自行超时退出时，VMS 不会收到退出事件，所以 `removeWhenExited` 也不会触发。

现场 VMS 日志从 15:30 到 15:34 多次显示：

```text
vms video open succeeded
duration=0 或接近 0
```

这正是命中内存缓存、没有重新创建媒体代理的表现。

### 6.2 live-server1 层

`live-server1/internal/control/controller.go:59-79` 对已有 session 同样只增加 `refs` 并返回 `running`，没有调用 `getMediaList` 检查 ZLM publisher 是否仍存在。

即使只修 VMS，让它再次调用 `control/pull`，live-server1 仍可能返回自己的旧 session，因此两个位置都需要处理失活状态，不能只改一层。

## 7. 当前配置放大了问题

以下两份配置都是：

```json
"retryCount": 0
```

- `live-server1/config/server.conf:26`
- `live-server1/config/server.parallel.conf:26`

该值通过 `live-server1/internal/zlm/client.go:102` 原样传给 ZLM `addStreamProxy` 的 `retry_count`。本次真实结果是 RTP 超时后代理没有恢复，因此当前配置不足以支撑摄像机或网络瞬断后的长期运行。

## 8. 与辅助控制修改的关系

上一批辅助控制只修改：

```text
internal/auxiliary/**
internal/ptz/**
```

并只重启 Windows Gin 8092。没有修改或重启 VMS 16634、ZLM、live-server1、39088 Nginx，也没有修改 `/webMims/video`。

ZLM 日志中的 RTSP 拉流超时发生在 15:18:04，是独立的摄像机媒体数据中断。辅助控制修改不是断流触发点。

## 9. 建议修复位置（本次尚未修改）

需要同时修复三个位置：

1. `live-server1/config/server.conf` 和 `server.parallel.conf`
   - 根据当前 ZLM 版本确认 `retry_count` 的无限/长期重试语义后，改为适合生产长连接的值；
   - 不能继续使用断一次即永久消失的配置。
2. `live-server1/internal/control/controller.go`
   - `Open` 命中已有 session 时，先查询 ZLM 中对应 RTSP publisher；
   - publisher 不存在时，删除失活 session/proxy 并重新 `AddPull + WaitReady`；
   - 避免只增加 `refs` 就返回假 `running`。
3. `vms-server/internal/live/service.go` 和 `zlmediakit_launcher.go`
   - VMS 复用已有会话前增加真实媒体存活检查；
   - 流不存在时原子移除旧 session 并重新启动；
   - `Process.Done` 应能反映 ZLM 流自行消失，而不只是显式 Stop。

还应增加以下测试：

- 流建立后 ZLM publisher 消失，再次 Open 必须重建；
- VMS 有 session、ZLM 无流时不得返回旧 URL 作为成功；
- RTSP 瞬断后自动恢复，URL 不变；
- 并发页面同时触发重建时只创建一个代理；
- 重建失败时返回明确 502，不保留假在线会话。

## 10. 本轮未执行的操作

本轮没有为了临时恢复页面而直接清空 VMS 会话或重启 VMS/ZLM。那样只能让当前视频暂时恢复，不能解决下一次 RTP 超时后的同类 404。

待确认后应按第 9 节修改并完成断流恢复测试，再重启正式服务验证。

## 11. 2026-08-31 已实施修改

本节记录用户确认后的实际修改。修复粒度固定为单个 `app/stream`；代码没有在单路断流时重启 ZLM、`live-server1` 或 VMS，也没有清空全局会话表。

### 11.1 live-server1

修改文件：

- `live-server1/internal/zlm/client.go`
  - 新增 `IsReady`，通过 ZLM `getMediaList` 精确检查指定 `vhost/app/stream` 是否存在带视频轨的 RTSP publisher。
- `live-server1/internal/control/controller.go`
  - `Open` 命中内存 session 后不再直接返回 `running`；
  - publisher 存在时继续复用；
  - publisher 不存在时只替换当前 key 的 session，只删除当前 proxy，并以相同流名执行 `AddPull + WaitReady`；
  - 恢复期间用 replacement session 的 `ready` 通道合并同一流的并发请求，其他流不受该恢复过程影响；
  - 重建成功返回内部状态 `restarted`，公开媒体地址规则不变。
- `live-server1/internal/control/controller_test.go`
  - 新增双流测试：模拟 `camera-1` publisher 消失后再次 Open；断言 `camera-1` 只重建一次，同时 `camera-2` 没有发生 DeletePull、没有重复 AddPull且仍为 ready。
- `live-server1/config/server.conf`
- `live-server1/config/server.parallel.conf`
  - `retryCount` 从 `0` 改为 `-1`，传入本次锁定 ZLM 的 `addStreamProxy.retry_count`，允许代理在源端失败后继续重试；单个代理重试不等于重启媒体服务。

### 11.2 VMS

修改文件：

- `vms-server/internal/live/launcher.go`
  - 增加可选 `HealthProcess` 能力，避免影响非 ZLM 测试启动器的既有 `Process` 合约。
- `vms-server/internal/live/zlmediakit_launcher.go`
  - `controllerProcess.Alive` 调用 `GET /stat/livestat?room=live/{stream}`；
  - 只有响应中存在完全相同的 publisher key 才认为会话真实存活。
- `vms-server/internal/live/service.go`
  - VMS 复用缓存会话前先调用 `Alive`；
  - 状态接口不可用时返回媒体不可用错误，不伪造成功；
  - publisher 不存在时只原子删除当前 session，并只停止、重建当前流；
  - 新增256槽按会话键分片锁，同一摄像机的并发 Open 被串行合并，不对所有摄像机使用一把全局重建锁。
- `vms-server/internal/live/service_test.go`
  - 新增两台摄像机会话测试：第一台失活后只启动第一台的新进程，第二台进程保持健康。
- `vms-server/internal/live/zlmediakit_launcher_test.go`
  - 增加精确 room 查询和 publisher 健康结果测试。

### 11.3 启动脚本

修改 `vms-server/deploy/start-with-zlmediakit.ps1`：

- 两处 `Start-Process` 改用 PowerShell 参数表；
- 解决现场执行时续行参数被解析成独立命令、导致 WSL 保活和 VMS 无法启动的问题；
- 端口、环境变量、ZLM地址和业务行为没有改变。

### 11.4 明确未修改

本批次没有修改：

- Vue 前端；
- Gin 的 `/webMims/video` 代码和响应字段；
- Nginx媒体路径；
- 数据库；
- AI接口；
- VDM历史录像；
- 摄像机配置。

## 12. 自动化验证结果

执行并通过：

```text
live-server1: go test ./...
live-server1: go vet ./...
live-server1: go build -buildvcs=false -trimpath ./cmd/live-main
vms-server: go test ./...
vms-server: go vet ./...
vms-server: go build -buildvcs=false -trimpath -o vms-zlmediakit-next.exe ./cmd/vms
```

新增的隔离测试明确覆盖“一路失活、另一正常流不发生删除或重复创建”。这不是用一台实机冒充200台实测；多流隔离由可重复的双流自动化测试证明，现场真实媒体由下节的173-2验证。

## 13. 部署和真实故障注入结果

部署结果：

- Ubuntu `live_main` 已重新构建并安装到 `/opt/webmims/live-server1/bin/live_main`；
- `/etc/webmims/live-server1/server.conf` 已更新为 `retryCount: -1`；
- 只主动重启了 `webmims-live-server1.service` 控制层；正式故障注入期间没有重启ZLM核心、控制层或VMS；
- 新VMS已提升为 `vms-server/vms-zlmediakit.exe`，PID `26520`，监听 `16634`；
- 旧正式VMS已备份到 `backups/vms-zlmediakit-stale-session-fix/vms-zlmediakit-before-api46.exe`；
- Gin `8092`、Vue `8080`、WSL保活和媒体服务均已启动。

真实摄像机：设备名173-2，UUID `3809b4ca-6660-42e6-baeb-8a64220`。验证中没有把摄像机密码或ZLM secret写入文档。

首次联调发现 WSL 为 `192.168.100.0/24` 错选 `192.168.0.80` 源地址，RTSP 554超时；精确修复路由首选源为 `192.168.100.112` 后，ping无丢包且554端口恢复。该问题是现场WSL mirrored networking路由，不是本次会话修复代码错误。

正常拉流结果：

```text
POST /webMims/video: 200
httpFlv: https://127.0.0.1:39088/live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220.flv
publisher: live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220
前端 video: readyState=4, 704x576, paused=false，currentTime持续增长
```

单路故障注入步骤和结果：

1. 通过 `DELETE /control/pull` 精确删除173-2这一条代理；
2. `publishers` 从1变为0；
3. 不重启ZLM、live-server1、VMS，再次调用原 `POST /webMims/video`；
4. 接口返回200，`publishers` 从0恢复为1；
5. publisher key和 `httpFlv` 与删除前完全相同；
6. 前端刷新后重新达到 `readyState=4`、704x576并持续播放。

这次实测证明的是：单条会话失效后，原接口可重建同一条流并恢复前端；没有通过重启整个媒体服务来恢复。整机重启期间仍会断流，服务器启动后自动预热全部200路仍属于独立的持久化恢复任务。

## 14. 2026-08-31 网卡拔插后路由恢复修改

现场再次验证发现：WSL mirrored networking 在网卡断开并重新连接后，会重新生成直连路由。服务器同时存在多个网段地址时，系统可能为摄像机目标选择另一个网段的源 IP。ZLM、live-server1 和 VMS 进程均正常，ZLM 也持续重试，但 RTSP 连接仍会因底层路由源地址错误而超时，最终向前端传递 502。

本次只修改 `live-server1` 的 Ubuntu 部署层：

- 修改 `live-server1/scripts/repair-mirrored-routes.sh`：自动读取本机全局 IPv4 地址和掩码并计算直连网段；路由正确时不操作；同一网段存在多个候选源地址时只报警，不擅自选择。
- 新增 `live-server1/config/route-repair.env`：支持 `auto`、`configured`、`disabled` 三种模式。代码和默认配置中不包含测试摄像机地址、测试网段或固定网卡名。
- 新增 `live-server1/deploy/webmims-live-server1-route.service`：以最小 `CAP_NET_ADMIN` 权限单次检查路由，不重启任何媒体服务。
- 新增 `live-server1/deploy/webmims-live-server1-route.timer`：每 5 秒触发一次幂等检查，用于覆盖网卡拔插后任意时刻发生的路由重建。
- 修改 `live-server1/deploy/install-ubuntu.sh`：安装配置、service 和 timer，并启用 timer。

生产环境若为原生 Ubuntu 且不存在该问题，可设置 `ROUTE_REPAIR_MODE=disabled`。若现场有复杂的同网段多地址情况，则使用 `configured`，通过部署配置填写 `网段,源IP,网卡`，无需修改代码。摄像机增加、减少或地址变化不需要逐台配置；自动模式只维护服务器自身的直连网段路由。

本次没有修改前端、Gin、VMS、Nginx、ZLM源码、AI接口、数据库或摄像机配置。路由修复不会重启 ZLM，因此不会使其他正常摄像机流随单路故障一起重启。

### 14.1 当前 Ubuntu 部署与验证

已将上述脚本、配置和两个 systemd 单元安装到当前 `Ubuntu-24.04`，并启用 `webmims-live-server1-route.timer`。部署没有重启 ZLM 或 live-server1：两者 PID 分别保持为 493、494，启动时间均保持为 08:41:52。

真实验证结果：

1. timer 为 `enabled`、`active`，每 5 秒检查一次；
2. 自动模式根据服务器网卡地址动态算出各直连网段及源地址；
3. 测试前访问当前相机的路由错误选择其他网段源 IP，首次检查后恢复为同网段源 IP，RTSP 554 可连接；
4. 受控注入一次错误源路由后，立即检查能够看到错误源；7 秒后 timer 自动恢复正确源地址；
5. 故障注入前后 ZLM 与 live-server1 的 PID、启动时间均未变化；
6. 前端 `http://localhost:8080/#/twoScreen` 实测视频为 `readyState=4`、704×576、`paused=false`，播放时间从约20秒继续增长到约56秒。

测试命令使用当前测试相机地址仅用于验证，地址没有写入脚本、环境配置或 systemd 单元。以后更换摄像机、服务器 IP 或网段，自动模式会重新依据服务器当时的网卡地址和掩码计算。
