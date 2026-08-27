# `/vdm/playvoice`、硬件及历史录像接入说明

## 1. 前端现有契约

前端保持原样，启动顺序固定为：

1. `POST /vdm/playvoice`；
2. POST 成功后连接 `/ws`；
3. 浏览器向 WebSocket 发送 8kHz、单声道、16-bit little-endian PCM；
4. 对讲时浏览器播放 WebSocket 收到的设备回调 PCM；
5. 用户停止时关闭 WebSocket，没有单独的 stop HTTP 接口。

因此 VDM 同一进程只维护一个“待绑定/已绑定”的实时语音会话。WebSocket 断开或 30 秒内未连接，都会停止 SDK 对讲并注销设备。相同方法、相同设备的重复 POST 按幂等请求返回现有格式；不同设备在已有会话存活时返回忙碌错误，不能顶掉当前会话。后端用内部会话代次绑定 WebSocket，过期连接断开时不会误释放后续会话。若未来需要多用户并发，必须给协议增加 sessionId；当前前端没有该字段，后端不能凭空区分并发会话。

## 2. 接口和方法

### `POST /vdm/playvoice`

请求字段保持前端拼写：

```json
{
  "method": "talk|broadcast|filecast",
  "device": [{
    "ip": "192.168.1.10",
    "port": 80,
    "username": "admin",
    "password": "***",
    "manufactor": "hk",
    "chn": 1
  }],
  "fileName": "仅 filecast 使用的 UUID",
  "loop": 5
}
```

成功格式：

```json
{"format":"g711u"}
```

- `talk`：严格一台设备，双向语音；设备回调 G711 解码为 PCM 返回浏览器。
- `broadcast`：至少一台设备，同一浏览器 PCM 编码后发送到全部设备；任意设备启动失败会关闭此前已打开的句柄并整体返回失败。
- `filecast`：从语音文件库读取 PCM，320 字节/20ms 分帧，循环结束后自动停止和注销。

### `POST /vdm/playback`

```json
{
  "device": {"ip":"192.168.1.10","port":80,"username":"admin","password":"***","manufactor":"hk","chn":1},
  "startTime":"2026-08-26 12:00:00",
  "endTime":"2026-08-26 12:10:00",
  "format":"flv"
}
```

后端成功登录并启动 `NET_DVR_PlayBackByTime_V40` 后才返回 URL。SDK 回调的系统头和 PS 数据写入 ffmpeg，输出保存于内存流注册表，前端从独立 HTTP-FLV 端口读取。30 秒未拉取、浏览器断开或 ffmpeg 结束都会停止 SDK 回放。

## 3. 代码位置

| 文件 | 作用 |
| --- | --- |
| `internal/device/driver.go` | 厂家路由、海康端口适配、多设备会话回滚和关闭 |
| `internal/device/hikvision_linux.go` | Linux CGO 登录、语音、回放、回调和句柄生命周期 |
| `internal/device/hikvision_bridge_linux.cc/.h` | 对官方 HCNetSDK C++ ABI 的最小桥接 |
| `internal/device/g711.go` | G711U/G711A 与浏览器 PCM 的双向转换 |
| `internal/voice/model.go` | 前端原始请求模型，不改字段名 |
| `internal/voice/service.go` | talk/broadcast/filecast 独立业务方法及 WebSocket 会话绑定 |
| `internal/ws/hub.go` | WebSocket 帧处理；浏览器 PCM 进入硬件，设备 PCM 返回浏览器 |
| `internal/playback/service.go` | 历史 PS 回调到 ffmpeg/FLV 的生命周期 |
| `internal/media/server.go` | HTTP-FLV 流注册、缓存、单客户端输出和清理 |
| `cmd/vdm/main.go` | 只在独立 VDM 中组装上述模块 |

每个公开方法和关键硬件方法均有中文注释。设备模型、语音 Logic、播放 Logic 分开，未把全部功能塞进一个 handler。

## 4. 数据真实性与缺口

真实数据：

- 设备 IP、用户名、密码、厂家、通道来自前端现有设备列表。
- 浏览器 PCM 来自真实麦克风。
- 对讲返回 PCM 来自海康 SDK `byAudioFlag=1` 的设备回调。
- 广播发送通过 `NET_DVR_VoiceComSendData`。
- 历史录像来自 `NET_DVR_SetPlayDataCallBack_V40` 回调。

后端适配数据：

- 前端设备的 `port=80/443` 是现有 HTTP/ONVIF 端口。对 `manufactor=hk`，VDM 内部改用配置的 8000；不修改前端、Gin、数据库。
- `chn<=0` 时使用海康语音通道 1。NVR 下挂 IPC 的真实语音通道可能不是录像通道号，需要根据设备登录返回的 `byStartDTalkChan` 后续扩展；当前请求模型没有 NVR/IP 通道关系字段。

当前没有伪造的数据：

- 没有设备时不会回环浏览器 PCM 冒充设备回调。
- playback 不再返回只含 13 字节 FLV 头的假录像。
- 不生成虚假设备成功、句柄或历史帧。

仍缺数据/资料：

- 实机型号、SDK 端口、语音通道、设备实际音频编码和允许操作时间。
- 大华完整 Linux SDK 头文件、匹配动态库版本、登录/语音/回放 demo。现有原 VDM 导入符号只能证明大华下载能力，不能证明大华语音。
- `.186` 主机的 Nginx 证书路径和系统权限。

## 5. 海康实机验收步骤

1. 确认测试设备可播放声音，现场允许发声，记录型号、IP、SDK 端口和语音通道。
2. 确认设备音频为 G711U 或 G711A、8kHz；其他编码会明确返回不支持。
3. 使用直接 VDM 地址先执行 talk，检查 SDK 登录和 start 返回成功。
4. 连接 `/ws`，发送已知低音量 PCM；确认设备发声。
5. 从设备端讲话；确认浏览器收到并播放回调 PCM。
6. 关闭 WebSocket；检查 `NET_DVR_StopVoiceCom` 和 logout 没有错误。
7. 选两台设备验证 broadcast；其中一台配置错误时应整体失败并释放另一台。
8. 上传短 PCM 验证 filecast 次数和结束释放。
9. 选择确定存在录像的时间段验证 FLV：响应体必须包含真实 FLV tag，浏览器可持续播放，而非只有 `FLV` 文件头。

日志不得记录设备密码；错误日志记录 IP、SDK 阶段和海康错误码，便于对照官方错误码表。

## 6. 后期大华接入方式

拿到完整官方 SDK 后，实现同一个 `device.Driver`：

- `StartVoice`：大华登录、语音回调、PCM/G711 编解码、发送、停止；
- `StartPlayback`：按时间下载/回放并把回调 PS 数据交给已有 playback Logic；
- `Close`：释放大华 SDK 全局资源。

随后只在 `Manager.resolve` 中把 `dh/dahua/大华` 路由到该驱动，HTTP、WebSocket、filecast、ffmpeg 和前端均不需要改。
