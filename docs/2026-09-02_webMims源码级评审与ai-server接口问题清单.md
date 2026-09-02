# webMims 源码级评审：ai-server 已改接口的问题清单

> 日期：2026-09-02
> 分析对象：`webMims_server_Upgrade.tar.gz`（新）+ `mims(1).zip`（参考）+ `D:\Go\workspace\gin\ai-server` 当前工作区
> 状态：**待你审核**。本文只分析和写文档，未修改任何业务代码。
> 结论先行：**你改的 3 批里，第 1、3 批目前是死代码（没有任何调用方），且 WS 契约漏了路径部分。**

---

## 0. 证据来源与可信度

本次拿到了比 `mims(1).zip` 更权威的东西。

| 来源 | 内容 | 可信度 |
|---|---|---|
| `webMims_main` 二进制（13MB，未 strip） | 完整 Go 符号表、源码路径、42411 条字符串、JSON tag、格式化串 | **最高**。等于拿到源码骨架 |
| `webMims_server/conf/server.conf` | 真实部署配置（端口、算法映射、VMS/IMS/LIVE 地址） | 高 |
| `webMims_server/conf/server.sql` | 建表语句 | **有坑**，见 §3.1 |
| `mims(1).zip` | 完整 Go 源码 | 高，但与 webMims 存在字段差异 |

二进制里暴露的源码路径：

```
/home/mnt/zuoan/webMims/src/clients/{vms,ims,onvif,public}_client.go
/home/mnt/zuoan/webMims/src/controllers/{video,behavior,mims,position,screen,device,...}_controller.go
/home/mnt/zuoan/webMims/src/models/{behavior,video,ws,device,position,tasks,...}_model.go
/home/mnt/zuoan/webMims/src/comms/token_comm.go        ← 注意这个
/home/mnt/zuoan/webMims/src/routers/router.go
```

标记约定：**【已证实】**= 可从归档直接复核；**【推断】**= 由多条证据交叉得出；**【未确认】**= 材料不足。

---

## 1. 五个服务各自的角色

先说清楚这五个包都是什么，避免复现错对象。

| 包 | 端口 | 角色 | 与 AI 的关系 |
|---|---|---|---|
| **webMims_server** | 8092 | **业务主服务**（你要复现的主体） | 编排 AI 任务、接收结果、判定告警 |
| **vms_server** | 6633 | 媒体+算法接入服务 | 提供 `POST /vms/video`、起 WS 监听 |
| **vdm_server** | 6662 | 视频诊断服务 | 无关 |
| **live_server** | 6670 | 流媒体（RTMP 10000 / FLV 10001 / HLS 10002） | 对应你的 ZLM |
| **nmm_server** | — | 网管服务 | 无关 |

webMims 的 `server.conf` 里三个关键地址：

```json
"videoVms": "127.0.0.1:6633,192.168.1.185:6633,192.168.1.186:6633",   // 后端视频分析
"photoIms": "127.0.0.1:6622,192.168.1.185:6622,192.168.1.186:6622",   // 后端图片分析
"liveUrl":  "127.0.0.1:10003,192.168.1.186:10003",                     // 媒体服务
"zimgUrl":  "127.0.0.1:4869"                                           // 图片存储
```

**注意**：`liveUrl` 是 `10003`，而 live_server 的 conf 里 `httpFlvAddr` 是 `10001`。这两个对不上，说明配置是不同部署环境的残留。**不要照抄这些地址。**

---

## 2. webMims 的真实 AI 契约

### 2.1 路由前缀是 `/webMims/`，不是 `/mims/`

**【已证实】** 二进制中提取到的完整路由清单（节选 AI 相关）：

```
/webMims/video              统一取流入口（前端播放）
/webMims/vms                VMS 节点管理
/webMims/algorithm          算法字典
/webMims/behaviorJob        行为任务（对应你的 s_mims_behavior_job）
/webMims/behaviorJobDevice  任务-设备绑定
/webMims/taskData           告警数据查询
/webMims/position/currentAnalysisDevice   当前分析设备  ← 关键
/webMims/position/positionAnalysis         位置分析配置
```

对外部服务的调用只有两个：

```
POST/DELETE /vms/video     → VMS（视频分析）
POST        /ims/test      → IMS（图片分析）
```

### 2.2 WS 地址：端口和路径都带通道号

**【已证实】** 这是本次最重要的发现。二进制中两条格式化串：

```
ws://%s:82/ws         前端分析（相机自带算法）
ws://%s:%d/ws%d       后端视频分析（VMS）
```

`mims(1).zip` 源码 `models/device_model.go:163,172` 完全印证：

```go
if device.AnalysisType == 1 { // 前端分析
    url = fmt.Sprintf("ws://%s:82/ws", device.Ip)     // 相机 IP，固定 82
} else {                      // 后端视频分析
    port := 82 + device.ChannelNum
    url = fmt.Sprintf("ws://%s:%d/ws%d", vmsAddr[0], port, port)
    //                            ↑端口 = 82+N      ↑路径 = ws+(82+N)  ← 两处都带 N
}
```

**你的 `BuildMIMSResultWSPort()` 只算了端口，没算路径。** 详见 §5.1。

### 2.3 协议结构体清单

**【已证实】** 二进制符号表：

| 结构体 | 用途 |
|---|---|
| `PostOnvifVideoReq` / `PostOnvifVideoRes` | 发给 VMS 的取流+分析请求/响应 |
| `DeleteOnvifVideoReq` | 停止分析 |
| `PostVideoReq` / `PostVideoRes` | 前端 `/webMims/video` 请求/响应 |
| `PostPhotoReq` / `PostPhotoRes` | 发给 IMS 的图片分析 |
| `WsMsg` / `WsMsgSend` | 算法结果消息 / 前端广播 |
| `DetectionResult` / `DetectionBox` | **视频模式**检测框 |
| `ImsDetectionResult` / `ImsDetectionBox` | **图片模式**检测框 |
| `TaskData` | 落库告警 |
| `RegionCfg` / `RegionInfo` / `RegionPoint` | ROI 区域 |
| `AlgorithmInfo` / `AnalysisDeviceInfo` / `CurrentAnalysisDeviceResp` | 算法与当前分析设备 |
| `BehaviorRealTime` | 前端实时广播 |
| `VmsInfo` | VMS 节点 |

### 2.4 字段清单（JSON tag 全量提取）

**【已证实】**

**发给 VMS 的**：`ip` `port` `userName` `password` `manufacturer` `channelId` `channelNum` `subType` `analysis` `wsPort` `pushModel` `deviceUuid` `deviceIp` `deviceName` `deviceType` `protocolType` `nvrIp` `nvrPassword` `nvrChannel` `vmsUrl` `vmsUrlList` `osdToken`

**VMS 返回的**：`url` `hls` `httpFlv` `rtmp`

**WS 消息（视频模式，全小写）**：`wst` `image` `total` `data` `x` `y` `w` `h` `score` `class`

**图片模式（大写）**：`Total` `DetBox` `X` `Y` `W` `H` `Score` `Class`

**行为任务**：`jobId` `jobType` `jobName` `jobUuId` `areaCoordinate` `execWeek` `execTime` `illegalThreshold` `illegalConfirm` `repeatTime` `sensitivity` `enable` `startTime` `endTime` `analysisType`

**落库**：`md5` `preset` `status` `confirm` `content` `boxes` `placeId` `channelId`

**JWT**：`aud` `exp` `iat` `iss` `jti` `nbf` `sub` `token`

### 2.5 算法名映射

**【已证实】** `server.conf` 中原文（与 mims zip 完全一致）：

```
区域入侵-border, 安全帽检测-safehat, 大块煤检测-block, 堆煤检测-heapblock,
护帮检测-sprag, 护帮分级-sprag_fold, 皮带站人-belt, 异物石块-impurity, 刮板机检测-chain
```

另有 `heapBlockOffset: 6` 和 `taskDataKeepDays: 30` 两个业务参数。

---

## 3. 你说的"字段不一定一样"—— 你说对了，而且比你以为的更严重

### 3.1 表名前缀冲突：二进制 vs 官方 SQL

这是本次发现的**最大坑**。

**【已证实】** 二进制内部的 SQL 全部用 `s_mims_` 前缀，共 15 张表：

```
s_mims_behavior_job        s_mims_device          s_mims_deviceshared
s_mims_task_data           s_mims_position_analysis / _relation
s_mims_position_machine / _machine_record / _auto_switch / _device
s_mims_screen_video / _title / _video_split / _head_tail_video / _last_alarm_video
```

**但** `webMims_server/conf/server.sql` 里只有 2 张表，且用 `s_mss_` 前缀：

```sql
CREATE TABLE `s_mss_behavior_job` (
  `uuid`, `channelId`, `jobName`, `jobType`, `pictureUrl`,
  `areaCoordinate`, `execWeek`, `execTime`,
  `illegalThreshold`, `illegalConfirm`, `enable`        -- 注意：没有 deviceUuid
);
CREATE TABLE `s_mss_task_data` (
  `uuid`, `jobId`, `startTime`, `endTime`, `channelId`, `jobType`, `md5`,
  `preset`, `status`, `confirm`, `placeId`, `content`, `boxes`
);
```

对比 `mims(1).zip` 的 `s_mims_behavior_job`：

| 字段 | mims zip (`s_mims_`) | webMims SQL (`s_mss_`) |
|---|---|---|
| 设备关联 | `deviceUuid` | **`channelId`** |
| `analysisType` | 有 | **无** |
| `repeatTime` / `sensitivity` | 有 | **无** |
| 时间字段 | `createTime` | **`startTime` / `endTime`** |
| 状态字段 | 无 | **`preset` / `status` / `confirm`** |

**更要命的一点**：另外 4 个服务（nmm / vms / vdm / live）的 `server.sql` 里全是 `s_adu_dispatcher`、`s_adu_group_info`、`s_adu_phone_info`…… 这是**大华 ADU 调度系统的残留模板**，跟视频监控毫无关系。

> **结论：`server.sql` 是模板残留文件，不可作为建表权威依据。**

**给你的建议**：你的 `repository.go` 用的是 `s_mims_behavior_job` + `j.deviceUuid` + `d.analysisType`，这跟**二进制一致**，是对的。但部署前**必须对目标库执行一次 `SHOW CREATE TABLE`**，确认线上到底是 `s_mims_*` 还是 `s_mss_*`。如果线上是 `s_mss_*`，你现在的 SQL 会直接报错（没有 `deviceUuid` 列）。

### 3.2 mims zip 能复用的部分

| 能力 | 能否照搬 | 依据 |
|---|---|---|
| WS 地址算法 `82+N`，路径 `ws+N` | **能** | 二进制与 zip 格式串完全一致 |
| 算法名 9 种映射 | **能** | server.conf 与 zip 一致 |
| 检测框 JSON（视频小写/图片大写） | **能** | 二进制 JSON tag 与 zip 一致 |
| `analysisType` 三模式（1前端/2视频/3图片） | **基本能** | 二进制有 `analysisType is not video` |
| `POST /vms/video` 字段 | **基本能** | 字段 tag 与 zip 一致 |
| 表名/字段名 | **不能直接照搬** | 见 §3.1 |
| 鉴权 | **不能** | zip 无鉴权，webMims 有 JWT，见 §5.4 |
| 位置联动启停分析 | zip 只有简化版 | webMims 复杂得多，见 §4 |

---

## 4. 回答你的判断："webMims 是根据后台处理字段选择是否 AI 分析"

**你的判断是对的，而且证据很硬。**

### 4.1 判定字段是设备的 `analysisType`

**【已证实】** 二进制中的两条错误串：

```
"analysisType is not video"
"get analysisType error, greater than or equal to"
```

第二条是关键：webMims 用的是**大于等于阈值**的判定，不是等于某个值。

结合 `mims(1).zip` 源码：

```go
// video_model.go
if device.AnalysisType == 1 {          // 前端分析：连相机自己的 82 端口
    url = fmt.Sprintf("ws://%s:82/ws", device.Ip)
} else {                               // 后端分析：连 VMS 的 82+N 端口
    port := 82 + device.ChannelNum
    url = fmt.Sprintf("ws://%s:%d/ws%d", vmsAddr[0], port, port)
}
```

### 4.2 但不止一个开关：`vmsVideoControl` + `myAnalysisMode`

**【已证实】** 二进制中的调试日志格式串（这是你在文档里已经提到的那个函数）：

```
------------vmsVideoControl, myAnalysisMode:%d
------------vmsVideoControl, deleteVideoAnaDevice:%+v
------------vmsVideoControl, newVmsVideoAnaDevice:%+v
------------vmsVideoControl, position:%d, direction:%d, frontSpragDeviceId:%s, backSprag...
------------vmsVideoControl, position:%d, positionAnalysis:%s, %s
```

**【推断】** 从 `position` / `direction` / `frontSpragDeviceId` / `backSpragDeviceIp` / `positionAnalysis` 这些参数看，`vmsVideoControl` 是**采煤机位置联动**：根据采煤机当前位置和运行方向，动态计算"当前该用哪几路相机做护帮分析"，然后下发 `newVmsVideoAnaDevice`（新增）和 `deleteVideoAnaDevice`（删除）。

这是 webMims 相比 mims zip **新增的复杂逻辑**——mims zip 里 `position_model.go` 只有简化版。

**【未确认】** `myAnalysisMode` 的具体取值枚举。二进制里它只出现在日志格式串中（Go 局部变量名不进符号表），无法直接读出值域。

> **对你的影响**：如果你的场景不涉及采煤机位置联动（护帮板自动切换相机），这部分可以先不做。但 `myAnalysisMode` 这个整体模式开关要先确认——它决定了 `analysisType` 是否生效。

---

## 5. 你改的接口：逐项问题清单

按严重程度排序。

### 5.1 【P0】WS 路径缺失 —— `contract.go`

**问题**：`BuildMIMSResultWSPort()` 只返回端口号，但 webMims 的 WS 地址**端口和路径都带通道号**。

```go
// 你的实现
func BuildMIMSResultWSPort(channelNum int) (int, error) {
    return mimsWSBasePort + channelNum, nil   // 只返回 82+N
}
```

```go
// webMims 实际用法（mims zip device_model.go:171-172）
port := 82 + device.ChannelNum
url = fmt.Sprintf("ws://%s:%d/ws%d", vmsAddr[0], port, port)
//                                                 ^^^^ 路径也是 ws+端口号
```

**后果**：你把 `WSPort: 89` 传给 AI 部门，AI 不知道路径要开在 `/ws89`。它大概率开在 `/ws` 或 `/`，你的 Dial 永远连不上，而日志只会报"WS 连接失败"，看不出根因。

**建议**：`StartRequest` 增加 `WSPath string` 字段，或改传完整 `ResultWSURL`。给 AI 部门的契约里必须写明完整 URL 模板。

---

### 5.2 【P0】第 1、3 批是死代码，没有任何调用方

**问题**：`BuildAlgorithmStartRequest()` 和整个 `internal/algorithm` 包**没有被业务代码调用**。

全仓 grep 结果（排除测试文件）：

```
./internal/task/algorithm_request.go:14   ← 自身定义
./internal/task/algorithm_request.go:17,19,23  ← 自身内部使用
（没有第四行）
```

`internal/algorithm` 的唯一非测试 import 是 `algorithm_request.go` 自己。`service.go` **完全没引用**。

**后果**：`POST /internal/ai/tasks` 走的是 `service.Start()`，而 `Start()` 里：

```go
if input.Mode == ModeServer {
    return Result{}, ErrProviderPending   // 直接 501
}
// 只有 ModeBoard 分支继续往下走
```

也就是说：**服务期模式永远返回 501，`BuildAlgorithmStartRequest` 永远不会被触发。**

**建议**：`Start()` 的 `ModeServer` 分支要调用 `BuildAlgorithmStartRequest()`，然后交给 `algorithm.Client` 适配器。现在这条链是断的。

---

### 5.3 【P0】`AnalysisType == 2` 与 `ModeServer` 自相矛盾

**问题**（上一轮已指出，本轮确认仍未改）：

```go
// service.go:73
if item.AnalysisType != 2 { return Result{}, ErrUnsupportedAnalysis }
// service.go:76
if input.Mode == ModeServer { return Result{}, ErrProviderPending }
```

`analysisType == 2` 就是"后端视频分析"，也就是服务期模式。**等于只放行一个注定失败的分支。**

**更麻烦的是**：webMims 用的是 `>=` 判定（`get analysisType error, greater than or equal to`），而你的 gin 主服务 `internal/device/logic.go:138` 允许 `0~3`。到底 2 是唯一合法值，还是 2 和 3 都算视频分析？**这需要先确认，不能凭猜。**

---

### 5.4 【P1】删掉 `X-AI-Token` 的方向，可能与 webMims 相反

**问题**：第 2 批把 `X-AI-Token` 删了。但 webMims 二进制里有完整的 JWT 链路：

```
comms/token_comm.go
controllers/login_controller.go
models/login_model.go / authorization_model.go
github.com/golang-jwt/jwt/*（StandardClaims, SigningMethodHMAC, NewWithClaims...）
Authorization header
```

**【已证实】** webMims **有** `Authorization`（JWT），而 **没有** `paasId`、`X-Subject-Token`、`X-Subject-Saas`（这些是 mims zip 的残留死代码）。

**判断**：如果目标是"对齐 webMims"，那方向应该是**加 JWT 鉴权**，而不是删 token。你删的那个 `X-AI-Token` 本来就是你自己加的、原版没有的东西——删它不算错，但**不能用"原版没有鉴权"作为理由**，因为原版有 JWT。

**风险**：删掉后 `16634` 裸奔。你在 README 里写了"只能监听在受限主机或容器网络"，这个缓解措施是够的，**但 compose 里目前还没有 ai-server 这个服务**，所以这条措施还没落地。

---

### 5.5 【P1】`StartResult` 的语义与 webMims 不是一回事

**你的定义**：

```go
type StartResult struct {
    ResultRTSPURL string   // "AI 返回分析结果 RTSP，之后再由 live-server1 注册到 ZLM"
}
```

**webMims 的定义**（`PostOnvifVideoRes`）：`url` / `hls` / `httpFlv` / `rtmp` —— 是**可直接播放的地址**。

这是两种完全不同的架构假设：

| | webMims | 你的假设 |
|---|---|---|
| AI 输出 | 一路可播放地址（可能已画框） | 一路结果 RTSP，再注册进 ZLM |
| 播放链路 | VMS → 前端 | AI → ZLM → 前端 |

**【未确认】** webMims 拿到的 `url` 究竟是原视频还是画过框的视频——VMS 是闭源二进制，无法从外部证明。

**建议**：这是架构分歧，必须跟 AI 部门确认——他们是"回传检测框 + 你自己叠加"，还是"输出一路画框 RTSP"。这个不定，`StartResult` 结构体就得改。

---

### 5.6 【P1】`StartRequest` 缺三个 webMims 有传的字段

**【已证实】** webMims 的 `PostOnvifVideoReq` 有：

| 字段 | 你的 `Device` 有 | 你的 `StartRequest` 有 | 说明 |
|---|---|---|---|
| `manufacturer` | 有 | **无** | VMS 靠它拼厂商 RTSP 路径（大华 channelId 要 +1） |
| `subType` | **无** | **无** | 主/子码流 |
| `pushModel` | **无** | **无** | 推流模式 |

**注意**：如果你走"AI 拉 ZLM 的 RTSP"方案（你文档里的推荐），这三个字段**确实不需要**——因为拼 RTSP 的脏活已经在 ZLM 侧做完了。这反而是你方案的优势。

所以这条**不算 bug，算需要在契约文档里明确说明的取舍**。

---

### 5.7 【P2】`validRTSP()` 只认 `rtsp://`

```go
func validRTSP(raw string) bool {
    parsed, err := url.Parse(strings.TrimSpace(raw))
    return err == nil && parsed.Scheme == "rtsp" && parsed.Host != ""
}
```

如果 AI 部门给的是 RTMP、GB28181、或者厂商 SDK 拉流，直接 400。考虑到你要走 ZLM，`rtsp://` 大概率够用，但建议在契约里留口子。

---

### 5.8 【P2】端口爆炸问题

`BuildMIMSResultWSPort` 的边界是 `channelNum <= 65535-82`。理论上能跑，但每路相机占一个端口，128 路相机要开 128 个监听端口。

**建议**：给 AI 部门的契约里，**优先谈单端口多路复用**（`ws://host:9000/ws?jobId=xxx` 或子协议区分），把 `82+N` 作为兼容备选。这一点你之前的文档已经提过，方向是对的。

---

## 6. 修改优先级

| 优先级 | 事项 | 位置 | 说明 |
|---|---|---|---|
| **P0** | 补 WS 路径 `/ws{82+N}` | `contract.go` | 否则联调必失败且难排查 |
| **P0** | 把 `BuildAlgorithmStartRequest` 接进 `service.Start()` | `service.go:76` | 否则第 1、3 批白做 |
| **P0** | 解开 `AnalysisType==2` 与 `ModeServer` 的矛盾 | `service.go:73,76` | 否则服务期模式恒 501 |
| **P1** | 确认 `analysisType` 合法值域（2 还是 2/3） | 需业务确认 | webMims 用 `>=` 判定 |
| **P1** | 确认 AI 输出形态（检测框 vs 画框 RTSP） | 需 AI 部门确认 | 决定 `StartResult` 结构 |
| **P1** | `SHOW CREATE TABLE` 验证表名前缀 | 需 DBA/运维 | `s_mims_*` 还是 `s_mss_*` |
| **P1** | 把 ai-server 加入 compose 并限制网络 | `compose.yaml` | 删 token 后的补偿措施 |
| **P2** | 放宽 `validRTSP` | `contract.go:84` | 视 AI 输入形态而定 |
| **P2** | 推动单端口 WS 方案 | 契约谈判 | 避免端口爆炸 |

---

## 7. 需要跟 AI 部门敲定的契约（更新版）

基于 webMims 二进制证据，之前那份清单有修正：

1. **WS 完整 URL 模板** —— 不是只给端口。要么沿用 `ws://{host}:{82+channelNum}/ws{82+channelNum}`，要么改成单端口。建议后者。
2. **算法名** —— 沿用 `border/safehat/block/heapblock/sprag/sprag_fold/belt/impurity/chain`（二进制与 zip 一致，可直接定）。
3. **JSON 字段名大小写** —— 视频模式小写（`data`/`x`/`y`/`w`/`h`/`score`/`class`），图片模式大写（`Total`/`DetBox`/`X`/`Y`/`W`/`H`/`Score`/`Class`）。坐标是否归一化 0~1 要确认。
4. **谁拉流** —— 建议 AI 拉 ZLM 的 RTSP（相机账密不外泄，且 `manufacturer`/大华 +1 这类适配你们已在 ZLM 侧做完）。
5. **AI 输出形态** —— 检测框 JSON 还是画框 RTSP？这决定 `StartResult`。
6. **`image` 何时带** —— webMims 是每条 WS 消息都带 base64 并先落盘再判定（带宽+磁盘双重浪费）。建议只在报警帧带，或回传图片 ID。
7. **鉴权** —— webMims 用 JWT + `Authorization` 头。AI 部门反向调用你们时要不要带？

---

## 8. 一个方法上的建议

你这次的改动有个明显特点：**先写了纯函数和测试，但没接线**。

`contract.go` + `algorithm_request.go` 两个文件加起来 121 行，配了 107 行测试，测试覆盖率很高，但 `service.go` 里没有任何调用点。这导致：

- 测试全绿 ≠ 功能可用
- 评审时容易被"已完成"误导

**建议**：后续每批改动，在文档里明确标注"本批是否形成端到端调用链"，而不是只标"测试通过"。你现在的实施状态表里已经标了"红色只表示代码已修改且自动化测试通过，不代表已经与真实 AI 联调成功"——这个表述很准确，建议再补一列"是否已接入主调用链"。

---

## 附：本次未确认事项

1. `myAnalysisMode` 的取值枚举（只出现在日志格式串中）
2. `vmsVideoControl` 的完整判定逻辑（需反汇编，本次未做）
3. webMims 返回的 `url` 是否包含 AI 画框
4. 线上数据库究竟是 `s_mims_*` 还是 `s_mss_*`
5. `analysisType` 的合法值域（2 还是 2/3）
