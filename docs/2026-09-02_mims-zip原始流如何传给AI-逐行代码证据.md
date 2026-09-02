# mims.zip：原始流是怎么"传给"AI 的 —— 逐行代码证据

> 目标：只看得到 MIMS 侧代码、看不到 AI 端，回答三件事：
> 1. 选择"要分析"时，流怎么走？
> 2. 传递了哪些字段给 AI？
> 3. 是 MIMS 请求 AI 的接口，还是 AI 来拉？
>
> 证据来源：`mims(1).zip` 解压后的真实 Go 源码 `mims/src/`，所有结论标注 `文件:行号`，可直接跳过去核。
> 本文只做源码事实陈述与推理解读，凡属推测一律显式标注 **[推测]**。

---

## 0. 一句话结论（先给答案，后面全是证据）

**MIMS 从来没有把视频流传给 AI。它只发了一条 HTTP POST，里面装的是「相机的 ONVIF 连接参数 + 算法名 + 一个 WS 端口号」，然后由 VMS（AI 侧）自己按参数去相机拉流。**

```
MIMS ──HTTP POST /vms/video（只传参数，不传流）──> VMS/AI
                                                    │
                                                    ├─ 按 manufacturer 拼 RTSP，自己去相机拉流
                                                    ├─ 跑算法
                                                    ├─ 在 wsPort 上起 WS 监听，推检测结果 JSON
                                                    └─ HTTP 响应回 url/hls/httpFlv（原始流播放地址）
MIMS <─WS 收检测结果（检测框坐标，不是视频）───────┘
```

**方向：MIMS 是 HTTP 请求方；AI 是 HTTP 被请求方，同时是 RTSP 拉流方、WS 服务端。**

⚠️ **这跟你 gin 项目里的架构是两回事**，见 §6。这是本文最需要你审核的一点。

---

## 1. 完整调用链（12 步，每步带行号）

| # | 环节 | 文件:行号 | 说明 |
|---|---|---|---|
| ① | 服务启动，加载煤机位置，算出"当前该分析哪些相机" | `position_model.go:1570` | `vmsVideoControl(positionList[0].Position, myMachineValidDirection)` |
| ② | 煤机位置/方向变化 → 重新计算分析相机集合 | `position_model.go:1675` | 同上，由位置上报 WS 驱动 |
| ③ | 差集计算：新增的 → 启分析，移除的 → 停分析 | `position_model.go:2100-2124` | 得到 `addVideoAnaDevice` / `deleteVideoAnaDevice` |
| ④ | 对新增设备调 `StartVmsAnalysisVideo` | `position_model.go:2150` / `:2154` | **唯一真正触发分析的地方** |
| ⑤ | 组装内部请求，固定 `sub` 辅码流 + `lan` 局域网 | `video_model.go:107-120` | `Analysis="enable"`（⚠️ 这个值没用上，见 §5.3） |
| ⑥ | 查设备，组装 ONVIF 参数 | `video_model.go:26-52` | ip/port/username/password/manufacturer/channelId |
| ⑦ | 算 WS 端口 | `video_model.go:53` | `WsPort = 82 + device.ChannelNum` |
| ⑧ | **判定要不要带算法名** | `video_model.go:58-62` | `isRealtimePlayVideo(uuid) && AnalysisType==2` |
| ⑨ | 反查算法英文名 | `video_model.go:60` → `behavior_model.go:242-253` | `getJobTypeImsByDeviceUuid()` |
| ⑩ | 中文算法名 → 英文 ims 名 | `behavior_model.go:282-299` | `CaclImsJobType()` 查配置 `paas.algorithm` |
| ⑪ | **发出 HTTP POST** | `vms_client.go:30-49` | `POST http://{vmsUrl}/vms/video?paasId=xxx` |
| ⑫ | 收响应，把播放地址交给前端 | `video_model.go:67-69` | `response.Rtmp/Hls/HttpFlv = sendRes.Url/Hls/HttpFlv` |

之后（异步、独立）：
- `ws_model.go:62` 每 6 秒扫一次设备表，对「在线 + 未连接 + `JobWsEnable`」的设备 `wsClientOpen`
- `device_model.go:171-172` 算 WS 地址并 `websocket.Dial`
- `ws_model.go:28` 收消息 → `behavior_model.go:1048` `WsMessageHandle` 处理

---

## 2. 传给 AI 的字段（完整清单）

请求体结构体定义在 `protos/video_protocol.go:3-16`：

```go
type PostOnvifVideoReq struct {
	Uuid         string `json:"uuid"`
	Ip           string `json:"ip"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Manufacturer string `json:"manufacturer"`
	SubType      string `json:"subType"`   //main:主码流 sub:辅码流
	ChannelId    int    `json:"channelId"`
	PushModel    string `json:"pushModel"` //推流模式,lan:本地 wan:外网
	Analysis     string `json:"analysis"`
	DeviceType   string `json:"deviceType"`
	WsPort       int    `json:"wsPort"`    //vms对后端分析视频的ws监听端口
}
```

逐字段来源（全部在 `video_model.go` 内赋值）：

| 字段 | 值来源 | 行号 | 备注 |
|---|---|---|---|
| `uuid` | `request.Uuid`（设备 UUID） | `:31` | 唯一标识，后续 DELETE 也靠它 |
| `ip` | 无 NVR → `device.Ip`；有 NVR → `device.NvrIp` | `:38` / `:45` | **相机 IP，不是流地址** |
| `port` | `int(device.Port)` | `:32` | ONVIF 端口，通常 80 或 8899 |
| `username` | `device.Username` | `:33` | 明文 |
| `password` | 无 NVR → `device.Password`；有 NVR → `device.NvrPassword` | `:39` / `:46` | **明文塞 JSON body** |
| `manufacturer` | `device.Manufacturer` | `:34` | 让 VMS 按厂商拼 RTSP 路径 |
| `subType` | `request.SubType` | `:35` | 启动分析时固定 `"sub"`（`video_model.go:113`） |
| `channelId` | 无 NVR → `0`，**大华 `dh` 则 +1**；有 NVR → `device.NvrChannel` | `:40-43` / `:47` | 厂商适配的脏活在这 |
| `pushModel` | `request.PushModel` | `:50` | 启动分析时固定 `"lan"`（`video_model.go:112`） |
| `analysis` | **不是前端传的**，服务端从任务表反查 | `:58-62` | 见 §3 |
| `deviceType` | `device.DeviceType` | `:52` | |
| `wsPort` | `82 + device.ChannelNum` | `:53` | **让 VMS 在这个端口起 WS 监听** |

### Query 参数（唯一带"身份"的地方）

`vms_client.go:42-44`：

```go
query.Add("paasId", paasId)
req.URL.RawQuery = query.Encode()
```

**`paasId` 是唯一随请求带出的身份标识，且不是 token**。它是 `controllers/video_controller.go:31` 从 `r.Form.Get("paasId")` 取的前端参数。

而在 `StartVmsAnalysisVideo`（`video_model.go:116`）里：

```go
paasId := ""
```

**内部触发的分析请求，`paasId` 是空字符串。** 也就是说连这个弱标识都没有。

### 停止时的字段（DELETE）

`vms_client.go:91-97`，注意全是 query 参数，且 **`subtype` 是全小写**（跟 POST 的 `subType` 不一致）：

```go
query.Add("channelId", strconv.Itoa(request.ChannelId))
query.Add("uuid", request.Uuid)
query.Add("subtype", request.SubType)   // ← 小写 t
query.Add("pushModel", request.PushModel)
query.Add("analysis", request.Analysis)
```

⚠️ 大小写不一致是原版事实。照抄时如果统一成 `subType`，AI 侧按 `subtype` 解析会拿到空值，静默失败。

---

## 3. "要不要分析"到底谁说了算

**不是前端，是后台的煤机位置联动 + 设备属性。**

### 3.1 三个前置条件（AND 关系）

`video_model.go:58`：

```go
if isRealtimePlayVideo(request.Uuid) && (device.AnalysisType == 2) {
	analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(request.Uuid)
	sendReq.Analysis = analysis
}
```

1. `isRealtimePlayVideo(uuid)` —— 设备在 `myVmsVideoAnaDevice` 集合里（`position_model.go:2162-2180`）
2. `device.AnalysisType == 2` —— 设备属性，2 = 后端视频分析
3. `getJobTypeImsByDeviceUuid()` 返回非空 —— 该设备有行为任务

### 3.2 `analysis` 是从任务表反查的，前端传了也被丢弃

`video_model.go:51`：

```go
//sendReq.Analysis = request.Analysis      ← 注释掉了
```

**这是关键证据。** 前端 `PostVideoReq` 里确实有 `Analysis` 字段（`video_protocol.go:37`），但服务端**明确不使用它**。

我在上一份文档里说过这点，这次再次确认：前端传什么算法名，MIMS 都不看。

### 3.3 中文 → 英文的映射

`behavior_model.go:282-299`，查配置文件 `conf/server.conf:18`：

```
"algorithm":"区域入侵-border,安全帽检测-safehat,大块煤检测-block,堆煤检测-heapblock,
             护帮检测-sprag,护帮分级-sprag_fold,皮带站人-belt,异物石块-impurity,刮板机检测-chain"
```

映射结果存进 `jobBehavior.JobTypeIms`（`behavior_model.go:342`、`behavior_model.go:410`）。

⚠️ 注意配置项只有 8 个，但 `WsMessageHandle` 里还处理了 `invade`（`behavior_model.go:1091`）—— **`invade` 不在配置里，走 `CaclImsJobType` 会返回空字符串**。`border` 和 `invade` 的处理逻辑完全一样（都是"警戒区内有人闯入"，`targetClass` 都是 `{0,1,2,3,4}` vs `{0}` 略有差异）。 **[推测]** 这是历史遗留，`invade` 已被 `border` 取代。

---

## 4. 流到底怎么走（核心）

### 4.1 MIMS 全程不碰视频字节

`PostOnvifVideoReq` 里**没有任何流地址字段** —— 没有 rtsp、没有 rtmp、没有 url。

全仓证据：

```
grep -rni "rtsp|rtmp" --include="*.go" .  （排除 github.com）
→ 只有 onvif_client.go:1093 的 GetOnvifStreamUri() 能拼 rtsp://
→ 但该函数全仓零调用（只在 1396 行的注释里出现过）
```

`ffmpeg` / `exec.Command` 全仓只有 ping 和 shell 脚本，**没有转码、没有推流进程**。

### 4.2 参数是下行，地址是上行

- **下行**（MIMS → VMS）：相机连接参数 + 算法名 + WS 端口
- **上行**（VMS → MIMS）：`url` / `hls` / `httpFlv`（`video_model.go:67-69`）

`PostOnvifVideoRes` 只有三个字段（`video_protocol.go:18-22`）：

```go
type PostOnvifVideoRes struct {
	Url     string `json:"url"`
	Hls     string `json:"hls"`
	HttpFlv string `json:"httpFlv"`
}
```

### 4.3 WS 回传的是检测框坐标，不是视频

`protos/ws_protocol.go:7-39`：

```go
type DetectionBox struct {
	X, Y, W, H float32 `json:"x"` ...   // 归一化 0~1
	Score      float32 `json:"score"`
	Class      int     `json:"class"`
}

type DetectionResult struct {
	Image  string         `json:"image"`   // base64 抓拍图
	Total  int            `json:"total"`
	DetBox []DetectionBox `json:"data"`    // ← 注意：字段名叫 data
}

type WsMsg struct {
	Wst  string          `json:"wst"`   // 算法名，用于匹配
	Data DetectionResult `json:"data"`
}
```

`behavior_model.go:1068` 用 `wst` 做路由：

```go
if wsInfo.Wst != jobBehavior.JobTypeIms {
	return
}
```

---

## 5. 三个照抄会踩的坑（原版自带的，不是我编的）

### 5.1 `StartVmsAnalysisVideo` 里的 `Analysis = "enable"` 是无效值

`video_model.go:110` 写 `videoReq.Analysis = "enable"`，但 `video_model.go:51` 把 `sendReq.Analysis = request.Analysis` 注释掉了。

**所以 `"enable"` 这个字符串从未被发送到 VMS。** 实际发出去的是 `getJobTypeImsByDeviceUuid()` 的结果（如 `"border"`），或者是空字符串（条件不满足时）。

⚠️ 如果你照抄这个模式，看到 `Analysis="enable"` 就以为 AI 侧要解析 `"enable"`，会对错协议。

### 5.2 WS 端口在两处独立计算，存在不同步风险

- `video_model.go:53`：`sendReq.WsPort = 82 + int(device.ChannelNum)` —— 告诉 VMS 在哪个端口监听
- `device_model.go:171-172`：`port := 82 + device.ChannelNum; url = fmt.Sprintf("ws://%s:%d/ws%d", vmsAddr[0], port, port)` —— MIMS 去连

两处**各自计算，没有共享常量**。如果设备 `ChannelNum` 在运行中被改，或者 VMS 端对端口做了别的处理，两边就会错开。

而失败时的日志只有一句（`device_model.go:182`）：

```
设备：%s，端口：%d ws连接失败！
```

**看不出是端口算错了、还是 analysis 没下发导致 VMS 没起监听。** 排查会很痛苦。

### 5.3 `liveStatSyncHandler` 的定时器被注释了（纠正我上一轮的说法）

`data_model.go:56-57`：

```go
//var myTimer10s bool
//easygo.StartTimer(&myTimer10s, 10000, liveStatSyncHandler)
```

全仓 grep `liveStatSyncHandler` 只有 2 处：定义（`:30`）和这个被注释的调用（`:57`）。

**结论：`live_model.go:24` 的 `LiveStatCheck`（我上一轮说的"定时扫描媒体服 publisher 列表、发现流不在就自愈补拉"）是死代码，从未执行。**

我前几轮把它当成主触发路径之一，这是**错的**，在此纠正。

真正触发 `StartVmsAnalysisVideo` 的只有两处：
- `position_model.go:2150` / `:2154` —— 位置联动（运行期）
- `position_model.go:1570` —— 服务启动时初始化

不过 `live_model.go:35` 这行还是有价值，它揭示了 VMS 侧生成流名的规则 **[推测]**：

```go
playId := "live/sub-lan-" + j.JobTypeIms + "-" + j.DeviceUuid
```

即 `live/{subType}-{pushModel}-{算法名}-{设备uuid}`。**流名里带算法名。** 这说明 VMS 后面还有一个类似 ZLM 的媒体服务（配置在 `conf/server.conf:23` 的 `liveUrl`，默认 `127.0.0.1:10003`）。

---

## 6. ⚠️ 跟你 gin 项目的根本架构差异（请重点审核这一节）

这是我认为最需要你拍板的地方。**zip 的画框在前端做，你的 gin 项目画框在 AI 侧做。**

| 维度 | mims.zip（原版） | 你的 gin 项目（现状设计） |
|---|---|---|
| 视频流 | VMS 拉相机 → 转封装 → 给前端 **无框流** | ZLM 拉相机 → 给 AI → **AI 推画框流回 ZLM** → 给前端 |
| 检测结果 | WS 推 **JSON 检测框坐标** | 融进视频帧里（画框流） |
| 画框在哪渲染 | **前端拿到 JSON 自己画** | **AI 侧画进像素** |
| 播放地址数量 | 1 条（原始流） | 2 条（原始 + `ai-` 前缀画框流） |
| 前端需要的工作 | 订阅 WS + canvas/SVG 叠加框 | 直接播 `ai-` 流 |

**原版前端必须同时做两件事**：播 `httpFlv` + 收 WS 的 `boxes` 自己叠加。这也解释了为什么原版 WS 消息里要带 `image`（base64 抓拍）—— 因为视频流上没有框，报警列表要展示截图就得单独传图。

**两套都能work，但不能混。** 你现在的代码里两套痕迹都有：

- `vms-server` 实现的是「AI 推画框流回 ZLM」（`zlmediakit_launcher.go:68-72` 算 `ai-` 前缀 output）
- `internal/realtime` 却在轮询 `s_mims_task_data` 的 `boxes` 字段（前端画框模式）

**建议二选一。** 如果 AI 部门能出画框流，就走 `ai-` 流模式，省掉前端叠加和 `boxes` 落库；如果 AI 只出检测框 JSON，就照抄 zip，落库 `boxes` + 前端叠加。

> 这一条如果不定死，第 5、9、10、11 步的改法都会返工。

---

## 7. 回答你的三个原始问题

**Q1：选择"要分析"时，流怎么走？**

不是"流传过去"，是"参数传过去"。MIMS 发一条 HTTP POST，VMS 收到后自己按 `ip/port/username/password/manufacturer/channelId` 去相机拉 RTSP。MIMS 全程不接触视频字节。

**触发点在 `position_model.go:2150`** —— 煤机位置联动算出该分析哪几路相机，新增的就调 `StartVmsAnalysisVideo`。

**Q2：传递了哪些字段？**

见 §2 完整表格。最关键三个：

- **`analysis`** —— 算法英文名（`border`/`safehat`/`block`/...），从任务表反查，**不是前端传的**
- **`wsPort`** —— `82 + ChannelNum`，告诉 VMS 在哪起 WS 监听
- **相机账密** —— 明文，让 VMS 能自己拉流

身份标识只有 query 里的 `paasId`，且内部触发时是空串。**没有 token。**

**Q3：是请求 AI 的接口，还是 AI 来拉？**

**两者都发生了，方向相反：**

| 方向 | 协议 | 内容 |
|---|---|---|
| MIMS → AI | HTTP POST `/vms/video` | 参数（含算法名、WS 端口） |
| AI → 相机 | RTSP（AI 自己发起） | 拉流 |
| AI → MIMS | HTTP 响应 | `url`/`hls`/`httpFlv` 播放地址 |
| AI → MIMS | **WebSocket**（AI 是服务端，MIMS 是客户端） | 检测框 JSON |

⚠️ 注意最后一行的方向：**WS 是 MIMS 主动 Dial 去连 AI**（`device_model.go:178` `websocket.Dial`），但监听方是 AI。所以是"MIMS 主动连接，AI 被动监听"。

---

## 8. 给你的落地建议（按优先级）

### P0 — 先定架构（§6）

「AI 出画框流」还是「AI 出检测框 JSON」，二选一。这决定 `boxes` 要不要落库、前端要不要叠加、`ai-` 流要不要做。

### P1 — 如果决定照抄 zip

1. **请求体按 §2 表格做**，别漏 `wsPort`
2. **`analysis` 从行为任务表反查**，别信前端传的
3. **DELETE 的 `subtype` 保持小写**（照抄原版的坑，但要跟 AI 部门明确约定）
4. **WS 端口抽成一个共享函数**，别在两个地方各算一遍
5. **analysis 为空时直接报错返回**，不要让流程继续走 —— 否则 AI 不起 WS 监听，你只会看到"ws连接失败"

### P2 — 别照抄的部分

- **`paasId`**：原版基本没用（内部触发时是空串）。你的 `X-AI-Token` 比它强，建议保留
- **相机明文账密外传**：你已经有 ZLM 了，建议给 AI 的是 ZLM 的 RTSP 地址而不是相机账密（这也是我上一份文档的建议）
- **`image` 每帧 base64**：原版是每条 WS 消息都带（`behavior_model.go` 先存图后判定），带宽和磁盘压力大。建议只在报警帧带，或改传图片 ID

---

## 9. 本文纠正的前序结论

| 前序说法 | 实际情况 | 证据 |
|---|---|---|
| "live_model 定时扫描自愈补拉是主触发路径之一" | ❌ 定时器被注释，是死代码 | `data_model.go:56-57`，全仓零调用 |
| "建任务时主动取流那行被注释掉了" | ✅ 成立，但补充：这是**唯一**被注释的触发点，另一处（位置联动）是活的 | `behavior_model.go:359-361` |
| "MIMS 全程不碰视频字节" | ✅ 成立，本轮再次验证 | §4.1 |

---

## 附：证据文件清单

| 文件 | 作用 |
|---|---|
| `protos/video_protocol.go:3-56` | 请求/响应结构体，字段权威定义 |
| `clients/vms_client.go:23-115` | HTTP POST/DELETE 实现，`paasId` 位置 |
| `models/video_model.go:12-135` | 取流主逻辑，参数组装，分析判定 |
| `models/behavior_model.go:242-299` | 算法名反查与中→英映射 |
| `models/behavior_model.go:1048-1140` | WS 消息处理，各算法的 targetClass |
| `models/device_model.go:150-190` | WS 地址构造与 Dial |
| `models/ws_model.go:15-74` | 6 秒定时连接与消息接收 |
| `models/position_model.go:1535-1600, 1936-2180` | 位置联动，触发分析 |
| `models/live_model.go:24-54` | 流名规则（死代码，但有参考价值） |
| `models/data_model.go:30-65` | 定时器清单 |
| `conf/server.conf:18,21,23` | 算法映射、VMS 地址、媒体服地址 |
