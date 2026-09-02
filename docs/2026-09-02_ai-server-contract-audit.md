# ai-server 与真实 AI 对接合同 出入审核报告

> 审核日期：2026-09-02
> 审核人：WorkBuddy
> 对照材料：
> - `mims(1).zip` 原版 WebMims Go 源码（设备/IPC/WS/二判/入库）
> - `api-对接文档.docx`（你 2026-08-28 用 WPS 写的、拟提交 AI/算法部门的需求稿，非 AI 部门回函）
> - `docs/2026-09-02_reverse-mims-tar-ai-video-flow-report.md`（你之前做的静态逆向报告）
> - 当前 `D:/Go/workspace/gin` 下 `ai-server`、`vms-server`、`live-server1` 源码
> 本轮性质：只读核对 + 写本报告；未修改任何业务代码。

## 0. 一句话结论

`ai-server` 的代码骨架（独立服务、`/internal/ai/tasks`、算法映射、`BuildAlgorithmStartRequest` 纯函数、Server 模式 `ErrProviderPending`）是干净且正确的**工程实践**，但它所依据的**接口契约**是「旧版逆向模型」，与你自己在 `api-对接文档.docx` 里定义的**真实对接合同**存在**结构性冲突**：

| 维度 | ai-server / reverse 报告采用 | `api-对接文档.docx` 真实合同 | 是否一致 |
|---|---|---|---|
| 二判（ROI/确认/重复报警/灵敏度/等级）谁做 | Go 侧（reverse §6.1、§13） | AI 程序自己做（doc §2.1.2、§7.3） | ❌ 直接冲突 |
| 结果回传机制 | WebSocket `ws://…:82+channelNum` | AI stdout 一行行 JSON（`status/detection/alarm`），用 `configVersion+eventId` 关联 | ❌ 完全不同 |
| 结果媒体 | `ResultRTSPURL`（AI 返回 RTSP） | AI 以 `-f flv <outputRtmpUrl>` 把带框流 RTMP 推给 ZLM | ❌ 应为 RTMP |
| 启动请求字段 | 5 个（`JobID/DeviceUUID/Algorithm/InputRTSPURL/WSPort`） | 26 个（含 `jobId/configVersion/areaCoordinate/illegalConfirm/repeatTime/sensitivity/alarmLevel…`） | ❌ 严重不足 |
| 停止接口 | `JobID+DeviceUUID` | `jobId+configVersion`(+uuid/channelId/subType/pushModel/analysis) | ❌ 缺 `configVersion` |
| `WSPort=82+channelNum` | 作为核心字段保留 | 合同中**完全没有**，被 stdout 协议取代 | ❌ 应删除 |

> 你的"修改点"（新增 `algorithm` 包、`BuildMIMSResultWSPort`、纯函数 `BuildAlgorithmStartRequest`）方向对、质量好，但**契约选错了参照物**，所以"有希望"的前提需要先把上面这张表对齐。

---

## 1. 三份材料的关系（先理清，否则容易混）

1. **`mims(1).zip`**：原版 WebMims 的 Go 后端源码。它告诉你"旧系统 WebMims 怎么调 VMS、怎么收结果、怎么二判入库"。这是**事实**。
2. **`reverse-mims-tar-ai-video-flow-report.md`**：你基于旧 TAR/ELF 做的**静态逆向**，结论是"旧链路是 WebMims→VMS→本地 codec，WebSocket 82+channelNum 回结果，Go 做二判"。这也是**对旧系统的正确描述**，但它把旧机制当成了"应当复现的目标"。
3. **`api-对接文档.docx`**：你写给 AI/算法部门的**需求稿**（创建者 `Un-named`/WPS，修改者 `admin`，2026-08-28）。它定义了**新的对接合同**：VMS 用 `task.json` + 命令行拉起 AI 程序，AI 用 stdout JSON Lines 回报，AI 自己完成二判并产出 `alarm` 事件。

关键事实：**第 2 份和第 3 份是冲突的**（二判归属、回传机制、字段集），而 `ai-server` 当前按第 2 份实现。你的两份自述材料需要先统一，再谈 ai-server 是否"对得上"。

---

## 2. 重大出入（按严重度排序）

### C1【最高】二判归属冲突：reverse 报告说 Go 做，api-对接文档说 AI 做

- `reverse` 报告 §6.1、§13 明确写："AI 只返回原始检测结果，Go 再二判；区域/时间/阈值/确认/重复不应擅发自 AI"。
- `api-对接文档.docx` §2.1.2 要求 AI 负责："支持视频解码、模型加载、推理、**跟踪、ROI 判断、持续确认和重复报警控制**"；§7.3 要求 AI 在达到 ROI+阈值+确认时间+重复间隔后才输出 `alarm` 事件。
- **当前 ai-server 现状**：`task.Detail` 已经查到了 `AreaCoordinate/ExecWeek/ExecTime/IllegalThreshold/IllegalConfirm/RepeatTime/Sensitivity`（repository.go 的 SQL 全查了），但 `BuildAlgorithmStartRequest` 故意把这些字段**全部丢弃**，只留 5 个字段给 AI，注释写"纯方法不把…规则字段传给 AI"。这**正是 reverse 报告的立场**，与 `api-对接文档` **相反**。

> 这不是"代码 bug"，是两版需求打架。**必须先拍板**：二判到底放 Go 还是放 AI。建议以 `api-对接文档.docx` 为准（否则 AI 返回的只是裸框，无法做幂等 `eventId` 报警），并据此重写 `BuildAlgorithmStartRequest` 把规则字段塞进 `task.json`。

### C2【高】`algorithm.StartRequest` 字段严重不足，且含 2 个错误字段

当前 `internal/algorithm/contract.go`：

```go
type StartRequest struct {
    JobID        string
    DeviceUUID   string
    Algorithm    string
    InputRTSPURL string
    WSPort       int
}
```

而 `api-对接文档.docx` §5.2 / §6.2 要求 AI 实际收到的字段（节选，共 26 个）：

`uuid, deviceId, ip, port, userName, password, manufacturer, deviceType, channelId, subType, pushModel, sourceUrl, jobId, jobName, configVersion, analysis, algorithmVersion, areaCoordinate, execWeek, execTime[], illegalThreshold, illegalConfirm, repeatTime, sensitivity, enable, alarmLevel`

出入：

- **缺 `configVersion`**：§5.7 明确要求"同一 jobId 用更高 configVersion 原子替换任务"，且停止必须以 `jobId+configVersion` 为准。当前 `StartRequest`/`StopRequest` 都没有它 → 未来会重复起任务、旧停止请求误关新任务。
- **缺 `jobName/areaCoordinate/execWeek/execTime/illegalThreshold/illegalConfirm/repeatTime/sensitivity/alarmLevel/algorithmVersion`**：这些是 AI 做二判和图片/事件必需的。
- **`WSPort` 是错误字段**：新合同没有 WS 端口概念，应删除（见 C5）。
- **`InputRTSPURL` 命名偏窄**：实际给 AI 的是 `sourceUrl`（可能含凭据的 RTSP），建议字段名与合同一致叫 `SourceURL`。

### C3【高】`WSPort=82+channelNum` 与 `ResultRTSPURL` 应废弃

- `internal/algorithm/contract.go` 的 `BuildMIMSResultWSPort` 和 `task/algorithm_request.go` 都依赖 `82+channelNum`。这是**旧 VMS WebSocket** 的关联手段，在 `api-对接文档` 的 stdout 协议里**不存在**。
- `StartResult.ResultRTSPURL`：新合同里 AI 的输出是 **RTMP**（`-f flv <outputRtmpUrl>`，doc §6.1/§6.2），由 ZLM 再转成 RTSP/RTMP/HLS。当前 `vms-server` 的 `LiveResponse` 已经有 `OutputRTSPURL`（ZLM 重新服务后的地址），语义上应对齐 ZLM 的 `url/httpFlv/hls`，而不是"AI 直接返回一条 RTSP"。
- reverse 报告 §13 自己也写了"若 AI 新协议不用端口 WS，应删除或仅留兼容模式"——而 `api-对接文档` 已确认新协议不用 WS。所以 **`WSPort` 应删除**，`ResultRTSPURL` 应改名/改为 RTMP 体系。

### C4【高】ai-server 公开接口与 VMS/AI 合同不成体系

`internal/server/router.go` 当前对外：

```
POST   /internal/ai/tasks      { jobId, deviceUuid, mode, boardRtspUrl }
GET    /internal/ai/tasks/:jobId
DELETE /internal/ai/tasks/:jobId   body { deviceUuid }
```

问题：

- 这个接口是"WebMims 调 ai-server"的封装，但**没有携带 `algorithm`（analysis 编码）、`configVersion`、任何规则字段**，也**没有把 `ModeServer` 接到真实 AI**（当前 `Service.Start` 在 `ModeServer` 直接返回 `ErrProviderPending` 501，正确但说明整条链路还没接）。
- `StopRequest` 只有 `DeviceUUID`（`omitempty` 还让它变可选），缺 `jobId`/`configVersion`。而 doc §5.7 停止需要 `jobId+configVersion`。删除接口若只传 deviceUuid，无法精确定位行为规则任务。
- 建议：`/internal/ai/tasks` 的请求体直接对齐 `/vms/analysis` 的 26 字段（或至少 `jobId/configVersion/analysis/规则字段`），`ModeServer` 的"Pending"可以保留到 AI adapter 就位，但请求模型要先长对。

### C5【高】结果回传机制写错：不是 WebSocket，是 stdout JSON Lines + RTMP

- reverse 报告全篇围绕"WebMims 主动 Dial `ws://VMS:82+channelNum/ws`"。这是旧 codec 的做法。
- `api-对接文档.docx` §6、§7 规定：**AI 程序是独立进程，通过 stdout 逐行输出 UTF-8 JSON**（`type=status|detection|alarm`），由 VMS 消费后写库/广播；AI 把带框流以 RTMP 推到 ZLM（`-f flv <outputRtmpUrl>`）。
- 因此：
  - `ai-server`/`vms-server` 都不应再实现"82+channelNum"的 WS 客户端去收 AI 结果。
  - 取而代之，需要的是：**VMS 拉起 AI 子进程、读其 stdout、解析 `alarm` 事件、按 `eventId` 幂等入库、向 WebMims `/ws` 广播**。当前代码库里**完全没有这段**。

### C6【中】`vms-server` 的 `/vms/analysis` 同样缺规则字段

`vms-server/internal/live/model.go` 的 `AnalysisRequest` 目前只内嵌 `LiveRequest` + `Analysis`，即只有设备字段，**没有** `jobId/configVersion/areaCoordinate/execWeek/execTime/illegalThreshold/illegalConfirm/repeatTime/sensitivity/enable/alarmLevel`。doc §5.2 已明确要求这些，`vms-server` 作为"VMS 侧"也必须扩展请求模型，否则 AI 收不到二判所需参数。

### C7【中】鉴权不一致

- reverse 报告 §14 结论："旧客户端无 Token，ai-server 应去掉 X-AI-Token"——ai-server 确实去掉了。
- 但 **当前 `vms-server` 的 `router.go` 启用了 `subjectSaasAuth`，要求 `X-Subject-Saas` 头**（来自原 Swagger）。`api-对接文档` §4 提到的保留接口 `/vms/analysis|/vms/status|/vms/detection` 也都在 vms-server 且受该鉴权保护。
- 后果：若 `ai-server` 或 WebMims 后续调 `vms-server` 的 `/vms/analysis`，**必须带 `X-Subject-Saas`**，否则 401。当前 ai-server 的 `MediaClient` 只调 `live-server1` 的 `/control/pull`，还没碰 vms，所以暂时不暴雷，但架构上要补上。report 说"旧客户端没有 Token"与当前 vms-server 实际"有 X-Subject-Saas"矛盾，需确认是沿用原 Swagger 还是文档漏写。

### C8【低/已对齐】`channelId` 基号差异

- 旧 `mims` onvif 逻辑：`channelId` 默认 0，大华直连 `+1`（即大华 IPC=1，其他 IPC=0）。
- `api-对接文档` §5.3：**"IPC 默认 1，NVR 用真实通道，双方统一从 1 开始"**。
- 当前 `vms-server` `Normalize()` 已把 `ChannelID==0 → 1`，与**新合同**一致，但与**旧 onvif（0 基）**不同。reverse 报告 §4.1#8 担心的"直连大华 +1 未实现"在新合同下其实不需要（统一 1 基）。属"旧模型残留担忧，新合同已解决"。

### C9【低/已对齐】`username` vs `userName`

- 旧 `mims` `PostOnvifVideoReq` 用 `username`（小写 n）。
- `api-对接文档` §5.2 用 `userName`（大写 N）；当前 `vms-server` `LiveRequest.UserName` 序列化即 `userName`，与**新合同**一致。
- reverse 报告 §4.1#4 曾担心"字段大小写不一致、要不要改回 username"——**新合同已采用 `userName`，无需回退**。这条出入已被你的需求稿自然消解，可在 reverse 报告里标注"已按新合同解决"。

---

## 3. 与你"修改点"的逐项核对（你说"感觉有希望"的地方）

| 你的修改 | 核对结果 |
|---|---|
| 新增 `ai-server/internal/algorithm` 包（稳定内部合同） | ✅ 方向正确、命名清晰、有 test。但 `StartRequest` 字段集错误（见 C2），`WSPort`/`ResultRTSPURL` 应改（见 C3）。 |
| `BuildAlgorithmStartRequest(detail, mapping, inputRTSPURL)` 纯函数 | ✅ 纯函数设计好、有校验、不传凭据。但**刻意丢弃了 `Detail` 里已查到的全部规则字段**，这与 `api-对接文档` 冲突（见 C1）。建议改为产出 `task.json` 结构（含规则字段），而非 5 字段。 |
| `BuildMIMSResultWSPort(channelNum)=82+channelNum` | ⚠️ 旧机制正确，新合同无此字段。建议改名 `BuildStreamNamePort` 仅留作兼容，或直接删除并改用 `configVersion` 关联。 |
| `algorithm.ResolveCode` 按 `paas.algorithm` 把 jobType 映射成 `border/safehat/…` | ✅ 与 `mims` 的 `CaclImsJobType`、doc §10 完全一致，正确。 |
| `Service.Start` 在 `ModeServer` 返回 `ErrProviderPending`（501） | ✅ 诚实，不伪造成功。但意味着"AI 对接"实际未接线，外部仍拿不到真实结果。 |
| `Detail` 已补 `ChannelNum/NVRIP/NVRPassword/NVRChannel` 并查库 | ✅ 正确，取流层字段齐全。但这些字段当前只用于"不传给 AI"的边界判断，未用来生成 `sourceUrl`（doc §5.3 要求 VMS 用 NVR 字段解析出 `sourceUrl` 给 AI）。 |
| `Device.UserName`（序列化 `userName`） | ✅ 已对齐新合同（C9）。 |

**总体：工程手法"有希望"，契约选型"有偏差"。改契约比改代码工作量大但方向明确。**

---

## 4. 建议的下一步（按优先级）

1. **统一两份自述文档的立场**（最重要）：在 `reverse` 报告或 `api-对接文档` 中明确"二判放在 AI 侧"，并把 reverse 报告 §6.1/§13 关于"Go 做二判"的论断标注为"旧系统事实，新合同已改"。
2. **重写 `algorithm.StartRequest`**：删除 `WSPort`；把 `InputRTSPURL`→`SourceURL`；新增 `JobID`(=jobId)、`ConfigVersion`、`JobName`、`Analysis`(=algorithm code)、`AlgorithmVersion`、`AreaCoordinate`、`ExecWeek`、`ExecTime`、`IllegalThreshold`、`IllegalConfirm`、`RepeatTime`、`Sensitivity`、`Enable`、`AlarmLevel`、`ChannelID`、`SubType`、`PushModel`、`DeviceID`、`Manufacturer`、`DeviceType`。或直接定义 `TaskConfig` 对齐 doc §6.2 的 `task.json`。
3. **`BuildAlgorithmStartRequest` 改为产出 `task.json`**，把 `Detail` 的规则字段写进去（不再丢弃），供 VMS 传给 AI 程序。
4. **停止接口加 `configVersion`**：`StopRequest{ JobID, ConfigVersion, DeviceUUID, Analysis }`，对齐 doc §5.7。
5. **结果接收**：在 `vms-server` 增加"拉起 AI 子进程 + 读 stdout + 解析 `alarm` 事件 + `eventId` 幂等入库 + 广播"的组件（当前完全缺失）。ai-server 暂时可继续 `ModeServer=Pending`，但请求模型先长对。
6. **`/vms/analysis` 与 `/internal/ai/tasks` 请求模型同步扩展**到上述 26 字段。
7. **鉴权**：确认 `vms-server` 的 `X-Subject-Saas` 是否为预期；若是，ai-server/WebMims 调 vms 时必须带该头，并在 `api-对接文档` 补一句。
8. **`ResultRTSPURL`**：改为 RTMP 体系（`url/httpFlv/hls`，即 ZLM 重新发布的地址），与 `vms-server.LiveResponse` 对齐。

---

## 5. 证据链（可复核）

- `mims(1).zip` `protos/video_protocol.go`：`PostOnvifVideoReq` 12 字段、`username`、`WsPort` —— 旧系统事实（C2/C8/C9 的旧侧）。
- `mims(1).zip` `models/video_model.go`：`sendReq.WsPort = 82 + int(device.ChannelNum)`；`dh` 直连 `ChannelId+1` —— 旧 WS 关联与 0/1 基（C3/C8）。
- `mims(1).zip` `models/behavior_model.go`：`WsMessageHandle` 内做 ROI/灵敏度/阈值/确认/重复报警二判、`addTaskData` 入库、`WsBroadcast` 广播 —— 旧系统 Go 二判事实（C1 旧侧）。
- `api-对接文档.docx` §2.1.2、§5.2、§6.1、§6.2、§7.3、§5.7：AI 自己二判、26 字段、stdout JSON Lines、`alarm` 事件、`jobId+configVersion` 停止、RTMP 输出 —— 新合同（C1–C5）。
- `api-对接文档.docx` docProps：`created 2026-08-28T05:43:00Z, creator Un-named, lastModifiedBy admin` —— 是你自己写的需求稿，非 AI 回函（§0/§1 关系澄清）。
- `ai-server/internal/algorithm/contract.go`：`StartRequest{JobID,DeviceUUID,Algorithm,InputRTSPURL,WSPort}`、`StartResult.ResultRTSPURL`、`BuildMIMSResultWSPort` —— 当前实现（C2/C3）。
- `ai-server/internal/task/algorithm_request.go`：`BuildAlgorithmStartRequest` 丢弃规则字段、仅设 5 字段 —— 当前实现（C1/C2）。
- `ai-server/internal/server/router.go` + `handler.go` + `service.go`：`/internal/ai/tasks` 4 字段、`ModeServer→ErrProviderPending` —— 当前实现（C4）。
- `vms-server/internal/live/model.go` + `handler.go` + `service.go`：`AnalysisRequest=LiveRequest+Analysis`，无规则字段；`X-Subject-Saas` 鉴权 —— 当前实现（C6/C7）。
- `live-server1/internal/control/controller.go` + `zlm/client.go`：`/control/pull` 调 ZLM `addStreamProxy(enable_rtsp/rtmp/hls=1)`，ZLM 重新服务 RTSP/RTMP/HLS —— 媒体链路事实（C3/C5 的 RTMP→ZLM 环节）。

---

## 6. 一句话给你的判断

ai-server **代码质量 OK、方向 OK，但踩在了"旧逆向模型"上**；你手里那份 `api-对接文档.docx` 才是真正要对齐的合同，而它与 reverse 报告在"二判归属 / 回传机制 / 字段集 / 停止方式"上**直接打架**。先把这两份文档统一（建议以 docx 为准），再按第 4 节重写 `algorithm.StartRequest` 与 `BuildAlgorithmStartRequest`，你的"希望"就能落到正确契约上。
