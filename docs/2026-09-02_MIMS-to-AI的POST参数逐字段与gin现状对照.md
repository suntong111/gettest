# MIMS → AI 的 POST /vms/video：逐字段清单与 gin 现状对照

> 证据来源：`mims_src/mims/src/`（zip 源码）与 `/d/Go/workspace/gin`（复现项目）。所有行号均以当前工作区文件为准。
> 本文只回答一件事：**这个请求到底发了哪些字段、每个字段从哪来；以及现在的 gin 项目（主服务 / vms-server / ai-server）是不是也这样做。**

---

## 0. 一句话结论

MIMS 发给 AI 的是一个 **13 项参数**的请求（12 个 body 字段 + 1 个 query），**没有任何视频数据、没有任何 RTSP 地址**——它只是把「相机门牌号 + 账密」交给 AI，让 AI 自己去拉流。

**而 gin 目前三处都不是这样做的：**

| 位置 | 是否发出等价请求 | 缺什么 |
|---|---|---|
| 主服务 `internal/video` | 发，但只发 10 个字段 | **缺 `analysis`、`wsPort`**，且 URL 硬编码 `/vms/video` |
| `vms-server` | 是接收端，`/vms/analysis` 已实现 | **全仓零调用方**，永远不会被打到 |
| `ai-server` | **一个字节都没发出去** | `algorithm` 包定义完整但从未注入，`ModeServer` 直接返回 501 |

---

## 1. 调用链（从触发到发包）

```
煤机位置联动
  models/position_model.go:1570 / :1675 / :2150 / :2154      ← 唯一真正触发点
        │
        ▼
StartVmsAnalysisVideo(deviceUuid)
  models/video_model.go:107-120
    PostVideoReq{ Cmd:"play", Analysis:"enable", PushModel:"lan", SubType:"sub", Uuid:deviceUuid }
    paasId := ""                          ← :116  注意：Analysis="enable" 在这里被写死，但后面会被丢弃
        │
        ▼
PostVideo(paasId, req, res)
  models/video_model.go:12-103
    device := myVideoDeviceMgr.get(req.Uuid)                  ← :14  查设备表
    if device.ProtocolType == "onvif" && req.Cmd == "play"    ← :26/:28
        填充 sendReq（见第 2 节）                              ← :29-62
        │
        ▼
clients.PostOnvifVmsVideo(paasId, videoVms, sendReq, sendRes)
  models/video_model.go:63
        │
        ▼
  clients/vms_client.go:23-74
    destUrl := "http://" + vmsUrl + "/vms/video"              ← :30
    json.Marshal(request) → body                              ← :31
    query.Add("paasId", paasId)                               ← :43
    http.Client{}.Do(req)                                     ← :48-49  ← 无超时
```

目标地址 `vmsUrl` 的取值（`clients/vms_client.go:25-28`、`models/video_model.go:54-57`）：
- 默认 `device.VmsUrl`（设备表里配的 VMS 地址）
- `device.AnalysisType == 3`（图片分析）时置空 → 回落 `myVmsUrl`，而 `myVmsUrl` 在 `clients/vms_client.go:145` 被硬编码为 **`127.0.0.1:6633`**

---

## 2. 请求规格（Swagger 风格）

### `POST http://{vmsUrl}/vms/video?paasId={paasId}`

**Headers**：无。源码 `clients/vms_client.go:46` 的 `Content-Type` 一行是注释状态，实际不设置任何 header，body 直接是裸 JSON。
**鉴权**：无。无 token、无签名、无 apiKey。
**超时**：无（`http.Client{}` 未设 Timeout）。

### Request body — `protos/video_protocol.go:3-16`

| 字段 | 类型 | 必填 | 取值来源（代码位置） | 说明 |
|---|---|---|---|---|
| `uuid` | string | 是 | `request.Uuid`，即设备 UUID（`video_model.go:31`） | 设备唯一标识，也是后续流名/会话 key 的一部分 |
| `ip` | string | 是 | NVR 为空 → `device.Ip`（`:38`）；否则 `device.NvrIp`（`:45`） | 相机的 IP |
| `port` | int | 是 | `int(device.Port)`（`:32`） | 相机 ONVIF/RTSP 端口 |
| `username` | string | 是 | `device.Username`（`:33`） | **注意是全小写 `username`** |
| `password` | string | 是 | NVR 为空 → `device.Password`（`:39`）；否则 `device.NvrPassword`（`:46`） | **数据库明文，无加密、无脱敏** |
| `manufacturer` | string | 是 | `device.Manufacturer`（`:34`） | `hk` / `dh`，AI 用它拼 RTSP 路径 |
| `channelId` | int | 是 | 无 NVR → `0`，`dh` 时 `+1`（`:40-43`）；有 NVR → `device.NvrChannel`（`:47`） | 大华通道号从 1 起，海康从 0 起 |
| `subType` | string | 是 | `request.SubType`（`:35`），实际由 `StartVmsAnalysisVideo` 写死为 `"sub"`（`:113`） | `main` 主码流 / `sub` 辅码流 |
| `pushModel` | string | 是 | `request.PushModel`（`:50`），实际写死为 `"lan"`（`:112`） | `lan` 内网 / `wan` 外网 |
| `analysis` | string | 条件 | **不是**请求里的 `"enable"`，见第 3 节 | 算法英文名，空串 = 不分析只转码 |
| `deviceType` | string | 是 | `device.DeviceType`（`:52`） | `ipc` / `nvr` |
| `wsPort` | int | 是 | `82 + int(device.ChannelNum)`（`:53`） | AI 回调检测框的 WS 端口 |

### Query

| 参数 | 值 | 代码位置 |
|---|---|---|
| `paasId` | `""`（空串） | `video_model.go:116` → `vms_client.go:43` |

### Response — `protos/video_protocol.go:18-22`

```json
{ "url": "rtmp://.../live/sub-lan--{uuid}", "hls": "http://.../live/sub-lan--{uuid}.m3u8", "httpFlv": "http://.../live/sub-lan--{uuid}.flv" }
```

`url` 是 **RTMP**（推流地址，不是拉流地址）。MIMS 拿到后塞进 `PostVideoRes`（`video_model.go:67-69`）返回前端。

---

## 3. `analysis` 字段的真实来历（这里最容易搞错）

三层转换，最终值跟请求里的 `Analysis` 字段**毫无关系**：

```
① video_model.go:110   videoReq.Analysis = "enable"     ← 写死
② video_model.go:51    //sendReq.Analysis = request.Analysis   ← 被注释掉，第①步的值根本没用上
③ video_model.go:58-62
     if isRealtimePlayVideo(uuid) && device.AnalysisType == 2 {
         analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(uuid)
         sendReq.Analysis = analysis                    ← 真正的赋值点
     }
```

- **前置条件**：`isRealtimePlayVideo(uuid)`（`position_model.go:2162-2180`，设备必须在当前分析列表里）**且** `device.AnalysisType == 2`（后端视频分析）。
- **取值**：`getJobTypeImsByDeviceUuid`（`behavior_model.go:242-253`）遍历行为任务表，找到 `DeviceUuid` 匹配的那条任务，返回它的 `JobTypeIms`（英文算法名）。
- 前置条件不满足时，`analysis` 保持零值 `""` → AI 只转码不分析。

### `analysis` 的合法取值（`src/conf/server.conf:18`）

映射表 `"algorithm": "区域入侵-border,安全帽检测-safehat,大块煤检测-block,堆煤检测-heapblock,护帮检测-sprag,护帮分级-sprag_fold,皮带站人-belt,异物石块-impurity,刮板机检测-chain"`

| 中文任务类型 | 发给 AI 的 `analysis` 值 |
|---|---|
| 区域入侵 | `border` |
| 安全帽检测 | `safehat` |
| 大块煤检测 | `block` |
| 堆煤检测 | `heapblock` |
| 护帮检测 | `sprag` |
| 护帮分级 | `sprag_fold` |
| 皮带站人 | `belt` |
| 异物石块 | `impurity` |
| 刮板机检测 | `chain` |

映射逻辑在 `behavior_model.go:282-299` `CaclImsJobType`：读配置 `paas.algorithm`，按 `-` 分隔，`[0]` 是中文名、`[1]` 是英文 ims 名，中文匹配则返回英文。

### `wsPort` 的配套约定

`wsPort = 82 + ChannelNum`，MIMS 随后**主动 Dial**（`device_model.go:171`）：

```go
fmt.Sprintf("ws://%s:%d/ws%d", addr, port, port)   // port = 82 + ChannelNum，路径里也带 N
```

即 `ws://{aiHost}:{82+N}/ws{82+N}`。这是 MIMS 连过去**收**检测框，不是 AI 连过来。

---

## 4. gin 现状逐项对照

### 4.1 主服务 `internal/video` —— 发，但缺 2 个关键字段

请求模型 `internal/video/model.go:47-58` `VMSVideoRequest`：

| gin 字段 | 对应 MIMS 字段 | 状态 |
|---|---|---|
| `uuid` | `uuid` | 一致 |
| `ip` | `ip` | 一致（NVR 优先，`logic.go:62-71`） |
| `port` | `port` | 一致 |
| `userName` | `username` | **大小写不同**，见下方说明 |
| `password` | `password` | 一致 |
| `manufacturer` | `manufacturer` | gin 强制归一化为 `hk`/`dh`（`logic.go:80-89`），MIMS 直接透传 DB 值 |
| `subType` | `subType` | 一致 |
| `channelId` | `channelId` | **差异**：gin 只在有 NVR 时才非 0，没有 MIMS 的「大华 +1」规则 |
| `pushModel` | `pushModel` | 一致 |
| `deviceType` | `deviceType` | gin 强制 `ipc`/`nvr`，MIMS 透传 DB 值 |
| — | **`analysis`** | **缺失** |
| — | **`wsPort`** | **缺失** |

> 关于 `userName` vs `username`：接收方是 Go，`encoding/json` 有大小写不敏感回退匹配，`username` 能落到 `userName` 上，所以 **跨 Go 服务不会出错**。但如果 AI 部门用 Python 严格按 key 取值、或中间有网关做字段校验，这里会静默丢字段。建议在对接前显式统一为 `username`。

其他差异（均为 gin 的改进，非缺陷）：
- gin 设置了 `Content-Type: application/json` 和 `X-Subject-Saas` header（`vms_client.go:41-44`）；MIMS 两者皆无
- gin 有请求超时 `cfg.RequestTimeout`；MIMS 无超时
- gin 响应模型 `VMSVideoResponse`（`model.go:61-65`）只有 `url/httpFlv/hls`，**丢掉了 `/vms/analysis` 会返回的 `inputRtspUrl` / `outputRtspUrl`**

**致命问题**：`internal/video/vms_client.go:77`
```go
parsed.Path = strings.TrimRight(parsed.Path, "/") + "/vms/video"
```
路径硬编码，全仓没有任何地方能让它变成 `/vms/analysis`。所以即便补上 `analysis` 字段，请求也会打到只做转码的 `OpenVideo`，而不是会返回 RTSP 输入输出地址的 `OpenAnalysis`。

### 4.2 `vms-server` —— 接收端已就绪，但 `/vms/analysis` 无人调用

- 路由已注册：`vms-server/internal/server/router.go:27-28` `POST/DELETE /vms/analysis`
- 实现已完整：`live/service.go:69-85` `OpenAnalysis` → 校验 `analysis` 非空 → `resolver.ResolveAnalysis` 查模型白名单 → `open(..., modelPath)`
- 返回扩展字段：`live/service.go:128-130`，当 `aiModel != ""` 时填充 `InputRTSPURL` / `OutputRTSPURL`
- **全仓 grep 结果**：`vms/analysis` 仅出现在 `vms-server` 自身的注释与路由定义里，**没有任何客户端调用**

也就是说：这条路由是"做好了但没人走"的死路径。

### 4.3 `ai-server` —— 目前完全没有发出任何请求给 AI

这是与用户预期偏差最大的一处。核实证据：

| 检查项 | 结果 | 证据 |
|---|---|---|
| `algorithm.Client` 是否被注入 | **否** | `cmd/ai/main.go:36` `task.NewService(repo, media)` 只传了两个依赖 |
| `Service` 结构体是否持有 AI 客户端 | **否** | `task/service.go:34-39` 字段只有 `repo / media / mu / runs` |
| `BuildAlgorithmStartRequest` 是否有业务调用 | **否** | 全仓 grep：仅出现在定义处与 `_test.go` |
| `ModeServer` 分支行为 | **直接 501** | `task/service.go:76-78` `if input.Mode == ModeServer { return Result{}, ErrProviderPending }`（映射为 HTTP 501 `AI_PROVIDER_CONTRACT_PENDING`） |

`ai-server` 现在实际能跑通的只有 **board（开发板）模式**：调用方 POST 一个 `boardRtspUrl`，ai-server 调 `live-server1` 把它注册进 ZLM，返回 `rtmp/httpFlv/hls`。这条链路跟 MIMS 的 `/vms/video` 协议**没有对应关系**。

它自己的入参（`task/model.go:13-18`）也证明了这一点：
```go
type StartRequest struct {
    JobID        string        `json:"jobId"`
    DeviceUUID   string        `json:"deviceUuid"`
    Mode         ExecutionMode `json:"mode"`
    BoardRTSPURL string        `json:"boardRtspUrl,omitempty"`
}
```
这是「WebMims → ai-server」的内部编排协议，只有 4 个字段，没有 ip/port/账密/algorithm/wsPort 中的任何一个。

而已经写好的、真正对齐 MIMS 语义的结构体在 `internal/algorithm/contract.go:30-36`：
```go
type StartRequest struct {
    JobID        string
    DeviceUUID   string
    Algorithm    string   // 对应 MIMS 的 analysis
    InputRTSPURL string
    WSPort       int      // 已实现 82 + channelNum（contract.go:77-82）
}
```
这个结构体**只被测试使用**，生产链路从未触达。它还缺一个 `OutputRTSPURL`（AI 把画框结果流推回哪里），且 `StartResult`（`contract.go:48-50`）目前假定"AI 返回结果 RTSP 由我们去拉"，与 `vms-server` 设计的"把 `outputRtspUrl` 交给 AI 去推"方向相反。

---

## 5. 三处落差的根因总结

| # | 落差 | 性质 | 影响 |
|---|---|---|---|
| 1 | 主服务缺 `analysis`、`wsPort`，URL 硬编码 | **缺陷** | AI 永远收不到算法名，也拿不到回调端口；且走的不是分析路由 |
| 2 | `vms-server` 的 `/vms/analysis` 零调用 | **缺陷** | 已实现的 RTSP 输入输出地址能力闲置 |
| 3 | `ai-server` 的 `algorithm` 包未接线 | **未完成** | "AI 对接"这一层在代码上不存在，只存在于结构定义 |
| 4 | 字段命名 `userName` / `username` | **风险（当前不致命）** | Go↔Go 可容错，跨语言或经网关会丢字段 |
| 5 | 响应模型丢 `inputRtspUrl`/`outputRtspUrl` | **缺陷** | 即便切到 `/vms/analysis`，主服务也读不到 RTSP 字段 |
| 6 | 取流方向两种设计并存 | **设计冲突** | `vms-server` 要 AI 推 RTSP 回 ZLM；`ai-server/contract.go` 却假定 AI 暴露端口我们去拉 |

---

## 6. 若要对齐，最小改动路径（供评审，未实施）

1. **主服务** `internal/video/vms_client.go`：把硬编码的 `/vms/video` 改为按是否携带 `analysis` 选择 `/vms/video` 或 `/vms/analysis`。
2. **主服务** `internal/video/model.go`：`VMSVideoRequest` 增加 `Analysis string`、`WsPort int`；`VMSVideoResponse` 增加 `InputRTSPURL`、`OutputRTSPURL`。
3. **主服务** `internal/video/logic.go`：`buildVMSRequest` 补 `analysis`（从行为任务表反查，等价 MIMS 的 `getJobTypeImsByDeviceUuid`）与 `wsPort = 82 + ChannelNum`；`Device` 结构需补 `ChannelNum`（当前 gin 的 `Device` **有** `ChannelNum` 字段，但未用于计算 wsPort）。
4. **主服务** `internal/video/model.go` `Device`：`VMSURL` 已在，但 gin 缺 MIMS 的 `AnalysisType` 判断（用于区分视频分析 / 图片分析 / 前端分析）——需确认是否要引入。
5. **ai-server** `cmd/ai/main.go` + `task/service.go`：注入 `algorithm.Client`，实现 HTTP adapter，去掉 `ModeServer` 的 501 短路，并在 `StartRequest` 补 `OutputRTSPURL`。
6. **字段命名**：与 AI 部门书面确认 `username` 还是 `userName`，一次性对齐，不要依赖 Go 的大小写容错。

---

## 附：待与 AI 部门确认的开放项

- 算法名沿用 zip 的 9 个英文 ims 名（`border/safehat/block/heapblock/sprag/sprag_fold/belt/impurity/chain`）还是重新定义？
- WS 是沿用 `82+N` 多端口，还是改成单端口复用（建议后者）？
- 检测框 JSON 字段名大小写：图片接口用大写 `DetBox/X/Y`，视频接口用小写 `data/x/y`，需统一。
- 取流方向：让 AI 直连相机（MIMS 原做法，需交出相机账密），还是走 ZLM 中转（gin `vms-server` 现设计，更安全）？
- 画框渲染：前端叠加坐标，还是播放 AI 回推的画框流？这一条决定 `StartResult` 与 `internal/realtime` 的取舍。
