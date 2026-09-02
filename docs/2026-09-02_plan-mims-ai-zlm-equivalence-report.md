# 按 MIMS 语义复用 AI/算法链路的完整改造方案

> 日期：2026-09-02  
> 状态：实施中；第 1、2、3、4 批保留，第 5 批已按旧版证据纠正并通过测试，等待审核  
> 目标：保留当前 ZLMediaKit 与 `live-server1`，复用 `mims(1).zip` 中可验证的 AI 业务语义，补齐当前 Gin 项目的 AI 闭环  
> 结论：可以复用，但只能做到“业务行为等价”，不能仅凭 ZIP 原样复制完整 AI/VMS 实现。
> 审核变更：按用户要求，当前 `ai-server` 的 `X-AI-Token` 已删除；因此 `16634` 只能暴露在受限内网，不能直接对外开放。
>
> <span style="color:#d32f2f"><strong>重要纠正：此前“AI只接收ZLM RTSP、设备/NVR凭据不进入AI请求”的设计前提已撤销。按用户确认的目标职责，AI将接替旧VMS/codec取流处理；本批因此改为生成旧WebMims已证实的12字段请求。NVR不是附加字段，而是覆盖统一的ip/password/channelId。</strong></span>

## 实施状态一览

- <span style="color:#d32f2f"><strong>【已完成】第 1 批：AI 出站内部合同</strong></span>
- <span style="color:#d32f2f"><strong>【已完成】第 2 批：删除 ai-server 的 X-AI-Token</strong></span>
- <span style="color:#d32f2f"><strong>【已纠正完成】第 3 批：补齐 channelNum/NVR 任务数据，并按旧12字段生成 algorithm.StartRequest</strong></span>
- <span style="color:#d32f2f"><strong>【已完成】第 4 批：对齐旧 WebMims 的 `jobType -> analysis` 受控映射</strong></span>
- <span style="color:#d32f2f"><strong>【已纠正替换】第 5 批：删除ZLM-only输入接口，串联旧MIMS设备/NVR请求准备</strong></span>
- <span style="color:#d32f2f"><strong>【文档复核完成】删除虚构VMS输入接口，纠正生命周期、结果流和WebSocket结论</strong></span>
- **【下一步·未执行】第 6 批：实现MIMS兼容的AI启动/停止HTTP客户端和模拟测试，不接入生产调用链。**

红色只表示代码已修改且自动化测试通过，不代表已经与真实 AI 联调成功。

## 当前三类接口必须分开看

<span style="color:#d32f2f"><strong>【已标明】当前存在“WebMims调用ai-server”“ai-server未来启动AI”“ai-server未来停止AI”三类操作。第一类已有真实路由；后两类只完成请求/响应结构，AI部门尚未提供可调用地址。</strong></span>

### 接口A：WebMims调用ai-server启动任务

| 项目 | 当前定义 |
|---|---|
| 请求方 | 根WebMims（尚未接线） |
| 接收方 | `ai-server` |
| 方法和路径 | `POST /internal/ai/tasks` |
| Token | 当前不需要`X-AI-Token` |
| 用途 | 告诉ai-server按哪个行为任务和设备准备服务器AI或开发板任务 |

服务器AI请求示例：

```http
POST /internal/ai/tasks
Content-Type: application/json
```

```json
{
  "jobId": "行为任务UUID",
  "deviceUuid": "摄像机UUID",
  "mode": "server"
}
```

| 字段 | 必填 | 含义 |
|---|---:|---|
| `jobId` | 是 | `s_mims_behavior_job.uuid`，用于读取算法、规则和绑定设备 |
| `deviceUuid` | 是 | `s_mims_device.uuid`，必须与行为任务绑定一致 |
| `mode` | 是 | `server`表示服务器AI；`board`表示外接开发板 |
| `boardRtspUrl` | 仅board | 开发板输出的结果RTSP；server模式不传 |

当前服务器模式返回：

```http
HTTP/1.1 501 Not Implemented
Content-Type: application/json
```

```json
{
  "code": "AI_PROVIDER_CONTRACT_PENDING",
  "msg": "AI部门服务器HTTP协议尚未配置"
}
```

这不是业务失败，也不是AI真实返回；它表示ai-server已完成下述12字段组装，但因AI URL/方法尚未确认而没有发送。

### 接口B：ai-server未来请求AI启动分析

| 项目 | 旧MIMS证据 / 当前状态 |
|---|---|
| 请求方 | `ai-server`（旧版对应WebMims） |
| 接收方 | AI部门程序（旧版对应VMS） |
| 旧版方法和路径 | `POST http://{VMS}/vms/video?paasId={paasId}` |
| 当前真实AI URL/方法 | **未提供，尚未实现HTTP调用** |
| Token | 旧MIMS没有；未来AI是否需要尚未确认 |
| 当前已完成 | 12字段结构、字段来源、NVR覆盖、校验和测试 |

普通摄像机请求体示例：

```json
{
  "uuid": "摄像机UUID",
  "ip": "192.0.2.20",
  "port": 554,
  "username": "<设备用户名>",
  "password": "<设备密码>",
  "manufacturer": "hk",
  "subType": "sub",
  "channelId": 0,
  "pushModel": "lan",
  "analysis": "safehat",
  "deviceType": "ipc",
  "wsPort": 89
}
```

NVR场景仍是相同12字段，不发送`nvrIp/nvrPassword/nvrChannel`三个额外字段：

```json
{
  "uuid": "摄像机UUID",
  "ip": "192.0.2.10",
  "port": 554,
  "username": "<设备记录中的用户名>",
  "password": "<NVR密码>",
  "manufacturer": "hk",
  "subType": "sub",
  "channelId": 8,
  "pushModel": "lan",
  "analysis": "safehat",
  "deviceType": "ipc",
  "wsPort": 89
}
```

12个字段来源：

| 字段 | 类型 | 来源/规则 |
|---|---|---|
| `uuid` | string | `deviceUuid` |
| `ip` | string | 直连取`device.ip`；NVR取`device.nvrIp` |
| `port` | int | 始终取`device.port` |
| `username` | string | 始终取`device.userName`；旧代码没有独立NVR用户名 |
| `password` | string | 直连取`device.password`；NVR取`device.nvrPassword` |
| `manufacturer` | string | `device.manufacturer` |
| `subType` | string | 自动分析固定`sub` |
| `channelId` | int | 普通直连0；大华`dh`直连1；NVR取`nvrChannel` |
| `pushModel` | string | 自动分析固定`lan` |
| `analysis` | string | `jobType`经过9项受控映射后的算法代码 |
| `deviceType` | string | `device.deviceType` |
| `wsPort` | int | `82 + device.channelNum` |

旧VMS启动成功响应为：

```json
{
  "url": "rtmp://媒体地址/live/流名",
  "hls": "http://媒体地址/live/流名.m3u8",
  "httpFlv": "http://媒体地址/live/流名.flv"
}
```

| 返回字段 | 含义 | 当前是否能保证 |
|---|---|---|
| `url` | 旧版RTMP播放地址 | 只能证明旧VMS返回；未来AI待确认 |
| `hls` | 旧版HLS播放地址 | 只能证明旧VMS返回；未来AI待确认 |
| `httpFlv` | 旧版HTTP-FLV播放地址 | 只能证明旧VMS返回；未来AI待确认 |

### 接口C：ai-server未来请求AI停止分析

旧版可证实形式：

```http
DELETE http://{VMS}/vms/video?analysis=safehat&channelId=8&pushModel=lan&subtype=sub&uuid={摄像机UUID}
```

注意DELETE使用小写`subtype`。旧版成功条件是HTTP 200且没有规定JSON响应体；当前仅完成`StopRequest.Query()`纯方法，没有真实发送。

## 1. 审核前先看结论

当前项目已经完成普通视频主链，不需要推倒重做：

```text
前端 → /webMims/video → vms-server → live-server1 → ZLM → HTTP-FLV → 前端
```

要达到 MIMS 后端视频分析模式的业务效果，还缺：

1. 行为任务到 AI 运行任务的生命周期联动。
2. 业务名称到算法代码的稳定映射。
3. 按旧MIMS规则把摄像机或NVR取流参数组装成统一12字段请求。
4. AI正式合同到位后，由Go主动向AI启动/停止接口发送已审核字段。
5. 接收 AI 原始识别结果。
6. 移植 MIMS 的时段、ROI、分数、数量、持续确认和重复抑制判断。
7. 保存告警证据图并写入 `s_mims_task_data`。
8. 持久化 AI 运行状态并在重启后对账恢复。
9. 如果要求连续分析视频，接入 AI 结果 RTSP 并转换成 ZLM HTTP-FLV。
10. 把 `ai-server` 加入部署，并用监听地址、容器网络和防火墙弥补取消 Token 后的访问边界。

其中前 8 项是完成 AI 告警闭环的必需项；第 9 项只有业务要求“连续画框视频”时才必需。

### 1.1 不能接受的错误前提

“MIMS 已经有完整代码，照抄就能对接 AI”这个前提不成立。

`mims(1).zip` 能证明的是：

- WebMims 怎样给 VMS 传 `analysis/wsPort`。
- WebMims 怎样连接结果 WebSocket。
- 结果消息长什么样。
- WebMims 怎样二次判断、保存图片、写数据库和广播前端。

ZIP 不能证明的是：

- VMS 怎样启动 AI 算法进程。
- VMS 怎样把视频交给 AI。
- VMS 怎样生成每通道 WS 服务。
- VMS 返回的播放地址是否一定是画框视频。
- AI 部门真实任务接口和鉴权方式。

原因是 ZIP 没有 VMS/AI 内部源码，所给原版 VMS 升级包也只有二进制。因此，本项目可以复用 MIMS 的上层业务逻辑和可见的 VMS 边界合同；当前按旧12字段准备数据，但AI部门最终URL、方法、鉴权和响应仍必须确认。

## 2. 本报告如何区分事实与方案

| 标记 | 含义 |
|---|---|
| 已证实 | 当前仓库或 `mims(1).zip` 源码可以直接复核 |
| 条件事实 | 在明确前提成立时才成立 |
| 未确认 | 所给材料没有真实接口或运行证据 |
| 建议 | 本报告提出的实施选择，不代表旧系统事实 |
| 估算 | 基于下述文件和能力拆分的规划范围，不是承诺工期 |

## 3. “和 MIMS 一样”应该怎样定义

建议把“一样”定义为业务行为等价，而不是网络端口和代码结构完全相同。

### 3.1 必须等价的行为

- 行为任务保存到 `s_mims_behavior_job`。
- 任务中文名称转换为 AI 稳定算法代码。
- AI 输入来源是当前任务绑定的设备视频。
- AI 返回原始图片和检测框，不直接决定业务告警。
- Go 校验任务、设备、算法和配置版本。
- Go 根据执行日期、时间、ROI、灵敏度、数量阈值、持续时间和重复间隔判断告警。
- 只在确认告警后保存图片并写 `s_mims_task_data`。
- 当前 Gin 的实时模块把数据库新告警推给前端。
- 前端仍通过现有 `httpFlv` 播放视频。

### 3.2 本次明确保持与不保持的旧实现

按本次“照 MIMS 做”的要求保持：

- `POST/DELETE /vms/video` 的方向。
- `analysis`、`wsPort` 和 `url/hls/httpFlv` 语义。
- 每通道 `82 + channelNum` 的结果 WS 方案。
- Go 主动 Dial、VMS/算法通过该连接发结果。
- 内部 AI 编排接口不使用 `X-AI-Token`。

不保持：

- 每台设备一个永不退出且不可管理的读取 goroutine。
- 固定 Origin `http://ai.com`。
- 用全局内存变量保存全部运行状态。
- 把页面播放作为唯一 AI 启动条件。
- 用 `../photos` 相对路径保存证据。

固定端口和无 Token 都有风险，但这是本次明确选择；分别用端口冲突检查和受限网络补偿，不能把风险写成不存在。

## 4. 当前完成度按能力块统计

以下统计以 16 个明确能力块为基准，不使用主观百分比。

| # | 能力块 | 当前状态 | 证据/说明 |
|---:|---|---|---|
| 1 | 行为任务 CRUD | 已完成 | `internal/behaviorjob` 已读写 `s_mims_behavior_job` |
| 2 | 普通设备源解析 | 已完成 | VMS 已支持海康、大华和 NVR 请求字段 |
| 3 | ZLM 拉流与就绪检查 | 已完成 | `live-server1 /control/pull` 和 `WaitReady` |
| 4 | 前端 HTTP-FLV 播放 | 已完成 | `/webMims/video` 返回 `httpFlv`，前端用 mpegts.js |
| 5 | WebMims→AI 内部控制接口 | 部分完成 | `ai-server` 有 POST/GET/DELETE且已删除Token；WebMims尚未调用 |
| 6 | AI 任务详情读取 | 已完成 | 已读取任务、设备、`channelNum`及NVR取流字段；没有把凭据复制给AI请求 |
| 7 | AI 结果流注册 | 部分完成 | 开发板模式能拉 RTSP；尚未接服务器 AI 返回值 |
| 8 | VMS AI 输入接口 | 部分完成 | `/vms/analysis` 能建输入流，但仍依赖本地模型配置并伪造输出 URL |
| 9 | 算法代码映射 | 已完成 | 已按旧`server.conf`配置全部9项映射，并在请求组装前受控解析 |
| 10 | MIMS VMS 客户端 | 未完成 | server 模式明确返回 501，尚未 POST/DELETE `/vms/video` |
| 11 | MIMS 结果接收 | 未完成 | 无兼容 WS client |
| 12 | MIMS 二次规则判断 | 未完成 | 当前项目没有 evaluator |
| 13 | 告警证据和数据库写入 | 未完成 | 有查询、无 AI 告警 writer |
| 14 | AI 运行态持久化/对账 | 未完成 | 当前 `runs` 仅在内存 |
| 15 | 分析视频选择与返回 | 未完成 | 普通视频已完成，未按 `jobId` 选择结果流 |
| 16 | AI 部署与监控 | 未完成 | `ai-server` 未加入根 Compose |

结论：6 项已完成、3 项部分完成、7 项未完成。这里的“完成”仅表示当前能力块的代码和测试完成，不代表已与真实AI联调；AI结果接收、二判和入库仍未完成。

## 5. 按 MIMS 方向修正后的最终调用链

```mermaid
sequenceDiagram
    participant UI as 前端
    participant WM as WebMims Gin
    participant DB as MySQL
    participant AS as ai-server
    participant VMS as vms-server
    participant LC as live-server1
    participant ZLM as ZLMediaKit
    participant AI as AI部门

    UI->>WM: 新增/启用行为任务
    WM->>DB: 提交 s_mims_behavior_job
    WM->>AS: POST /internal/ai/tasks（按要求不带Token）
    AS->>DB: 读取任务、设备和算法映射
    AS->>AS: 按旧MIMS规则选择摄像机或NVR字段
    AS->>AI: 启动请求：旧12字段（正式URL/方法待AI确认）
    AI-->>AS: url / hls / httpFlv
    AS->>AI: websocket.Dial(ws://AI或VMS:{82+channelNum}/ws...)
    AI-->>AS: 在已建立WS上持续发送原始检测结果
    AS->>DB: 保存 AI/VMS 运行态
    AS->>AS: MIMS等价规则判断
    alt 未构成业务告警
        AS->>AS: 丢弃或更新持续判断状态
    else 构成业务告警
        AS->>DB: 保存证据并插入 s_mims_task_data
        WM->>DB: realtime 增量轮询
        WM-->>UI: /ws 告警
    end
```

这条链保留 MIMS 的请求方向和旧12字段语义：Go主动发启动请求，并由AI根据摄像机/NVR参数取流。结果是否仍使用旧per-channel WebSocket，必须等待AI部门确认，不能从启动字段反推。

## 6. RTSP 和 ZLM 应该怎样用

### 6.1 已证实的当前能力

当前 `vms-server` 已能：

- 根据海康/大华字段构造受控 RTSP。
- 调用 `live-server1 /control/pull`。
- 等待 ZLM 真实 publisher。
- 返回 ZLM 的播放地址。

当前 `live-server1` 已能：

- 对相同 `app/stream/source` 幂等复用。
- 用 source digest 检测同名不同源冲突。
- 为拉流会话维护引用数。
- 在 ZLM publisher 消失后重建拉流。
- 返回 `inputRtspUrl`。
- 通过 `/stat/livestat` 查询真实媒体状态。

这些全部可以保留。

### 6.2 本轮确认的服务器AI输入链

```text
行为任务和设备记录
  → ai-server执行旧MIMS的直连/大华/NVR字段选择
  → AI部门接收统一12字段并自行取流/后续推流
```

ZLM仍用于当前项目的普通RTSP播放链；是否承载AI结果流取决于AI最终推流/返回协议，目前不能确定。

### 6.3 当前VMS与AI接口边界

当前 `/vms/analysis` 不适合作为正式外部 AI 输入接口，原因：

- `analysis` 先被映射成本地模型文件路径。
- 当前没有本地算法进程消费该模型。
- `outputRtspUrl` 只是字符串拼接，没有发布者。

<span style="color:#d32f2f"><strong>【已删除错误方案】</strong></span>此前文档提出的`POST /vms/ai-input`、`X-Subject-Saas`和`inputRtspUrl`没有ZIP/TAR依据，也与当前12字段方案冲突，不再作为实现计划。

当前能够作为兼容开发依据的只有旧WebMims→VMS合同：

- 启动：`POST /vms/video?paasId=...`，请求体为12字段。
- 停止：`DELETE /vms/video`，Query为5字段且使用小写`subtype`。
- 启动响应：`url/hls/httpFlv`。
- 旧客户端没有显式Token，也没有显式设置`Content-Type`。

当前`vms-server /vms/analysis`不能替代上述合同；AI部门若提供不同URL或字段，只在HTTP adapter中转换，不再修改任务数据和NVR规则。

## 7. MIMS 实际是谁请求谁

### 7.1 结论：不是 AI 主动请求 Go 启动任务

先区分两个不同接口。浏览器抓包只能看到第一跳，不能看到 WebMims 服务器发出的第二跳：

```text
浏览器
  → POST /mims/video（当前复现项目为 /webMims/video）
  → body 只有 cmd、pushModel、subType、uuid

WebMims 后端
  → 根据 uuid 查询设备、通道和行为任务
  → 组装新的 VMS 请求
  → POST http://{vms}/vms/video
  → body 才包含设备字段，并由后端补 analysis、wsPort
```

所以线上浏览器请求只有以下内容是正常且与 ZIP 一致的：

```json
{
  "cmd": "play",
  "pushModel": "lan",
  "subType": "sub",
  "uuid": "设备UUID"
}
```

旧 `PostVideoReq` 虽然定义了可选 `analysis` 字段，但后端没有信任前端值；`video_model.go` 中直接取行为任务算法，`wsPort` 则按 `82 + channelNum` 计算。ZIP 中后端视频分析（`analysisType == 2`）的完整方向如下：

| 阶段 | 连接发起方 | 接收方 | 已证实操作 |
|---|---|---|---|
| 页面点播 | 浏览器 | WebMims/Go | `POST /mims/video`，只传 `cmd/pushModel/subType/uuid` |
| 启动分析 | WebMims/Go 服务端 | VMS | 另发 `POST /vms/video`，JSON 带设备参数，并由后端补 `analysis/wsPort` |
| 建立结果通道 | WebMims/Go | VMS | `websocket.Dial(ws://{VMS-IP}:{82+channelNum}/ws{端口})` |
| 发送识别结果 | VMS/算法 | WebMims/Go | 在上述已建立的 WS 连接上持续发 `wst/data` |
| 停止分析 | WebMims/Go | VMS | `DELETE /vms/video`，参数全部放 query |

这里还有一个版本差异：当前 Gin 复现项目的第二跳 `internal/video.VMSVideoRequest` 尚未包含 `analysis/wsPort`，所以“前端四字段”已经复现，“后端补 AI 字段”还没有复现，这正是本报告要求补齐的缺口。

因此：

- 从“结果数据流向”看，是 VMS/算法把结果送给 Go。
- 从“谁发起网络请求”看，HTTP 和 WebSocket 握手都是 Go 发起。
- ZIP 没有 AI 主动调用 Go HTTP 回调的证据。
- 图片模式（`analysisType == 3`）也是 Go `POST /ims/test`，IMS 在同一个 HTTP 响应里返回检测框。

把它写成“AI 主动调用 Go 的任务接口”会与 MIMS 源码相反。

项目内 `docs/api-52-ai-server-and-board-integration-change-review.md` 和 `docs/api-53-ai-server-only-implementation-log.md` 还记录过此前业务口径：服务器分析由 Go 把分析流地址和配置发送给 AI 程序。该记录来自用户转述，不等同于 AI 部门正式接口文档，但方向与 MIMS 源码一致，也与“AI 主动请求 Go 启动任务”的猜测相冲突。

### 7.2 按 MIMS 复现的外部合同

若算法部门直接兼容 MIMS/VMS 合同，`ai-server` 应实现 HTTP 客户端，而不是提供接口让 AI 拉任务：

```http
POST http://{algorithm-vms}/vms/video?paasId={paasId}
Content-Type: application/json
```

旧 MIMS 请求字段是：

```json
{
  "uuid": "设备UUID",
  "ip": "摄像机或NVR地址",
  "port": 80,
  "username": "设备用户名",
  "password": "设备密码",
  "manufacturer": "hk",
  "subType": "sub",
  "channelId": 1,
  "pushModel": "lan",
  "analysis": "safehat",
  "deviceType": "ipc",
  "wsPort": 83
}
```

响应字段是 `url/hls/httpFlv`。停止请求严格按旧版使用：

```http
DELETE http://{algorithm-vms}/vms/video?channelId=1&uuid={设备UUID}&subtype=sub&pushModel=lan&analysis=safehat
```

注意停止参数名是小写 `subtype`，不是 POST JSON 中的 `subType`。

### 7.3 本批不新增ZLM输入字段

<span style="color:#d32f2f"><strong>已纠正：</strong></span>旧MIMS启动载荷没有`inputRtspUrl`。当前`algorithm.StartRequest`严格保留12个已证实字段，不再用自定义ZLM字段替换设备/NVR取流参数。NVR场景只覆盖`ip/password/channelId`，不会另增`nvrIp/nvrPassword/nvrChannel`。

ROI、置信度、持续时间和重复间隔仍由 Go 做最终告警判断，不需要全部下发给算法侧；这与 MIMS 语义一致。

## 8. 算法映射怎样复用

MIMS 的映射可作为初始数据：

| `jobType` | `algorithmCode` | 复用结论 |
|---|---|---|
| 区域入侵 | `border` | 可复用 |
| 安全帽检测 | `safehat` | 可复用，但需核对新模型 class |
| 大块煤检测 | `block` | 可复用 |
| 堆煤检测 | `heapblock` | 只能保留名称，旧判断实现被注释 |
| 护帮检测 | `sprag` | 可复用 |
| 护帮分级 | `sprag_fold` | 可复用名称，必须移植专用判断 |
| 皮带站人 | `belt` | 可复用 |
| 异物石块 | `impurity` | 可复用 |
| 刮板机检测 | `chain` | 可复用 |

当前数据库已有 `s_mims_algorithm_type` 用于算法名称查询，但是否包含稳定代码字段尚无 DDL 证据。实施前需要只读确认表结构：

```sql
SHOW CREATE TABLE s_mims_algorithm_type;
SHOW CREATE TABLE s_mims_behavior_job;
SHOW CREATE TABLE s_mims_task_data;
SHOW CREATE TABLE s_mims_device;
```

如果算法表只有中文 `name`，建议新增受控 `code` 字段或单独配置映射；不要继续解析 `中文-code` 拼接字符串。

## 9. AI 结果怎样接收

### 9.1 严格复制旧 MIMS 的方式

严格兼容需要 AI/VMS 提供：

```text
ws://{host}:{82+channelNum}/ws{82+channelNum}
```

消息：

```json
{
  "wst": "safehat",
  "data": {
    "image": "JPEG Base64",
    "total": 1,
    "data": [
      {"x": 0.1, "y": 0.2, "w": 0.3, "h": 0.4, "score": 0.92, "class": 0}
    ]
  }
}
```

问题：当前 VMS 没有建立这些 WS 端口的实现，AI 部门也未确认支持。因此这条路不能现在就编码为真实联调完成。

### 9.2 可复用但尚未确定：MIMS WebSocket客户端

旧MIMS明确实现了WS客户端、每6秒重连扫描和读循环，并把旧`wst/data`交给二次判断。这个行为可以作为兼容模式，但AI部门尚未确认结果传输方式，因此目前不能写成新系统已确定方案。

如果AI确认兼容旧WebSocket，再把消息转换成统一内部结构：

```go
type DetectionEvent struct {
    EventID       string
    JobID         string
    DeviceUUID    string
    ConfigVersion int64
    Algorithm     string
    CapturedAt    time.Time
    Image         []byte
    Boxes         []DetectionBox
}
```

如果AI部门提供HTTP回调或消息队列，应复用同一内部结构，但不能同时默认启用多种入口。

## 10. MIMS 规则判断器怎样移植

### 10.1 可复用规则

处理顺序应保持：

1. 任务存在且启用。
2. 当前 WS 连接绑定的 `jobId/deviceUuid/configVersion` 有效，且消息 `wst` 与任务算法一致。
3. 当前星期在 `execWeek`。
4. 当前时间在任一 `execTime`。
5. 未处于重复报警抑制期。
6. class 属于目标集合。
7. `score > clamp((10-sensitivity)/10, 0.1, 0.9)`。
8. 框中心点在任一启用 ROI 内；无启用 ROI 时全画面有效。
9. 有效框数量满足违规条件。
10. 连续违规达到 `illegalConfirm`。
11. 确认告警后更新重复抑制状态。

### 10.2 不能原样复制的状态保存

旧 MIMS 把 `LastIllegalTimeMs` 和 `LastAlarmTimeMs` 放在内存对象中。当前 `ai-server` 重启后若仍这样做，会出现：

- 持续确认计时被清零。
- 重复抑制失效，重启后重复报警。
- 多实例对同一任务重复处理。

建议：

- `LastAlarmTime` 持久化到 AI runtime。
- 持续确认状态可放带过期时间的状态存储；单实例第一阶段也可内存保存，但必须在文档中接受重启重新计时。
- 每个 `jobId` 串行处理事件，避免并发破坏计时。
- 旧 WS 无 `eventId`，首版依靠单连接串行处理和 `repeatTime/LastAlarmTime` 抑制重复；不能宣称具备传输级幂等。

### 10.3 算法特殊情况

- `sprag_fold` 必须独立移植，依赖采煤机方向、前后护帮设备身份和停机时间。
- `heapblock` 旧连续性实现被注释，不能列入首批“等价完成”。
- 新 AI 模型 class 字典若与旧值不同，只能修改 adapter 映射，不能静默沿用旧整数。

## 11. 数据库需要什么

### 11.1 继续复用的表

- `s_mims_behavior_job`：任务业务配置。
- `s_mims_device`：设备与分析类型。
- `s_mims_task_data`：最终确认告警。

### 11.2 运行态表不是当前批次

以下`s_mims_ai_task_runtime`只是长期备选，不是TAR/ZIP已有表，也不属于当前“不要复杂幂等”的实施范围。只有完成真实AI联调并确认需要重启恢复后，才重新审核DDL：

| 字段 | 作用 |
|---|---|
| `jobId` | 主键，关联行为任务 |
| `deviceUuid` | 防止串设备 |
| `configVersion` | 拒绝旧配置结果 |
| `desiredState` | `running/stopped` |
| `actualState` | `pending/starting/running/failed/stopped` |
| `externalHandle` | 可空；兼容服务若返回任务标识则保存，旧 MIMS 响应没有该字段 |
| `inputStreamName` | ZLM 输入流 |
| `resultStreamName` | 可选 AI 结果流 |
| `lastAlarmTime` | 重复抑制恢复 |
| `lastError` | 运维可见错误 |
| `updatedAt` | 对账时间 |

### 11.3 严格 MIMS 消息没有事件 ID

旧 WS 消息只有 `wst`、图片、总数和检测框，没有 `eventId/jobId/deviceId/configVersion`。因此首版必须：

- 从当前 WS 连接绑定关系取得 `deviceUuid/jobId/configVersion`。
- 用 MIMS 的 `repeatTime/lastAlarmTime` 做业务重复抑制。
- 不虚构算法事件 ID，也不把“数据库唯一事件幂等”列为已实现能力。
- 如果以后算法增加稳定 `eventId`，再给 `s_mims_task_data` 增加可空唯一字段或单独入站事件表。

### 11.4 告警图片

新增持久化目录和路由：

```text
GET /webMims/photos/alarm/{serverGeneratedName}
```

规则：

- 图片名由服务端随机生成。
- 限制请求体和解码后图片大小。
- 校验 JPEG/PNG 魔数，不信任 Content-Type。
- 数据库保存受控相对路径或图片 ID。
- Compose 挂持久卷。
- 只在 `needAlarm == true` 后保存，与 MIMS 顺序一致。

## 12. 行为任务怎样触发 AI

### 12.1 最小实现

行为任务提交成功后调用当前接口：

```http
POST /internal/ai/tasks
```

```json
{
  "jobId": "行为任务UUID",
  "deviceUuid": "设备UUID",
  "mode": "server"
}
```

删除或禁用时：

```http
DELETE /internal/ai/tasks/{jobId}
Content-Type: application/json

{"deviceUuid":"设备UUID"}
```

### 12.2 直接同步调用的风险

数据库事务和 AI HTTP 不可能成为一个原子事务：

- 数据库成功、AI 失败：页面有任务但算法没运行。
- AI 成功、HTTP 响应丢失：重试可能重复创建任务。
- 删除数据库成功、停止 AI 失败：形成僵尸任务。

### 12.3 生命周期事实与当前可选方案

旧MIMS不是简单地在“保存行为任务成功”后必然立即启动。源码能直接确认的自动启动路径包括：`LiveStatCheck`发现预期分析发布流缺失后调用`StartVmsAnalysisVideo`，以及位置业务触发的启停；停止也会由任务删除或位置变化触发。

如果新系统以后需要重启恢复，可以选择持久化reconciler，但这是新架构方案，不是旧版已证明事实：

1. 定期扫描启用且 `analysisType == 2` 的行为任务。
2. 与 `s_mims_ai_task_runtime` 比较。
3. 缺失则创建，版本变化则更新/重建。
4. 行为任务删除或禁用则停止 VMS/算法任务、WS 和媒体流。
5. 服务启动立即执行一次对账。

这相当于把旧 MIMS 的 `loadJobBehavior + WS重连 + live状态检查` 重新实现为适合独立服务的恢复机制。

## 13. 分析视频怎样复用 ZLM

### 13.1 MIMS已证实的播放响应

旧MIMS `POST /vms/video`只定义`url/hls/httpFlv`，没有`providerTaskId`或`resultRtspUrl`。因此当前主合同只能解析这三个字段，不能假定AI会返回RTSP再由ai-server拉入ZLM。

这三个播放地址是旧VMS/codec发布媒体后的结果，但静态样本不能证明它们一定是“连续画框视频”；需要真实运行抓包或AI部门说明。

### 13.2 AI向ZLM推送结果属于待确认替代方案

只有AI明确要求向当前ZLM推送时，才需要：

- 为任务分配 `live/ai-{jobId}`。
- 把 ZLM RTMP/RTSP 发布地址给 AI。
- 增加“等待外部 publisher”接口。
- publisher 未出现前，任务状态只能是 `starting`，不能返回可播放成功。

### 13.3 WebMims 返回分析视频

建议扩展请求，保持旧前端兼容：

```json
{
  "cmd": "play",
  "uuid": "设备UUID",
  "subType": "sub",
  "pushModel": "lan",
  "streamRole": "analysis",
  "jobId": "行为任务UUID"
}
```

- `streamRole` 缺省或为 `camera`：走现有普通视频。
- `streamRole == analysis`：查询 AI runtime，只有结果流 ready 才返回。
- 响应仍是 `rtmp/httpFlv/hls`，播放器不改。

如果业务不要求连续画框视频，本节全部可以后置。

## 14. Token 和安全边界

### 14.1 已证实事实

- 旧 MIMS→VMS 没有 Token。
- 旧 MIMS→IMS 没有 Token。
- 旧算法结果 WS 没有 Token。
- 当前 WebMims→VMS 有可选 `X-Subject-Saas`。
- 修改前 WebMims→`ai-server` 要求 `X-AI-Token`；第 2 批现已删除。
- 当前 `live-server1` 管理接口自身没有 Token。

### 14.2 <span style="color:#d32f2f">【已完成】删除 `X-AI-Token`</span>

删除前`X-AI-Token`的含义是WebMims→独立`ai-server`的服务间鉴权，不是浏览器登录Token，也不是AI部门提供的Token。它由当前项目自行增加，MIMS ZIP没有对应实现；当前代码已经不再要求它。

按用户要求，第 2 批已经删除：

- `Handler.RequireToken()` 及 `token` 字段。
- 路由组上的 `handler.RequireToken()` 中间件。
- `Config.AIToken`、`AI_INTEGRATION_TOKEN` 环境变量覆盖及非空校验。
- `main.go` 向 Handler 注入 Token 的参数。
- Swagger/README/deploy 配置里的 `X-AI-Token`。
- “匿名请求必须返回 401”的测试，改为“无 Token 可进入业务校验”的测试。

这是一项明确的兼容决定，不是由源码自动推出的安全结论。取消后必须同时满足：

- `ai-server:16634` 不映射到公网。
- 仅允许 WebMims 所在主机或 Compose 内网访问。
- 跨主机部署时用防火墙/IP 白名单限制来源。
- `live-server1` 管理端口同样保持回环或受限内网。

旧 MIMS→VMS、MIMS→IMS 和结果 WS 均未设置 Token；首版按此不向算法请求增加自定义 Token。若算法部门的实际兼容服务强制鉴权，只能按其合同增加，不能自行猜 Header 名称。

## 15. 文件级修改清单

### 15.1 根 WebMims

预计修改：

| 文件/模块 | 修改内容 |
|---|---|
| `config/config.go` | 增加 `ai-server` 地址和超时，不增加内部 Token |
| `cmd/server/main.go` | 装配 AI client，并注入行为任务/视频模块 |
| `internal/behaviorjob/logic.go` | CRUD 提交后触发 AI 期望状态；失败不回滚业务任务 |
| `internal/behaviorjob/repository.go` | 若采用同事务期望状态，增加相应写入 |
| `internal/video/model.go` | 增加可选 `streamRole/jobId` |
| `internal/video/logic.go` | 选择普通流或已就绪分析流 |
| `internal/realtime/logic.go` | `total` 使用真实框数量；保持 `wst=border` 兼容 |
| `internal/router/router.go` | 注册告警证据图片路由 |
| 新增 `internal/aiclient` | 封装 WebMims→`ai-server` 调用 |
| 新增 `internal/alarmevidence` | 安全读取告警证据图；写入可放 `ai-server` |

如果 `ai-server` 自己扫描数据库并承担全部对账，行为任务模块只需可选快速触发，根项目改动可以减少。

### 15.2 `ai-server`

长期可能修改/新增（除明确标注“下一批”外均未批准）：

| 文件/模块 | 修改内容 |
|---|---|
| `internal/config/config.go` | 删除 `AIToken`；增加算法/VMS、WS、证据目录和大小限制配置 |
| `internal/task/model.go` | NVR字段、channelNum、configVersion、VMS/WS/result状态 |
| `internal/task/repository.go` | 补齐 NVR字段；运行态、连接绑定和告警写入 |
| `internal/task/service.go` | AI正式地址和合同审核后才接入客户端并取消501 |
| `internal/task/media_client.go` | 仅在AI确认返回或推送结果RTSP时再抽象结果流；本批不改 |
| `internal/task/handler.go` | 删除 `RequireToken`；保留内部任务启动/查询/停止入口 |
| `internal/server/router.go` | 删除 Token 中间件；增加运行状态路由，不新增首版 HTTP 回调 |
| `cmd/ai/main.go` | 不再注入Token；待HTTP客户端审核并取得AI地址后再装配 |
| 新增 `internal/algorithm/http_client.go` | 下一批只对齐MIMS的`POST/DELETE /vms/video`客户端和模拟测试，不接Service |
| 新增 `internal/wsclient` | 仅在AI确认兼容旧WS后实现Dial、读循环、6秒重连和关闭逻辑 |
| 新增 `internal/detection` | 把 MIMS `wst/data` 转为统一检测事件 |
| 新增 `internal/evaluator` | MIMS 等价规则判断 |
| 新增 `internal/evidence` | 图片校验和持久化 |
| 新增 `internal/alarmstore` | `s_mims_task_data` writer |
| 新增 `internal/reconcile` | 重启恢复与状态对账 |

### 15.3 `vms-server`

当前服务器AI按旧12字段直接交给AI部门，`vms-server`不参与这组参数的转发。本阶段不新增`/vms/ai-input`，也不修改VMS路由、模型或取流实现。普通视频仍保留现有`vms-server → live-server1 → ZLM`链路。

### 15.4 `live-server1`

AI 返回 RTSP 时无需核心改造，只需复用：

- `/control/pull`
- `/stat/livestat`
- `/control/push`（仅 AI 要求系统推源时）

只有 AI 采用“向 ZLM 推送结果”模式时，才需要新增等待外部 publisher 的控制能力。

### 15.5 部署和数据库

| 位置 | 修改内容 |
|---|---|
| `compose.yaml` | 增加 `ai-server`、依赖、健康检查、环境变量和证据卷 |
| `ai-server/config/server.json` | 删除 `aiToken`；增加算法/VMS、WS 和证据配置 |
| SQL migration | AI/VMS runtime、连接绑定和最后告警时间字段/表 |
| Swagger/README | 固化双方确认后的真实合同 |

## 16. 改造量估算

以下是规划估算，不是已验证工期。

### 16.1 最小告警闭环

前提：

- AI部门确认接收旧MIMS的12个启动字段，或提供可明确映射的新合同。
- AI部门能根据摄像机/NVR取流参数取得视频并按约定输出结果。
- 算法/VMS 通过 MIMS 固定 WS 结构返回图片和检测框。
- 不要求连续画框视频。
- 不做位置动态启停和 GB28181。

估算范围：

- 修改现有 Go 文件：约 10–15 个。
- 新增 Go 文件：约 12–18 个。
- 数据库迁移：1–2 个。
- 配置/Compose/Swagger：4–6 个文件。
- 重点测试组：至少 10 组。

主要工作量在 MIMS VMS 客户端、结果 WS、evaluator、告警存储和 reconciler，不在播放器或 ZLM。

### 16.2 加上连续分析视频

在最小闭环基础上增加：

- AI 结果 RTSP 注册和状态持久化。
- `/webMims/video` 分析流选择。
- 前端可选流切换/未就绪提示。
- 断流、重连和串流测试。

若 AI 返回可拉取 RTSP，当前 `MediaClient + live-server1` 能明显减少新增代码；若 AI 要向 ZLM 推送，则还需修改 `live-server1`。

### 16.3 严格复刻旧 per-channel WS

除了上述工作，还要实现：

- 每通道端口分配、占用检查和回收。
- WS server/client 生命周期。
- 容器端口暴露和防火墙。
- 设备/通道到端口的持久映射。
- 断线重连和多实例归属。

这条路径改动更大、风险更高，而且 AI/VMS 侧源码缺失。除非 AI 部门只支持这一协议，否则不推荐。

### 16.4 无法估算的部分

在以下信息缺失时，不能给出可信工期：

- AI 部门真实接口。
- 算法 class 字典。
- 结果视频方式。
- 目标数据库 DDL。
- 是否要求采煤机位置动态启停。
- 是否要求 `sprag_fold/heapblock` 首批等价。

## 17. 分阶段实施与审核门

### 阶段 0：审核通过后的第一批修改

第一批只做方向校正和可独立验证的骨架，不先碰规则判断和前端：

- <span style="color:#d32f2f"><strong>【已完成】</strong></span> 删除 `X-AI-Token` 的 Handler、配置、路由中间件、文档和 401 测试；新增无 Token 路由测试。
- <span style="color:#d32f2f"><strong>【已完成】</strong></span> 定义并测试旧版12字段启动请求、`url/hls/httpFlv`响应和DELETE Query。
- **【下一步】**实现MIMS兼容HTTP客户端，并用本地假服务验证POST、`paasId`、DELETE小写`subtype`和无Token行为。
- WS消息结构和网络连接不与HTTP客户端同批；AI确认结果协议后再做。

这一批完成后仍不会真实启动算法，但能先消除当前方向和鉴权设计偏差。

进入下一阶段前必须确认：

- 算法侧是否直接提供兼容的 `/vms/video` 和 WS。
- AI启动接口是否沿用`/vms/video`，以及是否原样接收旧12字段。
- `wsPort` 是否严格使用 `82 + channelNum`，WS path 是否为 `/ws{port}`。
- `wst/data`、class 字典、坐标单位和图片大小限制。
- `url/hls/httpFlv` 是原视频还是连续画框结果视频。

未通过阶段 0，只能开发模拟 adapter，不能声称完成真实对接。

### 阶段 1：规则判断器

- 移植 MIMS 通用判断。
- 为星期、时间边界、ROI、灵敏度、数量、持续和重复间隔建立金样测试。
- 单独实现 `sprag_fold`。
- `heapblock` 标记未支持，直到规则重新确认。

### 阶段 2：接入AI与结果传输

- AI正式地址和合同审核后，`ai-server`接入已测试的HTTP adapter。
- 若AI兼容旧WS，再连接`82+channelNum`结果WS；否则按其正式结果接口适配。
- 只有真实运行需要重启恢复时才设计运行状态持久化。

### 阶段 3：结果到告警

- MIMS WS 消息解析。
- 绑定、版本、幂等和图片校验。
- evaluator。
- 证据图和 `s_mims_task_data`。
- 当前 realtime 推送验证。

### 阶段 4：生命周期恢复

- 创建、更新、禁用、删除联动。
- AI/VMS/ZLM 失败重试。
- `ai-server` 重启对账。
- 僵尸任务回收。

### 阶段 5：分析视频

只在业务确认需要时实施 AI 结果 RTSP/发布流和前端选择。

### 阶段 6：位置动态调度

只在仍需“跟随采煤机位置选择分析摄像机”时移植 MIMS 的设备集合差分逻辑。

## 18. 全链路候选验收用例

下列是未来全链路候选，不代表当前批次全部实施。涉及WS、恢复、复杂幂等和ZLM结果流的条目必须在AI合同与业务范围确认后启用：

- 行为任务启用后 AI 任务最终进入 running。
- AI 暂时不可用时，行为任务仍保存，恢复后自动启动。
- 重复启动不会重复 POST 同一设备/算法任务或增加媒体引用。
- 任务禁用/删除最终DELETE算法任务；仅在实际使用WS或结果流时关闭对应资源。
- 若使用旧WS，`wst`与连接绑定任务算法不匹配时被丢弃。
- 配置版本变化后旧连接被关闭并重新建立。
- 超大图片、非法 Base64、越界框被拒绝。
- 时段边界、星期、ROI、灵敏度、数量、持续时间和重复间隔符合金样。
- `sprag_fold` 与煤机方向/前后设备关系一致。
- AI server 重启后任务恢复且不重复告警。
- 若AI结果进入ZLM，publisher消失后能恢复或明确失败。
- 分析结果流未 ready 时不返回伪播放成功。
- 普通视频仍保持兼容，无 AI 时不受影响。
- 当前前端仍能接收 `wst=border` 的通用告警。

## 19. 风险与替代解释

| 风险/替代解释 | 结论 |
|---|---|
| AI 部门可能把“算法结果”定义为最终告警 | 仍建议接收原始框；否则无法保持 MIMS 的 ROI/持续/重复规则 |
| AI 返回的视频地址可能已经是 HTTP-FLV | 可直接展示，但会绕过 ZLM 的统一状态和访问控制；优先拉回 ZLM |
| AI 只返回 RTSP 结果流、不返回检测框 | 能播放但不能可靠复用 MIMS 告警逻辑，属于不同需求 |
| 页面播放可能被认为是 AI 启动入口 | 不推荐；无人看页面时也应按行为任务运行 |
| 一个设备可能需要多个算法 | 当前根项目限制一设备一规则，旧 MIMS 注释说明可能重复添加设备；这是额外数据模型问题 |
| 使用数据库轮询被认为不够实时 | 当前 1 秒轮询已存在；第一阶段可接受，之后再换消息队列，不影响 AI 主链 |
| 直接在 VMS 内实现全部 AI | 会把业务判断和媒体耦合；不符合当前已有独立 `ai-server` 的边界 |

特别注意“一设备一规则”：当前 `ensureDeviceAndUniqueJob` 明确禁止同一设备第二条行为任务。旧 MIMS 的设备注释允许同一物理设备以不同记录承载多种分析。如果本项目要一台摄像机同时跑多个算法，需要先修改数据约束和流复用模型；这不属于简单 AI adapter 改造。

## 20. Evidence → Finding → Path

### Evidence

| ID | 来源 | 观察 |
|---|---|---|
| E-001 | `mims/src/protos/video_protocol.go` | MIMS→VMS 请求有 `analysis/wsPort`，响应有 `url/hls/httpFlv` |
| E-002 | `mims/src/models/device_model.go` | 模式 2 连接每通道 VMS WS |
| E-003 | `mims/src/models/behavior_model.go` | MIMS 在确认告警后才写图、写库和广播 |
| E-004 | `mims/src/clients/vms_client.go`、`ims_client.go` | 旧 AI/VMS 调用没有 Token |
| E-005 | `internal/behaviorjob` | 当前行为任务 CRUD 已完成，但没有 AI 生命周期调用 |
| E-006 | `internal/video`、`vms-server/internal/live` | 普通视频设备字段映射和 VMS 点播已完成 |
| E-007 | `live-server1/internal/control` | ZLM 拉流幂等、冲突和 publisher readiness 已完成 |
| E-008 | `ai-server/internal/task/service.go` | server 模式仍返回 `ErrProviderPending` |
| E-009 | `ai-server/internal/task/repository.go`、`config/server.json` | 已读取任务、`channelNum/nvrIp/nvrPassword/nvrChannel`并配置9项算法映射；运行版本字段尚未设计 |
| E-010 | `vms-server/internal/live/zlmediakit_launcher.go` | 当前 output RTSP 仅为字符串拼接 |
| E-011 | `internal/realtime` | 当前可从 `s_mims_task_data` 增量广播告警 |
| E-012 | `compose.yaml` | ZLM、live-controller、VMS 已部署，ai-server 未加入 |
| E-013 | 历史设计文档 | “只发送ZLM流地址”的旧口径已被当前用户要求撤销，不能继续作为实现证据 |
| E-014 | `ai-server/internal/task/algorithm_request.go`、`algorithm_request_test.go` | 已用纯方法按旧WebMims规则组装12字段请求；NVR地址、密码和通道覆盖统一`ip/password/channelId` |
| E-015 | `mims/src/models/live_model.go`、`position_model.go`、`video_model.go` | 旧自动启停由流状态检查和位置业务触发；不能简化为保存任务后必然启动 |

### Findings

| ID | 发现 | Evidence | 置信度 |
|---|---|---|---|
| F-001 | 当前普通视频和 ZLM 基础无需重写 | E-006、E-007 | 高 |
| F-002 | MIMS 的规则判断和告警语义可复用 | E-001、E-002、E-003 | 高 |
| F-003 | MIMS ZIP 不足以复制 AI/VMS 内部实现 | E-001、E-002、E-008 | 高 |
| F-004 | 当前确定缺口是MIMS兼容HTTP客户端；结果传输、evaluator、写库和恢复需在AI合同确认后分批实现 | E-001、E-002、E-003、E-008、E-011 | 高 |
| F-005 | ZLM继续承担普通视频和可选结果视频媒体层；本批服务器AI输入改为旧设备/NVR字段 | E-001、E-006、E-007、E-014 | 高 |
| F-006 | 当前 `/vms/analysis` 不能证明分析结果视频存在 | E-010 | 高 |
| F-007 | 旧无 Token 不能作为新系统安全设计依据 | E-004 | 高 |
| F-008 | `ai-server` 需要加入实际部署后链路才成立 | E-012 | 高 |
| F-009 | “AI 主动请求 Go 启动任务”与 MIMS 源码及此前业务口径均冲突 | E-001、E-002、E-004、E-013 | 高；具体外部字段仍待正式合同确认 |
| F-010 | 按当前确认的AI职责，NVR凭据必须沿用旧MIMS覆盖规则进入AI请求；“只留取流层”已被撤销 | E-001、E-014 | 高 |

### Path

```text
s_mims_behavior_job
  → WebMims触发或ai-server读取任务（具体生命周期待后续审核）
  → ai-server按直连/大华/NVR规则生成旧12字段请求
  → MIMS兼容HTTP adapter发送POST/DELETE
  → AI结果传输方式确认
  → 如果兼容旧WS，ai-server主动Dial并解析wst/data
  → MIMS 等价 evaluator
  → 告警证据 + s_mims_task_data
  → 当前 realtime /ws
  → 前端告警

条件性结果视频：AI明确提供RTSP或ZLM推流协议后，才接live-server1/ZLM并返回HTTP-FLV
```

残余风险：AI 部门真实合同、目标 DDL、class 字典、多算法需求、结果视频方式和位置动态调度尚未确认。

## 21. 最终建议

建议采用“MIMS请求方向和设备取流字段保持一致，AI负责取流”的路径：

- 保留当前 ZLM、`live-server1`、VMS 普通视频和前端播放器。
- 在 `ai-server` 中复用 MIMS 的算法映射、检测消息内部模型、规则判断和告警数据语义。
- 下一批先实现但不接线的MIMS兼容`POST/DELETE /vms/video`客户端。
- 结果接收不预设WebSocket或HTTP回调；AI确认兼容旧WS后才实现主动Dial。
- `X-AI-Token` 已按审核要求删除；部署时必须保证 `16634` 只在受限网络内可达。
- AI启动数据包含旧版`ip/port/username/password/manufacturer/subType/channelId/pushModel/analysis/deviceType/wsPort/uuid`。
- 第一阶段先完成检测结果→告警闭环；连续分析视频在 AI 确认返回方式后再做。
- 不把当前伪 `outputRtspUrl` 当作已完成能力。

这条路径按要求复用旧MIMS启动字段和当前ai-server无Token行为，但不会把尚未确认的WS、URL、方法和响应冒充为AI正式合同。

## 22. 可复核命令与基线

当前工作区可执行：

```powershell
rg -n 'ErrProviderPending|ModeServer|X-AI-Token' ai-server
rg -n '/control/pull|WaitReady|SourceDigest|refs' live-server1
rg -n 'outputRtspUrl|AIModel|inputRtspUrl' vms-server
rg -n 's_mims_behavior_job|s_mims_task_data' internal/behaviorjob internal/realtime
rg -n 'analysis|wsPort' internal/video
```

本次基线测试已通过：

```powershell
go test ./...
Push-Location ai-server; go test ./...; Pop-Location
Push-Location vms-server; go test ./...; Pop-Location
Push-Location live-server1; go test ./...; Pop-Location
```

测试通过只能证明当前基线没有单元测试回归，不能证明真实 AI 接口、分析结果视频或目标数据库迁移已经完成。

## 23. 分批实施记录

### 23.1 第 1 批：AI 出站内部合同

状态：<span style="color:#d32f2f"><strong>【已完成】</strong></span>，尚未接入运行链路。

本批只定义 Go 内部准备交给 AI adapter 的稳定字段和方法，没有猜测 AI 部门的 URL、HTTP 方法、Header 和最终 JSON 字段名。

新增文件：

| 文件 | 已完成内容 |
|---|---|
| `ai-server/internal/algorithm/contract.go` | 定义 `Client.Start/Stop`、旧12个启动字段、5个停止语义字段、旧3个响应字段和校验方法 |
| `ai-server/internal/algorithm/contract_test.go` | 验证精确JSON字段、必填字段和 MIMS WS 端口计算 |

当前内部启动字段：

| 字段 | 来源/用途 | 是否发送给 AI |
|---|---|---|
| `UUID/IP/Port/Username/Password` | 设备标识和取流连接参数；NVR覆盖见下文 | 是 |
| `Manufacturer/DeviceType` | 厂家与设备类型 | 是 |
| `SubType/PushModel/ChannelID` | 自动分析固定`sub/lan`及旧通道规则 | 是 |
| `Analysis` | `jobType -> JobTypeIms`结果，例如`safehat` | 是 |
| `WSPort` | 旧结果端口规则`82 + channelNum` | 是 |

当前内部响应严格保留旧VMS已经证明的`url/hls/httpFlv`；不再猜测`ResultRTSPURL`。

已增加的方法：

```go
type Client interface {
    Start(ctx context.Context, request StartRequest) (StartResult, error)
    Stop(ctx context.Context, request StopRequest) error
}

func (r StartRequest) Validate() error
func (r StopRequest) Validate() error
func BuildMIMSResultWSPort(channelNum int) (int, error)
```

明确未做：

- 没有把 `Client` 注入现有 `task.Service`。
- 没有发送任何真实 HTTP 请求。
- 没有修改前端、根 WebMims、VMS、live-server1 或 ZLM。
- 没有实现运行状态表或复杂幂等。
- 本批当时没有删除 `X-AI-Token`；该项随后已在第 2 批完成。

测试命令：

```powershell
$env:GOCACHE='D:\Go\workspace\gin\ai-server\.gocache'
go test ./...
```

测试结果：`ai-server` 全部包通过，其中 `webmims-ai-server/internal/algorithm` 通过。

### 23.2 第 2 批：删除 X-AI-Token

状态：<span style="color:#d32f2f"><strong>【已完成】</strong></span>

本批完成：

| 文件 | 已完成内容 |
|---|---|
| `ai-server/internal/task/handler.go` | 删除 Token 字段、`RequireToken()` 和 Header 校验 |
| `ai-server/internal/server/router.go` | `/internal/ai` 路由不再挂 Token 中间件 |
| `ai-server/internal/config/config.go` | 删除 `AIToken`、`AI_INTEGRATION_TOKEN` 读取和非空校验 |
| `ai-server/cmd/ai/main.go` | Handler 装配不再传 Token |
| `ai-server/config/server.json` | 删除 `aiToken` 配置项 |
| `ai-server/docs/swagger.yaml` | 删除 `ServiceToken`、接口 security 和 401 声明 |
| `ai-server/README.md` | 删除 Token 启动步骤，增加受限网络警告 |
| `ai-server/internal/server/router_test.go` | 改为验证无 Token 请求能够进入业务参数校验 |
| `ai-server/internal/config/config_test.go` | 新增无 Token 配置可以通过校验的测试 |

测试命令：

```powershell
$env:GOCACHE='D:\Go\workspace\gin\ai-server\.gocache'
go test ./...
```

测试结果：`ai-server` 全部包通过。

安全边界：当前 `ai-server` 默认仍配置为 `0.0.0.0:16634`；部署时必须只放在受限主机或容器网络，不能直接映射到公网。

### 23.3 第 3 批：补齐任务设备数据并组装 AI 启动请求

状态：<span style="color:#d32f2f"><strong>【已完成】</strong></span>

本批完成：

| 文件 | 已完成内容 |
|---|---|
| `ai-server/internal/task/model.go` | 任务设备数据补齐 `ChannelNum/NVRIP/NVRPassword/NVRChannel`，删除语义不准确的 `ChannelID` 命名 |
| `ai-server/internal/task/repository.go` | 从 `s_mims_device` 读取 `channelNum/nvrIp/nvrPassword/nvrChannel` |
| `ai-server/internal/task/algorithm_request.go` | 新增并纠正`BuildAlgorithmStartRequest`纯方法，按旧MIMS组装12字段和停止字段 |
| `ai-server/internal/task/algorithm_request_test.go` | 验证直连、大华、NVR覆盖、停止请求、绑定、算法、地址、端口和通道错误 |
| `ai-server/internal/server/router.go` | 补充 `GET /health` 路由注释，其他三个任务路由保持逐条注释 |
| `ai-server/cmd/ai/main.go` | 在 `main` 注释中明确对外的 health 和 task 路由边界 |

与旧 WebMims/MIMS 对比后的字段结论：

| 数据 | 本批处理 | 理由 |
|---|---|---|
| `channelNum` | 补到任务设备并用于 `WSPort = 82 + channelNum` | 旧 MIMS 有源码证据，且是结果 WS 语义 |
| `nvrIp/nvrPassword/nvrChannel` | 补到任务设备；存在NVR时覆盖请求的`ip/password/channelId` | 完全对应旧`video_model.go`转换规则，不作为额外JSON字段发送 |
| `JobType` | 本批不直接当作 `Algorithm` | 旧 MIMS 会先用配置将中文 `jobType` 转成 `JobTypeIms/analysis`；当前本地任务数据还存在空值 |
| `algorithmCode` | 由`algorithmMapping`按`JobType`解析 | 对应旧`CaclImsJobType` |
| 设备取流字段 | 直接进入旧12字段请求 | AI按当前职责自行取流；不新增`inputRTSPURL` |

新增方法：

```go
func BuildAlgorithmStartRequest(
    detail Detail,
    algorithmMapping map[string]string,
) (algorithm.StartRequest, error)
```

> 第 4 批已调整第二个参数：不再接受调用方任意传入的 `algorithmCode`，而是根据 `detail.JobType` 从受控映射取得代码。

明确未做：

- 没有增加独立`nvrIp/nvrPassword/nvrChannel`字段；NVR值按旧版覆盖统一字段。
- 没有自动把 `JobType` 当成算法代码。
- 没有调用 `live-server1`、VMS 或真实 AI。
- 没有改任何前端或新增路由。
- 没有增加复杂幂等或运行状态表。

测试命令：

```powershell
$env:GOCACHE='D:\Go\workspace\gin\ai-server\.gocache'
go test ./...
```

测试结果：`ai-server` 全部包通过，`git diff --check` 无空白错误。

### 23.4 第 4 批：对齐 `jobType -> analysis` 受控映射

状态：<span style="color:#d32f2f"><strong>【已完成】</strong></span>

本批完成：

| 文件 | <span style="color:#d32f2f"><strong>已完成内容</strong></span> |
|---|---|
| `ai-server/config/server.json` | 增加 `algorithmMapping`，逐项录入旧 `server.conf` 的 9 项 `jobType -> analysis` 映射 |
| `ai-server/internal/config/config.go` | 增加算法映射配置结构；缺少映射、空业务名或空算法代码时拒绝启动 |
| `ai-server/internal/config/config_test.go` | 验证无 Token 但有算法映射可以启动，并验证非法映射被拒绝 |
| `ai-server/internal/algorithm/mapping.go` | 新增带中文注释的纯方法 `ResolveCode`，按旧 `CaclImsJobType` 语义查找代码 |
| `ai-server/internal/algorithm/mapping_test.go` | 逐项验证旧配置全部 9 项映射，并验证空值和未知任务被拒绝 |
| `ai-server/internal/task/algorithm_request.go` | 请求组装改为读取 `detail.JobType` 并调用受控映射，不再接受任意算法字符串 |
| `ai-server/internal/task/algorithm_request_test.go` | 验证映射后生成`analysis=safehat`，并覆盖`82+channelNum`、绑定、直连、大华和NVR字段转换 |
| `ai-server/cmd/ai/main.go` | `main` 中文注释补充算法映射配置职责；现有路由总览注释保留 |

对比依据：旧 WebMims `behavior_model.go` 的 `CaclImsJobType` 从 `paas.algorithm` 配置把业务 `jobType` 转为 `JobTypeIms`，`video_model.go` 再将后者填入 `analysis`。当前 Gin 只保存/读取 `jobType`，还没有这个稳定映射层，这是下一个最小且可审核的真实差距。

旧配置与本批配置逐项一致：

| `jobType` | `analysis` |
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

本批明确未做：

- 没有新增或调用 AI 部门 HTTP 地址。
- 本批最终纠正后，摄像机或转换后的NVR取流参数会进入`algorithm.StartRequest`。
- 没有把 `analysis/wsPort` 传给 `live-server1`；它仍只负责 ZLM 媒体控制。
- 没有实现回调、WebSocket结果接收、二次判断或告警入库。
- 没有新增路由，也没有增加复杂幂等逻辑。

测试命令：

```powershell
$env:GOCACHE='D:\Go\workspace\gin\ai-server\.gocache'
go test ./...
```

测试结果：`ai-server` 全部包通过，`git diff --check` 无空白错误。

### 23.5 第5批纠正：删除ZLM-only接口，改为旧12字段请求准备链

状态：<span style="color:#d32f2f"><strong>【已纠正替换并完成】</strong></span>

<span style="color:#d32f2f"><strong>撤销内容：</strong></span>此前新增的`InputStreamProvider`、`InputRTSPURL`、`ResultRTSPURL`和“凭据只留取流层”均建立在错误前提上，现已从代码删除，不再作为后续实现依据。

本批实际完成：

| 文件 | <span style="color:#d32f2f"><strong>已完成内容</strong></span> |
|---|---|
| `ai-server/internal/algorithm/contract.go` | `StartRequest`改为旧版精确12字段；`StartResult`改为`url/hls/httpFlv`；`StopRequest.Query`锁定5个旧Query字段及小写`subtype` |
| `ai-server/internal/task/algorithm_request.go` | 实现直连、大华、NVR覆盖规则，并新增停止请求纯方法 |
| `ai-server/internal/task/algorithm_request_test.go` | 覆盖普通设备、大华`channelId=1`、NVR覆盖、停止字段及非法数据 |
| `ai-server/internal/task/service.go` | 删除ZLM输入提供者依赖；服务器模式直接准备旧12字段，真实AI发送仍保持Pending |
| `ai-server/internal/task/handler.go` | 删除已经无效的`AI_INPUT_STREAM_PROVIDER_PENDING`分支 |
| `ai-server/cmd/ai/main.go` | 删除Pending输入流装配，保留并更新中文接口职责注释 |
| `ai-server/README.md`、`ai-server/docs/swagger.yaml` | 明确设备/NVR字段会交给AI，且正式AI传输合同尚未提供 |
| `ai-server/internal/task/input_stream.go`及测试 | <span style="color:#d32f2f"><strong>已删除</strong></span>，避免继续固化错误的ZLM-only边界 |

当前内部顺序：

```text
POST /internal/ai/tasks (mode=server)
  -> Repository.Find(jobId)
  -> 校验deviceUuid、enable、analysisType=2
  -> ResolveCode(JobType, algorithmMapping)
  -> 直连：ip/password取摄像机，channelId=0（manufacturer=dh时为1）
     NVR：ip/password/channelId覆盖为nvrIp/nvrPassword/nvrChannel
  -> wsPort = 82 + channelNum
  -> 生成旧12字段algorithm.StartRequest
  -> ErrProviderPending（正式AI URL/方法/鉴权未确认，不发送HTTP）
```

字段边界：

| 旧JSON字段 | 当前来源 |
|---|---|
| `uuid` | `deviceUuid` |
| `ip` | 直连`device.ip`；NVR时`device.nvrIp` |
| `port` | 始终`device.port` |
| `username` | 始终`device.userName`；旧库无独立NVR用户名字段 |
| `password` | 直连`device.password`；NVR时`device.nvrPassword` |
| `manufacturer/deviceType` | 始终设备记录 |
| `subType/pushModel` | 自动分析固定`sub/lan` |
| `channelId` | 普通直连0；大华直连1；NVR时`nvrChannel` |
| `analysis` | 9项受控映射结果 |
| `wsPort` | `82 + channelNum` |

本批没有修改根项目、`vms-server`、`live-server1`、前端或数据库；没有实现真实AI HTTP、结果WS、回调、二次判断或入库，也没有增加复杂幂等。

旧WebMims启动URL还带`?paasId=...`。它不是第13个JSON字段，且当前材料不能确定未来AI是否仍需要以及从何配置，因此本批只记录该事实，没有编造`paasId`值或AI URL。

测试证据：`go test ./...`与`go vet ./...`已使用本机完整Go 1.25.3工具链和项目内`GOCACHE`通过；差异检查见本节最终核验记录。

### 23.6 TAR/ZIP事实复核后的文档纠正

状态：<span style="color:#d32f2f"><strong>【文档修改完成】</strong></span>

| 已纠正内容 | 直接依据 | 当前结论 |
|---|---|---|
| 删除`/vms/ai-input`、`X-Subject-Saas`、`inputRtspUrl`建议合同 | ZIP `protos/video_protocol.go`、`clients/vms_client.go` | 旧兼容边界只有`POST/DELETE /vms/video` |
| WebSocket从“确定采用”改成“条件兼容” | ZIP `models/device_model.go`、`models/ws_model.go` | 只能证明旧WebMims主动Dial，不能证明新AI支持 |
| 删除把`resultRtspUrl`作为主链的表述 | ZIP `PostOnvifVideoRes`及VMS TAR媒体字符串 | 已证实响应只有`url/hls/httpFlv`；具体是否画框视频仍待运行证据 |
| 纠正“保存任务后必然立即启动” | ZIP `models/live_model.go`、`position_model.go`、`video_model.go` | 已证实入口包括流状态缺失和位置变化，保存动作不能直接等同启动 |
| 取消`total == len(data)`强校验计划 | ZIP `protos/ws_protocol.go`、`behavior_model.go:WsMessageHandle` | 旧二判直接使用检测框数组，没有该拒绝条件 |
| 取消本阶段修改`vms-server`的计划 | 当前确认的AI自行取流职责及旧12字段 | 普通视频继续走ZLM；服务器AI字段由ai-server直接准备 |

### 23.7 下一步标记

**【下一步·未执行】第6批：实现MIMS兼容的AI启动/停止HTTP客户端和模拟测试，不接入生产调用链。**

下一批只做：

1. 新增`ai-server/internal/algorithm/http_client.go`，实现现有`algorithm.Client.Start/Stop`。
2. `Start`按旧版发送`POST {baseURL}/vms/video?paasId={paasId}`，请求体只能是已审核的12字段，解析`url/hls/httpFlv`。
3. `Stop`按旧版发送`DELETE {baseURL}/vms/video`，Query严格为`uuid/subtype/channelId/pushModel/analysis`。
4. 使用`httptest.Server`验证方法、路径、`paasId`、完整JSON、停止Query、HTTP 200与非200错误。
5. 不添加Token，不增加复杂幂等，不接入`Service.Start`，不配置或调用真实AI地址。

审核要点：该客户端只代表“MIMS兼容adapter”。AI部门正式合同若不同，只替换adapter的传输映射；当前12字段来源和NVR覆盖规则不再重复修改。

再下一批才是旧识别结果结构：定义`WsMsg/DetectionResult/DetectionBox`和纯解析测试。解析时只校验JSON类型、`wst`和检测框基本范围；旧源码没有用`total == len(data)`作为拒绝条件，因此不能自行增加该强校验。是否建立WebSocket连接必须等待AI部门确认。
