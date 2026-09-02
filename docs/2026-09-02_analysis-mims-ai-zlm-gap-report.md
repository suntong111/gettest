# MIMS AI 对接源码拆解与当前 Gin/ZLM 差距报告

> 分析日期：2026-09-02  
> 分析对象：`mims(1).zip` 与当前 `gin` 工作区  
> 状态：审核稿；本次只分析和写文档，未修改业务代码  
> 重要限制：旧 MIMS 能完整参考的是 AI 编排、结果接收和告警处理思路；压缩包中**没有可运行的 GB28181 接入实现**。

## 1. 先回答你画的流程是否正确

你描述的流程是 `mims(1).zip` 中“后端视频分析，`analysisType == 2`”的主要路径，整体判断基本正确：

```text
WebMims 保存行为任务到 s_mims_behavior_job
  ↓
WebMims 决定当前设备需要进行实时分析
  ↓
WebMims 调用 POST /vms/video
  请求附带设备信息、analysis、wsPort
  ↓
VMS 启动/复用媒体与算法链路
  返回 url、hls、httpFlv
  ↓
前端调用 /mims/video 时获得 httpFlv 并播放

同时：
WebMims 主动连接 ws://VMS_IP:(82+channelNum)/ws(82+channelNum)
  ↓
接收算法原始图片和检测框
  ↓
按任务、时段、ROI、置信度、数量、持续时间、重复间隔二次判断
  ↓
确认告警后保存图片并写 s_mims_task_data
  ↓
WebMims 在 :81/ws 向浏览器广播告警
```

但必须修正四点：

| 你的理解 | 源码结论 |
|---|---|
| 保存行为任务后就启动分析 | 不完全正确。新增任务只保存数据库、写内存并设置 `JobWsEnable`；直接启动 `StartVmsAnalysisVideo` 的代码被注释 |
| 只有前端播放时才分析 | 也不完全正确。普通页面播放会经过 `/mims/video`；此外采煤机位置变化会由 `vmsVideoControl` 主动启停当前一组分析摄像机 |
| 请求中的 `analysis` 来自前端 | 实际上 `PostVideo` 忽略前端传入值，服务端通过行为任务的 `JobTypeIms` 重新计算算法代码 |
| VMS 返回的就是 AI 处理后视频 | 返回了播放地址是事实；该地址究竟是原视频还是画框视频，只有 VMS 内部实现能证明，而压缩包没有 VMS 源码 |

因此，旧 MIMS 的关键设计不是“打开页面才创建算法任务”，而是：

1. 行为任务决定算法和业务规则。
2. 位置控制决定当前哪些设备应当开启服务器视频分析。
3. `/mims/video` 是统一的媒体启停入口。
4. AI/VMS 返回原始检测结果，MIMS 再做业务规则判断。

## 2. MIMS 实际存在的三种 AI 模式

设备字段 `analysisType` 决定分析位置，定义可从 `mims/src/models/device_model.go` 直接确认。

| `analysisType` | 源码注释 | 请求方向 | 结果方向 | 当前可复用程度 |
|---:|---|---|---|---|
| `0` | 不分析 | 只走普通 VMS 视频 | 无算法结果 | 当前 Gin 已基本具备 |
| `1` | 前端分析 | 不向 VMS 下发算法；设备本身预先运行算法 | MIMS 连接 `ws://设备IP:82/ws` | 只有特定智能摄像机协议一致时才能复用 |
| `2` | 后端视频分析 | MIMS 调用 VMS `/vms/video`，带 `analysis`、`wsPort` | MIMS 连接 VMS 每通道 WS | 本次最值得参考的路径 |
| `3` | 后端图片分析 | MIMS 定时抓取 ONVIF 图片，multipart POST 到 IMS | HTTP 同步返回检测框 | 如果 AI 部门支持图片接口，可独立复用 |

这三种模式不要合并成一个模糊的“AI 接口”。它们的生命周期、媒体输入和结果回传方式不同。

## 3. 行为任务是怎样保存和转成算法参数的

### 3.1 对外行为任务接口

旧 MIMS 路由定义在 `mims/src/routers/router.go`：

| 方法 | 路径 | 作用 |
|---|---|---|
| `POST` | `/mims/behaviorJob` | 新增任务 |
| `PUT` | `/mims/behaviorJob` | 修改任务 |
| `DELETE` | `/mims/behaviorJob?id={uuid}` | 删除任务 |
| `GET` | `/mims/behaviorJob?id={uuid}` | 查询任务 |
| `GET` | `/mims/algorithm` | 查询算法中文名称列表 |

任务结构位于 `mims/src/protos/behavior_protocol.go`：

```json
{
  "deviceUuid": "设备UUID",
  "jobName": "安全帽检测任务",
  "jobType": "安全帽检测",
  "areaCoordinate": "{\"region\":[...]}",
  "execWeek": "1,2,3,4,5,6,7",
  "execTime": ["00:00:00~23:59:59"],
  "illegalThreshold": 0,
  "illegalConfirm": 3,
  "repeatTime": 60,
  "sensitivity": 5,
  "enable": 1
}
```

### 3.2 算法名称不是直接使用任务中文名

`CaclImsJobType` 从 `server.conf` 的映射中把业务名称转换为 AI/VMS 使用的代码：

| 业务名称 | 下发/回传算法代码 |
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

这部分可以直接借鉴：数据库保存面向业务的 `jobType`，对接层转换成稳定的 `algorithmCode`。当前项目应把这张映射放到数据库或受控配置中，不应散落在 handler。

### 3.3 新增任务时做了什么

`AddJobRuntime` 的真实顺序是：

1. 根据 `deviceUuid` 查设备。
2. 生成任务 UUID。
3. 把设备名称、IP、VMS 地址和 `analysisType` 复制到内存任务。
4. 把执行时段拼成数据库字符串。
5. 计算 `JobTypeIms` 算法代码。
6. 写入 `s_mims_behavior_job`。
7. 放入内存 `JobBehaviorMgr`。
8. 模式 1/2：只设置设备 `JobWsEnable = true`，等待 WS 连接器建立连接。
9. 模式 3：启动约 1 秒一次的抓图分析定时器。

源码中模式 2 的直接启动调用被注释：

```go
// if jobBehavior.AnalysisType == 2 {
//     StartVmsAnalysisVideo(jobBehavior.DeviceUuid)
// }
```

所以不能照搬成“行为任务 INSERT 成功就等于 AI 任务运行成功”。当前 Gin 应补一个可恢复的任务编排状态，而不是继续依赖进程内布尔值。

### 3.4 修改和删除的限制

旧代码不允许直接修改任务的 `deviceUuid` 和 `jobType`，原因是这会改变推流、算法和 WS 连接。删除任务时：

- 先删数据库任务。
- 关闭设备/VMS 结果 WS。
- 模式 2 调用 `StopVmsAnalysisVideo`。
- 清除 `JobWsEnable`。
- 模式 3 停止图片轮询定时器。

这一限制可以保留：变更设备或算法应当按“停止旧任务 → 创建新版本任务”处理，避免旧结果写入新规则。

## 4. MIMS 怎样调用 VMS、传哪些参数

### 4.1 浏览器到 WebMims

浏览器调用：

```http
POST /mims/video?paasId={optional}
Content-Type: application/json
```

```json
{
  "cmd": "play",
  "uuid": "设备UUID",
  "subType": "sub",
  "pushModel": "lan",
  "analysis": ""
}
```

`analysis` 虽然存在于前端请求模型，但 `models.PostVideo` 没有直接信任它，而是依据服务器当前状态重新赋值。

### 4.2 WebMims 到 VMS

`clients.PostOnvifVmsVideo` 调用：

```http
POST http://{vmsUrl}/vms/video?paasId={paasId}
```

旧代码没有显式设置 JSON `Content-Type`，但请求体确实是 JSON。当前实现应正确设置 `Content-Type: application/json`。

完整请求字段：

```json
{
  "uuid": "设备UUID",
  "ip": "摄像机或NVR地址",
  "port": 80,
  "username": "设备用户名",
  "password": "设备口令",
  "manufacturer": "hk或dh",
  "subType": "sub",
  "channelId": 0,
  "pushModel": "lan",
  "analysis": "safehat",
  "deviceType": "ipc或nvr",
  "wsPort": 84
}
```

字段来源和作用：

| 字段 | 来源 | 作用 |
|---|---|---|
| `uuid` | 设备表 | 媒体/WS 会话身份 |
| `ip` | IPC IP；有 NVR 时改为 NVR IP | VMS 获取源视频 |
| `port` | 设备表 | ONVIF/设备访问端口 |
| `username/password` | IPC；有 NVR 时口令换成 NVR 口令 | VMS 访问设备 |
| `manufacturer` | 设备表 | 厂商 RTSP/通道规则 |
| `subType` | 页面或后台固定 `sub` | 主/辅码流 |
| `channelId` | IPC 默认为 0，大华直连加 1；NVR 使用 `nvrChannel` | 选通道 |
| `pushModel` | 页面或后台固定 `lan` | 选择内外网播放基址 |
| `analysis` | 行为任务映射得到的 `JobTypeIms` | 选择算法；空表示普通视频 |
| `deviceType` | 设备表 | IPC/NVR 区分 |
| `wsPort` | `82 + channelNum` | 告诉 VMS 在哪个端口提供识别结果 WS |

VMS 成功返回：

```json
{
  "url": "rtmp://媒体地址/live/流名",
  "hls": "https://媒体地址/live/流名.m3u8",
  "httpFlv": "https://媒体地址/live/流名.flv"
}
```

WebMims 只做字段名转换：

```json
{
  "rtmp": "来自VMS的url",
  "hls": "来自VMS的hls",
  "httpFlv": "来自VMS的httpFlv"
}
```

前端播放 `httpFlv`。这一段当前 Gin 已经基本复现。

### 4.3 停止视频

旧 MIMS 调用：

```http
DELETE http://{vmsUrl}/vms/video
  ?channelId=0
  &uuid={uuid}
  &subtype=sub
  &pushModel=lan
  &analysis=safehat
```

注意旧查询参数是小写 `subtype`，与 POST JSON 的 `subType` 不一致。当前项目如果兼容旧二进制 VMS，必须保留协议测试。

### 4.4 分析不是对所有摄像机永久开启

`position_model.go` 中 `vmsVideoControl` 根据采煤机位置和方向计算新的分析设备集合：

1. 读取位置关系或人工位置分析配置。
2. 计算当前附近需要分析的摄像机。
3. 与 `myVmsVideoAnaDevice` 旧集合做差集。
4. 对移出的设备调用 `StopVmsAnalysisVideo`。
5. 先更新当前集合。
6. 对新增设备调用 `StartVmsAnalysisVideo`。

`PostVideo` 只有在 `isRealtimePlayVideo(uuid)` 为真且设备为模式 2 时，才把 `analysis` 放进 VMS 请求。因此你描述的链路中还缺了“当前设备是否被选为分析设备”这一层。

当前 Gin 尚未复现这套位置驱动的 AI 启停逻辑。是否需要复现，要看本项目是否仍要求“只分析采煤机附近若干摄像机”。如果要求，这是 AI 任务编排的一部分，不是普通播放器功能。

## 5. MIMS 怎样接收算法结果

### 5.1 模式 2：连接 VMS WebSocket

设备的 VMS 地址形如 `host:6633`。MIMS 只取主机部分，按通道号计算：

```text
port = 82 + channelNum
url  = ws://{vmsHost}:{port}/ws{port}
origin = http://ai.com
```

例如 `channelNum = 2`：

```text
ws://192.168.1.185:84/ws84
```

连接器每 6 秒扫描一次在线且 `JobWsEnable` 的设备；断线后清空连接，下一轮自动重连。每个分析设备有一个永久读取 goroutine。

### 5.2 模式 1：直接连接智能摄像机

```text
ws://{cameraIp}:82/ws
```

MIMS 没有向摄像机发送行为任务或 ROI，仅假设摄像机已经按约定运行算法并输出相同消息格式。因此这不是通用 ONVIF 能力，只有厂商设备明确支持时才可使用。

### 5.3 VMS/摄像机返回的数据格式

```json
{
  "wst": "safehat",
  "data": {
    "image": "JPEG图片Base64",
    "total": 2,
    "data": [
      {
        "x": 0.12,
        "y": 0.18,
        "w": 0.20,
        "h": 0.45,
        "score": 0.91,
        "class": 0
      }
    ]
  }
}
```

`wst` 必须等于当前任务的 `JobTypeIms`，否则整条消息被忽略。

旧协议没有：

- `jobId`
- `deviceUuid`
- `eventId`
- `configVersion`
- 时间戳
- 签名或 Token

设备身份完全依赖“这个 WS 连接属于哪台设备”。这能工作，但不适合作为新的跨服务正式合同。

## 6. MIMS 怎样做二次规则判断

算法返回的是检测框，不是最终业务告警。`WsMessageHandle` 的处理顺序是：

1. 按 WS 连接找到设备。
2. 检查设备是否允许接收算法结果。
3. 找到设备关联的行为任务。
4. 检查任务启用状态、星期和执行时段。
5. 检查 `wst == JobTypeIms`。
6. 检查重复报警抑制时间。
7. 按算法 class 字典挑选目标框。
8. 根据灵敏度计算最低置信度。
9. 取检测框中心点，判断是否在启用 ROI 多边形内。
10. 判断目标数量是否超过 `illegalThreshold`。
11. 连续违规达到 `illegalConfirm` 秒才确认告警。
12. 告警后更新 `LastAlarmTimeMs`。
13. 只有确认告警后才解码图片、写文件、写数据库和广播前端。

### 6.1 置信度计算

```text
threshold = (10 - sensitivity) / 10
threshold 最低 0.1，最高 0.9
box.score 必须大于 threshold
```

这意味着灵敏度越高，允许的最低分越低。

### 6.2 ROI 判断

检测框中心点：

```text
pointX = x + 0.5 * w
pointY = y + 0.5 * h
```

使用 crossing-number 点在多边形算法。没有启用的 ROI 时，源码把全部画面视为有效区域。

### 6.3 算法 class 规则

| 算法 | 旧源码判定的违规 class |
|---|---|
| `invade` | `0` |
| `border` | `0,1,2,3,4` |
| `safehat` | `0`，表示未戴安全帽 |
| `block` | `0` |
| `sprag` | `0` |
| `belt` | `0` |
| `impurity` | `0` |
| `chain` | `0`，`1` 被视为水平/正常 |
| `sprag_fold` | 根据采煤机方向、前后护帮设备身份动态选择 class，不能按普通规则处理 |
| `heapblock` | 相关连续性代码整段注释，不能认为已支持 |

这部分是最应该复用的业务代码，但必须用测试移植，不能直接复制旧全局变量和 goroutine 结构。

## 7. 告警怎样保存数据库并推给前端

### 7.1 图片和数据库

确认告警后：

1. 生成 `{时间}_{jobUuid}.jpg`。
2. 把 WS 中的 Base64 图片解码到 `../photos/`。
3. `addTaskData` 生成告警 UUID。
4. 检测框 JSON 序列化到 `boxes`。
5. 插入 `s_mims_task_data`。
6. 更新大屏“最后告警视频设备”。

写入字段：

| 字段 | 来源 |
|---|---|
| `uuid` | 新生成告警 UUID |
| `jobId` | 行为任务 UUID |
| `jobType` | 业务任务类型 |
| `createTime` | WebMims 当前时间 |
| `status` | `normal` / `illegal` 状态 |
| `deviceIp` | 设备信息 |
| `deviceName` | 设备信息 |
| `boxes` | 违规检测框 JSON |
| `content` | 业务告警文案 |
| `md5` | 实际上是图片文件名，并非文件 MD5 摘要 |

旧包带的 `server.sql` 仍是 `s_mss_*` 老表，和源码实际使用的 `s_mims_*` 名称、字段不完全一致，不能把它当当前生产库权威 DDL。

### 7.2 WebMims 到浏览器

旧 MIMS 自己监听：

```text
ws://{webMimsHost}:81/ws
```

广播：

```json
{
  "wst": "safehat",
  "data": {
    "deviceUuid": "...",
    "deviceIp": "...",
    "deviceName": "...",
    "jobName": "...",
    "jobType": "安全帽检测",
    "alarmTime": "2026-09-02 10:00:00",
    "alarmMsg": "安全帽工服异常！",
    "areaCoordinate": "{...}",
    "total": 1,
    "image": "Base64",
    "data": []
  }
}
```

当前 Gin 没有直接在 AI 入站处理时广播，而是每秒轮询 `s_mims_task_data` 再通过现有 `/ws` 推送。这种方式可以保留，优点是数据库是事实来源、服务重启不依赖内存广播。

## 8. 图片 AI 接口也可以参考

模式 3 使用 `clients.ImsPhotoTest`：

```http
POST http://{imsUrl}/ims/test?id={deviceIp+jobType}
Content-Type: multipart/form-data
```

表单：

| 名称 | 内容 |
|---|---|
| `uploadfile` | ONVIF 抓取的 JPEG 文件 |
| `algType` | `safehat`、`border` 等算法代码 |
| `threshold` | 默认字符串 `0.5` |

响应字段采用大写：

```json
{
  "Total": 1,
  "DetBox": [
    {"X": 0.1, "Y": 0.2, "W": 0.3, "H": 0.4, "Score": 0.9, "Class": 0}
  ]
}
```

随后走与视频 WS 基本相同的二次规则判断和落库流程。

当前 Gin 已经能通过 ONVIF 抓图，但没有定时将图片发送给 AI。若 AI 部门同时提供图片算法，这条链可以作为视频分析不可用时的降级方案，不过会增加抓图延迟和设备压力。

## 9. 旧 MIMS 有没有 Token 或鉴权

结论：**旧 AI/VMS 对接链没有实际 Token。**

| 链路 | 旧源码鉴权状态 |
|---|---|
| 浏览器 → MIMS REST | `AuthHandler` 读取过 `X-Subject-Saas` / `X-Subject-Token`，但当前函数在校验前直接 `return nil`，实际放行 |
| MIMS → VMS `/vms/video` | 没有 Token、签名或认证 Header |
| MIMS → IMS `/ims/test` | 没有 Token、签名或认证 Header |
| MIMS → VMS/摄像机 WebSocket | 没有 Token；固定 Origin 为 `http://ai.com` |
| 浏览器 → MIMS `:81/ws` | 没有鉴权 |

不能因为旧系统没用 Token，就要求新系统也裸奔。当前项目已有两种服务间凭据：

- WebMims → VMS：可发送 `X-Subject-Saas`。
- WebMims → `ai-server`：设计为 `X-AI-Token`，从 `AI_INTEGRATION_TOKEN` 注入。

但当前 `X-AI-Token` 只保护 WebMims 调用 `ai-server`，**不等于 AI 部门接口已经有鉴权**。`ai-server` → AI 部门以及 AI 部门 → 回调的 Token/签名仍需双方正式确认。

## 10. GB28181：压缩包里实际有什么

这里必须直接纠正：`mims(1).zip` 没有可复用的 GB28181 主链路。

实际只发现：

1. `models/ptz_model.go` 中有 `PtzGb28181Control` 草稿。
2. 该函数连同 `sip` import 被整段注释。
3. 压缩包没有 `sip` 包。
4. `behavior_model.go` 中调用 `GbsPhotoCapture`、`GbsPhotoDownload` 的抓图函数也在整段注释内。
5. 压缩包没有这两个 client 函数的实现。
6. `video_model.go` 只处理 `ProtocolType == "onvif"`，没有 GB28181 视频分支。
7. 没有 REGISTER、MESSAGE Catalog、INVITE、ACK、BYE、SSRC、RTP/PS 解复用或通道到媒体流的映射代码。

所以：

- AI 规则判断代码可以复用。
- `/vms/video + analysis + wsPort` 的旧协议可以参考。
- GB28181 不能从这个 ZIP 直接复用，只能看到系统曾预留过意图。

当前项目也只是 `vms-server` 中保存了 `gb28181` IP/RTP 端口配置，Compose 给 ZLM 配置了 RTP proxy 端口和范围。配置端口不等于完成 GB28181；仍缺 SIP 信令和媒体会话控制。

## 11. 当前 Gin 已经复现了什么

### 11.1 行为任务

已经有：

- `/webMims/behaviorJob` CRUD。
- 写入、读取 `s_mims_behavior_job`。
- 任务字段和输入校验。
- ONVIF 抓图及安全随机文件名。

缺少：

- 行为任务创建/启用后通知 `ai-server`。
- 删除/禁用后停止 AI 任务。
- 任务版本和旧回调隔离。
- 位置变化驱动分析摄像机集合启停。

### 11.2 普通视频

已经有完整路径：

```text
前端 POST /webMims/video
  → Gin 查询 s_mims_device
  → POST /vms/video
  → vms-server 解析厂商 RTSP
  → POST live-server1 /control/pull
  → ZLM addStreamProxy
  → VMS 确认 publisher 后返回 url/httpFlv/hls
  → Gin 返回前端
  → mpegts.js 播放 httpFlv
```

这部分不应推倒重写。

### 11.3 与旧 MIMS 视频请求相比缺少的字段

当前 `internal/video.VMSVideoRequest` 没有：

- `analysis`
- `wsPort`

这是有意把普通视频和 AI 分开的结果。建议继续分开，不要为了形式对齐又把 AI 强塞回普通 `/webMims/video`。播放器接口只负责选普通流或分析结果流。

### 11.4 `ai-server`

已经有：

- `POST /internal/ai/tasks`
- `GET /internal/ai/tasks/{jobId}`
- `DELETE /internal/ai/tasks/{jobId}`
- `X-AI-Token` 常量时间比较。
- 从数据库读取任务和设备信息。
- 校验任务启用、设备绑定和 `analysisType == 2`。
- 开发板模式：给定 `boardRtspUrl` 后调用 `live-server1 /control/pull`，返回 ZLM 的 HTTP-FLV/HLS。

缺少：

- 服务器模式目前直接返回 `501 AI_PROVIDER_CONTRACT_PENDING`。
- 没有调用 AI 部门任务接口。
- 没有把 ZLM 输入 RTSP 传给 AI 部门。
- 没有 AI 回调或 WS 结果客户端。
- 没有 MIMS 规则判断器。
- 没有保存告警图片和插入 `s_mims_task_data`。
- 运行任务只放内存 `runs`，重启会丢。
- 没有加入根 `compose.yaml`。

### 11.5 `live-server1` 和 ZLM

现在必须保留并使用的是 `live-server1` 目录构建出来的 `live-controller`，它不是旧 live-server 媒体进程，而是 ZLM 的受控兼容层。

可直接复用：

| 接口 | 当前作用 | AI 场景用途 |
|---|---|---|
| `POST /control/pull` | 拉一个 RTSP 到 ZLM | 拉摄像机源流，或拉 AI 返回的结果 RTSP |
| `DELETE /control/pull` | 关闭指定拉流代理 | 停止 AI 输入/结果流 |
| `GET /stat/livestat` | 查询真实 publisher | 判断输入或分析视频是否真正就绪 |
| `POST /control/push` | 把 ZLM 某流推到 RTSP/RTMP 目的地 | AI 部门要求主动推流时可用，但不应作为默认方案 |

`/control/pull` 已实现相同 stream/source 的幂等复用、引用计数、冲突检查和 ZLM publisher readiness，这部分比旧 MIMS 的固定流名和定时重试更可靠。

当前 VMS `/vms/analysis` 的问题是：它能在 ZLM 建输入流，却只是字符串拼出 `outputRtspUrl`，没有任何进程向该地址发布视频。因此不能把当前 `outputRtspUrl` 当成已经存在的分析流。

## 12. 当前项目与旧 MIMS 的逐项差距

| 能力 | 旧 MIMS | 当前 Gin/ZLM | 结论 |
|---|---|---|---|
| 行为任务 CRUD | 有 | 有 | 已复现 |
| 中文任务名转算法代码 | 配置映射 | 没有完整 AI 映射链 | 需要补 |
| 普通视频 | MIMS→VMS→旧媒体服务 | Gin→VMS→live-server1→ZLM | 已复现且更清晰 |
| 视频 AI 启动 | `/vms/video` 带 `analysis/wsPort` | `ai-server` server 模式 501 | 核心缺口 |
| AI 输入流 | VMS 内部处理，源码不可见 | ZLM 已能提供 RTSP | 基础具备，尚未传给 AI |
| AI 结果 | 每设备/通道 WS | 无 | 需要正式回调或兼容 WS |
| 二次规则判断 | 完整 | 无 | 可从 MIMS 移植 |
| 告警图片 | Base64 写 `../photos` | 只有普通抓图目录 | 需建告警证据存储 |
| 告警入库 | `s_mims_task_data` | 只有查询和 WS 轮询 | 需新增写入端 |
| 前端广播 | 直接 WS 广播 | DB 增量轮询再广播 | 可保留当前方式 |
| 分析视频 | VMS 返回地址，内部不透明 | 当前只合成伪输出地址 | 需按 AI 真实协议接通 |
| 服务鉴权 | 基本没有 | 内部 Token 骨架已有 | 新链路必须补齐 |
| 位置动态分析 | 有 | 未接入 AI 生命周期 | 业务需要时补 |
| GB28181 | 只有注释草稿 | 只有配置/RTP 端口 | 两边都未完成 |

## 13. 推荐怎样对接 AI 部门

### 13.1 推荐主链

旧 MIMS 的“参数、结果、规则”可以借鉴，但媒体部分应适配现在的 ZLM：

```mermaid
sequenceDiagram
    participant UI as 前端
    participant WM as WebMims Gin
    participant AS as ai-server
    participant VMS as vms-server
    participant LC as live-server1
    participant ZLM as ZLMediaKit
    participant AI as AI部门
    participant DB as MySQL

    UI->>WM: 创建/启用行为任务
    WM->>DB: 保存 s_mims_behavior_job
    WM->>AS: POST /internal/ai/tasks + X-AI-Token
    AS->>VMS: 获取并注册设备输入流
    VMS->>LC: POST /control/pull
    LC->>ZLM: addStreamProxy
    ZLM-->>LC: publisher ready
    LC-->>VMS: inputRtspUrl
    VMS-->>AS: inputRtspUrl
    AS->>AI: 创建AI任务：算法 + inputRtspUrl + callback
    AI-->>AS: providerTaskId / accepted
    AI->>AS: 检测结果回调
    AS->>AS: MIMS规则二次判断
    AS->>DB: 确认告警后写图片和 s_mims_task_data
    WM->>DB: 增量轮询
    WM-->>UI: /ws 告警
```

关键原则：

- Go 发送给 AI 的不是视频字节，而是**任务参数和 AI 可拉取的 ZLM RTSP 地址**。
- AI 返回原始检测框；Go 保留最终告警判断。
- 是否返回分析视频地址取决于 AI 部门真实能力，不能从旧 MIMS 推断。

### 13.2 WebMims 到 `ai-server`

当前接口可以继续使用：

```http
POST /internal/ai/tasks
X-AI-Token: {内部服务令牌}
Content-Type: application/json
```

```json
{
  "jobId": "行为任务UUID",
  "deviceUuid": "设备UUID",
  "mode": "server"
}
```

不要让 WebMims 再重复发送 ROI、密码和所有任务字段；`ai-server` 已经能按 `jobId` 从同一个数据库读取，减少两份参数不一致。

### 13.3 `ai-server` 到 AI 部门的合同草案

真实路径、Header 名称必须以 AI 部门文档为准。建议的请求内容为：

```json
{
  "clientTaskId": "行为任务UUID",
  "deviceId": "设备UUID",
  "algorithm": "safehat",
  "source": {
    "protocol": "rtsp",
    "url": "rtsp://ZLM地址/live/source-stream"
  },
  "callback": {
    "detectionUrl": "https://ai-server/internal/ai/callbacks/detections",
    "statusUrl": "https://ai-server/internal/ai/callbacks/status"
  },
  "outputVideo": {
    "required": false
  }
}
```

建议默认不把摄像机用户名/密码发给 AI 部门，AI 只访问 ZLM。这样设备协议、NVR 厂商规则和口令只留在 VMS/媒体层。

ROI、灵敏度和持续时间默认不必发给 AI，因为旧 MIMS 也是在 Go 侧二次判断。若 AI 部门为了减少检测量必须接收 ROI，可额外发送，但 Go 仍需做最终校验。

### 13.4 AI 检测结果回调草案

```json
{
  "eventId": "AI侧唯一事件ID",
  "providerTaskId": "AI侧任务ID",
  "clientTaskId": "行为任务UUID",
  "deviceId": "设备UUID",
  "algorithm": "safehat",
  "configVersion": 3,
  "capturedAt": "2026-09-02T10:00:00+08:00",
  "imageBase64": "...",
  "detections": [
    {"x": 0.1, "y": 0.2, "w": 0.3, "h": 0.4, "score": 0.92, "class": 0}
  ]
}
```

相比旧 WS，必须增加 `eventId/jobId/deviceId/configVersion/time`，才能处理重试、迟到消息、任务变更和多实例部署。

### 13.5 Token 怎样设计

分三层，不要共用一个 Token：

| 链路 | 建议 |
|---|---|
| WebMims → `ai-server` | 保留当前 `X-AI-Token` |
| `ai-server` → AI 部门 | 使用 AI 部门提供的 Bearer/API Key 或 mTLS，单独配置 |
| AI 部门 → `ai-server` 回调 | 使用独立回调签名密钥，至少校验时间戳、签名和 `eventId` |

旧 MIMS 没有 Token 只是旧实现事实，不是值得复用的设计。

## 14. AI 返回的视频地址怎样处理

你提到“Go 发数据内容，接收分析流视频地址”。如果 AI 部门确实返回一个结果 RTSP 地址，当前 `live-server1` 已经非常适合复用。

### 14.1 AI 返回结果 RTSP：推荐优先支持

```text
AI 返回 resultRtspUrl
  ↓
ai-server 调用 POST live-server1 /control/pull
  app = live
  name = ai-{jobId}
  url = resultRtspUrl
  ↓
live-server1 拉入 ZLM 并等待 publisher ready
  ↓
ai-server 保存结果流名和状态
  ↓
WebMims /webMims/video 选择 analysis 流
  ↓
返回 https://媒体地址/live/ai-{jobId}.flv
  ↓
现有 mpegts.js 直接播放
```

当前 `ai-server` 的开发板模式已经做了大部分相同操作：拿到 `boardRtspUrl` 后注册到 `live-server1` 并生成 HTTP-FLV/HLS。应把 `OpenBoard` 重构成通用 `OpenResultStream`，服务器 AI 返回 RTSP 时直接复用，而不是再写一套媒体客户端。

### 14.2 AI 要求推送到指定地址

如果 AI 不提供拉流结果地址，而是要求系统给它一个发布地址，则需要：

1. 给任务预留 `live/ai-{jobId}`。
2. 把 ZLM 的 RTMP/RTSP 发布地址发给 AI。
3. AI 向 ZLM 发布处理后视频。
4. `live-server1 /stat/livestat` 验证 publisher 存在。
5. 验证完成后才把 HTTP-FLV 返回前端。

当前代码尚不具备“等待外部 AI 发布者”的专门接口，需要在 `live-server1` 增加只检查/等待 publisher 的能力；不能继续使用 VMS 当前简单拼出的 `outputRtspUrl`。

### 14.3 不需要连续画框视频

如果业务只要求告警证据，最简单可靠的是：

- 前端继续播放普通摄像机 HTTP-FLV。
- AI 只返回快照和检测框。
- 告警详情叠加检测框。

这与 MIMS 的数据库模型最接近，也能先完成闭环。是否必须连续分析视频需要你和 AI 部门明确确认。

## 15. 具体需要修改哪些地方

### 15.1 根 WebMims Gin

`internal/behaviorjob`：

- 新增任务成功后写入“AI 期望状态/outbox”，不要在数据库事务里直接阻塞调用 AI。
- 更新启用、禁用和删除时更新期望状态。
- 设备或算法变化继续禁止原地修改，或递增 `configVersion` 后重建任务。
- 如果仍需跟机分析，将 `position_model` 的设备集合差分思想移植为独立调度器。

`internal/video`：

- 普通视频请求保持不变。
- 增加可选的 `streamRole: camera|analysis` 和 `jobId`。
- `analysis` 模式从 AI 运行态表获取已经 ready 的结果 stream，不把任务参数重新下发给 VMS。
- 响应继续使用 `rtmp/httpFlv/hls`，前端播放器无需重写。

`internal/realtime`：

- 保留从 `s_mims_task_data` 增量推送。
- 第一阶段保持 `wst: border`，因为当前全局 Alarm 插件只接受该值。
- `total` 应改为检测框实际数量。
- 图片使用告警证据路由，不必把 Base64 再塞进 WS。

新增告警图片路由：

```text
GET /webMims/photos/alarm/{serverGeneratedName}
```

### 15.2 `ai-server`

需要新增：

- `Provider` 接口：Create/Update/Get/Stop AI 任务。
- AI 部门 HTTP adapter 和独立认证配置。
- 从任务中文名或任务表映射 `algorithmCode`。
- 获取 ZLM 输入 RTSP 的媒体编排步骤。
- 检测结果和状态回调 handler。
- 从 MIMS 移植的 rule evaluator。
- 告警证据存储和 `s_mims_task_data` writer。
- `eventId` 幂等、`configVersion` 校验。
- 持久化运行态和重启对账，不再只使用内存 `runs`。
- AI 返回结果 RTSP 时复用 `live-server1 /control/pull`。

当前 `X-AI-Token` 可以直接保留，但只用于 WebMims 到 `ai-server`。

### 15.3 `vms-server`

建议把职责收窄为“设备源流 → ZLM 输入流”：

- 复用现有厂商/NVR RTSP 解析。
- 为 `ai-server` 提供明确的输入流注册接口和真实 `inputRtspUrl`。
- 删除或修正 `/vms/analysis` 的伪输出流语义。
- 不在 VMS 中再实现 ROI、阈值和告警入库。

可以继续兼容旧 `/vms/video`，但新 AI 编排不要依赖 `wsPort` 固定端口模型，除非 AI 部门只支持旧 VMS WS 协议。

### 15.4 `live-server1`

大部分不需要改：

- 保留 `/control/pull`、`/control/push`、`/stat/livestat`。
- 输入 RTSP 和 AI 返回的结果 RTSP 都用 `/control/pull` 管理。
- 如果 AI 是推送模式，再增加“预留流 + 等待 publisher ready”接口。
- 管理端口当前没有自身 Token；生产环境至少应限制为回环/内网，或增加服务认证。

### 15.5 Compose

- 把 `ai-server` 加入根 `compose.yaml`。
- 配置 `AI_INTEGRATION_TOKEN`。
- 配置 AI provider 地址、provider 凭据和回调公开地址。
- 配置持久化告警图片卷。
- 确保 AI 部门能访问 ZLM 对外 RTSP 地址，不能给它容器内 `127.0.0.1`。
- 保留 `zlm` 和 `live-controller`；它们是当前媒体链核心。

## 16. 哪些可以直接复用、哪些只能借鉴

| 旧 MIMS 内容 | 处理意见 |
|---|---|
| 行为任务字段与算法映射 | 直接复用语义 |
| 时段、星期、灵敏度、ROI、数量、持续确认、重复抑制 | 迁移并建立金样测试后复用 |
| 算法 class 映射 | 与 AI 部门新模型字典核对后复用 |
| `sprag_fold` 特殊业务判断 | 单独移植，不并入普通规则 |
| `heapblock` | 不直接复用，旧实现被注释 |
| `/vms/video` 请求字段 | 作为理解旧 VMS 的兼容参考 |
| 每通道 `82+channelNum` WebSocket | 仅在 AI 部门明确要求旧协议时兼容 |
| 6 秒 WS 重连 | 可参考重连思想，不复制每设备死循环结构 |
| 告警后写图、写 `s_mims_task_data` | 复用数据语义，重写安全存储和事务 |
| 浏览器 `:81/ws` 直接广播 | 不复制；保留当前 Gin 的数据库增量推送 |
| IMS multipart 图片接口 | AI 部门接口相同时可直接做 adapter |
| 无 Token 的内部调用 | 不复用 |
| GB28181 注释草稿 | 不可复用 |

## 17. 开始编码前必须拿到的信息

1. AI 部门创建、停止、查询任务的真实接口文档。
2. AI 输入是拉取 ZLM RTSP，还是系统向 AI 推流。
3. AI 结果是 HTTP 回调、WebSocket，还是两者都支持。
4. 结果是否包含图片、检测框和连续结果视频地址。
5. 如果返回结果视频，协议是否为 RTSP，地址生命周期如何定义。
6. AI provider 和回调分别使用什么认证方式。
7. 坐标是归一化还是像素，class 字典是什么。
8. 是否仍需根据采煤机位置只启动附近摄像机分析。
9. 是否必须复现模式 3 的图片分析。
10. GB28181 由哪个组件承担 SIP 信令；`mims(1).zip` 无法提供这部分实现。

拿不到上述信息时，可以先开发 provider 接口、规则判断器、告警存储和模拟 adapter，但不能声称真实 AI 已对接完成。

## 18. Evidence → Finding → Path

### Evidence

| ID | 源码位置 | 不可变观察 |
|---|---|---|
| E-001 | `mims/src/models/video_model.go` | 模式 2 且设备在实时分析集合中时，`analysis` 才被加入 `/vms/video` 请求 |
| E-002 | `mims/src/protos/video_protocol.go` | 旧 VMS 请求包含 `analysis` 和 `wsPort`，响应包含 `url/hls/httpFlv` |
| E-003 | `mims/src/models/device_model.go` | 模式 2 WS 地址为 `ws://vmsHost:(82+channelNum)/ws(82+channelNum)` |
| E-004 | `mims/src/models/ws_model.go` | MIMS 读取 WS JSON，断线后由 6 秒扫描器重连 |
| E-005 | `mims/src/models/behavior_model.go` | 检测结果经过时段、ROI、分数、数量、持续和重复判断，告警后才写图入库 |
| E-006 | `mims/src/clients/ims_client.go` | 图片 AI 使用 `/ims/test` multipart 接口且无 Token |
| E-007 | `mims/src/models/ptz_model.go` | GB28181 PTZ 和 `sip` import 均被注释 |
| E-008 | `mims/src/models/video_model.go` | 视频路径只处理 `ProtocolType == onvif` |
| E-009 | `internal/video/*`、`vms-server/internal/live/*` | 当前普通视频已通过 VMS 和 live-server1 注册到 ZLM |
| E-010 | `ai-server/internal/task/service.go` | 当前服务器 AI 模式返回 `ErrProviderPending` |
| E-011 | `live-server1/internal/control/controller.go` | 当前已有幂等 RTSP 拉流、publisher readiness 和状态查询 |
| E-012 | `vms-server/internal/live/zlmediakit_launcher.go` | 当前分析输出地址仅由字符串拼接，没有输出流生产者 |

### Findings

| ID | 发现 | 证据 | 置信度 |
|---|---|---|---|
| F-001 | 你描述的是旧 MIMS 模式 2 主链路，但漏了位置驱动的分析设备选择 | E-001、E-002 | 高 |
| F-002 | 旧系统把 AI 原始结果交给 Go 二次业务判断，而不是直接落 AI 告警 | E-004、E-005 | 高 |
| F-003 | 当前普通 ZLM 视频已完成，核心缺口是 AI provider、结果入站和告警写入 | E-009、E-010 | 高 |
| F-004 | `live-server1` 可直接承接 AI 返回的结果 RTSP，无需新写媒体服务 | E-011 | 高 |
| F-005 | 当前 `/vms/analysis` 返回的输出 URL 不能代表分析视频已存在 | E-012 | 高 |
| F-006 | 旧 MIMS AI 链没有可复用 Token；新系统必须另定正式鉴权 | E-002、E-003、E-006 | 高 |
| F-007 | `mims(1).zip` 没有可运行 GB28181 接入，不能据此复现 SIP/媒体链 | E-007、E-008 | 高 |

### Path

```text
行为任务提交
  → 持久化期望状态
  → ai-server 获取 VMS/ZLM 输入 RTSP
  → 调用 AI 部门创建任务
  → AI 回调原始检测结果
  → 移植后的 MIMS 规则判断器
  → 告警证据文件 + s_mims_task_data
  → 当前 realtime 增量推送
  → 前端告警展示

AI 返回结果 RTSP（可选）
  → live-server1 /control/pull
  → ZLM publisher ready
  → /webMims/video 返回分析流 httpFlv
  → 现有 mpegts.js 播放
```

残余风险：AI 合同、输出视频模式、class 字典、目标数据库 DDL 和 GB28181 信令组件均未提供真实联调证据；这些部分不能仅凭旧 MIMS 源码确定。

## 19. 最终判断

当前项目不是“视频全没做”，而是：

- 普通摄像机 → VMS → live-server1 → ZLM → HTTP-FLV → 前端，已经基本完成。
- 行为任务 CRUD 和告警查询/广播骨架已经完成。
- 真正缺的是中间的 AI 闭环：**任务启动、ZLM RTSP 交给 AI、结果接收、MIMS 规则移植、图片保存、告警入库、运行态恢复、分析视频就绪**。
- `mims(1).zip` 对上述闭环有很强参考价值，尤其是字段、算法映射、WS 消息和二次规则判断。
- GB28181 不在该 ZIP 的可复用范围内，需要单独确定 SIP/媒体接入组件后实现。

## 20. 可复核命令

下面的 PowerShell 命令要求本机已安装 `rg`。运行时输入 `mims(1).zip` 的绝对路径；临时目录由系统自动生成，不修改项目代码。

```powershell
$mimsZip = Read-Host '请输入 mims(1).zip 的绝对路径'
$reviewDir = Join-Path ([System.IO.Path]::GetTempPath()) ('mims-review-' + [guid]::NewGuid().ToString('N'))
Expand-Archive -LiteralPath $mimsZip -DestinationPath $reviewDir
$src = Join-Path $reviewDir 'mims/src'

rg -n 'PostOnvifVmsVideo|DeleteOnvifVmsVideo|analysis|wsPort' "$src/clients/vms_client.go" "$src/models/video_model.go" "$src/protos/video_protocol.go"
rg -n 'wsClientOpen|82.*ChannelNum|WsMessageHandle|commonJobRealTimeCheck' "$src/models/device_model.go" "$src/models/ws_model.go" "$src/models/behavior_model.go"
rg -n 'ImsPhotoTest|/ims/test|uploadfile|algType|threshold' "$src/clients/ims_client.go" "$src/models/behavior_pic_model.go"
rg -n -i --glob '!**/github.com/**' --glob '!**/view/**' 'gb28181|sip|invite|ssrc|catalog|GbsPhoto' $src
rg --files $src | Where-Object { $_ -match '(^|\\)sip(\\|$)|gb28181|gbs' }
```

当前 Gin/ZLM 差距可在仓库根目录复核：

```powershell
rg -n 'ErrProviderPending|ModeServer|X-AI-Token' ai-server
rg -n '/control/pull|/control/push|/stat/livestat|WaitReady' live-server1
rg -n 'outputRtspUrl|AIModel|inputRtspUrl' vms-server
rg -n 's_mims_task_data|WST: "border"' internal/realtime
rg -n 'analysis|wsPort' internal/video
```

预期结果：前三组能定位旧 AI 视频、WS 和图片接口；GB 检索只能定位被注释草稿，找不到 SIP 实现目录；当前 Gin 检索能定位 AI server 模式的待实现错误、live-server1 媒体控制能力，以及普通视频模型中缺少 `analysis/wsPort`。
