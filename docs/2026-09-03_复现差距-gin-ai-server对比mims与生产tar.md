# 复现差距分析：gin ai-server ↔ mims(zip) ↔ 生产 tar

> 本文档只做**只读代码比对**，不写任何实现代码。结论均标注来源（文件:行 或 实测）。
> 对象：gin `ai-server`（你的复现）/ mims `mims(1).zip`（参考源码）/ 生产 `*.tar.gz`（线上部署）。
> 视角：你做的是「复现」——**以生产 tar（webmims 部署包）的 AI 调度行为为准**，在 gin 里复现并能对接生产 VMS+codec；**mims(zip) 仅作参考源码与可复用代码来源，不是对齐目标**。

---

## 1. 三方角色定位（必须先说清，否则差距无从谈起）

| 组件 | 真实角色 | 关键证据 |
|---|---|---|
| **mims(zip)** | **AI 调度/编排层**（不含推理）。① 暴露 `/mims/*` 管理 API；② 调 VMS `/vms/video` **启动真正推理**；③ 通过 WS 接收 codec 推来的检测结果；④ 二判 + 写 `s_mims_task_data` + 广播。 | `routers/router.go`；`clients/vms_client.go:PostOnvifVmsVideo` 真发 `POST 127.0.0.1:6633/vms/video` |
| **生产 tar**（vdm/vms/nmm/webMims/live） | **媒体 + 推理引擎**。`vms` 的 `/vms/video` 真实可用（拉流+起 codec）；codec 做真 AI 推理并把检测帧推到 WS 83–90；`/vms/analysis` 是**硬编码桩**（恒返 `analysis-1111`）。 | 上一轮实测：6633 三组入参返回不同流名；`/vms/analysis` 任意入参恒返 `analysis-1111`；WS 83–90 全部 101 握手 |
| **gin ai-server** | 复现生产 tar 的 **AI 调度层角色**（mims 与之实现一致，可作参考）：接收检测帧 + 二判 + 入库 + 告警广播 + 任务编排。 | `internal/ingest`(WS收帧)、`internal/judge`(二判)、`internal/task`(编排)、`cmd/ai/main.go` |

**结论一句话**：mims 与 gin 都是「调度层」，真正做 AI 推理的 codec 在**生产 tar 里**，三方都没有把 codec 复现出来（codec 是二进制，zip/tar 里只有启动它的契约）。

---

## 2. 已对齐 / 已实现的部分（gin 已做到位）

| 能力 | gin 现状 | mims 对应 | 结论 |
|---|---|---|---|
| WS 检测帧接入 | `internal/ingest/ws.go`：每通道独立端口 `82+channelNum`，路径 `/ws{port}`，子协议 `wst/data`，origin 校验 | mims `82+channelNum` + `wst/data` | ✅ **契约对齐**（本次收尾的 socket） |
| 检测帧结构 | `DetectionFrame{Wst,Data{image,total,data[{x,y,w,h,score,class}]}}` | mims `WsMsg` 同构 | ✅ 对齐 |
| 二判逻辑 | `internal/judge`：时段→星期→灵敏度阈值→ROI 点内→计数→持续确认→重复抑制 | `models/behavior_model.go` `commonJobRealTimeCheck` | ✅ 逐行对齐 |
| 告警入库 | `repository.WriteAlarm` 写 `s_mims_task_data`(uuid,jobId,jobType,status,deviceIp,deviceName,boxes,content,md5) | `models/tasks_model.go` `addTaskData` | ✅ 字段对齐 |
| 证据图落盘 | `ingest/filesaver.go` 存 `photos/` | mims 存图（base64） | ✅ 已实现（文件名已修无冒号） |
| 任务/设备读取 | `repository.LoadActiveJobs` 读 `s_mims_behavior_job`+`s_mims_device` | mims 同表 | ✅ 对齐 |
| 服务器模式请求组装 | `algorithm_request.go` 组装 12 字段（uuid,ip,port,username,password,manufacturer,subType,channelId,pushModel,analysis,deviceType,wsPort） | mims `PostOnvifVideoReq` 同 12 字段 | ⚠️ **形状对齐，但没发出去**（见 §3.1） |

---

## 3. 核心差距（决定复现是否成立）

### 3.1 🔴 P0 — gin 没有真的去启动 codec（最关键的差距）
- **mims**：`clients/vms_client.go:23-74` 在 `PostOnvifVmsVideo` 里**真的** `POST http://127.0.0.1:6633/vms/video?paasId=`，把 12 字段请求发给 VMS，VMS 才去拉流+起 codec。
- **gin**：`service.go:80-85` 的 `ModeServer` 分支调用 `prepareServerStartRequest` 组装好请求后，**直接 `return ErrProviderPending`**，注释写「AI部门HTTP合同审核前不发送请求」。也就是说 gin **构建了对的请求，但从不发给生产 VMS**。
- **后果**：gin 的「服务器分析模式」目前**无法触发任何实际推理**。它没有替代生产 tar 里 VMS 的推理启动契约（mims 的 `PostOnvifVmsVideo` 只是该契约的一种实现参考）。要复现生产 tar 的完整闭环，必须真把这个 POST 发到生产 VMS（6633），或发到你能控制的 codec 启动接口。
- **这是你「和 生产 tar 差距」里最大的一条（mims 同样有这一步，故可作参考）。**

### 3.2 🔴 P0 — 真正的 AI 推理（codec）三方都没复现
- codec 在生产 tar 的二进制里（VMS 包 + 独立推理进程），mims zip 和 gin 都是「调它」而非「实现它」。
- **后果**：gin 复现的是**调度+二判+告警**，但「谁能产生检测帧」仍依赖外部——要么接生产 codec（§3.1 把 POST 发出去），要么接外接开发板。
- 你之前提的「外接 AI 开发板分析」：gin 的 `ModeBoard` 已能拉开发板 RTSP 转发（`media.OpenBoard`→live-server1 `/control/pull`），**但开发板若只转发视频、不推检测帧，二判就永远没输入、告警永不触发**（见 §3.5）。

### 3.3 🟡 P1 — 告警广播协议不同
- mims：`WsBroadcast` 用 **WebSocket** 把 `BehaviorRealTime` 推给前端。
- gin：`internal/ai/alarms/stream` 用 **SSE** 推送。
- 差距：前端订阅方式不同（WS vs EventSource）。功能等价，但前端对接代码要按 gin 的 SSE 改，不能照搬 mims 前端。

### 3.4 🟡 P1 — 管理 API 拆分到不同服务
- mims（单服务）暴露：`/mims/vms /mims/device /mims/ptz /mims/preset /mims/osd /mims/auxiliary /mims/video /mims/photo /mims/behaviorJob /mims/algorithm /mims/taskData /mims/taskDataExport /mims/screen/* /mims/position/* /mims/log/analysis /mims/debug`。
- gin ai-server（独立服务）只暴露：`/internal/ai/tasks`(POST/GET/DELETE)、`/internal/ai/detections`、`/internal/ai/alarms/stream`、`/health`。
- 差距：设备/行为任务/算法/任务数据/云台/预置位/OSD/大屏/位置 等 CRUD 在 gin 里是 **WebMims(`/webMims/*`)** 的职责，不在 ai-server。这是**架构拆分差异**，不是功能缺失——但意味着 mims「一个服务全包」的形态，gin 是用「WebMims + ai-server 两个服务」分担的。

### 3.5 🟡 P1 — 采煤机位置跟随启停缺失
- mims 有 `/mims/position/currentAnalysisDevice`（按采煤机位置动态选分析摄像机、自动启停 AI）。
- gin：**完全没有**位置相关接口。
- 差距：若你的业务需要「跟机自动分析」，这块 gin 未覆盖。

### 3.6 🟢 低危 — `/vms/analysis` 桩
- 生产 `/vms/analysis` 是硬编码桩（恒返 `analysis-1111`），mims 调它但无意义。
- gin 没复现这个桩——**正确做法**，不必补。

---

## 4. 行为 / 部署差距（vs 生产 tar 实测）

| 项 | 生产 tar | gin ai-server | 差距 |
|---|---|---|---|
| 端口 | VMS=6633；WS=83–90；ZLM=18080/8554/11935 | ai-server=16635；WS=`82+channel`；ZLM 复用 | ⚠️ 端口号不同（16634→16635 已规避与 vms-server 冲突） |
| `/vms/video` 真启动推理 | ✅ 三组入参返不同流名 | ❌ 只组装不发送（ErrProviderPending） | 🔴 见 §3.1 |
| `/vms/analysis` | 桩（analysis-1111） | 无 | 🟢 不必补 |
| 检测 WS 83–90 | 监听中，但线上无人连（上一轮实测） | `82+channel` 监听（本次收尾） | 端口基址一致（82） |
| `s_mims_task_data` | 表存在但**线上 0 行**（告警链断裂） | 已实现 writer，可写入 | ✅ gin 反而比线上完整 |
| 行为任务数据 | 3 条任务字段**全空**、`enable=0` | 读同表，空则任务不加载 | ⚠️ 需补业务数据才能跑 |

---

## 5. DB schema 差距（gin 依赖的库 vs mims 期望）

| 字段 | mims/需求期望 | gin 库现状 | 差距 |
|---|---|---|---|
| `configVersion` | docx 要求 | **无此列** | 🟡 P1 |
| `eventId` | 事件幂等 | **无此列/无协议字段** | 🟡 P2 |
| `s_mims_algorithm_type.code` | 算法码 | 只有中文 `name` | 🟡 P1 |
| `s_mims_task_data` 列 | uuid/jobId/jobType/status/deviceIp/deviceName/boxes/md5/content/createTime | gin writer 已对齐 | ✅ |

---

## 6. 你之前两个判断的复核（来自更早的审核报告）

1. **「mims zip 即 AI 服务器」**：部分对。mims 是「AI 调度服务器」没错，但**真正的推理在 VMS+codec（tar）里**，mims 只是调它。gin ai-server 复现的是这个调度角色。
2. **「两种分析模式」**：对。`ModeServer`（调 VMS 起 codec）与 `ModeBoard`（拉开发板 RTSP）都在 mims/gin 里存在。但 gin 的 `ModeServer` **目前没把请求发出去**（§3.1），`ModeBoard` 只转发视频、**不产生告警**（除非开发板也推检测帧）。

---

## 7. 风险与待你确认（预测级，非已验证）

- **R1**：若「服务器分析模式」要真正跑通，必须决定 gin 把 12 字段 POST 发给**谁**（生产 VMS 6633？还是你自己的 codec 启动接口？）。现在 ErrProviderPending 是占位，不是实现。
- **R2**：外接开发板能否产出**结构化检测帧**（而非只有视频流）？这决定「开发板模式」告警是否成立。需你向开发板厂商确认协议。
- **R3**：codec 不在复现范围内，意味着 gin 永远需要外部推理源。这是架构事实，不是 bug。
- **R4**：gin 告警用 SSE、mims 用 WS——前端对接代码需按 gin 改写。

---

## 8. 一句话结论

gin ai-server **已经复现了生产 tar 中 AI 调度层的「后半段」**（mims 与之实现一致，相关代码直接复用；收帧→二判→入库→广播→任务编排），且 WS 契约、二判逻辑、入库字段都与 生产 tar（mims 一致）对齐；**但「前半段」——真正去启动推理（调 VMS `/vms/video`，mims 的 `PostOnvifVmsVideo` 即该契约的参考实现）——还没有发出请求（ErrProviderPending）**，而真正做推理的 codec 在三方里都只在生产 tar 的二进制中。复现能否「端到端跑通告警」，卡在 R1（发给谁）和 R2（开发板给不给结构化数据）两点，不是代码量的问题。

> 注：本报告所有「gin 现状」基于阅读 `ai-server` 当前源码（含本轮收尾的 WebSocket）；「mims」基于 `mims(1).zip` 解压源码；「生产 tar」基于上一轮对 6633/83–90/ZLM 的实测。未运行新的修改。
