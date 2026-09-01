# ai-server 源码级评审 & 对齐 MIMS(AI/算法) 对接补齐方案

> 对照基准：`mims(1).zip` 真实源码（`src/models/behavior_model.go`、`device_model.go`、`ws_model.go`、`tasks_model.go`、`clients/vms_client.go`、`clients/ims_client.go`、`protos/*.go`）
> 评审对象：`D:/Go/workspace/gin/ai-server`（852 行 Go，4 个接口）
> 结论一句话：**代码质量不错，但它现在是个"媒体注册器"，不是"AI 对接器"。契约方向搞反了，结果回传链路整条缺失。**

---

## 1. 先说 ai-server 写对了什么

这部分别推翻，是好的底子：

| 项 | 评价 |
|---|---|
| 分层 | `handler / service / repository / media_client` 职责清楚，接口可 mock（`TaskRepository`、`MediaController`） |
| 鉴权 | `X-AI-Token` + `subtle.ConstantTimeCompare`，**比 MIMS 原版严格**（原版 `auth_controller.go:29` 直接 `return nil`，全是裸奔） |
| 诚实性 | `ModeServer` 直接返回 `501 AI_PROVIDER_CONTRACT_PENDING`，不伪造调用 —— 这是对的 |
| 幂等 | 同一 `jobId` 重复 Start 返回已有结果，不会重复建流 |
| 绑定校验 | `ValidateBinding` 防止跨设备回报，原版都没有 |
| 运维 | 优雅退出、启动时 DB ping、配置 `Validate()` 强制 `aiToken` 非空 |
| 测试 | `service_test.go` / `media_client_test.go` / `router_test.go` / `swagger_test.go` 齐全 |

**问题是它解决的问题，跟 zip 里 AI 对接要解决的问题，只重叠了大约 15%。**

---

## 2. 核心问题：契约方向搞反了

### zip 的真实方向（MIMS 主动调 AI）

```
WebMims ──POST /vms/video(带 analysis + wsPort)──▶ VMS/算法服务
WebMims ◀──WS://算法侧:{82+N}/ws{82+N}──────────── 算法推识别结果
```

MIMS 是**发起方**：它告诉算法"分析这路视频、结果往这个 WS 端口推"。

### 你的 ai-server 的方向（AI 被动等指令）

```
WebMims ──POST /internal/ai/tasks(带 boardRtspUrl)──▶ ai-server ──POST /control/pull──▶ live-server1
```

ai-server 是**被动接收方**：它假设"AI 已经把结果流推出来了（`boardRtspUrl`），我只是注册进 ZLM"。

### 后果

1. **没有"告诉 AI 去分析"这一步**。`StartRequest.BoardRTSPURL` 是调用方传进来的，ai-server 自己不知道 AI 在哪、跑什么模型、结果往哪回。
2. `validRTSP()` 硬要求 `rtsp://` scheme。AI 部门如果给 RTMP / GB28181 / SDK 推流 / HTTP-FLV，直接 `400 AI_INVALID_PARAMETER`。
3. `executionMode` 这个枚举名本身就暴露了错位 —— zip 里对应的是 `device.analysisType`（1前端 / 2后端视频 / 3后端图片），是**设备属性**，不是调用方能选的运行模式。你把它做成了请求参数，还允许调用方传 `board` 绕过数据库校验。

---

## 3. zip 的 AI 交互面：4 个，你实现了 0.5 个

| # | 交互面 | 方向 | zip 实现 | ai-server |
|---|---|---|---|---|
| 1 | **下发分析任务 / 取流** | MIMS → 算法 | `POST /vms/video` + `analysis` + `wsPort` | ❌ 方向反了，无 analysis、无 wsPort |
| 2 | **结果回传** | 算法 → MIMS | AI 侧起 WS Server，MIMS 定时 Dial 收 | ❌ **完全没有 WS 客户端** |
| 3 | **二次判定 + 落库 + 广播** | MIMS 内部 | 九道闸 → `s_mims_task_data` → `:81/ws` 广播 | ❌ 全缺 |
| 4 | **图片分析模式** | MIMS → IMS | `POST /ims/test` multipart 抓图 | ❌ 无 |

---

## 4. 接口规格（Swagger 风格）

### 4.1 【zip】`POST /vms/video` — 开启分析取流

**MIMS → VMS/算法服务**

- Method / Path：`POST http://{vmsUrl}/vms/video`
- Query：`paasId={paasId}`
- Header：**无鉴权**（原版没设 Content-Type，Go 默认也不带 —— 实测 body 直接 JSON）
- Body：

| 字段 | 类型 | 必填 | 说明 | zip 来源 |
|---|---|---|---|---|
| `uuid` | string | ✅ | 设备 UUID | `device.Uuid` |
| `ip` | string | ✅ | 相机 IP；有 NVR 时填 `device.NvrIp` | `video_model.go:36~44` |
| `port` | int | ✅ | 相机端口 | `device.Port` |
| `username` | string | ✅ | 相机账号 | `device.Username` |
| `password` | string | ✅ | **明文**；有 NVR 时填 `NvrPassword` | 同上 |
| `manufacturer` | string | ✅ | 厂商（hk/dh/…） | `device.Manufacturer` |
| `subType` | string | ✅ | `main` 主码流 / `sub` 辅码流 | 前端传，分析固定 `sub` |
| `channelId` | int | ✅ | 通道；**大华 dh 要 +1** | `device.NvrChannel` 或 0/1 |
| `pushModel` | string | ✅ | `lan` 本地 / `wan` 外网 | 分析固定 `lan` |
| `analysis` | string | ⚠️条件 | **算法名（英文 ims 名）**，见 §5 | `getJobTypeImsByDeviceUuid()` |
| `deviceType` | string | ✅ | 设备类型 | `device.DeviceType` |
| `wsPort` | int | ✅ | **算法回推结果的 WS 端口** = `82 + device.ChannelNum` | `video_model.go:47` |

- **`analysis` 不是前端传的**：`video_model.go:51` 里 `//sendReq.Analysis = request.Analysis` 是**注释掉的**。服务端按 `isRealtimePlayVideo(uuid) && device.AnalysisType == 2` 才填，值来自行为任务表反查。
- **Response 200**：

```json
{ "url": "rtmp://...", "hls": "http://.../xxx.m3u8", "httpFlv": "http://.../xxx.flv" }
```

- 非 200 一律 `errors.New("response error")`，不解析 body。

### 4.2 【zip】`DELETE /vms/video` — 停止分析取流

- Path：`DELETE http://{vmsUrl}/vms/video`
- **无 body，全部走 Query**：

| 参数 | 说明 |
|---|---|
| `channelId` | 同 POST |
| `uuid` | 设备 UUID |
| `subtype` | 注意这里是**全小写** `subtype`，POST 里是驼峰 `subType` |
| `pushModel` | `lan` / `wan` |
| `analysis` | 算法名，同上条件填充 |

- 200 即成功，不解析响应体。

### 4.3 【zip】算法 → MIMS 结果回传（WebSocket）

**连接建立**（`device_model.go:150~186`）：

```
AnalysisType == 1（前端分析）: ws://{相机IP}:82/ws
AnalysisType == 2（后端视频）: ws://{VMS地址IP}:{82+ChannelNum}/ws{82+ChannelNum}
Origin 头硬编码: "http://ai.com"
```

**触发时机**：不是点播放触发。`behavior_model.go:363` 建任务时置 `device.JobWsEnable = true`，然后 `ws_model.go` 起 **6 秒定时器**扫全设备表，满足 `Status=="online" && wsClientConn==nil && JobWsEnable` 就自动 `websocket.Dial`。**与前端是否播放无关**。

**算法推送的消息体**（`protos/ws_protocol.go`）：

```json
{
  "wst": "border",
  "data": {
    "image": "<base64 JPEG，不带 data:image 前缀>",
    "total": 2,
    "data": [
      { "x": 0.12, "y": 0.34, "w": 0.08, "h": 0.21, "score": 0.93, "class": 0 }
    ]
  }
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `wst` | string | **算法类型标识**，必须等于任务的 `jobTypeIms`，否则整条消息丢弃 |
| `data.image` | string | 抓拍图 base64，落盘为 `../photos/{时间}_{jobUuid}.jpg` |
| `data.total` | int | 检测框总数 |
| `data.data[]` | array | 检测框数组（**字段名是 `data`，不是 `detBox`**） |
| `x/y/w/h` | float32 | **归一化 0~1**，相对画面宽高 |
| `score` | float32 | 置信度 0~1 |
| `class` | int | 类别 ID，含义按算法而定，见 §5 |

> ⚠️ **大小写陷阱**：视频模式 JSON 用小写 `data`/`x`/`y`/`w`/`h`/`score`/`class`；图片模式（§4.5）用**大写** `Total`/`DetBox`/`X`/`Y`/`W`/`H`/`Score`/`Class`。两套不一致，必须跟 AI 部门确认死。

### 4.4 【zip】MIMS → 前端广播（WebSocket）

- 监听：`:81/ws`（`WsServer()`），与算法的 `82+N` **是两个端口，别混**
- 结构体 `BehaviorRealTime`：

```json
{
  "deviceUuid": "...", "alarmMsg": "警戒区内有人闯入！", "total": 2,
  "image": "<base64>", "data": [ {...检测框...} ],
  "areaCoordinate": "{...}", "jobName": "区域入侵", "jobType": "区域入侵",
  "deviceName": "...", "deviceIp": "192.168.1.x", "alarmTime": "2026-09-01 15:04:05"
}
```

- 广播 key 用 `jobBehavior.JobTypeIms`（`WsBroadcast(jobTypeIms, bs)`）

### 4.5 【zip】`POST /ims/test` — 图片分析模式（AnalysisType==3，不走视频）

- Path：`POST http://{imsUrl}/ims/test?id={cid}`
- Content-Type：`multipart/form-data`

| part | 说明 |
|---|---|
| `uploadfile`（file） | ONVIF 抓图文件，每 10 秒一次 |
| `algType`（field） | 算法名 |
| `threshold`（field） | 阈值，空则默认 `0.5` |

- Response（`ImsDetectionResult`，**全大写**）：

```json
{ "Total": 2, "DetBox": [ { "X":0.1,"Y":0.2,"W":0.3,"H":0.4,"Score":0.9,"Class":0 } ] }
```

### 4.6 【你】ai-server 现有接口

```
GET    /health                       —— 无鉴权
POST   /internal/ai/tasks            —— 需 X-AI-Token
GET    /internal/ai/tasks/{jobId}    —— 需 X-AI-Token
DELETE /internal/ai/tasks/{jobId}    —— 需 X-AI-Token
```

**`POST /internal/ai/tasks`**

| 字段 | 类型 | 必填 | 问题 |
|---|---|---|---|
| `jobId` | string | ✅ | ok |
| `deviceUuid` | string | ✅ | ok |
| `mode` | enum(`server`/`board`) | ✅ | ❌ 不该由调用方传，应由 `device.analysisType` 决定 |
| `boardRtspUrl` | string | board 必填 | ❌ 硬校验 `rtsp://`；且这应该由 ai-server 从设备表拼，不是调用方给 |

**Response 200**：`{jobId, deviceUuid, mode, status, streamName, rtmp, httpFlv, hls, message}`
❌ 缺 `analysis`（算法名）、`wsPort`（结果回推端口）—— 而这两个恰恰是 AI 对接的命门。

**`DELETE /internal/ai/tasks/{jobId}`**：DELETE 带 JSON body，部分反代/网关会丢弃 body → 建议改 query（对齐 zip 的做法）。

**错误码**：

| HTTP | code | 触发 |
|---|---|---|
| 400 | `AI_INVALID_PARAMETER` | 参数空 / RTSP 非法 |
| 401 | `AI_UNAUTHORIZED` | token 不对或配置为空 |
| 404 | `AI_TASK_NOT_FOUND` | 任务不存在 / 查内存 map 未命中 |
| 409 | `AI_TASK_DISABLED` / `AI_BINDING_MISMATCH` | enable≠1 / uuid 不匹配 |
| 422 | `AI_ANALYSIS_TYPE_UNSUPPORTED` | `analysisType != 2` |
| 501 | `AI_PROVIDER_CONTRACT_PENDING` | **server 模式，未实现** |
| 502 | `AI_MEDIA_UNAVAILABLE` | live-server1 异常 |

---

## 5. 算法名映射（必须照抄）

`conf/server.conf:18`：

```
algorithm = "区域入侵-border,安全帽检测-safehat,大块煤检测-block,堆煤检测-heapblock,
             护帮检测-sprag,护帮分级-sprag_fold,皮带站人-belt,异物石块-impurity,刮板机检测-chain"
```

映射函数 `CaclImsJobType(jobType)`：中文名 → 英文 ims 名，传给 `analysis` 字段。

**各类别的 `class` 含义**（`behavior_model.go:1085~1135`，必须原样给 AI 部门）：

| jobTypeIms | 中文 | targetClass | class 含义 |
|---|---|---|---|
| `invade` | 区域入侵 | `[0]` | 0=人 |
| `border` | 越界/警戒区 | `[0,1,2,3,4]` | 0=none, 1=白, 2=蓝, 3=红, 4=黄安全帽 |
| `safehat` | 安全帽 | `[0]` | 0=未戴安全帽, 1=戴, 2=未穿工服, 3=穿工服 |
| `block` | 大块煤 | `[0]` | 0=大块煤 |
| `sprag` | 护帮 | `[0]` | 0=护帮 |
| `sprag_fold` | 护帮分级 | 专用函数 | 0=全收起, 1=三级收起, 2=三级半展开, 3=全展开 |
| `belt` | 皮带站人 | `[0]` | 0=站人 |
| `impurity` | 异物石块 | `[0]` | 0=异物 |
| `chain` | 刮板机 | `[0]` | 0=倾斜, 1=水平 |

> 你的 `Detail.JobType` 已经从库里查出来了，但**没有做这个映射**，也没地方用。

---

## 6. 二次判定引擎：九道闸（照抄 `WsMessageHandle`）

`behavior_model.go:1048` 起，收齐一条 WS 消息后按顺序：

| # | 闸 | 逻辑 | 你的状态 |
|---|---|---|---|
| 1 | 任务使能 | `device.JobWsEnable == true` | ❌ 无此字段 |
| 2 | 时间窗 | `checkJobBehaviorActive()`：enable=1 + 今天星期在 `execWeek` + `HH:MM:SS` 落在 `execTime` 的 `start~end` 内 | ❌ 字段查了没用 |
| 3 | 算法匹配 | `wsInfo.Wst == job.JobTypeIms`，**不等则整条丢弃** | ❌ 无 WS |
| 4 | 重复间隔 | `(now - lastAlarmTimeMs) < (repeatTime - illegalConfirm)*1000` 则跳过；`repeatTime <= illegalConfirm` 时视为 0 | ❌ 无状态 |
| 5 | 类型分支 | 按 `jobTypeIms` 走 switch，default 直接 return | ❌ |
| 6 | 类别过滤 | 只保留 `class ∈ targetClass` 的框 | ❌ |
| 7 | 灵敏度 | `threshold = (10 - sensitivity)/10`，钳制到 `[0.1, 0.9]`；`score > threshold` 才留 | ❌ 字段查了没用 |
| 8 | 区域多边形 | 取框中心 `(x+w/2, y+h/2)`，对 `areaCoordinate` 做 `cn_PnPoly` 点在多边形内判定 | ❌ 字段查了没用 |
| 9 | 数量 + 持续 | `countIn > illegalThreshold`（bigCompare=true 时）；记录 `lastIllegalTimeMs`；持续 `>= illegalConfirm*1000` 才判定违规并清零重置 | ❌ 字段查了没用 |

通过九道闸后：

1. base64 存图 `../photos/{2006-01-02_15:04:05.999}_{jobUuid}.jpg`
2. `addTaskData()` 写 `s_mims_task_data`：`uuid / jobId / jobType / createTime / md5(文件名) / status / deviceIp / deviceName / detBox / content`
3. `SaveLastAlarmVideo(deviceUuid)` 存报警录像
4. 组装 `BehaviorRealTime` → `WsBroadcast(jobTypeIms, json)` 推 `:81/ws`

> **你现在的状况**：`repository.Find()` 用一条 SQL 查了 13 个字段，实际只用 3 个（`JobID`、`DeviceUUID`、`AnalysisType`）。`AreaCoordinate / ExecWeek / ExecTime / IllegalThreshold / IllegalConfirm / RepeatTime / Sensitivity` **七个字段查出来躺在结构体里睡大觉**。

---

## 7. 差距矩阵

| 能力 | zip | ai-server | 缺口 |
|---|---|---|---|
| 下发分析任务（带 analysis + wsPort） | `POST /vms/video` | ❌ | **P0** |
| 停止分析 | `DELETE /vms/video`(query) | DELETE + body | **P1** |
| 算法名映射（中→英） | `CaclImsJobType` + conf | ❌ | **P0** |
| WS 结果接收客户端 | 6s 定时 Dial + 读线程 | ❌ | **P0** |
| 二次判定引擎（九道闸） | `WsMessageHandle` | ❌ | **P0** |
| 报警落库 `s_mims_task_data` | `addTaskData` | ❌ | **P0** |
| 抓拍图落盘 | `../photos/` | ❌ | **P1** |
| 前端广播 WS | `:81/ws` | ❌ | **P0** |
| 图片分析模式 | `POST /ims/test` | ❌ | **P2**（可选） |
| 状态持久化 | DB + 定时自愈 | 进程内存 `map` | **P1** |
| 拉流转封装 | VMS 内部 | live-server1 `/control/pull` | ✅ 已通 |
| 服务鉴权 | 无（裸奔） | `X-AI-Token` | ✅ 更严 |

---

## 8. 你现有代码的具体 Bug / 隐患

### 8.1 `service.go:76` — `ModeServer` 直接 501

```go
if input.Mode == ModeServer {
    return Result{}, ErrProviderPending
}
```

诚实但**阻断主路径**。zip 里 `analysisType==2` 是后端视频分析，就是 server 模式。你的 `Start()` 又要求 `item.AnalysisType == 2`，等于**只允许通过一个注定返回 501 的分支**。逻辑自相矛盾。

### 8.2 `service.go:95` — `Get()` 只查内存 map

进程重启 → `runs` 清空 → `Get` 返回 404，但 ZLM 里的流还在跑 → **僵尸流，无法回收**。
zip 的做法是 DB + 6 秒定时扫描自愈。

### 8.3 `config/server.json` — 容器网络地址错误

```json
"manageBase":  "http://127.0.0.1:19003",        // 容器内 127.0.0.1 = 容器自己
"httpFlvBase": "https://127.0.0.1:39088",       // https 自签？前端直连会被拦
"hlsBase":     "https://127.0.0.1:39088"
```

应改为 compose 服务名（如 `http://live-controller:19003`）和实际可访问的外网地址。

### 8.4 `config/server.json` — `aiToken` 为空

`config.Validate()` 会拒绝启动（必须靠 `AI_INTEGRATION_TOKEN` 注入），但 compose 里**根本没配 ai-server 服务**。

### 8.5 ai-server 未接入部署

- `compose.yaml` 里只有 `zlm / live-controller / vms / vdm / nmm / webmims-api / web-gateway / app-net`，**没有 ai-server**
- `D:/Go/workspace/gin/internal/aiintegration/` 是**空目录**
- 全仓 grep `16634` / `ai-server` / `AI_INTEGRATION`：除 ai-server 自身外**零引用**

**→ 这个服务目前没有任何调用方，是个孤儿。**

### 8.6 `DELETE` 带 body

`Stop` 用 `DELETE /internal/ai/tasks/{jobId}` + JSON body。zip 的 `DELETE /vms/video` 全走 query，建议对齐。

---

## 9. 补齐方案：要新增什么

### 9.1 新增协议层 `internal/task/ai_protocol.go`

```go
// 下发分析任务（对齐 zip PostOnvifVideoReq）
type AnalysisStartReq struct {
    UUID         string `json:"uuid"`
    IP           string `json:"ip"`
    Port         int    `json:"port"`
    Username     string `json:"username"`
    Password     string `json:"password"`
    Manufacturer string `json:"manufacturer"`
    SubType      string `json:"subType"`
    ChannelID    int    `json:"channelId"`
    PushModel    string `json:"pushModel"`
    Analysis     string `json:"analysis"`
    DeviceType   string `json:"deviceType"`
    WsPort       int    `json:"wsPort"`
}

// 算法回推结果（对齐 zip WsMsg）
type WSMessage struct {
    Wst  string          `json:"wst"`
    Data DetectionResult `json:"data"`
}
type DetectionResult struct {
    Image string         `json:"image"`
    Total int            `json:"total"`
    Data  []DetectionBox `json:"data"`
}
type DetectionBox struct {
    X, Y, W, H, Score float32 `json:",inline"` // 见下方说明
    Class int `json:"class"`
}
```

> Go 不支持 inline tag，需显式写：`X float32 \`json:"x"\`` 逐个写全。

### 9.2 新增 `internal/algorithm/` — 算法名映射

照抄 `CaclImsJobType`，配置化：

```json
"algorithm": {
  "区域入侵": "border", "安全帽检测": "safehat", "大块煤检测": "block",
  "堆煤检测": "heapblock", "护帮检测": "sprag", "护帮分级": "sprag_fold",
  "皮带站人": "belt", "异物石块": "impurity", "刮板机检测": "chain"
}
```

配套 `targetClass` 表（见 §5）。

### 9.3 新增 `internal/wsclient/` — WS 结果接收

- 6 秒定时扫描：设备在线 + 未连接 + 任务使能 → Dial
- 地址规则：`ws://{aiHost}:{82+channelNum}/ws{82+channelNum}`（server 模式）/ `ws://{相机IP}:82/ws`（board 模式）
- `Origin: http://ai.com`（与 zip 一致，避免算法侧校验拦截）
- 每设备一个读 goroutine，断线自动重连（靠定时扫描自愈）
- **状态存 DB 或 Redis**，不用内存 map

### 9.4 新增 `internal/judge/` — 二次判定引擎

严格照抄 §6 九道闸。输入：`WSMessage` + `Detail`（那 7 个睡大觉的字段正好用上）+ `targetClass`。输出：`(needAlarm bool, invalidBoxes []DetectionBox, content string)`。

`sprag_fold` 需要单独的 `spragFoldJobRealTimeCheck`。

### 9.5 新增落库 + 抓拍 + 广播

- `s_mims_task_data` 写入（字段见 §6）
- 抓拍图 base64 → 落盘（路径配 `photoDir`）
- **新起 `:81/ws` WS Server**（或复用主服务），广播 `BehaviorRealTime`

### 9.6 新增 `internal/aiintegration/`（主服务侧）

`internal/aiintegration/` 现在是空目录。需要：
- WebMims 调 ai-server 的 HTTP 客户端（带 `X-AI-Token`）
- 建任务时联动启动分析
- 把 ai-server 加进 `compose.yaml`

---

## 10. 落地顺序

| 步骤 | 内容 | 依赖 |
|---|---|---|
| **0（最高优先）** | 跟 AI 部门定死 4 个契约（见 §11），**不定这步后面可能白写** | 无 |
| 1 | 补 `algorithm` 映射 + `targetClass` 表 | 无 |
| 2 | 补 `AnalysisStartReq`（analysis + wsPort）+ 算法客户端 | 契约 1、2 |
| 3 | 补 WS 接收客户端（定时 Dial + 读线程 + 重连） | 契约 2、3 |
| 4 | 补九道闸判定引擎 | 契约 3、4 |
| 5 | 补落库 + 抓拍 + `:81/ws` 广播 | 步骤 4 |
| 6 | 状态从内存 map 迁到 DB/Redis | 步骤 3 |
| 7 | 修 `config/server.json` 容器地址 + ai-server 进 compose | 无 |
| 8 | 打通 `internal/aiintegration` | 步骤 1~7 |
| 9 | （可选）图片分析模式 `POST /ims/test` | 契约 1 |

---

## 11. 取流方向：zip 到底是谁拉流（结论：类型 2 是 AI 拉，类型 3 才是我们推）

> 这节是专门追查"谁拉流"得到的结论，推翻了"Go 推给 AI"的直觉。

### 11.1 三种模式的取流方向完全不同

| AnalysisType | 谁取流 | 具体做法 | MIMS 碰不碰视频字节 |
|---|---|---|---|
| **1 前端分析** | **相机自己** | 相机自带算法，直接 `ws://{相机IP}:82/ws` 推结果给 MIMS | ❌ 不碰 |
| **2 后端视频分析** | **AI / VMS 自己拉** | MIMS 只 POST `/vms/video` 传相机的 ONVIF 连接参数，**VMS 自己拼 RTSP 去相机拉** | ❌ 不碰 |
| **3 后端图片分析** | **MIMS 抓图推给 AI** | MIMS 自己 ONVIF `GetSnapshotUri` 抓 JPEG，multipart POST `/ims/test` | ✅ 只碰一张图 |

### 11.2 类型 2 是"AI 拉"的硬证据

1. **`PostOnvifVideoReq` 里没有任何 RTSP / 流地址字段** —— 只有 `ip / port / username / password / manufacturer / channelId / subType`。
   `manufacturer` 存在的唯一意义就是让 VMS 按厂商拼 RTSP 路径（海康/大华规则不同）；`channelId` 大华还要 +1（`video_model.go:38-40`）。
2. **MIMS 自己会拼 RTSP，但那是死代码**：`clients/onvif_client.go:1093` 的 `GetOnvifStreamUri()`
   能拼出 `rtsp://user:pass@ip/...`，**全仓零调用**（只在 1396 行被注释掉）。
3. **全仓无转码/推流进程**：grep `ffmpeg` / `exec.Command` 只有 ping 和 shell，没有媒体处理。
4. **地址是反方向回传的**：`video_model.go:67` `response.Rtmp = sendRes.Url` ——
   VMS 拉流转封装后把 flv/hls **回给** MIMS。即：**参数下行，地址上行**。

### 11.3 触发顺序（这里有坑）

建任务时主动取流的那行**被注释掉了**（`behavior_model.go:360`）：

```go
//if jobBehavior.AnalysisType == 2 {
//	StartVmsAnalysisVideo(jobBehavior.DeviceUuid)   // ← 注释掉了
//}
```

真正触发取流的是两个自愈/联动点：

- **`live_model.go:48`**：定时扫媒体服 publisher 列表，发现 `live/sub-lan-{jobTypeIms}-{deviceUuid}` 不存在就自动补拉（自愈）
- **`position_model.go:2150`**：采煤机位置变化时，自动开/关对应位置的相机分析

**顺序链条（不能乱）**：

```
建任务 → JobWsEnable = true
       → 位置/跟机分析把设备加入 myVmsVideoAnaDevice
       → live_model 定时发现没流 → StartVmsAnalysisVideo()
       → POST /vms/video（此时 isRealtimePlayVideo()==true 才带 analysis）
       → VMS 拉流 + 在 {82+ChannelNum} 端口起 WS 监听
       → ws_model 6 秒定时扫描把 WS 连上
       → 结果回传
```

> ⚠️ **陷阱**：`analysis` 为空时 VMS 不知道跑什么算法，多半也不会起对应端口的监听
> → MIMS 的 `websocket.Dial` **永远失败**，且日志只报"ws连接失败"，看不出根因是 analysis 没下发。
> **所以 `isRealtimePlayVideo()` 这个前置条件比 WS 拨号本身更关键。**

### 11.4 关于 `image` 字段的浪费（可优化）

`WsMessageHandle` 里是**先存图后判定**（`behavior_model.go:1140` 起）：
不管最终报不报警，每条 WS 消息都 base64 解码写盘 `../photos/`。
实测每轮都带 base64 JPEG，**带宽 + 磁盘双重压力**。清理靠 `clearTaskDataByDays()` 定期删。

建议改成二选一：
- 只在判定为报警时才回带 `image`
- 或回带图片 ID / URL，由平台侧按需取

### 11.5 对你的建议：不要在类型 2 上照抄 zip

zip 让 AI 自己拉相机，是因为 VMS 是他们的闭源媒体服务。
**你这边媒体层已经在 live-server1/ZLM 里了**，更优的方案是：

```
相机 ──(ZLM addStreamProxy，账密只在你们手里)──▶ ZLM ──RTSP/FLV 地址──▶ AI 部门拉
                                                  └──flv/hls──▶ 前端播放
```

相比 zip 的三个好处：
1. **相机账密不外泄**（zip 是把明文账密塞 JSON body 里给 VMS 的）
2. **AI 部门不用适配各厂商 ONVIF/RTSP 规则**（`manufacturer`、大华 +1 这些脏活你们已经做完了）
3. **一路相机只拉一次**，播放和分析共用同一条 ZLM 流；zip 里 VMS 是为分析单独再拉一路

---

## 12. 给 AI 部门的对接清单（4 个必须敲定的契约）

1. **算法名**：用 zip 的英文 ims 名（`border/safehat/block/heapblock/sprag/sprag_fold/belt/impurity/chain`）还是新定？中文→英文映射表谁维护？
2. **WS 地址方案**：沿用 `ws://{host}:{82+channelNum}/ws{82+channelNum}`（zip 方案，每通道一个端口），还是改成单端口 + 路径/子协议区分？**建议改单端口多路复用**，82+N 在多通道时端口爆炸。
3. **JSON 字段名大小写**：视频模式小写 `data`/`x`/`y`… 还是统一大写？坐标是否归一化 0~1？
4. **谁拉流**（详见 §11）：
   - zip 类型 2 = **AI 自己按相机 ONVIF 参数拉**（我们只给账密，不给流地址）
   - zip 类型 3 = **我们抓图推给 AI**
   - **建议不照抄**：你们已有 ZLM，改成「ZLM 拉流 → 把 RTSP/FLV 地址给 AI」，账密不外泄、AI 不用适配厂商、一路只拉一次
   - `image` 字段：zip 是每条 WS 都带 base64 且**先存图后判定**（磁盘会爆），建议改成只在报警帧带，或改回传图片 ID

**建议补充确认**：是否需要 token（zip 没有，但你有 `X-AI-Token`，反向调用时也要问 AI 部门要不要）。
