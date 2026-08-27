# API 17：原后台设备、PTZ 与视频链路复现修改方案

## 1. 文档目的

本文初版是在**不修改任何代码、前端和数据库**的前提下，对当前 Gin、现有接口 MD、Vue 调用方式以及已提供的原后台升级包进行对照审查；后续实施进度也统一追加在本文：

- 为复现原后台，哪些现有接口需要修改；
- 哪些接口可以保持不变；
- 哪些接口目前缺失，需要新增；
- 每个接口后续应如何按 Gin MVC 分层实现；
- 应使用哪些现有数据库字段；
- 哪些协议细节仍缺失，不能写死或伪造；
- 哪些现有 MD 在代码实施后需要修订。

初版实际变更仅为新增本 MD。此后已按本文顺序启动原升级包并逐项复现，具体完成情况见第 15 节；Vue 和数据库字段始终未修改。

## 2. 复现目标

原后台的主要链路已经可以确认：

```text
设备管理页面
  -> /webMims/device 管理设备连接信息

PTZ 页面
  -> /webMims/ptz、/preset、/auxiliary
  -> webMims 使用 Go ONVIF 客户端
  -> 摄像机 ONVIF 服务

视频播放器
  -> POST /webMims/video
  -> webMims 根据 UUID 查询设备及 vmsUrl
  -> POST http://{vmsUrl}/vms/live
  -> VMS 通过 ONVIF / RTSP / GB28181 从硬件取流
  -> VMS 向 live_server:10000 推 RTMP
  -> live_server 输出 RTMP、HTTP-FLV、HLS
```

需要特别区分：

- `vmsUrl` 是 VMS 服务地址，例如 `127.0.0.1:6633`，不是摄像机 RTSP 地址；
- PTZ 直接走 ONVIF，不经过 `libdarknet.so`、`libx264.so.161` 或 VMS；
- `libdarknet.so` 和 `libx264.so.161` 被 `vms_server/bin/codec` 使用，属于视频分析/编码链路；
- 原升级包包含自己的 `live_main`，目前没有证据证明原系统使用 ZLMediaKit；
- `GET/POST/PUT/DELETE /webMims/screen/video` 是分屏窗口绑定 CRUD，不是硬件视频点播。

## 3. 当前接口审查总表

| 接口 | 当前 Gin 状态 | 复现原系统的处理 | 优先级 |
| --- | --- | --- | --- |
| `GET /webMims/device` | 已完成关联列表、参数校验、zap 和权限 `300` | 已完成，详见 `api-19-device-crud.md` | 已完成 |
| `POST /webMims/device` | 已完成，离线设备可保存为 `offline` | 已完成；真实硬件探测留给独立状态服务 | 已完成 |
| `PUT /webMims/device` | 已完成，保留运行状态并更新连接信息 | 已完成；VMS 缓存失效等待 VMS Client 阶段 | 已完成 |
| `DELETE /webMims/device?id=...` | 已完成，检查四类现有数据库引用 | 已完成；活动流检查等待 VMS Client 阶段 | 已完成 |
| `GET /webMims/vms?analysisType=...` | 已完成配置节点查询、RBAC、日志和测试 | 已完成，详见 `api-18-vms-node-list.md` | 已完成 |
| `POST /webMims/ptz` | 已完成 | 当前 Gin 内嵌纯 Go ONVIF Client，详见 `api-20-device-ptz.md` | 已完成 |
| `GET /webMims/preset` | 已完成 | 当前Gin内嵌ONVIF GetPresets，详见`api-21-device-preset-list.md` | 已完成 |
| `POST /webMims/preset` | 已完成cmd=move | 实时GetPresets映射Token后执行ONVIF GotoPreset；未越界实现设置/删除，详见`api-22-device-preset-move.md` | 已完成，待审核 |
| `POST /webMims/auxiliary` | 已完成，待用户审核 | 已按原程序新增 ONVIF Device 雨刷/灯光辅助命令；当前海康真机明确返回不支持 | 已完成，待审核 |
| `POST /webMims/video` | 已实现为 RTSP + ZLMediaKit 兼容方案 | 若复刻原系统，改为调用 VMS `/vms/live` | 高 |
| `DELETE /webMims/video` | 当前前端未调用，Gin 缺失 | 原 VMS 有停止接口；建议增加后端内部停止能力，外部路由是否暴露需联调确认 | 中 |
| `/webMims/screen/video` CRUD | 已实现 | 不改业务和返回格式 | 不改 |
| `/webMims/screen/userSplit` | 已实现 | 与硬件取流无关 | 不改 |
| `/webMims/screen/videoSplit` | 已实现 | 与硬件取流无关 | 不改 |
| `GET /webMims/position/machinePosition` | 已实现 | 只返回选用设备 UUID，不直接控制媒体；修改文档术语即可 | 低 |
| `GET /webMims/device/standbyIp` | 已实现 | 保留；后续可作为设备连接故障切换数据源，不能直接替代 VMS | 中 |
| `/webMims/behaviorJob` | 当前 Gin 路由缺失 | 属于设备管理“配置规则”，但不属于本次 PTZ/点播核心；应单独复现 | 中 |
| `POST /webMims/photo` | 当前 Gin 路由缺失 | 用于规则配置抓拍图；应通过原 IMS/设备抓图链路另行确认 | 中 |
| `/webMims/battery*` | 当前 Gin 路由缺失 | 与 PTZ/视频无关，单独复现 | 低 |

## 4. 现有 MD 审查结果

### 4.1 `api-01-device-list.md`

当前内容只覆盖 `GET /webMims/device`。设备列表关联 `bss_place` 和 `s_mims_behavior_job` 的做法可以保留：

- `placeName` 来自 `bss_place.name`；
- `jobUuId` 来自 `s_mims_behavior_job.uuid`；
- 关联不会改变 PTZ/VMS 的调用方式。

需要在真正实施设备管理复现后修改该文档：

1. 文档范围从“仅分页查询”扩充为设备管理 CRUD，或者将新增接口集中写入当次审核 MD；
2. 明确 `ip + port + userName + password` 是 ONVIF 设备连接参数；
3. 明确 `vmsUrl` 是 VMS HTTP 服务端点，不是 RTSP URL；
4. 明确 `channelNum` 在原 VMS 请求中对应视频通道信息，但前端名称“通道号”和数据库名称 `channelNum` 存在语义歧义，实施时不得自行改字段；
5. `GET /webMims/device` 必须加设备管理权限 `300`，当前路由直接公开读取设备列表，不符合设备账号密码的敏感程度；
6. 当前响应为兼容前端返回设备密码，风险较高。前端编辑表单依赖原值，因此不能直接脱敏后再原样提交。实施时可采用“查询不返回真实密码，空密码表示保持原值”的后端协议，但这会改变前端行为；在用户坚持不改前端时，只能先保持返回格式并依靠 RBAC、TLS、日志脱敏保护，文档必须注明风险；
7. 每个 CRUD 接口分别记录 zap 业务日志，但不能记录摄像机/NVR 密码。

### 4.2 `api-02-video-play.md`

该文档需要在实施原链路时重点重写。当前以下表述不再适合作为原系统复现方案：

- 只查询 `uuid, vmsUrl` 后直接生成地址；
- 地址生成成功即认为点播成功；
- 将媒体注册细节全部指向 `api-14` 的 ZLMediaKit 方案。

应改为：

1. 查询设备的 `uuid/deviceId/channelNum/protocolType/ip/port/userName/password/manufacturer/vmsUrl/nvrIp/nvrPassword/nvrChannel`；
2. 将前端的 `subType=main|sub` 转换成 VMS 的 `subtype=0|1`；
3. 确认 `deviceId` 在原 VMS 中是数据库数值 ID、设备编号还是运行时注册 ID。VMS Swagger 将其声明为整数，而当前数据库/JSON 中的 `deviceId` 是字符串，因此**不能直接强转或写死**；
4. 调用 `POST http://{vmsUrl}/vms/live`，只有 VMS 确认启动成功后才返回播放地址；
5. `pushModel=lan|wan` 决定使用 VMS 配置中的内网/外网推拉地址；
6. 播放地址仍严格保持 `{rtmp,httpFlv,hls}`，前端无需修改；
7. 增加 VMS 超时、连接拒绝、鉴权失败、设备未注册、取流失败等 502/503 错误；
8. 保留“不将动态播放地址硬塞入现有数据库字段”的结论；
9. 日志新增 `vms_endpoint`、VMS 耗时、VMS 状态、流名，禁止记录设备密码、完整带凭据 RTSP 和 VMS 密钥。

### 4.3 `api-10-screen-video.md`

无需修改接口实现。该接口只维护 `s_mims_screen_video` 的窗口与设备绑定：

```text
GET/POST/PUT/DELETE /webMims/screen/video
POST /webMims/screen/videoList
```

后续只需在文档中把“真正播放由 `/webMims/video` 完成”继续指向新的 VMS 实现。不能把 `{rtmp,httpFlv,hls}` 改成 `/screen/video` 的返回值，也不能在该表写入动态播放地址。

### 4.4 `api-11-system-set.md`

备用 IP 表可以保留，但不能把 `s_mims_standby_ip.rtspUrl1/rtspUrl2` 当作 `vmsUrl`：

- `vmsUrl`：VMS 服务端点；
- `rtspUrl1/rtspUrl2`：设备备用取流地址；
- `onvifPort1/onvifPort2`：备用 ONVIF 端口；
- `sdkPort1/sdkPort2`：可能用于其他厂商适配，但本次没有证据证明 PTZ 使用该 SDK 端口。

若后续实现故障切换，应由独立连接解析逻辑读取备用 IP 表，不能修改数据库字段含义。

### 4.5 `api-14-video-hardware-integration.md`

该文档记录的是当前 Gin 已实现的“RTSP + ZLMediaKit 兼容 API”方案，不是本次升级包所证明的原后台方案。复现原系统时需要整体修订：

- 标题不再把 ZLMediaKit 作为已确认原组件；
- 调用链从 `getMediaList/addStreamProxy` 改成 `/vms/live -> live_main`；
- `internal/video/media_client.go` 的角色由 ZLM Client 改成可选媒体后端或移除；
- 增加 VMS Client 的请求/响应、超时、鉴权和停止接口说明；
- 删除“原系统就是 ZLMediaKit”的推断；
- 保留 RTSP 模板作为 VMS 内部取流分析或备用后端资料，不能继续声称由 Gin 原样执行；
- 配置项从 `MEDIA_CONTROL_API/MEDIA_SECRET` 为主，调整为 VMS 与 live_server 配置为主；
- 若决定同时保留两套实现，应明确 `VIDEO_BACKEND=vms|zlm`，默认值由用户审核决定。

### 4.6 `api-15-machine-position.md`

接口代码不需要因本次分析而修改。需要在未来修订其中的链路描述：

```text
当前写法：machinePosition -> /webMims/video -> RTSP/ZLMediaKit
原系统复现：machinePosition -> /webMims/video -> VMS -> live_server
```

定位接口只负责选择设备 UUID，不参与 ONVIF PTZ、RTSP、VMS 或视频编码。

### 4.7 `api-16-device-ptz-video-binary-analysis.md`

该文档是证据和结论记录，无需修改。本文 `api-17` 作为基于该证据形成的实施清单。

## 5. 需要修改的现有 Gin 接口

## 5.1 `GET /webMims/device`

### 当前问题

- 只有查询，没有完整 CRUD；
- 路由未加权限 `300`；
- 文档未把 `port` 明确为 ONVIF/设备服务端口；
- `vmsUrl` 容易被误认为 RTSP URL；
- 返回真实密码，虽然兼容前端，但属于高风险行为。

### 后续修改方式

- 保留当前关联 SQL和返回字段，不修改数据库字段；
- 路由加入设备管理 RBAC `300`；
- Repository 仍只负责查询，不在 Controller 中写 SQL；
- Logic 增加分页和字段语义校验；
- Handler 保留前端期望的 `{total,deviceInfoList}`；
- zap 成功日志记录操作者、筛选条件、total 和 returned，禁止记录密码。

### 返回格式

返回格式不变，避免修改前端。

## 5.2 `POST /webMims/video`

### 当前问题

当前实现位于：

| 层 | 当前文件 |
| --- | --- |
| Controller | `internal/video/handler_play.go` |
| Logic | `internal/video/logic.go` |
| Repository | `internal/video/repository.go` |
| ZLM Client | `internal/video/media_client.go` |
| 配置 | `config/config.go` |
| 装配 | `cmd/server/main.go` |
| 路由 | `internal/router/router.go` |

当前 `Logic.Play` 自己拼海康/大华 RTSP，再调用 ZLMediaKit `getMediaList/addStreamProxy`。这与原升级包链路不同。

### 后续修改方式

1. 保持 `PlayRequest` 和 `PlayResponse` JSON 不变；
2. 扩充 `internal/video/model_device.go`，读取 VMS 所需设备信息；
3. 修改 `internal/video/repository.go` 的设备查询，但不修改数据库结构；
4. 新增独立 VMS Client，建议放在 `internal/vmsclient`，不要把第三方 HTTP 调用写入 Handler；
5. `internal/video/logic.go` 负责 `main/sub -> 0/1` 映射、选择 VMS 地址并调用 Client；
6. VMS 启动成功后按原规则形成 `sub-lan--UUID` 等流名及三种播放地址；
7. `media_client.go` 不应直接删除，除非用户确认完全放弃 ZLM。更安全的结构是抽象 `VideoBackend`：

```go
type VideoBackend interface {
    Start(ctx context.Context, device Device, request PlayRequest) (StreamResult, error)
    Stop(ctx context.Context, stream StreamIdentity) error
}
```

实现可以分别为：

```text
VMSBackend  -> /vms/live
ZLMBackend  -> getMediaList/addStreamProxy（可选兼容方案）
```

8. 配置增加 `VIDEO_BACKEND`、VMS 超时和 live_server 出口配置；
9. 取消“未注册也返回地址”的默认兼容行为。复现模式下 VMS 没成功启动流就不能返回成功；
10. 每个方法加中文 Go 注释、Swagger 注释和 zap 日志。

### 不允许做的修改

- 不把 `vmsUrl` 当 RTSP URL；
- 不把播放地址写入 `s_mims_screen_video` 或备用 IP 字段；
- 不在日志打印设备密码或完整 RTSP；
- 不在 VMS 未响应时伪造成功结果。

## 6. 需要新增的接口

## 6.1 设备 CRUD

### 路由

```text
POST   /webMims/device
PUT    /webMims/device
DELETE /webMims/device?id={uuid}
```

全部使用权限 `300`，返回格式完全配合现有 Vue：新增、修改、删除成功响应只要能被当前请求封装识别即可，不能要求修改前端。

### 建议 MVC 文件

```text
internal/device/model_create.go
internal/device/model_update.go
internal/device/logic.go
internal/device/handler_create.go
internal/device/handler_update.go
internal/device/handler_delete.go
internal/device/errors.go
```

Repository 可以继续使用 `internal/device/repository.go`，但每个数据库方法必须独立并加中文注释。

### 新增校验

- IP、端口范围、UUID、协议类型和分析类型；
- `protocolType=onvif` 时检查必要连接字段；
- `analysisType=2` 时 `vmsUrl` 必须来自允许的 VMS 节点；
- 新增时可选择执行有限超时的 ONVIF 探测，但探测失败是否阻止保存需要用户审核，不能先写死；
- 删除前检查 `s_mims_behavior_job` 和 `s_mims_screen_video`；
- 修改/删除运行中设备前如何停止 VMS 流仍需先确认停止协议。

## 6.2 `GET /webMims/vms`

前端在设备表单切换 `analysisType` 时调用：

```text
GET /webMims/vms?analysisType=2
```

期望响应：

```json
{
  "vmsUrlList": ["127.0.0.1:6633"]
}
```

原 `webMims` 配置中存在按分析类型区分的服务列表，例如视频 VMS、图片 IMS。当前数据库没有明确的 VMS 节点配置表，不能编造表。建议优先从后端环境配置读取：

```text
VIDEO_VMS_URLS=127.0.0.1:6633,...
PHOTO_IMS_URLS=127.0.0.1:6622,...
```

如果用户以后允许增加配置表，再迁移到数据库；现阶段不修改数据库字段。

## 6.3 `POST /webMims/ptz`

### 前端入参

```json
{
  "uuid": "设备UUID",
  "cmd": "up",
  "step": false,
  "speed": 4,
  "stop": false
}
```

支持命令至少包含：

```text
up、down、left、right、zoomIn、zoomOut
```

### 已实施 MVC

```text
internal/ptz/model.go
internal/ptz/repository.go
internal/ptz/onvif_client.go
internal/ptz/logic.go
internal/ptz/handler.go
```

生产模块严格控制为以上5个Go文件；另有不参与生产运行的 `ptz_test.go` 验证速度公式和SOAP调用顺序。

调用步骤：

1. Handler 绑定 JSON并建立超时 Context；
2. Logic 校验 cmd、speed、stop；
3. Repository 按 UUID 查询 `ip/port/userName/password/protocolType`；
4. ONVIF Client 建立认证连接并取得 Profile Token；
5. `stop=false` 调 `ContinuousMove`；
6. `stop=true` 调 `Stop`；
7. 成功返回前端可接受的空对象或原接口格式；
8. zap 记录操作者、UUID、命令、速度、停止标志、耗时和结果，不记录 IP 凭据。

`step` 的精确语义已从原二进制恢复：`step=true` 时先发送持续移动，等待约100毫秒后自动停止；当前前端固定传 `false`，使用按下移动、松开停止模式。

## 6.4 `GET /webMims/preset`

前端请求：

```text
GET /webMims/preset?id={设备UUID}&channel=1
```

已于2026-08-24完成，实际返回：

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

数据实时来自 ONVIF `GetPresets`，没有伪造到数据库。`index/name/posX/posY`分别映射PresetToken、Name和PanTilt坐标；Vue实际执行`zoom === 1`过滤，因此zoom按已确认方案映射请求channel。非数字Token按同一次响应顺序生成唯一数字index，后续POST必须用相同规则还原真实Token。

建议文件：

```text
internal/preset/model.go
internal/preset/repository.go
internal/preset/onvif_client.go
internal/preset/logic.go
internal/preset/handler.go
```

生产模块共5个文件。PTZ与preset复用同一个`use-go/onvif` Client、认证会话及ProfileToken；针对依赖库只能承载一个Preset的问题增加了多节点XML解析。接口已接入权限200/800/810和zap日志，详见`api-21-device-preset-list.md`。

## 6.5 `POST /webMims/preset`

前端当前用于转到预置位：

```json
{
  "channel": 1,
  "uuid": "设备UUID",
  "cmd": "move",
  "index": "1",
  "name": "预置位1"
}
```

后端应将 `index` 映射为 ONVIF PresetToken 后调用 `GotoPreset`。原二进制还包含 `SetPreset/RemovePreset`，但当前 Vue 没有调用证据；在用户确认前不要扩展前端协议或伪造路由。

每个功能使用独立 Logic 方法，例如：

```text
MoveToPreset
SetPreset（确认需要后再加）
RemovePreset（确认需要后再加）
```

## 6.6 `POST /webMims/auxiliary`

前端请求示例：

```json
{
  "uuid": "设备UUID",
  "cmd": "tt:Wiper|on"
}
```

当前还会使用：

```text
tt:Wiper|off
tt:IRLamper|on
tt:IRLamper|off
```

后端通过 ONVIF `SendAuxiliaryCommand` 发送。辅助命令具有厂商差异，必须采用白名单，不能允许前端传任意字符串直通摄像机。

实际独立模块：

```text
internal/auxiliary/model.go
internal/auxiliary/repository.go
internal/auxiliary/logic.go
internal/auxiliary/onvif_client.go
internal/auxiliary/handler.go
```

生产模块共5个文件，错误定义合并在`model.go`，避免为单个接口拆出过多文件。已确认原二进制使用`Device.SendAuxiliaryCommand`而不是PTZ Profile接口；只放行Vue已使用的四条命令。详见`api-23-device-auxiliary-control.md`。

## 7. VMS Client 复现细节

原 VMS Swagger 已确认：

```text
POST   /vms/live
DELETE /vms/live
```

Swagger 请求模型显示：

```json
{
  "deviceId": 60,
  "channelId": 1,
  "subtype": 0
}
```

但存在两个不能直接编码的问题：

1. Swagger 的 `required` 写成不存在的 `id`，文档本身有缺陷；
2. VMS 声明 `deviceId` 为整数，而当前 `s_mims_device.deviceId` 示例是设备序列号字符串。

所以实施前必须先完成一次原 VMS 联调或抓包，确认：

- `deviceId` 是哪一个数据库字段或运行时注册编号；
- `channelId` 使用 `channelNum`、`nvrChannel` 还是固定通道；
- VMS 是否要求 API Key/Authorization；
- 成功响应是否返回流名、播放地址或空响应；
- 重复播放同一路视频的行为；
- `DELETE /vms/live` 的准确参数；
- VMS 错误码和错误响应格式。

在这些项目没有确认前，VMS Client 可以定义接口和模型草案，但不能写死“调用成功”或伪造响应。

## 8. 配置修改方案

原系统复现建议配置模型：

```text
VIDEO_BACKEND=vms
VIDEO_VMS_URLS=127.0.0.1:6633
PHOTO_IMS_URLS=127.0.0.1:6622
VMS_REQUEST_TIMEOUT=8s
ONVIF_REQUEST_TIMEOUT=5s
LIVE_RTMP_BASE=rtmp://127.0.0.1:10000
LIVE_PUBLIC_BASE=https://浏览器可访问IP:28088
LIVE_APP=live
```

如果保留当前 ZLMediaKit 方案：

```text
VIDEO_BACKEND=zlm
MEDIA_CONTROL_API=...
MEDIA_SECRET=...
```

两种后端不能同时对同一请求重复拉流。生产启动时必须校验配置完整性，不能在 VMS 未配置时静默返回假播放地址。

## 9. RBAC 方案

| 接口 | 建议权限 |
| --- | --- |
| 设备列表/新增/修改/删除 | `300` 设备管理 |
| VMS 地址列表 | `300` 设备管理 |
| PTZ/预置位/辅助控制 | `810` 监控大屏；若主页组态也调用，再允许 `800` |
| 视频点播 | 保留当前任一 `200/800/810` |
| 分屏窗口 CRUD | 保留 `810` |

必须以实际页面调用为准。不能为了省事把 PTZ 或设备密码查询设置为公开接口。

## 10. zap 日志要求

所有新增和修改接口必须同时保留通用请求日志与独立业务日志。

允许记录：

- 操作者 ID；
- 设备 UUID；
- PTZ 命令、速度、停止标志；
- VMS 节点（不含凭据）；
- 流名称；
- HTTP 状态和下游耗时；
- ONVIF/VMS 成功或失败类型。

禁止记录：

- 设备密码、NVR 密码；
- 数据库密码；
- 带用户名密码的 RTSP URL；
- ONVIF SOAP 鉴权头；
- VMS/API secret；
- 完整敏感请求体。

下游原始错误只进入服务端受控日志，前端错误响应不能泄露内网地址、SQL或密码。

## 11. 实施文件清单

以下是总计划文件及当前状态：

| 文件/目录 | 后续动作 |
| --- | --- |
| `internal/router/router.go` | 增加设备 CRUD、VMS、PTZ、preset、auxiliary 路由与 RBAC |
| `cmd/server/main.go` | 装配新增 Repository、Logic、Handler、ONVIF/VMS Client |
| `config/config.go` | 增加 VMS、ONVIF 和视频后端配置 |
| `internal/device/*` | 已扩展为 5 文件完整 CRUD，已增加中文注释和 zap 日志 |
| `internal/video/logic.go` | 从直接 ZLM 注册改为视频后端抽象/VMS 调用 |
| `internal/video/repository.go` | 查询 VMS 请求需要的真实设备字段 |
| `internal/video/media_client.go` | 仅在保留 ZLM 兼容后端时继续使用 |
| `internal/vmsclient/*` | 新增原 VMS `/vms/live` 客户端 |
| `internal/ptz/*` | 新增 ONVIF 云台模块 |
| `internal/preset/*` | 新增 ONVIF 预置位模块 |
| `internal/auxiliary/*` | 新增 ONVIF 辅助控制模块 |
| `docs/api-01-device-list.md` | 已补 RBAC 和 CRUD 审核结果，完整说明见 `api-19` |
| `docs/api-02-video-play.md` | 实施后重写为 VMS 点播链路 |
| `docs/api-14-video-hardware-integration.md` | 实施后修订 ZLM 推断并记录最终后端选择 |
| `docs/api-15-machine-position.md` | 实施后将播放链路术语改为 VMS/live_server |

前端目录 `webconfigurationproject-main` 不在修改清单中。

## 12. 推荐逐个审核顺序

为符合“一次一个接口，审核通过再继续”，建议按以下顺序实施：

1. `GET /webMims/vms`：先解决设备表单 VMS 地址来源；
2. `POST /webMims/device`；
3. `PUT /webMims/device`；
4. `DELETE /webMims/device`；
5. 给 `GET /webMims/device` 补 RBAC 和语义校验；
6. `POST /webMims/ptz`；
7. `GET /webMims/preset`；
8. `POST /webMims/preset`；
9. `POST /webMims/auxiliary`；
10. 完成原 VMS `/vms/live` 协议联调；
11. 修改 `POST /webMims/video`；
12. 确认是否需要对外增加停止点播接口；
13. 最后再处理行为规则、抓图和电池接口。

每一步单独写当次接口 MD、测试真实请求、检查 zap 日志，经用户审核后才能进行下一步。

## 13. 验收标准

复现完成至少满足：

- 前端零修改；
- 所有请求/响应字段与当前 Vue 完全一致；
- Gin 严格 MVC，每个页面/功能独立模块，每个功能独立方法；
- 所有 Go 方法有中文注释，所有接口有 Swagger/Gin 注释；
- 每个接口有 zap 日志且不泄露密码；
- 设备 CRUD 真正落现有数据库，不修改字段含义；
- PTZ 按下持续移动、松开停止；
- 预置位来自真实 ONVIF，不写死；
- VMS 启动流成功后才返回 `{rtmp,httpFlv,hls}`；
- 浏览器能够实际播放 HTTP-FLV/HLS，而不仅是获得格式正确的 URL；
- VMS/摄像机离线时返回明确错误，不伪造成功；
- `/screen/video` 分屏配置与 `/video` 点播职责保持分离；
- 单元测试、接口测试和真实硬件联调均通过。

## 14. 当前剩余问题

视频主链已经完成，以下不再是“开始修改前阻塞项”，而是当前剩余边界：

- ~~可运行的 Linux VMS 环境~~：已在本地 Ubuntu 安装并启动原 `vms_main`；
- ~~VMS `deviceId` 的真实映射规则~~：真实主协议已经确认是携带设备连接字段的`/vms/video`，不是以deviceId为主；
- ~~`/vms/live` 成功响应和鉴权方式~~：真实主协议及`X-Subject-Saas`已经完成联调；
- ~~live_server 28088 反向代理配置~~：旧28088和新并行29088均已验证FLV/HLS；
- ~~至少一台可联调的 ONVIF 摄像机~~：已有`192.168.100.120`完成PTZ、预置位和辅助命令联调；
- ONVIF 辅助命令跨型号兼容性：当前海康真机返回`ter:AuxiliaryDataNotSupported`，仍缺支持该命令的海康/大华/佐安设备。

当前视频剩余关键问题是同一个设备`port`同时被ONVIF和RTSP使用：数据库值80可用于PTZ，但VMS点播需要RTSP 554。不得用写死成功数据绕过该问题。

## 15. 实施进度（2026-08-24）

| 顺序 | 接口 | 状态 | 审核文档 |
| --- | --- | --- | --- |
| 1 | `GET /webMims/vms` | 已完成 | `api-18-vms-node-list.md` |
| 2 | `POST /webMims/device` | 已完成 | `api-19-device-crud.md` |
| 3 | `PUT /webMims/device` | 已完成 | `api-19-device-crud.md` |
| 4 | `DELETE /webMims/device` | 已完成 | `api-19-device-crud.md` |
| 5 | `GET /webMims/device` RBAC/语义 | 已完成 | `api-01-device-list.md`、`api-19-device-crud.md` |
| 6 | `POST /webMims/ptz` | 已完成 | `api-20-device-ptz.md` |
| 7 | `GET /webMims/preset` | 已完成 | `api-21-device-preset-list.md` |
| 8 | `POST /webMims/preset` | 已完成，待用户审核 | `api-22-device-preset-move.md` |
| 9 | `POST /webMims/auxiliary` | 已完成，待用户审核；当前海康型号不支持原命令 | `api-23-device-auxiliary-control.md` |
| 10 | 原 VMS 点播协议联调 | 已完成并经用户确认 | `api-24-vms-live-integration-findings.md` |
| 11 | 修正独立`vms-server`协议和真实启流 | 已完成；海康主辅码流、publisher和DELETE均实机通过，待用户审核 | `api-24-vms-live-integration-findings.md` |
| 12 | 修改 Gin `POST /webMims/video` | 已完成；8092、海康、VMS、publisher、28088 FLV/HLS端到端通过，待用户审核 | `api-25-webmims-video-vms.md` |
| 13 | 复现独立 `live_server` | 已安装到Ubuntu并与旧版并行运行；旧/新对比和真实摄像头链路通过，待用户审核是否切换 | `api-26-live-server-reproduction.md` |
| 14 | 核对并实现`cmd=stop`停止链路 | 下一项；当前Vue没有实际调用，需先确认原触发时机 | 待新增 |

设备模块已按用户要求控制为 `model/repository/logic/handler/errors` 共 5 个 Go 文件。原包和当前 Gin 的 CRUD 都已进行真实请求验证；测试设备已删除。设备运行状态后台探测、真实 `deviceId` 映射、修改后的 VMS 会话失效和删除前活动流检查尚未完成，不能在文档中冒充已完成。

当前 Gin 新版本已在 Windows `:8092` 重新启动；设备列表未带 token 返回 418，admin 带 token 返回 200。前端代码未改。

PTZ 已按“当前 Gin 内嵌纯 Go ONVIF Client”的原结构完成，生产模块为 `model/repository/onvif_client/logic/handler` 5个文件；新增依赖 `github.com/use-go/onvif v0.0.9`，未使用海康 HCNetSDK、VMS或独立ONVIF服务端口。已使用现有 `manufacturer` 字段完成 `hk/dh/zn/rtsp/other` 厂家归一化、多Profile选择、旧固件Profile回退、可选轴SOAP和失效会话自动重发现；不新增兼容表或字段。SOAP模拟、全后端测试和构建通过。当前数据库可用于验证的设备配置为 `offline`，对它仅发送安全的停止请求并真实返回502；尚无海康/大华实机成功证据，不能把模拟测试冒充实机认证。详见 `api-20-device-ptz.md`。

预置位转到已按“一个接口、审核后再继续”完成`POST /webMims/preset`的`cmd=move`。它复用GET列表、设备Repository和PTZ ONVIF会话，实时GetPresets并把前端index映射回真实PresetToken后执行GotoPreset；不写预置位表，未实现没有前端证据的SetPreset/RemovePreset，preset生产模块仍严格为5个文件。全量测试、SOAP报文测试、RBAC和zap均已验证；2026-08-25又使用数据库中的海康摄像机完成六种PTZ动作、GetPresets 300条和GotoPreset 1的真实HTTP 200联调。该设备同时暴露海康保留功能位，正式修改前需要用户确认过滤规则。详见`api-22-device-preset-move.md`和`onvif-camera-192.168.100.120-test-report.md`。

辅助控制已按原二进制证据完成`POST /webMims/auxiliary`：独立5文件MVC模块、四命令白名单、权限200/800/810、zap日志、Device.SendAuxiliaryCommand及SOAP测试全部完成。真实海康`192.168.100.120`对四条命令均返回502；直读SOAP Fault确认是`ter:AuxiliaryDataNotSupported`，因此后端没有伪造200，也没有擅自切换海康私有SDK。下一项为独立VMS的`POST /vms/live`协议联调，必须等待本接口审核通过。详见`api-23-device-auxiliary-control.md`。

根据用户后续要求，已在当前工作区新增独立Go模块`vms-server/`，开始从无源码状态复现`vms_server_Upgrade.tar.gz`，没有把6633服务塞入现有Gin。已实现`POST/DELETE /vms/live`、`X-Subject-Saas`、设备源Resolver、受控codec进程生命周期、三个播放地址、分析模型白名单、`POST/DELETE /vms/analysis`兼容层、状态接口、zap轮转日志和测试；Windows测试实例运行在16633，未配置源时真实返回404。原codec依赖的CUDA10/cuDNN7和现场deviceId映射仍缺失，不能宣称AI推理或原VMS实机成功。完整边界见`vms-server/README.md`。现有Gin`/webMims/video`尚未切换到该独立服务。

2026-08-25进一步对Ubuntu中正在运行的原`webMims_main/vms_main/live_main`完成真实协议联调，推翻了旧Swagger作为当前主协议的假设：真实点播路由是`POST/DELETE /vms/video`；请求直接携带UUID、IP、端口、设备账号、厂家、字符串`subType`、整数`channelId`和`pushModel`，不以`deviceId` Resolver为主；VMS响应字段为`url/httpFlv/hls`，由webMims转换成`rtmp/httpFlv/hls`。原VMS会在空请求或codec立即EOF时仍返回200，属于不能照搬的假成功缺陷。live_main实际监听10000～10003，28088是当前缺失的外部代理；WSL到新摄像机不通且codec缺CUDA10/cuDNN7，所以尚无真实publisher。当前独立`vms-server`代码未修改，全部差异和建议见`api-24-vms-live-integration-findings.md`，等待用户确认后再修正。

用户确认后已完成独立`vms-server`修正：新增真实`POST/DELETE /vms/video`直连协议，响应为`url/httpFlv/hls`，旧`/vms/live`仅保留兼容；新增海康/大华RTSP规则、RTSP TCP、publisher `clients>0`成功判定、超时502、跨平台停流、敏感日志保护和部署地址覆盖。实测发现`.112`不可达而`.120`的80/554/8000均通；海康101主码流为H.264 1920×1080，102辅码流为H.264 704×576。新VMS在16634调用POST后原live_main出现真实publisher，DELETE后VMS会话归零且publisher/player均清空。全量测试和vet通过。尚缺28088 HTTPS代理，Gin`/webMims/video`未修改，等待本项审核。

随后已完成主Gin`POST /webMims/video`：移除旧ZLMediaKit兼容分支，改为查询`s_mims_device`真实连接字段并调用独立`POST /vms/video`，把VMS`url`适配成Vue`rtmp`，生产模块收敛为5个Go文件，保留200/800/810 RBAC和zap敏感信息保护。Ubuntu已安装Nginx 1.24并启用28088 TLS，FLV/HLS/状态分别代理10001/10002/10003，本地证书已加入Windows当前用户信任。正式8092实测返回200，publisher clients=1，FLV三秒读取266746字节，HLS返回m3u8及真实ts分片，DELETE后会话和publisher清空。数据库没有修改，`.120`设备沿用现有记录；本地用环境变量把原6633节点临时覆盖到16634。详见`api-25-webmims-video-vms.md`。

用户随后选择把视频VMS下拉来源迁到数据库：新增最小表`s_mims_vms_node(vmsUrl varchar(64) primary key)`并幂等插入`127.0.0.1:16634`；`GET /webMims/vms`对非3分析类型改为查询该表，类型3图片IMS仍读取原配置。已删除`VIDEO_VMS_URLS`和`VIDEO_VMS_ENDPOINT_OVERRIDE`代码，点播重新严格使用设备自身`vmsUrl`。正式8092 PID更新为27168，接口实测返回`{"total":1,"vmsUrlList":["127.0.0.1:16634"]}`。摄像头`.120`及其原`vmsUrl=6633`未修改，等待用户在设备管理页面绑定。详见`api-18-vms-node-list.md`和`api-25-webmims-video-vms.md`。

用户随后要求从无源码状态复现`live_server_Upgrade.tar.gz`。当前已新增独立`live-server/` Go module，没有塞入Gin或VMS；按原二进制函数符号和真实运行响应恢复RTMP、HTTP-FLV、HLS、状态/Relay和调试接口，并使用同源LiveGo协议栈、zap滚动日志和原格式`server.conf`。2026-08-25已在Ubuntu安装为独立systemd服务`webmims-live-reproduced.service`，使用11000～11003/16670并行端口；Nginx另开29088，旧`LIVE-Manager.service`和28088保持运行。旧、新两套均完成FFmpeg RTMP、publisher、HLS和HTTP-FLV对比；新链路又使用真实海康`.120`经临时VMS 16635完成端到端点播和停止。发现数据库设备`port=80`同时被PTZ当ONVIF端口、被VMS当RTSP端口，原值点播502，临时使用RTSP 554则全部成功；该字段语义冲突尚未擅自修改。完整安装、接口调用位置、差异和切换方案见`api-26-live-server-reproduction.md`。

用户审核代码diff后已确认修复上述端口冲突：仅修改独立VMS的海康RTSP地址生成，`manufacturer=hk`默认使用554，数据库`port=80`继续保留给Gin ONVIF；大华、Gin、Vue和数据库均未修改。正式16634已运行新构建，从8081入口按数据库原值实测返回200，publisher、28088 HLS/HTTP-FLV均通过。测试同时发现Vue页面打开期间会重复POST，VMS首次启流存在同会话并发启动竞争窗口；该新问题未扩大修改，等待单独审核。详见`api-25-webmims-video-vms.md`和`api-26-live-server-reproduction.md`。

用户随后确认把当前VMS媒体后端切换到最新复现`live-server`。16634已从旧10000/10003/28088切换为新11000/11003/29088，旧服务继续运行作为回滚；Gin、Vue、数据库和业务Go代码未改。新增`vms-server/deploy/start-with-reproduced-live.ps1`自动发现WSL地址并重复启动该配置，完整切换、测试和回滚说明见`api-27-switch-vms-to-reproduced-live.md`。

twoScreen切换后持续加载，经浏览器和Windows/Ubuntu双侧验证定位为29088自签名证书未进入登录用户信任库，以及LiveGo与Nginx重复输出CORS头。用户确认后已把证书导入admin的CurrentUser Root，并在29088隐藏上游CORS、由Nginx统一输出一份；`nginx -t`、reload、Windows可信TLS请求和HLS 200均通过。浏览器需完全关闭重开以清除此前证书错误缓存，详见`api-27-switch-vms-to-reproduced-live.md`。
