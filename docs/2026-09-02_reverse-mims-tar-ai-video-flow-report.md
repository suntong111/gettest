# 原版 MIMS / WebMims / VMS 的 AI 视频链路与当前 gin 差距审计报告

> 报告日期：2026-09-02  
> 审计状态：<span style="color:red"><strong>已完成本轮静态扫描，可提交人工或其他 AI 复核</strong></span>  
> 本轮变更范围：复核报告并同步记录`ai-server`请求合同纠正；未修改根WebMims、VMS、live-server1、前端、数据库或压缩包。  
> 结论强度说明：本文把“源码/二进制直接证实”“根据证据推断”“样本无法确认”分开书写。
>
> <span style="color:red"><strong>纠正声明：此前报告推荐“只给AI传ZLM RTSP、不传设备/NVR凭据”，这是架构建议，不是旧版事实，且与用户确认的AI自行取流职责冲突。当前实现已改为旧WebMims可证实的12字段：NVR地址、密码和通道覆盖统一ip/password/channelId；不新增inputRtspUrl。</strong></span>

## 1. 结论先行

### 1.1 可以确认的原版链路

原版后端视频分析的启动方向是 **WebMims 主动调用 VMS**，不是 AI 主动请求 WebMims：

```mermaid
sequenceDiagram
    participant FE as WebMims 前端
    participant WM as WebMims
    participant DB as MIMS 数据库
    participant VMS as 原版 VMS
    participant Codec as VMS 本地 codec/算法进程
    participant Browser as 前端播放器

    FE->>WM: POST /mims/video<br/>cmd, uuid, subType, pushModel
    WM->>DB: 查询设备、NVR、通道、行为任务
    WM->>VMS: POST /vms/video?paasId=...<br/>设备/NVR字段 + analysis + wsPort
    VMS->>Codec: 启动本地进程<br/>源RTSP + -aimodel + -uuid
    Codec-->>VMS: 发布媒体流并输出识别结果
    VMS-->>WM: url, hls, httpFlv
    WM-->>FE: rtmp, hls, httpFlv
    Browser->>Browser: 播放 httpFlv/HLS/RTMP
    WM->>VMS: Dial ws://VMS主机:(82+channelNum)/ws(82+channelNum)
    VMS-->>WM: wst + image + total + 检测框
    WM->>WM: 区域/类别/置信度/数量/持续时间/重复间隔判断
    WM->>DB: INSERT s_mims_task_data
    WM-->>FE: WebMims 自有 WebSocket 广播告警
```

### 1.2 对“原版是否也把流给 AI”的独立判断

结论是：**功能层面可以说“VMS 把摄像机流交给算法处理”，但协议层面不能说“WebMims 把 ZLM RTSP URL POST 给外部 AI 部门”。**

- 源码直接证实 WebMims 把摄像机或 NVR 的地址、端口、用户名、密码、通道等发给 `/vms/video`。
- VMS 二进制证实它在内部拼接源 RTSP，并启动同包内的 `codec`；启动参数中存在 `-aimodel %s -uuid %s`。
- 原版 `codec` 是带 FFmpeg 特征的本地 ELF 程序；结合 VMS 命令行证据，可以确认它承担取流、算法模型选择和媒体输出链路。
- 没有证据表明 WebMims 在这条链路中调用了某个独立“AI 部门 HTTP 服务”。

因此，当前按用户确认采用“AI接收旧设备/NVR取流字段并自行取流”。这复刻的是WebMims→VMS的可见边界，并不证明AI部门最终URL、HTTP方法、鉴权和响应一定与旧VMS完全相同。

### 1.3 当前最重要的三个判断

1. **NVR 凭据边界**：原版NVR地址和密码会从WebMims发到VMS；当前按用户确认同样交给AI，但转换成统一`ip/password/channelId`，不是三个附加NVR JSON字段。
2. **AI 输出流**：原版证据是VMS/codec发布媒体流并返回`url/hls/httpFlv`；没有证据证明AI部门返回结果RTSP，因此代码已删除猜测性的`ResultRTSPURL`。
3. **回调方向**：原版不是 AI 通过 HTTP 回调 Go，而是 WebMims 主动连接 VMS WebSocket 并持续接收结果。

## 2. 审计范围、样本和限制

### 2.1 纳入样本

| Evidence ID | 样本 | SHA-256 |
|---|---|---|
| E-01 | `webMims_server_Upgrade.tar.gz` | `281F76C5215B90F30AF506B43EF412F11FF769870AFB1D7310E83CC82BB993A8` |
| E-02 | `vms_server_Upgrade.tar.gz` | `1B23F4554FD94287931DF88AD47BFBFDD83331592043B4BD4D4C3F9237FE1102` |
| E-03 | `nmm_server_Upgrade.tar.gz` | `A5AAC5FC02EACC252F731E32AA54ACC3C2D637200C43143EC73847F39655AC68` |
| E-04 | `vdm_server_Upgrade(1).tar.gz` | `755917DFCAC0E252355AF690C76D6C7C563C73CF7EB0B2BF1B455A80FA0A8EAF` |
| E-05 | `mims(1).zip` | `78578049ADAF764B31DB681F1595E28324F64A2305FCB900097CC80823456550` |

解包后的主要 ELF 也计算了 SHA-256：

| Evidence ID | 文件 | SHA-256 |
|---|---|---|
| E-06 | `webMims_main` | `7A92ED6AC56BEFE4DCC8FBF839E58688B556C06201F360EB0785876158FE9484` |
| E-07 | `vms_main` | `F13D97069ACFF0B6E1B0D591704EA4EC2EEA4442CD82A8B17F4F0BE3094A8E72` |
| E-08 | `codec` | `158A177AE1F04FF70A384869D132BF9A7F8C56F29F85CC7561FBCE6416F1261C` |
| E-09 | `nmm_main` | `40769F58B2656337FEA022DDB6AC99F9259D3DBC1C166491667F007857AE64D3` |
| E-10 | `vdm_main` | `3B6EA072CF7D071DD89F6AB7FCDD45D6926E6196A5ED26878410981ADDB6F741` |

### 2.2 有意排除

- `live_server_Upgrade.tar.gz` 未作为当前实现依据，因为需求已经明确当前使用 `live-server1`，旧 live-server 不再是目标运行组件。
- 本报告只分析 AI/算法、取流、播放、结果接收与入库相关部分；不评价其他业务模块。

### 2.3 方法和局限

- `mims(1).zip` 按 Go 源码逐行检查。
- TAR 中的 Linux ELF 采用文件头、字符串、Go `pclntab` 函数名、嵌入源码路径和配置交叉验证。
- 当前环境没有 GoReSym、IDA、Ghidra 或 radare2，且未在真实 Linux 运行环境做动态抓包。
- 因此可以确认路由、结构体字段、函数关系和命令行格式；不能仅凭本轮扫描还原 `codec` 内部算法实现或未知外部 AI 厂商协议。
- 配置中的真实地址、账号和密码不写入本文；示例统一使用占位符。

## 3. 两层接口不能混为一谈

用户在线上看到的四个字段属于**前端调用 WebMims**：

```json
{
  "cmd": "play",
  "pushModel": "lan",
  "subType": "sub",
  "uuid": "84c786c5-019a-4674-9879-d3f84bd"
}
```

这并不能证明 WebMims 下游只发四个字段。源码显示 WebMims 收到这四个业务字段后，会查询设备和任务数据，再组装另一个 12 字段请求发给 VMS。

| 层级 | 调用 | 可见字段 |
|---|---|---|
| 前端 → WebMims | `POST /mims/video` | `cmd`、`uuid`、`subType`、`pushModel`；结构体还定义了 `analysis`，但自动启动函数中的 `"enable"` 不会直接作为下游算法名 |
| WebMims → VMS | `POST /vms/video?paasId=...` | 12 个 JSON 字段，详见下一节 |

## 4. WebMims → VMS：POST `/vms/video` 全字段扫描

### 4.1 请求体字段（共 12 个）

| # | 原 ZIP JSON 名 | Go 类型 | 原版来源/计算规则 | 示例 | 当前 gin `/vms/video` | 判断 |
|---:|---|---|---|---|---|---|
| 1 | `uuid` | string | 前端请求的设备 UUID | `camera-1` | 已有 `uuid` | 对齐 |
| 2 | `ip` | string | 无 NVR 时为设备 IP；有 NVR 时改为 `nvrIp` | `192.168.1.10` | 已实现设备/NVR选择 | 语义基本对齐 |
| 3 | `port` | int | 始终取 `device.Port`；源码未切换到独立 NVR 端口 | `554` | 已有 | 对齐原源码，但需确认数据库对 NVR 场景的含义 |
| 4 | `username` | string | 始终取 `device.Username`，原模型没有单独 NVR 用户名 | `admin` | 当前 JSON 是 `userName` | **字段大小写不一致** |
| 5 | `password` | string | 无 NVR 为设备密码；有 NVR 为 `nvrPassword` | `<redacted>` | 已实现 NVR 密码优先 | 对齐 |
| 6 | `manufacturer` | string | 原版直接取设备厂商字段 | `dh` | 当前会归一化为 `hk/dh` | 行为有差异；可能是兼容修正 |
| 7 | `subType` | string | 自动分析固定 `sub`；浏览器点播可传 `main/sub` | `sub` | 已有 | 对齐 |
| 8 | `channelId` | int | 直连默认 0；直连且 `manufacturer == "dh"` 时为 1；NVR 时为 `nvrChannel` | `8` | NVR 已支持；直连大华 `+1` 未实现 | **部分缺失** |
| 9 | `pushModel` | string | 自动分析固定 `lan`；浏览器可传 `lan/wan` | `lan` | 已有 | 对齐 |
| 10 | `analysis` | string | 满足实时播放且 `analysisType == 2` 时，由行为任务 `JobTypeIms` 得到；否则为空 | `safehat` | 当前根项目 `/vms/video` 请求模型没有 | **缺失于点播链路** |
| 11 | `deviceType` | string | 直接取设备表 `deviceType` | `ipc` | 当前 NVR 场景强制改成 `nvr` | 与原版不完全一致 |
| 12 | `wsPort` | int | `82 + channelNum` | `89` | 当前根项目 `/vms/video` 请求模型没有；ai-server 内部合同已能计算 | **尚未接入真实调用链** |

原 ZIP 对应结构体字段名明确是 `username`，不是 `userName`。当前 gin 使用 `userName` 可能来自现有复现 VMS 的接口选择，但如果目标是严格兼容原 ZIP，需要在 VMS 侧兼容两种名字，或把下游字段改回 `username`；在审核决定前不应擅自修改。

### 4.2 查询参数、Header、超时

| 项目 | 原版事实 | 说明 |
|---|---|---|
| HTTP 方法 | `POST` | `http.NewRequest("POST", ...)` |
| URL | `http://{vms}/vms/video` | `videoVms` 非空时覆盖默认本机地址 |
| Query | `paasId` | 自动分析 `StartVmsAnalysisVideo` 传空字符串；浏览器路径可能传调用方值，因此不能说它永远为空 |
| Header | 没有显式认证 Header | 源码没有 Token；被注释的 `Content-Type` 也没有执行 |
| 请求体 | `json.Marshal(PostOnvifVideoReq)` | 虽然内容是 JSON，旧客户端没有显式设置 `Content-Type: application/json` |
| HTTP client 超时 | 未配置 | 使用 `&http.Client{}`，存在永久等待风险 |
| 成功条件 | HTTP 200 | 仅在 200 时读取并反序列化响应 |

### 4.3 响应字段（共 3 个）

| VMS 响应 JSON | WebMims 返回前端 JSON | 用途 |
|---|---|---|
| `url` | `rtmp` | RTMP 播放地址 |
| `hls` | `hls` | HLS 播放地址 |
| `httpFlv` | `httpFlv` | 浏览器主要播放地址之一 |

原版响应中没有 `inputRtspUrl` 或 `outputRtspUrl`。当前项目把这些字段加入 `/vms/analysis`，属于当前设计，不能归因于旧 `/vms/video` 合同。

## 5. 停止接口：DELETE `/vms/video` 全字段扫描

原版停止请求没有 JSON body，使用 Query：

| # | Query 名 | 来源 | 注意点 |
|---:|---|---|---|
| 1 | `channelId` | 与启动相同的直连/NVR规则 | 大华直连仍为 1 |
| 2 | `uuid` | 设备 UUID | 用于定位会话 |
| 3 | `subtype` | `subType` 的值 | **这里是全小写 `subtype`，与 POST JSON 的 `subType` 不同** |
| 4 | `pushModel` | `lan/wan` | 自动分析固定 `lan` |
| 5 | `analysis` | 行为任务算法代码或空 | 与启动时算法选择对应 |

当前复现 VMS 的 `CloseVideo` 读取 JSON body，而旧版客户端发 Query 且无 body，这是明确的兼容差距。

## 6. `analysis` 的真实含义和来源

`StartVmsAnalysisVideo` 中虽然先设置：

```text
cmd=play, pushModel=lan, subType=sub, analysis=enable, uuid={deviceUuid}
```

但 `PostVideo` 没有把这个 `enable` 直接复制给 VMS。真正下发的 `analysis` 逻辑是：

1. 根据 UUID 查设备。
2. 判断 `isRealtimePlayVideo(uuid)`。
3. 判断 `device.AnalysisType == 2`，即后端视频分析。
4. 从关联行为任务读取 `JobTypeIms`。
5. 将 `JobTypeIms` 写入下游 `PostOnvifVideoReq.analysis`。

已扫描到的业务名称 → 算法代码映射如下：

| 业务名称 | `analysis` / `JobTypeIms` |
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

映射由配置项 `paas.algorithm` 读取，逗号分隔不同项，短横线分隔中文业务名和算法代码。映射是部署配置，不宜硬编码成唯一真值；新系统仍应把“业务类型 → AI 算法代码”留作配置或数据库映射。

### 6.1 行为任务字段的完整用途

这些字段来自 `s_mims_behavior_job`。它们不是旧 WebMims 启动 `/vms/video` 时全部传给算法的字段；大部分由 WebMims 留在本地做调度和二次判断：

| JSON/数据库字段 | 原类型 | 原版用途 | 是否进入旧 `/vms/video` |
|---|---|---|---|
| `uuid` | string | 行为任务 ID；告警记录的 `jobId` | 否 |
| `deviceUuid` | string | 关联摄像机 | 间接；下游使用设备 `uuid` |
| `jobName` | string | 前端告警名称 | 否 |
| `jobType` | string | 中文/业务任务类型 | 不直接进入；先映射为 `JobTypeIms` |
| `areaCoordinate` | string(JSON) | 区域点集，WebMims 本地判断框中心是否在区域内 | 否 |
| `execWeek` | string | 任务生效星期 | 否 |
| `execTime` | string array；数据库保存字符串 | 任务生效时间段 | 否 |
| `illegalThreshold` | int64 | 违规目标数量阈值 | 否 |
| `illegalConfirm` | int64 | 连续违规确认秒数 | 否 |
| `repeatTime` | int64 | 重复报警间隔秒数 | 否 |
| `sensitivity` | int64 | 换算检测分数阈值 | 否 |
| `enable` | int64 | 0 停用、1 启用 | 否 |
| `JobTypeIms` | 运行时 string | 由 `jobType` 和配置映射出的算法代码 | **是，作为 `analysis`** |
| `LastIllegalTimeMs` | 运行时 int64 | 记录一次连续违规的起点 | 否 |
| `LastAlarmTimeMs` | 运行时 int64 | 重复报警节流 | 否 |
| `LastPic` | 运行时 string | 最近图片相关状态 | 否 |
| `IsIllegal` | 运行时 string | 当前业务判定状态 | 否 |

这说明当前 `algorithm.StartRequest` 不应在 AI 合同未知时把区域、时间、阈值等字段全部擅自发给 AI。若按 MIMS 语义复现，这些规则应先保留在 Go 侧；AI 只返回原始检测结果，Go 再二判。只有 AI 部门明确要求在算法侧执行区域规则时，才应调整职责。

## 7. 原版 VMS 内部如何把视频交给算法

### 7.1 二进制直接证据

`vms_main` 中扫描到：

- 路由/字符串：`/vms/video`、`/vms/analysis`、`rtsp://`、`rtmp://`、`httpFlv`、`analysis`、`wsPort`。
- 处理函数：`models.PostVideo`、`models.VideoPlay`、`models.DeleteVideo`、`models.PostAnalysis`、`models.analysis`。
- 客户端/进程函数：`clients.Analysis`、`clients.StartProcess`、`clients.WsServer`、`clients.WsBroadcast`。
- 嵌入源码路径：`clients/codec_client.go`、`clients/ws_client.go`、`models/analysis_model.go`、`models/live_model.go`、`controllers/live_controller.go`、`routers/router.go`。
- RTSP 格式：`rtsp://%s:%s@%s:%d/%s`。
- RTMP 格式：`rtmp://%s/live/%s`。
- 算法启动参数片段：`-tune zerolatency -preset ultrafast -g 25 -c:v libx264 -aimodel %s -uuid %s`。
- 其他媒体参数包含 `-rtsp_transport tcp`、`-vcodec copy`、`-acodec aac` 等。

结合同包 `codec` 的 FFmpeg 特征，最稳妥的结论是：**原版 VMS 是媒体与算法网关，接收设备凭据后自行构造 RTSP，启动本地算法 codec，并负责对外媒体地址和结果 WebSocket。**

### 7.2 `/vms/analysis` 的边界

原版 `vms_main` 确实存在 `/vms/analysis` 和相应处理函数，因此不能说这个路由完全是当前项目凭空创建的。

但是：

- WebMims 的已确认视频分析链路调用的是 `/vms/video`，不是 `/vms/analysis`。
- 原版二进制没有扫描到 `inputRtspUrl`、`outputRtspUrl` 字段标记。
- 在没有完整反编译或动态抓包的情况下，无法确认旧 `/vms/analysis` 的精确请求/响应合同。

所以当前 `vms-server` 对 `/vms/analysis` 的“返回 AI 输入/输出 RTSP”解释，只能标为当前实现设计，不能标为已复原的旧版事实。

## 8. 识别结果 WebSocket：连接方向和全部消息字段

### 8.1 连接方向

WebMims 是 WebSocket 客户端，主动执行 `websocket.Dial`：

| `analysisType` | WebSocket URL |
|---|---|
| 1，前端分析 | `ws://{device.ip}:82/ws` |
| 2，后端视频分析 | `ws://{VMS主机}:{82+channelNum}/ws{82+channelNum}` |

`wsPort` 传给 VMS 的值也是 `82 + channelNum`。连接时使用的 WebSocket Origin 字符串为 `http://ai.com`，它只是 `websocket.Dial` 的 Origin 参数，**不能据此认定存在 `ai.com` HTTP 服务**。

### 8.2 VMS → WebMims 消息字段

顶层结构：

| JSON 字段 | 类型 | 含义 |
|---|---|---|
| `wst` | string | 算法/消息类型；WebMims 要求它等于当前任务的 `JobTypeIms` |
| `data` | object | 检测结果 |

`data`：

| JSON 字段 | 类型 | 含义 |
|---|---|---|
| `image` | string | Base64 图片 |
| `total` | int | 检测总数 |
| `data` | array | 检测框数组；Go 字段名为 `DetBox`，JSON 名仍是 `data` |

每个检测框：

| JSON 字段 | 类型 | 含义 |
|---|---|---|
| `x` | float32 | 左上角或框基准 X |
| `y` | float32 | 左上角或框基准 Y |
| `w` | float32 | 宽度 |
| `h` | float32 | 高度 |
| `score` | float32 | 置信度 |
| `class` | int | 算法类别编号 |

旧消息没有 `eventId`、`jobId`、`deviceUuid`、`configVersion` 等关联字段；关联依赖“每个设备对应的 WebSocket 连接”和端口规则。这种设计可复现，但多任务、多算法共用设备时容易产生关联歧义。

## 9. WebMims 的二次判断、入库和前端广播

WebMims 收到消息后并非全部直接入库，而是依次执行：

1. 检查设备存在且 `JobWsEnable == true`。
2. 根据设备 UUID 找关联行为任务。
3. 检查任务当前是否在启用日期和时间范围内。
4. 检查 `wst == JobTypeIms`。
5. 执行重复报警间隔限制。
6. 根据算法类型选取目标 `class`。
7. 根据 `sensitivity` 计算置信度阈值：约为 `(10-sensitivity)/10`，并限制在 `0.1~0.9`。
8. 以检测框中心点判断是否在 `areaCoordinate` 区域内。
9. 按 `illegalThreshold` 判断数量条件。
10. 按 `illegalConfirm` 判断违规是否持续足够时间。
11. 达到报警条件后解码 Base64 图片并保存文件。
12. 调用 `addTaskData`，最终插入 `s_mims_task_data`。
13. 保存报警视频，并通过 WebMims 自己的 `WsBroadcast` 向前端广播。

### 9.1 `s_mims_task_data` 字段

| 字段 | 来源/含义 |
|---|---|
| `uuid` | 新生成的告警记录 UUID |
| `jobId` | 行为任务 UUID |
| `jobType` | 业务任务类型 |
| `createTime` | 告警时间 |
| `status` | 判定状态 |
| `deviceIp` | 设备 IP |
| `deviceName` | 设备名称 |
| `boxes` | 检测框数组序列化后的 JSON 字符串 |
| `content` | 告警说明 |
| `md5` | 实际用作图片文件名/图片引用的字段 |

### 9.2 前端实时广播字段

源码构造的 `BehaviorRealTime` 至少包含：`deviceUuid`、`alarmMsg`、`total`、`image`、`data`、`areaCoordinate`、`jobName`、`jobType`、`deviceName`、`deviceIp`、`alarmTime`。它与 VMS 原始检测消息不是同一个协议：前者是 WebMims 完成规则判断后的业务告警。

## 10. NMM、VDM 在这条 AI 链路中的实际位置

### 10.1 NMM

在 `nmm_main` 中扫描到设备监测和视频地址字段，例如：

- `dbs.GetDevice`、`models.MonitorDevice`、`PingDevice`；
- `rtspUrl1/2`、`rtspPort1/2`、`onvifPort1/2`、`sdkPort1/2`；
- 设备 IP、用户名、密码等设备信息。

本轮没有扫描到能把 NMM 放入上述 `/vms/video → analysis → wsPort` 算法启动链路的直接证据。结论应是“当前样本未发现支持证据”，而不是绝对断言 NMM 永远不参与任何视频业务。

### 10.2 VDM

在 `vdm_main` 中扫描到厂商 SDK、语音/设备媒体、RTMP/HTTP-FLV 等相关标记，但没有发现 `/vms/video`、`analysis`、`wsPort` 共同构成 AI 启动链的证据。当前 AI 视频复现不应依赖 VDM。

## 11. 原版与当前项目的架构对照

| 环节 | 原版 MIMS/VMS | 当前 gin 目标 | 是否等价 |
|---|---|---|---|
| 设备/NVR凭据归属 | WebMims 查库并传给 VMS | ai-server查库并按旧覆盖规则准备给AI | 可见请求语义一致；外部合同待确认 |
| 源流生成 | VMS 根据凭据拼 RTSP | vms-server → live-server1 → ZLM 拉源 | 媒体层替换 |
| 算法启动 | VMS 启动同包本地 `codec -aimodel` | 未来 ai-server adapter 调 AI 部门接口 | 实现完全不同，合同未到位 |
| 算法标识 | `analysis=JobTypeIms` | `algorithm.StartRequest.Algorithm` | 语义可复用 |
| 结果端口 | `wsPort=82+channelNum` | 已在纯方法中保留 | 计算规则已复用，尚未接线 |
| 结果接收 | WebMims 主动连 VMS WS | 尚未完成正式 AI 结果接收 | 缺失 |
| 媒体返回 | VMS 返回 RTMP/HLS/HTTP-FLV | ZLM 可提供 RTSP/RTMP/HLS/HTTP-FLV | 可适配 |
| 告警二判 | WebMims 内执行 | 当前需要复用/重建 | 未形成完整运行链 |
| 告警入库 | `s_mims_task_data` | 当前需要接真实结果后入库 | 未形成完整运行链 |
| 前端告警 | WebMims 自有 WS 广播 | 当前需要接二判结果广播 | 未形成完整运行链 |

当前确认的数据流是：

```text
行为任务 + 摄像机/NVR记录
    -> ai-server按旧MIMS规则生成12字段
    -> 未来AI adapter（URL/方法/鉴权待确认）
    -> AI自行取流并处理
    -> AI 识别结果（正式协议待定）
    -> WebMims 规则二判
    -> s_mims_task_data
    -> 前端 WebSocket
```

这条路线按当前职责允许AI取得摄像机/NVR密码。主要风险是明文凭据跨服务传输，因此正式接口至少应部署在受限网络，并由AI部门确认是否需要TLS或其自有鉴权。

## 12. 当前 gin 已完成和未完成的精确差距

### 12.1 <span style="color:red">已经完成</span>

- `ai-server/internal/task.Device` 已补入 `ChannelNum`、`NVRIP`、`NVRPassword`、`NVRChannel`。
- 行为任务查询已扫描这些设备/NVR字段。
- 已定义稳定内部合同`algorithm.StartRequest`，精确使用旧版12个JSON字段：`uuid/ip/port/username/password/manufacturer/subType/channelId/pushModel/analysis/deviceType/wsPort`。
- 已实现纯方法`BuildAlgorithmStartRequest(detail, algorithmMapping)`和`BuildAlgorithmStopRequest`。
- `StopRequest.Query`已锁定旧DELETE的五个Query字段，并保留源码中的小写`subtype`。
- 纯方法会执行`WSPort = 82 + ChannelNum`、9项算法映射、任务设备绑定及设备连接数据校验。
- 已覆盖普通直连、大华直连`channelId=1`和NVR覆盖`ip/password/channelId`。
- 已有单元测试覆盖成功和非法输入。
- ai-server 的任务路由已不再要求 `X-AI-Token`；README 同时警告该服务只能放在受限网络内。

### 12.2 <span style="color:red">已写结构但未进入生产调用链</span>

- `BuildAlgorithmStartRequest`已接入`Service.Start`服务器模式的数据准备链。
- `algorithm.Client` 接口已定义，但没有注入 `task.Service`，也没有任何 AI 部门 HTTP adapter。
- `ModeServer` 当前明确返回 `ErrProviderPending`，HTTP 层对应 501；这比伪造成功结果更诚实。
- `StartResult`仅保留旧VMS已证实的`url/hls/httpFlv`，猜测性的`ResultRTSPURL`已删除。

### 12.3 <span style="color:red">仍然缺失</span>

1. AI部门正式启动/停止接口的URL、HTTP方法、是否原样使用旧JSON名称、认证方式、超时、错误码和响应。
2. 旧启动URL的`paasId`是否仍需要，以及未来值由哪一方配置；它不是POST JSON字段。
3. `algorithm.Client`的真实实现与注入。
4. AI返回识别结果的正式协议：WebSocket、HTTP回调、消息队列或其他方式。
5. 如果继续兼容MIMS WebSocket，建立连接、重连、端口占用和任务关联逻辑。
6. MIMS的区域、类别、置信度、数量、持续时间、重复报警间隔二判。
7. 告警图片保存、`s_mims_task_data`写入、报警视频保存。
8. WebMims自有WebSocket的前端业务告警广播。
9. 启停时媒体流、AI任务和结果接收之间的生命周期协调。
10. 根项目`/vms/video`的`analysis/wsPort`是否仍需兼容旧VMS的审核决定。
11. 多任务/多算法共用同一设备时，不能只靠`82+channelNum`关联结果的问题。

## 13. 当前字段分层结论

### 13.1 已进入AI内部启动合同的字段

| 字段 | 理由 | 状态 |
|---|---|---|
| `UUID` | 旧`uuid`，取设备UUID | 已实现 |
| `IP/Port/Username/Password` | 旧取流参数；NVR只覆盖IP和Password，Port与Username仍取设备记录 | 已实现 |
| `Manufacturer/DeviceType` | 旧厂家和设备类型 | 已实现 |
| `SubType/PushModel/ChannelID` | 自动分析固定`sub/lan`；直连0、大华1、NVR取NVR通道 | 已实现 |
| `Analysis` | 旧`JobTypeIms`受控映射 | 已实现 |
| `WSPort` | 旧`82+channelNum`语义 | 已实现 |

### 13.2 NVR字段转换而不是新增字段

| 字段 | 原版是否给 VMS | 当前建议 |
|---|---:|---|
| `ip/port` | 是 | 进入AI请求；NVR时仅IP被NVR地址覆盖 |
| `username/password` | 是 | 进入AI请求；NVR时Password被NVR密码覆盖，Username仍取设备用户名 |
| `nvrIp/nvrPassword/nvrChannel` | 通过`ip/password/channelId`转换后给VMS | 按相同规则转换后给AI，不增加NVR专有JSON字段 |
| `manufacturer/deviceType` | 是 | 进入AI请求 |
| `subType/pushModel/channelId` | 是 | 进入AI请求 |

`nvrUsername`并不存在于当前旧表查询和旧请求模型中，因此不能自行增加；这也是为什么NVR场景的`username`仍沿用设备`userName`。若现场NVR要求另一账号，必须先补数据库和双方合同，不能在本批猜测。

## 14. Token 结论

- `mims(1).zip` 的 WebMims → VMS 客户端没有设置 Token、Authorization 或其他认证 Header。
- 当前 ai-server 已按本轮需求去掉 `X-AI-Token` 要求。
- 但“旧内网接口没 Token”只能证明旧 VMS 调用方式，不能证明未来外部 AI 部门接口一定没有认证。
- 在 AI 合同未给出前，不应自创 `X-AI-Token`，也不应写死“永远无 Token”。最终 adapter 应严格按 AI 部门合同实现。
- 当前无 Token 的 ai-server 必须限制在受控主机/容器网络，不能直接暴露公网。

## 15. 事实、推断和未知项分表

### 15.1 已证实事实

| ID | 事实 | 证据 | 置信度 |
|---|---|---|---|
| F-01 | WebMims 主动 POST `/vms/video` | E-05 源码、E-06 二进制 | 高 |
| F-02 | 下游 POST body 有 12 个字段，并带 `paasId` Query | E-05 `video_protocol.go`、`vms_client.go` | 高 |
| F-03 | NVR 场景会将 NVR IP/密码/通道转换为 `ip/password/channelId` | E-05 `video_model.go` | 高 |
| F-04 | 算法名是 `JobTypeIms`，不是字面值 `enable` | E-05 `video_model.go`、`behavior_model.go` | 高 |
| F-05 | `wsPort=82+channelNum`，WebMims 主动连接该端口 | E-05 `video_model.go`、`device_model.go` | 高 |
| F-06 | 结果消息包含 `wst/image/total/data/x/y/w/h/score/class` | E-05 `ws_protocol.go` | 高 |
| F-07 | WebMims 二判后写 `s_mims_task_data` 并广播 | E-05 `behavior_model.go`、`db_mysql.go` | 高 |
| F-08 | 原 VMS 内部存在 RTSP 拼接、本地进程和 `-aimodel/-uuid` 参数 | E-07 字符串和 Go 符号 | 中高 |
| F-09 | 原 `/vms/analysis` 路由存在，但 WebMims 已确认链调用 `/vms/video` | E-06、E-07 | 高 |
| F-10 | 旧客户端没有显式 Token、Content-Type 和超时 | E-05 `vms_client.go` | 高 |
| F-11 | 旧自动启动入口包括`LiveStatCheck`发现分析流缺失和位置变化，不能简化为保存行为任务后必然启动 | E-05 `live_model.go`、`position_model.go`、`video_model.go` | 高 |
| F-12 | 旧结果结构包含`total`，但`WsMessageHandle`二判直接消费检测框数组，没有`total == len(data)`拒绝逻辑 | E-05 `ws_protocol.go`、`behavior_model.go` | 高 |

### 15.2 有证据支持的推断

| ID | 推断 | 支撑证据 | 置信度 |
|---|---|---|---|
| I-01 | 原 `codec` 同时承担拉流、算法执行和结果媒体编码/发布 | E-07 启动格式 + E-08 FFmpeg特征 | 中高 |
| I-02 | VMS 是原系统中的媒体/算法网关，不只是播放器地址服务 | E-07 函数、命令、WS标记 | 中高 |
| I-03 | AI接收旧12字段后可承担原VMS/codec的取流入口职责 | 原业务字段与当前内部合同对照 | 中；依赖AI确认合同并能访问设备网络 |

### 15.3 样本无法确认

| ID | 未知项 | 需要的外部证据 |
|---|---|---|
| U-01 | AI 部门正式 URL 和 HTTP 方法 | AI 接口文档/联调环境 |
| U-02 | AI 外部 JSON 字段名和是否要 Token | AI 接口文档 |
| U-03 | AI 是拉流还是要求系统推流 | AI 流媒体合同 |
| U-04 | AI 是否返回结果视频 RTSP | AI 响应样例/抓包 |
| U-05 | AI 识别结果通过 WS、HTTP 回调还是 MQ | AI 回调协议 |
| U-06 | 原 VMS `/vms/analysis` 的精确请求/响应 | 原源码、反编译或运行抓包 |
| U-07 | `codec` 内部模型实现和输出协议细节 | codec 源码或动态分析 |

## 16. Evidence → Finding → Path 可复核链

### Path P-01：原版服务器视频分析完整链

1. **E-05 / `StartVmsAnalysisVideo`**：构造 `play/lan/sub/uuid` 并进入 `PostVideo`。
2. **E-05 / `PostVideo`**：查询设备和 NVR，生成 12 字段 `PostOnvifVideoReq`，计算 `analysis` 与 `wsPort`。
3. **E-05 / `PostOnvifVmsVideo`**：POST `/vms/video?paasId=...`，无显式 Token。
4. **E-07**：VMS 拼接 RTSP，启动带 `-aimodel/-uuid` 的本地 codec，提供媒体地址与 WS 服务。
5. **E-05 / `wsClientOpen`**：WebMims 主动连接 VMS 的 `82+channelNum` WebSocket。
6. **E-05 / `WsMessageHandle`**：按任务、算法、区域、分数、数量和时间规则二判。
7. **E-05 / `DbAddTaskData`**：插入 `s_mims_task_data`。
8. **E-05 / `WsBroadcast`**：把业务告警广播给前端。

由此得到 F-01 至 F-10。该链证明旧可见边界接收设备/NVR取流字段，没有出现`inputRtspUrl`字段。

### Path P-02：当前复现需要的适配链

1. ai-server读取行为任务、摄像机和NVR记录。
2. 按旧规则选择直连、大华或NVR字段，生成精确12字段内部请求。
3. AI合同到位后，由adapter决定URL、方法、鉴权以及是否原样发送这些JSON字段。
4. 收到AI结果后复用MIMS二判、入库和前端广播语义。

该路径是建议方案，不是对原版网络协议的事实描述。

## 17. 风险与替代解释

| 风险/替代解释 | 结论 |
|---|---|
| 把前端四字段当作 WebMims→VMS 全字段 | 错误；混淆了两层接口 |
| 把 VMS 本地 codec 称为外部 AI 部门 | 证据不足；它是本地进程集成 |
| 认为 AI 会主动请求 Go | 原版链不支持；原版是 Go 主动 POST VMS、主动 Dial WS |
| 认为 AI 必定返回结果 RTSP | 原样本不支持；需要 AI 合同确认 |
| 因旧链无 Token 就永久取消所有认证 | 有内网暴露风险；只能暂不自创 AI Header |
| 继续按端口区分任务 | 单设备多任务时可能冲突；新协议最好返回稳定 AI taskId/eventId |
| 将NVR专有字段直接追加给AI | 与旧报文不一致；应覆盖统一`ip/password/channelId` |
| 明文设备密码跨不可信网络发送 | 高风险；正式AI接口需受限网络，并确认TLS/鉴权要求 |
| 用当前 `/vms/analysis` 的输出 RTSP 字符串当已启动 AI | 错误；当前代码只是构造字符串，没有算法进程或 AI 调用 |

## 18. 审核后建议的下一步（本轮未执行）

<span style="color:red"><strong>下一步只建议做一件事：实现MIMS兼容的`POST/DELETE /vms/video` HTTP客户端并用本地模拟服务验证；不接入`Service.Start`，不调用真实AI。</strong></span>

开始前需要审核确认：

1. 客户端启动严格使用旧12字段和`paasId` Query，停止严格使用5个Query及小写`subtype`。
2. 只使用`httptest.Server`测试，不配置或访问真实AI地址。
3. 不增加Token；AI未来若要求鉴权，只在adapter中补充。
4. AI正式合同到位后再决定是否把兼容客户端接入`Service.Start`。

识别结果`WsMsg/DetectionResult/DetectionBox`纯解析排在其后一批；是否建立旧WebSocket连接仍等待AI部门确认。在此之前不实现真实AI调用、回调路由或数据库写入。

## 19. 复核命令

以下命令只读；路径可按复核机器的解包目录替换。

```powershell
# 核对原始包哈希
Get-FileHash -Algorithm SHA256 -LiteralPath 'D:\App\WeixinData\xwechat_files\wxid_g1qhupvwir2v12_0752\msg\file\2026-09\mims(1).zip'

# 扫描 ZIP 源码中的请求、WebSocket、算法和入库链
rg -n -S 'PostOnvifVideoReq|PostOnvifVmsVideo|StartVmsAnalysisVideo|wsClientOpen|WsMessageHandle|DbAddTaskData|s_mims_task_data' '<mims-src>'

# 扫描当前项目已完成和待接线部分
rg -n -S 'BuildAlgorithmStartRequest|type StartRequest|BuildMIMSResultWSPort|ErrProviderPending|ChannelNum|NVRIP|NVRPassword|NVRChannel' 'D:\Go\workspace\gin\ai-server'

# 扫描当前 /vms/video 与 /vms/analysis 的字段和路由
rg -n -S '/vms/video|/vms/analysis|inputRtspUrl|outputRtspUrl|analysis|wsPort' 'D:\Go\workspace\gin\internal' 'D:\Go\workspace\gin\vms-server'
```

## 20. 本轮时间线

| 日期 | 操作 | 结果 |
|---|---|---|
| 2026-09-02 | 核对五个输入压缩包 SHA-256 | 完成 |
| 2026-09-02 | 逐行检查 `mims(1).zip` 的视频请求、VMS客户端、WS协议、二判与入库代码 | 完成 |
| 2026-09-02 | 静态扫描 WebMims/VMS/NMM/VDM/codec ELF | 完成；受静态分析方法限制 |
| 2026-09-02 | 对照当前 gin、vms-server、live-server1、ai-server | 完成 |
| 2026-09-02 | 输出本独立审计报告 | <span style="color:red"><strong>完成，等待审核</strong></span> |
