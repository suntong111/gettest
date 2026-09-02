# AI 对接、ZLM 视频与 GB28181 改造审核稿

> 日期：2026-09-02  
> 状态：待审核，尚未授权实施  
> 结论：当前材料足以确定改造边界和推荐架构，但不足以直接编码 AI 部门协议、分析视频发布链路和 GB28181 信令。本文不把推测写成既有事实。

## 审核前必须先确认

1. 用户所说的“gb218”本文按 **GB28181** 理解；仓库和原包中没有 `gb218` 这一协议名。若实际是别的厂内协议，本报告的 GB28181 部分不适用。
2. “live-server 不用了”存在歧义。当前 Compose 没有使用旧目录 `live-server`，但仍通过 `live-server1` 服务管理 ZLMediaKit。若连 `live-server1` 也删除，现有 VMS 拉流链路会失效。本文建议仅淘汰旧 `live-server`，保留并重命名/明确 `live-server1` 的“ZLM 控制器”职责。
3. AI 部门的真实 URL、鉴权、请求/响应字段、回调方式、重试语义和视频发布协议均未提供。文中的 `/api/v1/...` 是**建议合同草案**，不是已存在接口。
4. 仓库没有 `s_mims_behavior_job`、`s_mims_task_data` 的权威建表或迁移文件。实施前必须对目标库执行只读 `SHOW CREATE TABLE`，否则不能安全确定 INSERT、索引、默认值和迁移方案。

## 1. 最终结论

不建议照现有《ai-server-对齐MIMS源码的算法对接改造清单》直接修改。那份文档方向上抓到了“任务下发、结果接收、告警落库、视频展示”四块，但混淆了源码事实和方案设想，并且漏掉 GB28181 的真正工作量。

推荐按以下边界实施：

- WebMims 继续负责行为任务配置和业务查询。
- `ai-server` 成为 AI 任务编排、AI 部门协议适配、原始检测结果校验、规则判定和告警落库的服务。
- `vms-server` 与 ZLM 控制器负责媒体会话，不负责替 AI 做检测。
- AI 拉取 ZLM 的标准 RTSP 输入；如果确实需要“画过框的分析视频”，由 AI 将输出流发布回 ZLM，前端仍播放 ZLM 的 HTTP-FLV。
- GB28181 是“设备流如何进入 ZLM”的独立媒体接入链路，不应塞进 AI 回调协议。
- 先复用 MIMS 的业务判定语义，再通过金样测试证明等价；不要先抽象成一套看似统一、实际改变行为的“九道门”。

## 2. 范围与证据等级

### 2.1 本次查看范围

已查看：

- `nmm_server_Upgrade.tar.gz`
- `vdm_server_Upgrade(1).tar.gz`
- `vms_server_Upgrade.tar.gz`
- `webMims_server_Upgrade.tar.gz`
- `mims(1).zip`
- 当前 `gin` 仓库中与 AI、行为任务、VMS、ZLM、实时告警、视频播放和 GB28181 配置有关的代码与文档

按用户要求未查看：

- `live_server_Upgrade.tar.gz`
- 与本次 AI/视频/GB28181 无关的业务代码

### 2.2 本文标记

| 标记 | 含义 |
|---|---|
| 已证实 | 可由所给归档或当前仓库源码直接复核 |
| 未确认 | 材料中没有合同、实现或运行证据 |
| 建议 | 本报告给出的目标设计，不代表原系统现状 |

## 3. 原始归档实际能证明什么

### 3.1 升级包不是源码包

四个已检查的 `*_server_Upgrade.tar.gz` 外层主要是安装脚本和内层负载包；内层是可执行文件、动态库、配置和调试页面，没有对应 Go/C++ 源码。因此：

- 可以核对部署组成、配置键、公开调试接口和二进制身份。
- 不能仅凭这些包还原 VMS 内部如何调用 AI、如何生成输出流。
- 本报告对旧业务逻辑的源码级判断来自 `mims(1).zip`，不能写成“原版 VMS 二进制源码已证明”。

### 3.2 归档指纹

| 文件 | SHA-256 |
|---|---|
| `nmm_server_Upgrade.tar.gz` | `A5AAC5FC02EACC252F731E32AA54ACC3C2D637200C43143EC73847F39655AC68` |
| `vdm_server_Upgrade(1).tar.gz` | `755917DFCAC0E252355AF690C76D6C7C563C73CF7EB0B2BF1B455A80FA0A8EAF` |
| `vms_server_Upgrade.tar.gz` | `1B23F4554FD94287931DF88AD47BFBFDD83331592043B4BD4D4C3F9237FE1102` |
| `webMims_server_Upgrade.tar.gz` | `281F76C5215B90F30AF506B43EF412F11FF769870AFB1D7310E83CC82BB993A8` |
| `mims(1).zip` | `78578049ADAF764B31DB681F1595E28324F64A2305FCB900097CC80823456550` |

未读取的 `live_server_Upgrade.tar.gz` 不在指纹表中。

### 3.3 原版配置与公开接口

已证实：

- 原 VMS 的 `server.conf` 存在 `gb28181` 配置，只包含内外网 IP 和 RTP 端口范围。
- 原 VMS 随包 Swagger 只列出 `/debug/log`、`/debug/test`、`/live`，没有 `/vms/video` 或 `/vms/analysis`。
- 原 WebMims 配置保存了算法中文名到代码的映射，例如 `border`、`safehat`、`block`、`sprag`、`sprag_fold`、`belt`、`impurity`、`chain`。

因此，`mims(1).zip` 中调用的 `/vms/video` 可以证明“这份同事源码按该内部协议调用 VMS”，但不能证明它是原升级包公开合同，更不能直接称为“AI 部门接口”。

## 4. `mims(1).zip` 中可复用的 AI 部分

### 4.1 视频参数与返回地址

`clients/vms_client.go` 向 VMS 发送 `POST /vms/video?paasId=...`，请求体结构在 `protos/video_protocol.go`，主要字段为：

```json
{
  "uuid": "设备标识",
  "ip": "设备地址",
  "port": 0,
  "username": "已脱敏",
  "password": "已脱敏",
  "manufacturer": "厂商",
  "subType": 1,
  "channelId": "通道",
  "pushModel": 1,
  "analysis": "算法代码",
  "deviceType": 2,
  "wsPort": 84
}
```

VMS 返回 `url`、`httpFlv`、`hls`。这证明旧 WebMims 把设备参数和算法代码交给 VMS，并把媒体播放地址返回前端；它不证明 VMS 内部究竟直连 AI、启动哪个进程或输出流是否已经有发布者。

需要特别注意：旧 DELETE 查询参数使用小写 `subtype`，而请求 JSON 使用 `subType`。兼容旧 VMS 时必须做协议测试，不能靠字段名猜测。

### 4.2 分析启动时机与原说法不一致

已证实：

- 行为任务新增时，源码中的 `StartVmsAnalysisVideo` 调用被注释。
- `analysis` 字段只有在“设备正在实时播放”且 `analysisType == 2` 时才随视频请求发送。
- 因此旧源码不是稳定的“新增行为任务后由定时器自动启动 AI”模型，而是把服务器分析和视频播放路径耦合。

这个耦合不应照搬。新系统应由行为任务的期望状态驱动 AI 任务，与是否有人打开播放页面无关。

### 4.3 AI 返回的是结构化检测结果，不只是视频地址

旧 MIMS 通过 WebSocket 接收：

```json
{
  "wst": "safehat",
  "data": {
    "image": "base64快照",
    "total": 1,
    "data": [
      {"x": 0, "y": 0, "w": 0, "h": 0, "score": 0.9, "class": "person"}
    ]
  }
}
```

`models/ws_model.go` 负责连接和重连，`behavior_model.go` 负责按任务、时段、ROI、灵敏度、持续时间和重复间隔做业务判定。

关键事实：图片解码、文件写入和 `addTaskData` 只发生在 `needAlarm` 为真之后。旧改造清单中“每条 WS 消息先写盘再判断”的说法是错误的。

### 4.4 哪些逻辑可以复用，哪些不能机械搬运

可复用：

- 算法代码映射的总体思路。
- 时间窗口、星期、ROI 中心点、置信度、持续确认、重复抑制的业务语义。
- 告警成功后保存图片、检测框和任务数据的链路。
- 断线重连和任务/设备绑定校验的思想。

不能未经测试机械搬运：

- `sprag_fold` 使用专门判定逻辑，不能被通用 class 分支直接替代。
- `heapblock` 的旧分支处于注释状态，不能把它列为“已支持”。
- 旧代码把每设备 WebSocket 映射到 `82 + channelNum`；该方案有端口碰撞、容量和暴露面问题，只适合做可选兼容适配器。
- 旧代码把设备口令发给 VMS。新链路优先让 VMS/ZLM 持有设备凭据，AI 只拿短生命周期或内网 RTSP 地址，减少凭据扩散。

## 5. 当前项目的真实状态

### 5.1 已经存在

- `/webMims/video` 查设备后调用 VMS，并把 `rtmp`、`httpFlv`、`hls` 返回前端。
- 前端 `player.vue` 使用返回的 `httpFlv`，`video-wrap.vue` 使用 `mpegts.js` 播放 FLV。因此分析视频只要也能稳定返回 `httpFlv`，播放器本身可复用。
- `vms-server` 已有 `/vms/live`、`/vms/video`、`/vms/analysis`、`/vms/status`。
- ZLM 控制器已有 `/control/pull`，能把源流注册进 ZLM。
- 实时告警模块每秒轮询 `s_mims_task_data` 并推送 WebSocket。
- `ai-server` 已有健康检查和内部任务 POST/GET/DELETE 骨架；开发板模式能注册 RTSP 到媒体服务。

### 5.2 尚未存在

- `ai-server` 的服务器 AI 模式目前明确返回 `501 / ErrProviderPending`。
- 没有 AI 部门 HTTP 客户端、正式任务合同、检测回调入口、旧 WebSocket 接收适配器、规则判断器、告警图片存储和告警落库实现。
- `ai-server` 未加入根 `compose.yaml`。
- 行为任务 CRUD 没有调用 `ai-server`，也没有持久化待处理事件或重启对账机制。
- 仓库没有完整 GB28181 SIP 注册、目录、INVITE/BYE、RTP/PS 解复用或会话映射实现。
- 仓库没有证据表明 AI 输出流的发布者已实现。

### 5.3 当前 `/vms/analysis` 的风险

当前 ZLM launcher 在带 `AIModel` 时会构造一个带 `ai-` 前缀的 `outputRtspUrl`，但实际执行的仍是源流拉取；代码中没有启动 AI/codec，也没有向该输出流发布数据的实现。

所以这个地址目前只是“预留地址字符串”，不是“可播放分析流”的证据。接口应改为以下两种之一：

- 在确认发布者就绪后才返回 `ready` 和播放地址；或
- 明确返回 `pending`，由状态接口/回调通知发布就绪。

不能让前端拿到一个格式正确但没有发布者的 URL 后无限重试。

### 5.4 当前实时事件兼容风险

后端当前固定发送 `wst: "border"`；前端全局 Alarm 插件也明确忽略非 `border` 消息。这说明 `border` 在现项目里实际兼任了“通用告警事件类型”。

旧清单建议后端立即按算法发送不同 `wst`，这会导致全局告警提示失效。第一阶段应保持 `wst: "border"` 兼容，真实算法仍从事件数据的 `jobType` 读取。若要改名，建议前后端一起迁移为语义更清楚的 `alarm`。

## 6. 现有改造清单的错误前提与缺口

| 原假设/表述 | 判定 | 结论与风险 |
|---|---|---|
| `/vms/video` 就是 AI 部门接口 | 错误归因 | 只证明 MIMS 调用 VMS；AI 部门合同未提供 |
| `streamUrl`、`X-AI-Token` 是既有字段 | 未证实 | 可作为草案，但不能据此实现生产客户端 |
| 新增行为任务会自动启动旧 VMS 分析 | 与源码不符 | 启动调用被注释，分析与实时播放耦合 |
| 每条检测消息先写图片再判断 | 错误 | 旧源码仅在确认告警后写盘和入库 |
| 把后端 `wst` 改成算法代码即可 | 会造成回归 | 当前前端只处理 `border` |
| 当前告警前后端链路已经完整 | 不完整 | 轮询存在，但缺 AI 入站、图片持久化和专用读取路由 |
| `/vms/analysis` 返回值就是现成分析视频 | 错误 | 当前没有输出流发布者 |
| 所有算法可走同一通用判定 | 风险高 | `sprag_fold` 专用，`heapblock` 未启用 |
| 输入 URL 可统一放宽到 RTSP/RTMP/HTTP | 角色混淆 | 拉流地址和 AI 发布地址必须分字段、分协议验证 |
| 每通道一个 WS 端口应作为新主协议 | 不推荐 | 端口容量、冲突、安全和运维成本高 |
| 代码量、工期、完成度百分比可精确估算 | 缺依据 | 在合同、DB、真实 AI 和 GB 设备未确认前只能阶段估算 |
| GB28181 只需保留 IP 和 RTP 端口配置 | 错误 | 缺 SIP 信令、媒体会话和 RTP/PS 接入实现 |

## 7. 推荐目标架构

```mermaid
flowchart LR
    DEV[摄像机 / NVR / GB28181 设备]
    GB[GB28181 信令与媒体接入]
    VMS[vms-server]
    CTL[ZLM 控制器\nlive-server1]
    ZLM[ZLMediaKit]
    WEB[WebMims API]
    AIS[ai-server\n任务编排 + 规则判定]
    AIP[AI 部门服务]
    DB[(MySQL)]
    UI[Web 前端]

    DEV -->|ONVIF/RTSP| VMS
    DEV -->|SIP + RTP/PS| GB
    GB --> ZLM
    VMS --> CTL --> ZLM
    WEB -->|期望任务状态| AIS
    AIS -->|输入 RTSP + 算法| AIP
    AIP -->|原始检测回调| AIS
    AIP -. 可选：发布分析流 .-> ZLM
    AIS -->|确认告警| DB
    WEB --> DB
    UI -->|HTTP-FLV/HLS| ZLM
    WEB -->|告警事件/图片地址| UI
```

核心约束：无论设备原始来源是 ONVIF、普通 RTSP 还是 GB28181，进入 AI 前都统一成 ZLM 中可定位的输入流。AI 不需要理解 GB28181。

## 8. 建议的 AI 部门协议草案

以下只用于推动双方评审，不能在未签字确认前当成真实接口。

### 8.1 创建或更新任务

建议使用幂等接口：

```http
PUT /api/v1/tasks/{jobId}
```

```json
{
  "jobId": "行为任务ID",
  "deviceUuid": "设备UUID",
  "configVersion": 3,
  "algorithmCode": "safehat",
  "source": {
    "protocol": "rtsp",
    "url": "rtsp://zlm-internal/live/source-stream"
  },
  "output": {
    "required": false,
    "protocol": "rtmp",
    "publishUrl": "rtmp://zlm-internal/live/ai-job-id"
  }
}
```

推荐由 Go 保留 ROI、时段、置信度、持续确认和重复抑制的最终裁决权。若 AI 为降低算力需要接收 ROI 或阈值，应把它们定义为优化提示，并明确不能替代 Go 的最终业务判断。

### 8.2 停止和查询

```http
DELETE /api/v1/tasks/{jobId}
GET /api/v1/tasks/{jobId}
```

停止必须幂等：任务已不存在仍可返回成功状态，避免删除重试形成僵尸任务。

### 8.3 检测回调

推荐统一回调，不为每个通道开一个监听端口：

```http
POST /internal/ai/callbacks/detections
```

```json
{
  "eventId": "AI侧全局唯一事件ID",
  "jobId": "行为任务ID",
  "deviceUuid": "设备UUID",
  "configVersion": 3,
  "algorithmCode": "safehat",
  "capturedAt": "2026-09-02T10:00:00.000+08:00",
  "image": {
    "mode": "url",
    "value": "http://ai-internal/evidence/event-id.jpg"
  },
  "detections": [
    {
      "class": "person_without_helmet",
      "score": 0.93,
      "box": {"x": 0.12, "y": 0.18, "w": 0.21, "h": 0.46}
    }
  ]
}
```

需要双方确定坐标是像素还是归一化、框是左上角宽高还是两点坐标、时间时区、类别字典和图片大小限制。Base64 可做旧协议兼容，但不应默认允许无限大小请求体。

### 8.4 状态回调

```http
POST /internal/ai/callbacks/status
```

状态至少应区分：`accepted`、`starting`、`running`、`degraded`、`stopped`、`failed`。如果需要分析视频，只有收到发布就绪并由 ZLM 验证流存在后，才能对外宣告 `running`。

### 8.5 鉴权与重放防护

`ai-server` 内部已有静态 Token 校验思路，但 AI 部门跨服务回调的真实安全要求未知。建议优先：

- 内网 mTLS；或
- 请求体签名 + 时间戳 + nonce/eventId，并设置允许时钟偏差；
- 所有密钥通过环境/密钥系统注入，不写进仓库或日志。

## 9. 视频如何展示

### 9.1 推荐默认方案：原视频 + 告警框/快照

AI 只返回结构化结果和证据图；前端继续播放普通 ZLM `httpFlv`，告警页面使用 `detBox` 叠框。这与旧 MIMS 的业务数据模型最接近，链路短、延迟和算力成本低。

### 9.2 可选方案：AI 标注视频

若业务明确要求连续“画框视频”：

1. `ai-server` 为任务预留唯一输出 stream ID。
2. AI 从 ZLM RTSP 拉取输入。
3. AI 通过双方确认的 RTMP 或 RTSP 发布地址把处理后视频推回 ZLM。
4. ZLM 确认发布者在线。
5. WebMims 返回该流对应的 `httpFlv`/`hls`。
6. 现有 `mpegts.js` 播放器直接复用。

建议给 `/webMims/video` 增加显式可选参数，而不是重载 `analysis` 字符串：

```json
{
  "uuid": "设备UUID",
  "subType": 1,
  "pushModel": 1,
  "streamRole": "analysis",
  "jobId": "行为任务ID"
}
```

`streamRole` 取 `camera` 或 `analysis`；响应仍保持 `rtmp`、`httpFlv`、`hls`，避免改播放器。找不到分析发布者时应返回明确的 `not_ready`，不能静默回落到错误流。

## 10. 回调、业务判断与数据库

### 10.1 入站处理顺序

```mermaid
sequenceDiagram
    participant AI as AI 部门
    participant AS as ai-server
    participant DB as MySQL
    participant WM as WebMims 实时模块
    participant UI as 前端

    AI->>AS: 检测回调 eventId/jobId/version/boxes
    AS->>AS: 鉴权、限流、大小和字段校验
    AS->>DB: 读取任务和设备绑定
    AS->>AS: 校验版本、时段、ROI、阈值、持续、重复间隔
    alt 不构成告警
        AS-->>AI: 202 accepted/no_alarm
    else 构成告警
        AS->>AS: 安全保存证据图
        AS->>DB: 事务写入告警与幂等标识
        AS-->>AI: 202 accepted/alarm
        WM->>DB: 增量轮询
        WM-->>UI: WebSocket 告警事件
    end
```

必须先校验再落证据图，避免无效帧造成磁盘放大攻击。图片文件名必须由服务端生成，禁止使用回调原始路径。证据目录必须挂持久卷，并增加容量、保留期和清理策略。

### 10.2 幂等与重启恢复

数据库不能只记录最终告警，还需要持久化 AI 任务运行态或等价的对账信息。建议新增一张运行态表，至少包含：

- `job_id`
- `desired_version`
- `provider_task_id`
- `desired_state` / `actual_state`
- 输入与输出 stream ID
- `last_error`
- `updated_at`

行为任务数据库提交后，再由持久化 outbox/对账器异步创建或删除 AI 任务，避免“数据库成功、AI 调用失败”形成不可恢复的分布式半状态。服务重启后按期望状态与 AI/ZLM 实际状态对账。

检测回调必须用 `eventId` 幂等。可在 `s_mims_task_data` 增加唯一来源事件字段，也可单建入站事件表；最终选型要以真实表结构和数据量为依据。

### 10.3 告警图片路由

当前前端按 `BASE_URL + md5` 读取图片，而当前后端没有明确的 AI 告警证据图路由。建议固定为类似：

```text
GET /webMims/photos/alarm/{safeGeneratedName}
```

数据库保存受控相对路径或图片 ID，不保存容器内的 `../photos` 路径。路由需做路径穿越防护、内容类型限制和缓存策略。

### 10.4 实时推送兼容

第一阶段：

- 保持 `wst: "border"`，避免破坏现有全局告警插件。
- `total` 改为真实事件条数或保持兼容定义，需和前端确认。
- 算法类型从事件的 `jobType` 读取。
- 图片由告警查询/证据路由加载，不强制在 WebSocket 中重复传 Base64。

第二阶段如要清理语义，应前后端同版本把通用事件名改成 `alarm`。

## 11. GB28181 的独立改造结论

现状中的 `gb28181` IP 和 RTP 端口范围只是配置占位，不等于已经支持 GB28181。完整链路至少包含：

- 平台角色：上级/下级平台或设备直连。
- SIP 域、设备/平台 ID、注册鉴权、心跳、目录查询。
- INVITE/BYE、SSRC 与通道/stream ID 映射。
- UDP/TCP 传输、RTP 端口分配、NAT 和防火墙。
- PS over RTP 解复用以及 H.264/H.265 兼容。
- 断流、重邀、超时回收和服务重启后的会话恢复。

建议链路：

```text
GB28181 设备 --SIP--> GB 信令组件
GB28181 设备 --RTP/PS--> ZLM 或媒体接入组件
ZLM 标准流 --RTSP--> AI 部门
ZLM 标准流 --HTTP-FLV/HLS--> 前端
```

实施前必须选择“由 ZLM 的 GB 能力承担 SIP/媒体”还是“引入独立 GB 网关后向 ZLM 转流”。不能仅根据当前端口配置决定。NMM、VDM 的所给升级包没有提供可复核源码，也没有证据表明它们承担这条信令链，因此第一阶段不应擅自修改它们。

## 12. 审核通过后的文件级改造边界

### 12.1 `ai-server`

- 新增 AI provider 接口和 HTTP 实现；把建议合同隔离在 adapter 中。
- 新增检测/状态回调 handler、鉴权、请求上限和幂等处理。
- 移植并测试 MIMS 的业务判定语义。
- 新增证据存储、告警仓储、运行态仓储和重启对账器。
- 将进程内 `runs` 视为缓存，不再作为唯一事实来源。
- 补齐配置、Swagger、单元测试和集成测试。

### 12.2 根 WebMims API

- 行为任务变更写入持久化 outbox 或期望状态，不在数据库事务中同步依赖 AI 网络调用。
- `/webMims/video` 可选支持 `streamRole + jobId`，保持旧请求兼容。
- 增加受控告警图片读取路由。
- 暂时保持实时事件 `wst: border` 兼容。

### 12.3 `vms-server` 与 ZLM 控制器

- 明确输入流注册、输出流预留、发布者就绪检查和会话回收。
- 修正 `/vms/analysis`：不再把合成 URL 当成已存在的分析流。
- 为 GB28181 接入提供稳定 stream ID，与普通 RTSP 输入统一映射。
- 不在 VMS 中复制 AI 规则判断逻辑。

### 12.4 部署

- 将 `ai-server` 加入 Compose/systemd 目标部署。
- 配置 WebMims、AI、ZLM 三方实际可达的内部地址；禁止把容器内 `127.0.0.1` 当跨容器地址。
- 持久化告警证据目录和运行态数据库。
- 配置健康检查、日志脱敏、超时、限流、磁盘水位和监控指标。

## 13. 实施顺序与验收门槛

### 阶段 0：合同和数据基线

- AI 双方签字确认任务、回调、鉴权、错误码、重试、图片和视频发布合同。
- 获取目标库 `SHOW CREATE TABLE` 与数据量/索引基线。
- 确认是否需要连续标注视频。
- 确认 GB28181 部署角色和真实设备参数。

未通过阶段 0，不进入生产实现。

### 阶段 1：判定器等价移植

- 为旧 MIMS 的时段、ROI、置信度、持续时间、重复间隔建立金样测试。
- 为每个实际启用算法建立 class 映射测试。
- 单独覆盖 `sprag_fold`；`heapblock` 在产品确认前标为未支持。

### 阶段 2：回调到告警闭环

- 完成鉴权、校验、幂等、判定、图片存储、数据库和实时推送。
- 前端可查看证据图和检测框。

### 阶段 3：任务生命周期

- 完成 provider adapter、outbox/对账、创建/更新/删除和故障恢复。
- AI 不可用时行为任务数据库仍保持一致，并能在恢复后自动收敛。

### 阶段 4：分析视频（仅在业务确认需要时）

- 验证 AI 真实发布、ZLM 发布者就绪、任务与流绑定、前端切换和断流提示。

### 阶段 5：GB28181

- 先完成设备到 ZLM 的单通道闭环，再复用同一 AI 输入合同。
- 覆盖注册过期、邀流、停流、重邀、H.264/H.265、UDP/TCP 和重启恢复。

### 必测场景

- 重复 `eventId` 不产生重复告警。
- 错误 job/device/algorithm 绑定被拒绝。
- 旧 `configVersion` 的迟到结果不污染新任务。
- ROI 内外、时间边界、星期、灵敏度、持续确认和重复间隔与金样一致。
- 超大图片、非法 Base64、越界框和路径字段被拒绝。
- AI 超时、回调重试、服务重启、ZLM 重启后能对账恢复。
- 分析视频无发布者时不返回伪“可播放”状态。
- 普通流和分析流不会串到其他设备/任务。
- GB28181 启用后，SIP 会话与媒体流释放一致。

## 14. 审核时需要给出的决定

以下问题不是实现细节，而是继续编码所需的输入：

1. “gb218”是否确认指 GB28181？系统在 GB 体系中扮演哪种平台角色？
2. “live-server 不用”是否只指旧目录 `live-server`，并允许保留当前 `live-server1` 作为 ZLM 控制器？
3. AI 部门服务器的真实接口文档、测试地址、鉴权和错误码是什么？
4. AI 是从 ZLM 主动拉 RTSP，还是要求 Go 推送帧/文件？“Go 发的是数据内容”具体指任务 JSON、图片帧还是视频流？三者不是同一合同。
5. AI 回传的是原始检测框、告警结果、分析视频地址，还是三者都有？
6. 是否必须展示连续标注视频？若不是，优先采用原视频 + 告警框/快照。
7. 若有分析视频，AI 支持向 ZLM 发布 RTMP 还是 RTSP？如何通知发布就绪？
8. 是否接受统一 HTTP 回调作为主协议，并把旧 per-channel WebSocket 仅做兼容？
9. 实际启用的算法及 class 字典是什么？`heapblock` 是否要求恢复？
10. 是否允许新增 AI 运行态/幂等表和告警证据持久卷？

## 15. 证据 → 发现 → 改造路径

| 证据 | 发现 | 改造路径 |
|---|---|---|
| 原升级包仅有二进制/配置 | VMS 内部 AI 实现不可源码审计 | 不伪造旧内部实现；用 provider adapter 对接正式合同 |
| MIMS `/vms/video` 传 `analysis` 并收媒体 URL | 旧入口把媒体与分析耦合 | 新任务生命周期与页面播放解耦 |
| MIMS WS 返回 boxes/image | Go 侧可保留最终业务判断 | 移植判定器，AI 返回原始检测结果 |
| 旧源码只在 `needAlarm` 后写盘 | 当前清单的写盘顺序错误 | 先校验和判定，再持久化证据 |
| 当前前端只处理 `wst=border` | 单改后端会丢全局告警 | 第一阶段兼容，后续前后端联合迁移 |
| 当前 VMS 只合成输出 URL | 分析视频没有已证实发布者 | AI 发布回 ZLM，并以 publisher readiness 为准 |
| 当前仅有 GB 配置结构 | GB28181 功能未落地 | 单列 SIP/媒体接入工作流，再统一成 ZLM RTSP |
| 当前 AI `runs` 在内存 | 重启和部分失败会丢状态 | 持久运行态 + outbox/对账器 |
| 没有权威 DDL | 直接写 SQL 风险不可控 | 先读取目标库真实表结构再定迁移 |

## 16. 验证记录与限制

已在当前工作区执行并通过：

- 根 Go 模块：`go test ./...`
- `ai-server`：`go test ./...`
- `vms-server`：`go test ./...`
- `live-server1`：`go test ./...`

这些结果只能说明现有单元测试通过，不能证明真实 AI、真实视频发布、目标数据库或 GB28181 设备端到端可用。

本次没有修改任何业务代码，没有读取被排除的 `live_server_Upgrade.tar.gz`，也没有连接生产数据库或真实 AI/GB28181 设备。
