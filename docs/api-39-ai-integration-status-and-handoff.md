# AI/算法对接现状、接口分工与交付清单

> 编写日期：2026-08-28  
> 依据：[api-38-ai-detection-algorithm-interface-audit.md](./api-38-ai-detection-algorithm-interface-audit.md)、当前 Gin、VMS、VDM、Live 和 Vue 源代码。  
> 阅读对象：AI/算法开发人员、Go 后端开发人员、联调和测试人员。  
> 本文只做分类和对接约定，不修改 `api-38`，也不代表下文“建议新增”的接口已经开发。

## 1. 一句话说明当前状态

当前已经完成的是“前端配置保存、设备和规则查询、摄像机抓图、普通视频流、报警历史读取和 WebSocket 展示框架”；只完成一部分的是“算法类型、VMS 分析进程入口、位置联动和报警链路”；完全没有完成的是“真实模型推理、Go 向 AI 下发任务、AI 向 Go 上报警报和图片、模型管理与运行监控”。

因此目前还不是完整 AI 系统。页面能配置规则，不等于规则已经传给算法；VMS 有 `/vms/analysis` 路由，不等于模型已经运行；报警页面能查询，不等于 AI 有报警写入入口。

## 2. 三类状态总表

### 2.1 已完成：现在可以直接使用

| 模块 | 已完成内容 | 接口/位置 | 数据是否真实 | AI 人员是否需要实现 |
|---|---|---|---:|---:|
| 设备管理 | 摄像机/NVR CRUD，保存 IP、厂家、分析类型、分析地址、通道、报警等级 | `GET/POST/PUT/DELETE /webMims/device` | 是 | 否，但 AI 要消费这些字段 |
| 分析节点选择 | 按分析类型返回 VMS/IMS 地址列表 | `GET /webMims/vms?analysisType=` | 是/配置项 | 否 |
| 行为规则 | 规则查询、新增、修改、删除 | `GET/POST/PUT/DELETE /webMims/behaviorJob` | 是 | 否，但 AI 要接收转换后的规则 |
| 设备规则 | 按设备读取规则和 ROI | `GET /webMims/behaviorJobDevice?id=` | 是 | 否 |
| 规则底图 | 从真实摄像机抓图并安全读取 | `POST /webMims/photo`、`GET /webMims/photos/cap/:name` | 是 | 否 |
| 普通视频 | Gin 调用 VMS 拉摄像机视频，返回 RTMP/FLV/HLS | `POST /webMims/video` → `POST /vms/video` | 是 | AI 可复用媒体接入方式 |
| Live 媒体服务 | RTMP、HTTP-FLV、HLS、流状态、RTMP Relay | `/stat/livestat`、`/control/push`、`/control/pull` | 是 | AI 需要决定是否从 Live 取流 |
| 报警历史读取 | 查询、处理、统计、导出真实报警表 | `/webMims/taskData...` | 是 | 否；AI 需要提供写入来源 |
| 报警 WebSocket | 从真实报警表读取新记录并向前端发送文本 JSON | `GET /ws`，消息 `wst=border` | 是 | 否；AI 需先把真实事件送到 Go |
| 位置配置 | 定位开关、设备位置、位置分析设备、相机关联、Excel 导入 | `/webMims/position/...`、`/mims/position/upload...` | 是 | AI 若做位置联动需要消费 |

“数据真实”表示这些接口读取或修改真实数据库、真实相机或真实媒体会话，不表示已经有真实 AI 推理结果。

### 2.2 部分完成：已有外壳，但不能当成 AI 已接通

| 模块 | 已有部分 | 还差什么 | 当前能否生产使用 |
|---|---|---|---:|
| 算法类型 | `GET /webMims/algorithm` 返回 9 个中文名称 | 缺稳定算法 ID、旧编码、版本、模型、类别表、参数定义、CRUD 和启停 | 否，只能作为前端下拉框 |
| 行为规则 | 已保存任务名称、算法名称、时段、ROI、阈值、灵敏度和 enable | 保存后没有通知 AI；修改/删除也没有同步、重试或状态 | 否，只有配置数据 |
| VMS 分析 | 当前有 `POST/DELETE /vms/analysis` 和 `/vms/status` | 模型白名单为空；旧 codec 源码、模型文件和依赖不完整；Gin 没有调用 | 否 |
| 旧 VMS 检测 | 旧包有 `GET /vms/detection?id=` | 当前 VMS 未复现；旧协议没有帧时间、任务版本和模型版本 | 否 |
| 位置联动 | 配置表和查询接口存在 | 没有根据位置变化自动启动/停止 AI 任务的完整调度器 | 否 |
| 报警链路 | Gin 能查询数据库并推 WebSocket | 没有 AI 报警接收接口、图片上传、幂等、认证和回调审计 | 否 |
| 报警图片 | 规则配置抓图可用 | 这是配置底图，不是报警图；WebSocket `image` 当前为空 | 否 |
| 后端图片分析 | 设备可以选 `analysisType=3`，能返回旧 IMS 地址 | 当前工作区没有真实 IMS 图片识别服务，也没有图片任务协议 | 否 |
| 前端分析 | 存在 `analysisType=1` 名称 | Vue 中没有浏览器模型加载和推理代码 | 否 |
| 多算法 | 有算法列表和单条 behaviorJob | 当前一台设备只允许一条规则，前端只有单个 `jobUuId` | 否，不支持一机多算法 |

### 2.3 未完成：需要 AI 和 Go 共同开发

| 未完成项 | 主要负责人 | 说明 |
|---|---|---|
| 真实 AI 推理服务 | AI | 视频解码、模型加载、推理、跟踪、ROI 判断、持续确认、重复报警控制 |
| 算法能力接口 | AI | 告诉 Go 支持哪些算法、版本、类别和参数 |
| AI 任务接收接口 | AI | 接受 Go 下发的设备、媒体源、算法、时段、ROI、阈值和版本 |
| AI 任务启停和状态接口 | AI | 启动、停止、删除、状态、错误、FPS、延迟和最后推理时间 |
| 任务同步客户端 | Go | behaviorJob 成功后调用 AI，处理版本、重试、失败状态和补偿 |
| 报警事件接收接口 | Go | AI 调用，Go 校验后写入 `s_mims_task_data` |
| 报警图片上传和读取 | Go | AI 上传图片，Go 返回 imageId，并提供安全读取地址 |
| 服务间鉴权 | 双方 | Token/mTLS、请求 ID、超时、重放保护和日志脱敏 |
| 算法编码表完善 | Go/AI | 恢复中文名称到内部编码的稳定映射，并保存版本和启停状态 |
| AI 运行状态展示/运维 | Go/AI | 节点健康、模型状态、任务状态、失败原因、GPU 和并发 |
| 位置联动调度 | Go | 根据位置事件计算应运行设备，幂等切换 AI 任务 |
| 端到端验收 | 双方 | 从前端配置到真实报警、图片、WebSocket 和历史查询 |

## 3. 已确认的 9 种算法编码

AI 服务和 Go 服务内部都应使用稳定编码。前端继续显示中文，不需要修改。

| 中文名称 | 必须使用的兼容编码 | 当前模型是否已取得 |
|---|---|---:|
| 区域入侵 | `border` | 否 |
| 安全帽检测 | `safehat` | 否 |
| 大块煤检测 | `block` | 否 |
| 堆煤检测 | `heapblock` | 否 |
| 护帮检测 | `sprag` | 否 |
| 护帮分级 | `sprag_fold` | 否 |
| 皮带站人 | `belt` | 否 |
| 异物石块 | `impurity` | 否 |
| 刮板机检测 | `chain` | 否 |

当前 `GET /webMims/algorithm` 只返回中文字符串。Go 后续需要在数据库或配置中保存 `name + code`，不能再依靠中文字符串猜编码。

## 4. 双方接口分工

### 4.1 AI/算法人员需要提供给 Go 的接口

AI 团队至少提供以下 7 个接口。建议统一前缀 `/ai/v1`，统一 JSON 错误格式。

| 方法 | 路径 | 用途 | 是否第一阶段必须 |
|---|---|---|---:|
| `GET` | `/ai/v1/health/ready` | 判断 AI 服务是否可接任务 | 是 |
| `GET` | `/ai/v1/algorithms` | 返回真实支持的算法和版本 | 是 |
| `PUT` | `/ai/v1/jobs/:jobId` | 幂等新增或更新完整任务配置 | 是 |
| `POST` | `/ai/v1/jobs/:jobId/start` | 启动已配置任务 | 是 |
| `POST` | `/ai/v1/jobs/:jobId/stop` | 停止任务但保留配置 | 是 |
| `DELETE` | `/ai/v1/jobs/:jobId` | 停止并删除任务 | 是 |
| `GET` | `/ai/v1/jobs/:jobId/status` | 返回运行状态和错误 | 是 |

AI 团队不需要实现 WebMims 前端接口，也不要要求前端直接调用 AI。前端仍然只调用 Go，Go 负责转换和下发。

### 4.2 Go 人员需要提供给 AI 的接口

| 方法 | 建议路径 | 用途 | 当前状态 |
|---|---|---|---|
| `POST` | `/webMims/internal/ai/images` | 上传报警图片，取得 `imageId` | 未开发 |
| `POST` | `/webMims/internal/ai/events` | 上报结构化报警事件 | 未开发 |
| `GET` | `/webMims/internal/ai/jobs/:jobId` | 可选：AI 重启后拉取单条期望配置 | 未开发 |
| `GET` | `/webMims/internal/ai/jobs` | 可选：AI 重启后按节点全量对账 | 未开发 |

第一阶段建议采用“Go 主动 PUT 任务 + AI 重启后由 Go 定时对账”，两个可选查询接口可以稍后增加。

## 5. AI 必须实现的接口详细协议

以下是双方可以直接据此开发的建议协议。它们目前尚未实现，正式开发前需要双方确认 base URL 和鉴权方式。

### 5.1 `GET /ai/v1/health/ready`

用途：Go 在下发任务前检查 AI 是否真正准备好，不能只检查进程端口。

成功响应：

```json
{
  "ready": true,
  "serviceVersion": "1.0.0",
  "nodeId": "ai-node-01",
  "time": "2026-08-28T10:00:00.000+08:00"
}
```

`ready=true` 至少表示：模型目录可访问、推理运行时初始化成功、媒体解码可用、任务存储可用。GPU 服务还应检查驱动和显存，而不是固定返回 true。

### 5.2 `GET /ai/v1/algorithms`

用途：AI 把实际能力提供给 Go；Go 再转换为现有前端需要的中文名称列表。

成功响应：

```json
{
  "total": 1,
  "list": [
    {
      "id": "algo-border-v1",
      "code": "border",
      "name": "区域入侵",
      "version": "1.0.0",
      "framework": "onnxruntime",
      "enabled": true,
      "supportsVideo": true,
      "supportsImage": false,
      "supportsRoi": true,
      "labels": [
        {"id": 0, "name": "person", "displayName": "人员"}
      ],
      "parameters": {
        "confidence": {"type":"number", "min":0, "max":1, "default":0.5},
        "sensitivity": {"type":"integer", "min":1, "max":10, "default":5}
      },
      "modelChecksum": "sha256:..."
    }
  ]
}
```

AI 必须保证 `code + version` 稳定且唯一。更换模型权重但不改版本会导致报警无法审计。

### 5.3 `PUT /ai/v1/jobs/:jobId`

用途：Go 幂等新增或更新任务。相同 `jobId + configVersion` 重试必须返回同一结果，不能重复创建推理线程。

请求头：

| 请求头 | 必填 | 含义 |
|---|---:|---|
| `Authorization: Bearer <token>` | 是 | 服务间认证；也可最终改为 mTLS |
| `Content-Type: application/json` | 是 | JSON |
| `X-Request-Id` | 是 | Go 生成的请求追踪 ID |

建议请求体：

```json
{
  "jobId": "behaviorJob的UUID",
  "configVersion": 12,
  "jobName": "173-2区域入侵",
  "enabled": true,
  "device": {
    "uuid": "s_mims_device.uuid",
    "deviceId": "设备业务编号",
    "name": "173-2",
    "manufacturer": "hk",
    "deviceType": "ipc",
    "ip": "192.168.100.120",
    "managementPort": 80,
    "userName": "admin",
    "password": "设备密码",
    "channelId": 1,
    "streamProfile": "sub",
    "nvr": null
  },
  "media": {
    "mode": "directDevice",
    "protocol": "rtsp",
    "rtspPort": 554
  },
  "algorithm": {
    "id": "algo-border-v1",
    "code": "border",
    "version": "1.0.0"
  },
  "schedule": {
    "timezone": "Asia/Shanghai",
    "weekDays": [1,2,3,4,5,6,7],
    "timeRanges": ["00:00:00~23:59:59"]
  },
  "roi": [
    {
      "enable": true,
      "points": [
        {"x":0.10,"y":0.20},
        {"x":0.80,"y":0.20},
        {"x":0.80,"y":0.80}
      ]
    }
  ],
  "parameters": {
    "illegalThreshold": 0,
    "confirmSeconds": 3,
    "repeatSeconds": 30,
    "sensitivity": 5,
    "confidence": 0.5
  },
  "alarm": {
    "level": 2,
    "eventCallback": "http://Go服务地址/webMims/internal/ai/events",
    "imageCallback": "http://Go服务地址/webMims/internal/ai/images"
  }
}
```

#### 设备字段规则

| 字段 | 必填 | 规则 |
|---|---:|---|
| `device.uuid` | 是 | 使用 WebMims UUID，所有事件原样带回 |
| `manufacturer` | 是 | 第一阶段支持 `hk`、`dh` |
| `deviceType` | 是 | `ipc` 或 `nvr` |
| `ip` | 是 | IPC 地址；走 NVR 时为 NVR 地址或使用 `nvr` 对象 |
| `managementPort` | 是 | 设备管理/ONVIF 端口，不等于 RTSP 或 SDK 端口 |
| `userName/password` | directDevice 模式是 | 只能在受信内网加密传输，日志严禁输出密码和完整带密码 URL |
| `channelId` | 是 | 建议统一从 1 开始；IPC 为空或 0 时 Go 转为 1，NVR 必须传真实通道 |
| `streamProfile` | 是 | `main` 或 `sub`，第一阶段建议 AI 默认用 `sub` |
| `media.rtspPort` | 是 | 海康通常 554；不能使用 VDM SDK 端口 8000 |

海康 RTSP 可按以下规则构造：

```text
rtsp://用户名:密码@IP:554/Streaming/Channels/{channelId}01   主码流
rtsp://用户名:密码@IP:554/Streaming/Channels/{channelId}02   辅码流
```

大华常见形式：

```text
rtsp://用户名:密码@IP:RTSP端口/cam/realmonitor?channel={channelId}&subtype=0|1
```

现场设备可能修改 RTSP 端口，所以正式表结构后续应增加独立 `rtspPort`，不能永久从管理端口猜测。

#### NVR 字段建议

设备通过 NVR 时，把当前 `nvrIp/nvrPassword/nvrChannel` 转换为：

```json
{
  "nvr": {
    "ip": "NVR地址",
    "port": 554,
    "userName": "NVR账号",
    "password": "NVR密码",
    "channelId": 17
  }
}
```

当前设备表没有独立 `nvrUserName`，现有 VMS 会复用设备 `userName`。这属于数据缺口，正式接多台 NVR 前需要补字段或确认现场账号一致。

#### 规则字段转换

| WebMims 原字段 | Go 下发给 AI | 转换方式 |
|---|---|---|
| `jobType="区域入侵"` | `algorithm.code="border"` | 查算法映射表，不能靠 AI 猜中文 |
| `areaCoordinate` JSON 字符串 | `roi` 数组 | Go 解析 `{region:[...]}` |
| `region[].enable=0/1` | `roi[].enable=false/true` | 转布尔值 |
| `region[].point[].x/y` | 原比例坐标 | 0～1，不能转像素后下发 |
| `execWeek="1,2,3"` | `weekDays:[1,2,3]` | 拆分、去重和排序 |
| `execTime` | `timeRanges` | 保持 `HH:mm:ss~HH:mm:ss` |
| `illegalConfirm` | `confirmSeconds` | 秒 |
| `repeatTime` | `repeatSeconds` | 秒 |
| `sensitivity` | `sensitivity` | 原值 1～10；映射规则由 AI 给出 |
| `enable=0/1` | `enabled=false/true` | 转布尔值 |
| 设备 `alarmLevel` | `alarm.level` | 1～4 |

`illegalThreshold` 的业务单位目前不清楚。AI 人员必须针对每种算法给出含义，例如人数、面积比例、像素、距离或连续帧数；在确认前 Go 只做非负整数透传。

成功响应：

```json
{
  "jobId": "规则UUID",
  "configVersion": 12,
  "accepted": true,
  "state": "configured",
  "algorithmCode": "border",
  "algorithmVersion": "1.0.0"
}
```

版本冲突响应建议使用 HTTP 409：

```json
{
  "code": "aiConfigVersionConflict",
  "msg": "received version 11, current version is 12",
  "requestId": "..."
}
```

### 5.4 `POST /ai/v1/jobs/:jobId/start`

- 请求体：`{"configVersion":12}`。
- AI 必须完成：校验配置、打开真实视频源、加载指定模型、启动推理循环。
- 成功响应：

```json
{
  "jobId": "规则UUID",
  "state": "running",
  "startedAt": "2026-08-28T10:00:00.000+08:00"
}
```

只有真实读取到视频帧且推理循环启动后才能返回 `running`。正在异步启动时返回 HTTP 202 和 `state=starting`，不能先返回假成功。

### 5.5 `POST /ai/v1/jobs/:jobId/stop`

- 请求体：`{"reason":"disabled|updated|deleted|manual","configVersion":12}`。
- 成功响应：`{"jobId":"...","state":"stopped"}`。
- 必须释放：拉流连接、解码器、推理队列、GPU/模型引用计数和结果发送协程。
- 重复 stop 应幂等返回 stopped。

### 5.6 `DELETE /ai/v1/jobs/:jobId`

- 先停止，再删除持久化配置。
- 已不存在也建议幂等返回 HTTP 200：`{"jobId":"...","deleted":true}`。
- Go 只有收到成功后才能把同步状态记为删除完成；AI 暂时不可用时需要后台重试。

### 5.7 `GET /ai/v1/jobs/:jobId/status`

成功响应至少包括：

```json
{
  "jobId": "规则UUID",
  "state": "running",
  "configVersion": 12,
  "algorithmCode": "border",
  "algorithmVersion": "1.0.0",
  "streamConnected": true,
  "lastFrameAt": "2026-08-28T10:01:00.100+08:00",
  "lastInferenceAt": "2026-08-28T10:01:00.080+08:00",
  "inputFps": 25.0,
  "inferenceFps": 12.5,
  "latencyMs": 45,
  "restartCount": 0,
  "lastError": null
}
```

状态建议限定为：`configured/starting/running/stopping/stopped/error`。不能只用进程 PID 判断 running。

## 6. Go 必须实现给 AI 的回调接口

本节接口当前全部未开发。AI 人员可以先按以下格式实现客户端，Go 人员按相同契约实现服务端。

### 6.1 `POST /webMims/internal/ai/images`

用途：AI 先上传报警原图或标注图，Go 返回稳定 `imageId`。不要把图片 base64 长期塞在报警 JSON 中。

请求：`multipart/form-data`。

| 字段 | 类型 | 必填 | 说明 |
|---|---|---:|---|
| `file` | file | 是 | JPEG 或 PNG |
| `eventId` | string | 是 | 与后续事件相同的全局唯一 ID |
| `jobId` | string | 是 | 行为规则 UUID |
| `deviceUuid` | string | 是 | 设备 UUID |
| `capturedAt` | RFC3339 string | 是 | 抓图时间，含毫秒和时区 |
| `sha256` | string | 是 | 文件 SHA-256，用于校验和去重 |

请求头必须包含 `Authorization`、`X-Request-Id`。

成功响应：

```json
{
  "imageId": "img-全局ID",
  "sha256": "...",
  "url": "/webMims/photos/alarm/img-全局ID"
}
```

Go 需要限制 MIME、魔数、字节数、图片尺寸和像素总量，服务端生成文件名。AI 不得传服务器本地路径。

### 6.2 `POST /webMims/internal/ai/events`

用途：AI 上报一次结构化报警。Go 校验、补全设备快照、写数据库，并由现有 `/ws` 推给前端。

请求：

```json
{
  "eventId": "evt-全局唯一ID",
  "jobId": "行为规则UUID",
  "deviceUuid": "设备UUID",
  "algorithmCode": "border",
  "algorithmVersion": "1.0.0",
  "configVersion": 12,
  "frameId": "camera-or-ai-frame-123456",
  "occurredAt": "2026-08-28T10:20:30.123+08:00",
  "alarmLevel": 2,
  "content": "警戒区域内检测到人员",
  "boxes": [
    {
      "x": 0.10,
      "y": 0.20,
      "w": 0.30,
      "h": 0.40,
      "score": 0.95,
      "class": 0,
      "label": "person"
    }
  ],
  "imageId": "img-全局ID",
  "extra": {}
}
```

字段规则：

| 字段 | 必填 | 规则 |
|---|---:|---|
| `eventId` | 是 | 全局唯一且可重试；Go 建唯一索引 |
| `jobId` | 是 | 必须存在且属于 `deviceUuid` |
| `deviceUuid` | 是 | 与任务配置一致 |
| `algorithmCode/version` | 是 | 必须与当前任务一致 |
| `configVersion` | 是 | 旧配置产生的迟到事件要明确标记或拒绝 |
| `frameId` | 是 | 用于同帧去重和问题定位 |
| `occurredAt` | 是 | 事件发生时间，不是 Go 收到时间 |
| `boxes` | 是 | 可以空数组，但每个坐标必须在 0～1 |
| `boxes[].class` | 是 | 模型类别整数 ID |
| `boxes[].label` | 建议是 | 便于跨版本审计；Go 前端兼容表可只保存 class |
| `imageId` | 建议是 | 无图报警时允许空，但需要写明原因 |

成功响应：

```json
{
  "eventId": "evt-全局唯一ID",
  "accepted": true,
  "duplicate": false,
  "alarmUuid": "s_mims_task_data.uuid"
}
```

同一 `eventId` 重试时返回 HTTP 200、`duplicate=true` 和原 `alarmUuid`，不能重复生成报警。

### 6.3 Go 写库和前端兼容转换

Go 收到 AI 事件后负责：

1. 根据 `jobId` 查询 behaviorJob，校验设备和算法。
2. 根据 `deviceUuid` 查询设备和区域，补充 `deviceIp/deviceName/placeId/alarmLevel`。
3. 把 `algorithmCode` 映射回前端中文 `jobType`。
4. 把 `boxes` 中前端支持的 `x/y/w/h/score/class` 保存到 `s_mims_task_data.boxes`。
5. 保存 `eventId/configVersion/algorithmVersion/frameId/imageId`。当前表缺这些字段，需要新增字段或独立事件扩展表。
6. 提交数据库事务后，由现有 `/ws` 轮询到新记录并发送 `wst=border` 文本 JSON。
7. 报警历史 `GET /webMims/taskData` 继续返回 `detBox`，不修改前端。

## 7. Go 调用 AI 的准确时机

### 7.1 新增规则

```text
前端 POST /webMims/behaviorJob
  -> Go 校验并保存规则
  -> Go 生成 configVersion=1
  -> PUT /ai/v1/jobs/:jobId
  -> enabled=1 时 POST /start
  -> 记录同步成功/失败状态
  -> 返回前端
```

建议第一阶段采用“数据库保存成功后同步 AI，AI 失败则规则保留但标记 syncError”，不要因 AI 暂时离线把用户规则永久丢失。需要后台重试和页面/日志可见状态。

### 7.2 修改规则

```text
前端 PUT /webMims/behaviorJob
  -> 数据库事务更新并 configVersion + 1
  -> PUT AI 完整新快照
  -> AI 原子替换配置
  -> enable=1 保持/恢复 running；enable=0 执行 stop
```

AI 不应接收“只改 sensitivity”之类的局部补丁；使用完整快照更容易对账。

### 7.3 删除规则

```text
前端 DELETE /webMims/behaviorJob?id=...
  -> 标记 deleting
  -> DELETE /ai/v1/jobs/:jobId
  -> AI 确认停止和释放
  -> Go 删除规则或完成软删除
```

当前代码会直接删数据库，后续开发需要调整。AI 离线时不能假装任务已经停止，应保留待删除记录并重试。

### 7.4 Go/AI 服务重启对账

- Go 启动后扫描所有 `enable=1` 规则，并与 AI job status 对账。
- AI 重启后不应自行恢复未知旧任务，除非其持久化配置版本与 Go 一致。
- Go 是业务期望状态的权威来源；AI 是实际运行状态的权威来源。
- 两边不一致时，以 Go 当前最高 `configVersion` 重新 PUT，再 start/stop。

## 8. 第一阶段建议只做的范围

为了尽快打通真实闭环，第一阶段建议限定：

- 只做 `analysisType=2` 后端视频分析。
- 只接海康 IPC，RTSP 554，单通道，辅码流。
- 只接 `border` 区域入侵一个算法。
- 一台设备保持一条 behaviorJob，暂不改前端为多算法。
- AI 直接拉设备 RTSP；联调稳定后再决定统一从 VMS/Live 取流。
- 支持 ROI、全周/时段、确认秒数、重复报警秒数、灵敏度和置信度。
- 完成事件图片、结构化框、报警入库、WebSocket 和历史查询。

第一阶段不应被以下内容阻塞：

- VDM 特征提取和比对；
- 后端图片 IMS；
- 浏览器前端分析；
- 位置联动自动切换；
- 其余 8 种算法；
- 报警前后录像。

## 9. AI 人员交付给 Go 的资料清单

AI 接口开发完成时，除了程序，还必须交付：

1. AI 服务 base URL、监听端口和启动/停止命令。
2. OpenAPI/Swagger 或与本文一致的接口文档。
3. 鉴权方式、Token 配置方式和 Token 轮换方案。
4. 全部算法的 `id/code/name/version`。
5. 每个算法的标签表 `class → label/displayName`。
6. 模型文件、配置文件、SHA-256 和版本说明。
7. CUDA/cuDNN/驱动/ONNX Runtime/TensorRT 等准确依赖版本。
8. 每种算法的输入尺寸、颜色格式、归一化和 NMS 参数。
9. `sensitivity=1～10` 的准确映射表。
10. `illegalThreshold` 的准确含义和单位。
11. 最小 GPU 显存、单卡最大路数、目标 FPS 和最大延迟。
12. 断流重连、模型异常、GPU OOM 的错误码和恢复策略。
13. 一套可重复的测试视频、期望框和期望报警结果。
14. AI 服务日志位置、指标地址和问题排查方式。
15. 确认是否允许同设备多算法、同模型多实例和动态模型更新。

## 10. Go 人员交付给 AI 的资料清单

Go 侧需要向 AI 团队提供：

1. 测试设备 UUID、厂家、类型、IP、管理端口、RTSP 端口和通道规则。
2. 临时测试账号密码的安全传递方式，不能写入 MD、Git 或普通日志。
3. behaviorJob 的真实测试规则和 configVersion。
4. 中文算法名称与稳定编码映射。
5. ROI 坐标格式和示例。
6. 报警等级、区域和设备字段的映射规则。
7. 图片上传和事件回调的可访问地址、鉴权 Token 和超时。
8. Go 回调接口的错误码、大小限制和重试约定。
9. WebSocket 最终展示格式和报警历史验收地址。
10. 联调环境的网络方向：Go 能否访问 AI、AI 能否访问相机和 Go 回调。

## 11. 统一错误响应和重试约定

双方新增内部接口统一使用：

```json
{
  "code": "aiJobNotFound",
  "msg": "job does not exist",
  "requestId": "与X-Request-Id一致",
  "retryable": false
}
```

建议状态码：

| HTTP | 场景 | 是否重试 |
|---:|---|---:|
| 400 | 字段格式、坐标、枚举错误 | 否，修配置 |
| 401/403 | Token 无效或无权限 | 否，告警运维 |
| 404 | 算法、任务、设备不存在 | 视业务处理 |
| 409 | configVersion 冲突、资源冲突 | 先对账再重试 |
| 413 | 图片或 JSON 太大 | 否，缩小数据 |
| 422 | 字段合法但算法不支持 | 否，换算法或参数 |
| 429 | AI 并发或限流 | 是，指数退避 |
| 500 | 未知内部错误 | 是，有限次数 |
| 502/503/504 | 模型、媒体或依赖暂不可用 | 是，指数退避 |

Go 调 AI 和 AI 调 Go 都建议：连接超时 3 秒、普通请求总超时 10 秒、模型启动接口可异步返回 202；重试必须使用同一个 `X-Request-Id` 和业务幂等 ID。

## 12. 安全要求

- 所有 AI 控制和回调接口只开放在受控内网，生产使用 TLS 或 mTLS。
- 摄像机密码、NVR 密码、Bearer Token、完整 RTSP URL 不进入普通日志。
- AI 不允许通过 HTTP 参数指定任意宿主机模型路径；模型必须通过白名单 ID 解析。
- 图片上传校验 MIME、文件魔数、尺寸和大小，服务端生成文件名。
- `eventId`、任务版本和时间戳用于防重放和重复报警。
- 删除任务、换模型和批量启停必须记录操作者、配置版本和结果。
- AI 容器只授予读取模型和必要设备/媒体网络的权限，不直接授予 WebMims 数据库管理员权限。

## 13. 端到端验收标准

第一阶段只有同时满足以下条件才算“AI 已对接完成”：

1. 前端创建一条区域入侵规则，Go 数据库出现真实 behaviorJob。
2. Go 成功向 AI PUT 同一 `jobId`，AI status 显示相同 `configVersion`。
3. AI 能连接指定海康相机并持续读取真实帧。
4. AI status 有真实 `lastFrameAt/lastInferenceAt/FPS/latency`。
5. 人员进入 ROI 并达到确认时间后，AI 只产生一次符合重复间隔规则的报警。
6. AI 上传真实报警图，Go 返回 imageId。
7. AI 上报真实 boxes，Go 幂等写入报警表。
8. 浏览器 `/ws` 收到文本 `wst=border`，没有 Blob/JSON.parse 错误。
9. 页面显示正确设备、算法中文名、报警时间、图片和检测框。
10. `GET /webMims/taskData` 能查询同一报警，刷新页面后仍存在。
11. 重复提交同一 eventId 不产生第二条报警。
12. 禁用规则后 AI 停止推理，删除规则后流和 GPU 资源释放。
13. AI 或 Go 重启后能够按 configVersion 自动对账恢复。
14. 摄像机断网、密码错误、模型不存在、GPU OOM 都返回明确错误，不能返回假成功。

## 14. 当前明确不能说“已完成”的内容

- 不能说真实 AI 算法已经接入。
- 不能说 `/vms/analysis` 当前能运行旧模型。
- 不能说 behaviorJob 保存后 AI 会自动生效。
- 不能说现有报警来自 AI；必须按数据库真实来源逐条确认。
- 不能把 VDM 四个固定空结果接口算作特征算法完成。
- 不能把 `POST /webMims/photo` 当成图片 AI 分析。
- 不能把 Live 有 publisher 当成模型推理成功。
- 不能把旧 VMS 固定返回的 `analysis-1111` 当成有效任务。
- 不能说当前支持一台相机同时配置多个算法。
- 不能说位置联动已经会自动启动或停止 AI。

## 15. 建议双方第一次评审会议直接确认的 10 个决定

1. 第一阶段是否确认只做海康 IPC + `border` + 辅码流。
2. AI 第一阶段直接拉 RTSP，还是必须从 VMS/Live 取流。
3. AI 服务的 base URL、端口和部署目录。
4. 服务间鉴权使用 Token 还是 mTLS。
5. `illegalThreshold` 在 `border` 算法中的确切含义。
6. 灵敏度 1～10 到 confidence/跟踪参数的映射。
7. ROI 是否允许多个区域，`enable=0` 区域是否下发。
8. 报警图片用原图、带框图还是两者都保存。
9. 一台相机多算法是本期还是后期需求。
10. 任务同步失败时前端显示、自动重试和人工重试方式。

