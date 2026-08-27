# API 14：视频窗口配置、视频点播与硬件/ZLMediaKit 对接

> **历史方案提示（2026-08-25）**：本文第3～14节记录的是取得原VMS真实协议前的ZLMediaKit兼容方案，现已停止使用。当前生产代码已经删除`media_client.go/getMediaList/addStreamProxy`，改为原链路`Gin -> 独立VMS /vms/video -> live_main`，并完成28088 HTTPS实机播放验证。当前实施以`docs/api-25-webmims-video-vms.md`为准；本文保留用于说明为什么旧方案被替换。

## 1. 两个接口不能混淆

用户提供的 `{rtmp,httpFlv,hls}` 正式响应属于 `POST /webMims/video`，不属于 `GET /webMims/screen/video`。

| 接口 | 真实职责 | 返回格式 |
| --- | --- | --- |
| `GET/POST/PUT/DELETE /webMims/screen/video` | 保存大屏窗口绑定的设备 | `{total,screenVideoList}`、`{uuid}` 或 `{msg}` |
| `POST /webMims/video` | 点播指定设备并返回播放地址 | `{rtmp,httpFlv,hls}` |

前端 `two-screen.ts`、`five-screen.ts` 使用 `/screen/video` 做窗口 CRUD；`api/video/video.ts` 使用 `/video` 点播；播放器从后者解构 `httpFlv`。因此没有修改 `/screen/video` 的返回格式，也没有修改任何 Vue 文件。

## 2. `/screen/video` CRUD 状态

该接口已由独立 `internal/screenvideo` MVC 模块完成：

| 方法 | 功能 | RBAC |
| --- | --- | --- |
| GET `/webMims/screen/video` | 分页查询窗口绑定 | `810` |
| POST `/webMims/screen/video` | 新增窗口绑定 | `810` |
| PUT `/webMims/screen/video` | 修改窗口绑定 | `810` |
| DELETE `/webMims/screen/video?id=...` | 删除窗口绑定 | `810` |
| POST `/webMims/screen/videoList` | 批量配置/一键停止 | `810` |

它使用 `s_mims_screen_video.uuid/channelId/deviceUuid/subType/screenType`。完整 CRUD 见 `docs/api-10-screen-video.md`。

## 3. 硬件链路分析

浏览器不能直接播放摄像机 RTSP，实际链路应为：

```text
Vue 播放器
  -> POST /webMims/video（设备 UUID）
  -> Gin 查询 s_mims_device 并形成 RTSP
  -> 媒体服务 getMediaList / addStreamProxy
  -> 摄像机或 NVR 的 RTSP
  -> 媒体服务输出 RTMP、HTTP-FLV、HLS
```

原 `aiVideoMonitorProject/mims_srv/controller/camera.go` 确实拼接海康/大华 RTSP，并调用带 `secret/vhost/app/stream/url` 的 `/index/api/addStreamProxy`。接口形态与 ZLMediaKit 高度一致，本次按“ZLMediaKit 兼容 API”实现。但仓库没有媒体服务器源码和正式部署配置，所以具体版本、端口和 secret 仍不能当作已确认事实。

## 4. 示例设备真实数据

`d7db200d-1281-4f60-be1c-3925fdf` 当前数据：

| 字段 | 真实值 | 用途 |
| --- | --- | --- |
| `ip` | `192.168.1.84` | 摄像机 RTSP 主机 |
| `manufacturer` | `hk` | 海康 RTSP 规则 |
| `deviceType` | `ipc` | 直连摄像机 |
| `status` | `online` | 数据库当前状态 |
| `vmsUrl` | `127.0.0.1:6633` | 旧 VMS 端点，不是完整 RTSP URL |
| `nvrIp` | 空 | 不经 NVR |

用户名和密码存在数据库中，但文档及日志不记录密码。本次未修改数据库结构。

## 5. POST `/webMims/video`

请求：

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "d7db200d-1281-4f60-be1c-3925fdf"
}
```

响应严格保持前端格式：

```json
{
  "rtmp": "rtmp://127.0.0.1:10000/live/sub-lan--d7db200d-1281-4f60-be1c-3925fdf",
  "httpFlv": "https://192.168.138.198:28088/live/sub-lan--d7db200d-1281-4f60-be1c-3925fdf.flv",
  "hls": "https://192.168.138.198:28088/live/sub-lan--d7db200d-1281-4f60-be1c-3925fdf.m3u8"
}
```

流名为 `{subType}-{pushModel}--{deviceUuid}`。

## 6. 媒体注册流程

配置 `MEDIA_CONTROL_API` 和 `MEDIA_SECRET` 后：

1. 校验 `cmd=play`、`sub/main`、`lan/wan`；
2. 查询 `s_mims_device`；
3. 调用 `getMediaList` 查询同名流；
4. 已存在则复用；
5. 不存在则调用 `addStreamProxy`；
6. 媒体服务返回 `code=0` 后才返回播放地址；
7. 注册失败返回 502，不假装成功。

`addStreamProxy` 参数包含 `secret/vhost/app/stream/url/enable_hls/enable_mp4/retry_count`。密码、secret、完整 RTSP 都不会进入 zap 日志。

## 7. RTSP 规则

优先使用 `vmsUrl` 中完整的 `rtsp://` 或 `rtsps://`。否则：有 `nvrIp` 时使用 NVR 参数；没有时使用 IPC 参数；未知厂商不猜测，返回 422。

海康：

```text
主码流 rtsp://user:password@host:554/Streaming/Channels/{channel}01
子码流 rtsp://user:password@host:554/Streaming/Channels/{channel}02
```

大华：

```text
主码流 rtsp://user:password@host:554/cam/realmonitor?channel={channel}&subtype=0
子码流 rtsp://user:password@host:554/cam/realmonitor?channel={channel}&subtype=1
```

直连 IPC 的 channel 为 1；经过 NVR 时使用 `nvrChannel`。

## 8. 上线配置

```powershell
$env:MEDIA_CONTROL_API='http://媒体服务器IP:控制端口/index/api'
$env:MEDIA_SECRET='ZLMediaKit配置中的api.secret'
$env:MEDIA_VHOST='__defaultVhost__'
$env:MEDIA_APP='live'
$env:MEDIA_RTMP_BASE='rtmp://客户端可达IP:10000'
$env:MEDIA_PUBLIC_BASE='https://浏览器可达IP:28088'
$env:MEDIA_REQUIRE_REGISTRATION='true'
go run ./cmd/server
```

生产注意事项：

- `127.0.0.1` 对浏览器表示浏览器自己的机器，生产地址必须可达；
- HTTPS 页面不能播放 HTTP-FLV 混合内容，媒体服务需提供 HTTPS；
- Gin 必须能访问摄像机/NVR 554 端口及媒体控制端口；
- 浏览器必须能访问 `MEDIA_PUBLIC_BASE`；
- secret 只能放环境变量或密钥系统，不能放前端。

## 9. 兼容与严格模式

当前未提供正式控制 API 和 secret，本地处于兼容模式：查询真实设备并按正式规则生成地址，但不调用媒体服务，日志明确写 `media_registered=false`。地址只是协议约定，不证明真实流已启动。

硬件联调和生产应设置 `MEDIA_REQUIRE_REGISTRATION=true`。此时未配置控制 API 返回 503，注册失败返回 502，RTSP 参数不足返回 422，不会返回无法证明可播放的地址。

## 10. RBAC

真正点播接口新增 RBAC，拥有以下任一权限即可调用：

| 权限 | 页面 |
| --- | --- |
| `810` | 一屏至五屏监控播放器 |
| `800` | 主页组态播放器 |
| `200` | 组态编辑预览 |

无 token 返回 418，无权限返回 403。`/screen/video` CRUD 仍只要求 `810`。

## 11. MVC 与代码位置

| 层 | 文件 | 职责 |
| --- | --- | --- |
| Model | `internal/video/model_request.go` | 点播请求模型 |
| Model | `internal/video/model_response.go` | 三种播放地址响应模型 |
| Model | `internal/video/model_device.go` | 数据库设备取流模型 |
| Repository | `internal/video/repository.go` | 查询设备硬件连接字段 |
| Logic | `internal/video/logic.go` | 参数、RTSP、流名、播放地址规则 |
| 第三方适配 | `internal/video/media_client.go` | `getMediaList/addStreamProxy` |
| Controller 公共 | `internal/video/handler.go` | 超时、错误、操作者 |
| Controller 方法 | `internal/video/handler_play.go` | 独立 Play 方法及 Gin 中文注释 |
| 错误 | `internal/video/errors.go` | 独立业务错误 |
| 配置 | `config/config.go` | 媒体环境变量 |
| 路由 | `internal/router/router.go` | 点播 RBAC |
| 装配 | `cmd/server/main.go` | 分层依赖注入 |

## 12. 日志

成功记录操作者、设备 UUID、流名、`media_registered` 和不含密码的旧 VMS 端点。失败记录设备 UUID 和业务错误。日志不记录摄像机/NVR 密码、媒体 secret 和完整 RTSP。

## 13. 缺失、伪造和默认值

### 当前缺失

- 正式媒体控制 API 地址和 `api.secret`；
- `127.0.0.1:6633` 旧 VMS 的协议文档；
- 媒体服务真实版本和端口配置；
- `manufacturer=other` 的 RTSP 模板；
- NVR 独立用户名字段；
- 数据库没有流实例或代理 key 表。

### 没有伪造

- 设备和窗口绑定均来自数据库；
- 未配置控制 API 时不声称媒体注册成功；
- 未向数据库写入虚假播放地址或测试流；
- 未调用未经确认的硬件地址。

### 可覆盖的默认配置

- `MEDIA_RTMP_BASE=rtmp://127.0.0.1:10000`；
- `MEDIA_PUBLIC_BASE=https://192.168.138.198:28088`；
- `MEDIA_VHOST=__defaultVhost__`；
- `MEDIA_APP=live`；
- `MEDIA_REQUIRE_REGISTRATION=false`（当前兼容模式）。

## 14. 验证

- `go test ./...` 通过；
- 海康 IPC、海康 NVR、大华 RTSP 规则已有单元测试；
- 未知厂商拒绝猜测的测试通过；
- 返回格式保持 `{rtmp,httpFlv,hls}`；
- 前端文件未修改。
