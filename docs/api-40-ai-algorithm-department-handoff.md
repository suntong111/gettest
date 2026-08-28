# AI/算法部门正式对接需求

> 本文可直接交给 AI/算法部门。  
> 本文只描述尚未完成、需要 AI 部门提供或与 Go/VMS 联调的内容。  
> 不要求修改现有前端；前端继续只访问 WebMims。  
> 不新增 `/ai/v1/*` 路由，也不要求 AI 直接访问 WebMims 数据库。
> **2026-08-28媒体链路确认**：AI不得绕过项目媒体服务器直接长期读取摄像机；最终链路统一为“VMS把原始视频发布到复现LiveGo -> AI从LiveGo拉RTMP -> AI把分析结果以RTMP推回复现LiveGo”。Linux部署地址由VMS配置生成并逐任务传给AI，AI代码不得写死IP。

## 1. 本次交付目标

AI 部门需要提供可被 VMS 调用的真实视频分析程序，完成以下闭环：

```text
WebMims 保存设备和 behaviorJob 规则
  -> Go 查询设备、规则和算法编码
  -> Go 调用 VMS POST /vms/analysis
  -> VMS 确保原始视频已经发布到项目LiveGo
  -> VMS生成AI输入RTMP地址和输出RTMP地址
  -> VMS 启动 AI 分析程序并把两个完整地址交给AI
  -> AI从项目LiveGo拉取原始视频、加载模型并推理
  -> AI把带框结果视频以RTMP推回项目LiveGo
  -> AI 向 VMS 输出检测结果、报警事件和报警图片
  -> VMS/Go 写入 WebMims 报警数据
  -> 现有 /ws 和报警查询页面显示真实结果
```

完成标准不是“返回了播放地址”，而是实际读取视频、实际推理、实际产生检测结果，并且能够停止和释放资源。

## 2. 双方职责边界

### 2.1 AI/算法部门负责

1. 提供真实 AI 推理程序，可以是 Linux 可执行文件或常驻服务，但必须提供稳定的调用协议。
2. 支持视频解码、模型加载、推理、跟踪、ROI 判断、持续确认和重复报警控制。
3. 接收本文第 5 节的任务参数。
4. 输出本文第 7 节的检测结果、报警事件、报警图片和运行状态。
5. 支持任务停止，释放取流连接、解码器、推理队列、线程、模型引用和 GPU 显存。
6. 交付模型、版本、类别表、运行依赖、性能数据和错误码。
7. 对每种算法说明参数含义，不能固定返回成功、空框或演示图片。

### 2.2 Go/WebMims/VMS 负责

1. WebMims 保持现有前端接口和返回格式。
2. Go 从设备表和 `behaviorJob` 读取配置，转换成 AI 任务参数。
3. VMS 对外提供 `/vms/analysis`、`/vms/status` 和 `/vms/detection` 等 HTTP 接口。
4. VMS 管理 AI 程序的启动、停止、异常退出和状态汇总。
5. Go 负责报警幂等入库、设备和区域信息补全、WebSocket 推送及历史查询。
6. Go/VMS 负责服务间鉴权，摄像机密码不得进入普通日志。
7. VMS负责读取Linux部署配置、生成每个任务的 `inputRtmpUrl/outputRtmpUrl`，AI不得自行拼接媒体服务器IP。
8. VMS负责确认原始流和AI结果流已经在LiveGo中出现publisher，不能只返回字符串地址。

除非双方另行确认由 AI 部门接管整个 `vms-server`，否则 AI 部门不需要重新开发 WebMims 前端接口，也不需要直接写 MySQL。

## 3. AI 部门必须交付的能力

| 编号 | 能力 | 必须交付的内容 |
|---:|---|---|
| 1 | 视频输入 | 支持协议、编码、分辨率、FPS、认证、超时和断流重连 |
| 2 | 任务配置 | 接收设备、视频源、算法、ROI、时段、阈值、版本和报警规则 |
| 3 | 任务生命周期 | 启动、更新、停止、异常退出和重启恢复 |
| 4 | 真实推理 | 模型加载、检测、分类、跟踪和规则判断 |
| 5 | 检测结果 | 输出每帧或抽样检测框，供监控画面查看 |
| 6 | 报警事件 | 达到确认条件后输出唯一、可幂等的报警事件 |
| 7 | 报警图片 | 输出真实原图或标注图，并能与事件一一对应 |
| 8 | 运行状态 | FPS、延迟、最后视频帧、最后推理时间、错误信息和模型版本 |
| 9 | 模型资料 | 9种算法的模型、类别表、参数说明和版本校验值 |
| 10 | 部署资料 | GPU、驱动、CUDA、cuDNN、推理框架、动态库和启动方式 |
| 11 | 性能资料 | 单路资源、单卡最大路数、100路部署建议和压测报告 |
| 12 | 故障处理 | 断流、密码错误、模型缺失、显存不足和程序崩溃的错误码与恢复方式 |

## 4. Go/VMS 对外保留的现有接口

以下接口名称来自现有或旧 VMS。HTTP Controller 由 Go/VMS 负责，AI 部门负责其背后的真实算法能力。

| 方法 | 接口 | 用途 | 当前情况 |
|---|---|---|---|
| `POST` | `/vms/analysis` | 启动或更新一路分析任务 | 只有进程外壳，规则字段和真实模型未接通 |
| `DELETE` | `/vms/analysis` | 停止分析任务 | 有停止外壳，AI 资源释放需要真实实现 |
| `GET` | `/vms/status` | 查询运行任务 | 当前只表示子进程存在，不代表推理正常 |
| `GET` | `/vms/detection?id={deviceUuid}` | 兼容旧系统读取最近检测结果 | 旧包存在，当前复现 VMS 尚未实现 |

AI 部门不应再单独定义一套 `/ai/v1/*` HTTP 路由。若 AI 最终采用常驻服务而不是可执行程序，其内部地址和协议由双方确认，但 VMS 对 WebMims 仍保持上表接口。

## 5. `POST /vms/analysis` 最终任务参数

### 5.1 调用方向

```text
WebMims Go -> VMS Go -> AI 程序
```

### 5.2 Go 调用 VMS 的请求体

```json
{
  "uuid": "设备UUID",
  "deviceId": "设备业务编号",
  "ip": "192.168.100.120",
  "port": 80,
  "userName": "摄像机账号",
  "password": "摄像机密码",
  "manufacturer": "hk",
  "deviceType": "ipc",
  "channelId": 1,
  "subType": "sub",
  "pushModel": "lan",
  "sourceUrl": "",

  "jobId": "behaviorJob规则UUID",
  "jobName": "任务名称",
  "configVersion": 1,
  "analysis": "border",
  "algorithmVersion": "由AI部门提供",
  "areaCoordinate": "{\"region\":[{\"enable\":1,\"point\":[{\"x\":0.10,\"y\":0.20},{\"x\":0.80,\"y\":0.20},{\"x\":0.80,\"y\":0.80}]}]}",
  "execWeek": "1,2,3,4,5,6,7",
  "execTime": ["00:00:00~23:59:59"],
  "illegalThreshold": 0,
  "illegalConfirm": 3,
  "repeatTime": 30,
  "sensitivity": 5,
  "enable": 1,
  "alarmLevel": 2
}
```

以上示例只说明字段格式，不是真实现场账号、密码或规则数据。

`sourceUrl`是当前复现VMS保留的兼容字段。正式生产链路中Go不需要为AI填写摄像机RTSP；VMS根据设备信息拉取摄像机，并另外生成第6节的 `inputRtmpUrl` 给AI。这样AI既不保存摄像机密码，也不会在Linux换IP后继续使用旧地址。

当前 VMS 代码尚未解析 `jobId` 到 `alarmLevel` 这些新增规则字段，Go/VMS 开发时需要扩展现有 `/vms/analysis` 请求模型；AI 部门必须按本文接收这些字段。

### 5.3 设备和视频参数

| 参数 | 类型 | 来源 | AI 使用方式 |
|---|---|---|---|
| `uuid` | string | `s_mims_device.uuid` | 稳定设备主键，所有结果原样返回 |
| `deviceId` | string | 设备业务编号 | 仅作现场关联，不代替 UUID |
| `ip` | string | 设备或 NVR 地址 | 只交给VMS；AI不直接使用 |
| `port` | integer | 设备管理端口 | 不等于海康 RTSP 554，也不等于 SDK 8000 |
| `userName/password` | string | 设备表 | 只用于取流，禁止写入日志和结果 |
| `manufacturer` | string | 设备表 | `hk` 海康、`dh` 大华 |
| `deviceType` | string | 设备表 | `ipc` 或 `nvr` |
| `channelId` | integer | IPC默认1，NVR用真实通道 | 视频通道号，双方统一从1开始 |
| `subType` | string | Go配置 | `main` 主码流、`sub` 辅码流 |
| `pushModel` | string | Go配置 | `lan` 或 `wan` |
| `sourceUrl` | string | 当前VMS兼容字段 | 正式链路留空或仅供VMS内部使用；AI真正打开的是第6节 `inputRtmpUrl` |

海康 RTSP 当前规则：

```text
主码流：rtsp://账号:密码@IP:554/Streaming/Channels/{channelId}01
辅码流：rtsp://账号:密码@IP:554/Streaming/Channels/{channelId}02
```

海康 SDK 端口 8000 只用于 VDM 语音和厂商 SDK，不用于视频 AI 拉流。

NVR设备由Go/VMS使用 `nvrIp/nvrPassword/nvrChannel`取得原始视频并先发布到LiveGo。AI不查询WebMims数据库，也不接收NVR密码，只接收VMS生成的 `inputRtmpUrl`。

### 5.4 任务和算法参数

| 参数 | 类型 | AI必须处理的含义 |
|---|---|---|
| `jobId` | string | 规则任务唯一ID；任务、状态、事件和图片必须携带 |
| `jobName` | string | 用户可读名称，只用于日志定位 |
| `configVersion` | integer | 每次规则修改递增；拒绝旧版本覆盖新版本 |
| `analysis` | string | 稳定算法编码，用于选择模型 |
| `algorithmVersion` | string | 本次实际加载的模型/算法版本 |
| `areaCoordinate` | JSON string | ROI多边形，解析规则见下一节 |
| `execWeek` | string | `1`至`7`逗号分隔；只在指定星期有效 |
| `execTime` | string[] | `HH:mm:ss~HH:mm:ss`；只在指定时段报警 |
| `illegalThreshold` | integer | 具体含义和单位由AI按算法提供，不能自行猜测 |
| `illegalConfirm` | integer | 连续满足违规条件多少秒后产生报警 |
| `repeatTime` | integer | 同任务同目标重复报警最小间隔，单位秒 |
| `sensitivity` | integer | 1至10；AI提供到置信度、NMS或跟踪参数的映射 |
| `enable` | integer | `1`运行，`0`停止推理但保留配置 |
| `alarmLevel` | integer | 报警等级1至4，报警事件原样返回 |

### 5.5 ROI坐标格式

`areaCoordinate` 解析后：

```json
{
  "region": [
    {
      "enable": 1,
      "point": [
        {"x": 0.10, "y": 0.20},
        {"x": 0.80, "y": 0.20},
        {"x": 0.80, "y": 0.80}
      ]
    }
  ]
}
```

规则：

1. `x/y` 是相对图像宽高的0至1比例，不是像素。
2. 每个启用区域至少3个点。
3. `enable=1` 的区域参与分析，`enable=0` 的区域忽略。
4. 支持多个区域时，事件中需要返回命中的区域序号。
5. 检测框 `x/y/w/h` 也统一使用0至1相对坐标。

### 5.6 启动成功响应

```json
{
  "url": "rtmp://Live地址:11000/live/ai--规则UUID--设备UUID",
  "httpFlv": "https://浏览器媒体地址:29088/live/ai--规则UUID--设备UUID.flv",
  "hls": "https://浏览器媒体地址:29088/live/ai--规则UUID--设备UUID.m3u8"
}
```

只有满足以下条件后才能返回HTTP 200：

1. 视频源已经打开；
2. 指定模型已经成功加载；
3. 推理循环已经运行；
4. 如果要求输出带框视频，Live中已经出现真实publisher。

不能只拼接三个播放地址，也不能模型未运行仍返回成功。

### 5.7 更新和停止接口

同一 `jobId` 使用更高的 `configVersion` 再次调用 `POST /vms/analysis`，表示完整替换任务配置。AI不能把它当成第二个独立任务。

停止接口：

```http
DELETE /vms/analysis
  ?jobId={规则UUID}
  &configVersion={当前配置版本}
  &uuid={设备UUID}
  &channelId=1
  &subType=sub
  &pushModel=lan
  &analysis=border
```

| 参数 | 必填 | 用途 |
|---|---:|---|
| `jobId` | 是 | 准确定位行为规则任务 |
| `configVersion` | 是 | 防止迟到的旧停止请求关闭新任务 |
| `uuid` | 是 | 校验任务所属设备 |
| `channelId` | 是 | 校验视频通道 |
| `subType` | 是 | 校验主辅码流 |
| `pushModel` | 是 | 校验输出网络类型 |
| `analysis` | 是 | 校验算法编码 |

当前复现VMS只使用 `uuid/channelId/subType/pushModel/analysis` 定位任务，尚未支持 `jobId/configVersion`；Go/VMS需要扩展现有接口。AI内部停止任务必须以 `jobId + configVersion` 为准。

停止成功返回：

```json
{}
```

任务已经停止时重复调用也应返回成功，不能产生新的报警。

## 6. VMS调用AI程序的内部协议

### 6.1 旧codec证据与最终AI启动方式

旧VMS已确认使用以下核心参数，它表示旧程序可以直接读取视频源，但不是本项目最终要求AI采用的取流边界：

```text
-rtsp_transport tcp
-i <sourceUrl>
-aimodel <algorithmCode或受控模型配置>
-uuid <deviceUuid>
-f flv <outputRtmpUrl>
```

最终链路中，VMS先把摄像机原始视频发布到LiveGo。新AI程序不再接收摄像机RTSP账号密码，而是接收两个由VMS生成的完整RTMP地址：

```text
inputRtmpUrl  = AI从项目LiveGo读取的原始视频
outputRtmpUrl = AI把分析结果推回项目LiveGo的目标地址
```

为了传递完整规则，新AI程序还必须接收一个由VMS生成的任务配置文件：

```text
-task-config <绝对JSON文件路径>
```

完整启动示意：

```text
ai-codec \
  -i <inputRtmpUrl> \
  -aimodel <algorithmCode> \
  -uuid <deviceUuid> \
  -task-config <task.json> \
  -f flv <outputRtmpUrl>
```

VMS不通过Shell拼接命令，所有参数使用独立参数数组传入。AI程序不得把完整媒体地址中的鉴权信息输出到日志。Linux服务器地址由VMS读取配置后生成，AI只使用本次任务收到的地址，不保存固定IP。

如果 AI 部门选择常驻服务模式，必须提供与 `task.json`、状态消息和事件消息语义完全一致的协议，并由 Go/VMS 增加适配器；不能要求前端直接连接 AI。

### 6.2 `task.json` 内容

```json
{
  "schemaVersion": 1,
  "job": {
    "jobId": "规则UUID",
    "jobName": "任务名称",
    "configVersion": 1,
    "enabled": true
  },
  "device": {
    "uuid": "设备UUID",
    "deviceId": "业务编号",
    "manufacturer": "hk",
    "deviceType": "ipc",
    "channelId": 1
  },
  "media": {
    "originProtocol": "rtsp",
    "inputProtocol": "rtmp",
    "inputRtmpUrl": "rtmp://项目Live地址:11000/live/source--设备UUID--sub",
    "streamType": "sub",
    "outputRtmpUrl": "rtmp://项目Live地址:11000/live/ai--规则UUID--设备UUID"
  },
  "algorithm": {
    "code": "border",
    "version": "由AI部门提供",
    "sensitivity": 5,
    "illegalThreshold": 0
  },
  "rule": {
    "regions": [
      {
        "index": 0,
        "points": [
          {"x": 0.10, "y": 0.20},
          {"x": 0.80, "y": 0.20},
          {"x": 0.80, "y": 0.80}
        ]
      }
    ],
    "execWeek": [1, 2, 3, 4, 5, 6, 7],
    "execTime": ["00:00:00~23:59:59"],
    "illegalConfirmSeconds": 3,
    "repeatIntervalSeconds": 30,
    "alarmLevel": 2
  },
  "output": {
    "imageDirectory": "由VMS分配的任务图片目录",
    "resultFormat": "json-lines-v1"
  }
}
```

`originProtocol`表示摄像机最初来自RTSP还是GB28181转换流；`inputProtocol`表示AI实际打开的协议。本项目最终要求 `inputProtocol=rtmp`，所以即使原始设备是RTSP或GB28181，AI也统一从项目LiveGo读取。

`task.json`由VMS创建并控制权限。AI只能读取该任务配置和写入指定图片目录，不允许任意访问服务器其他目录。

### 6.3 停止和释放

VMS 调用 `DELETE /vms/analysis` 后：

1. VMS 向 AI 进程发送正常终止信号；
2. AI 停止产生新事件；
3. AI 关闭视频源、解码器、推理队列和输出流；
4. AI 释放模型引用和显存；
5. AI 在约定超时内正常退出；
6. 超时后 VMS 才执行强制终止并记录异常。

重复停止必须幂等。更新规则时，AI必须按更高的 `configVersion` 原子替换任务，不能同时运行新旧规则。

## 7. AI向VMS输出的数据

AI程序使用stdout逐行输出UTF-8 JSON。stdout只允许输出结构化消息；普通调试日志写stderr，并且不得包含凭据。

### 7.1 就绪状态

```json
{"type":"status","jobId":"规则UUID","deviceUuid":"设备UUID","configVersion":1,"state":"running","algorithmCode":"border","algorithmVersion":"1.0.0","sourceCodec":"h264","width":1920,"height":1080,"fps":20.0,"latencyMs":45,"lastFrameAt":"2026-08-28T14:00:00.123+08:00","lastInferenceAt":"2026-08-28T14:00:00.120+08:00","errorCode":"","errorMessage":""}
```

`state` 至少支持：

- `starting`
- `running`
- `stopped`
- `source_error`
- `model_error`
- `gpu_error`
- `failed`

### 7.2 普通检测结果

普通检测结果用于 `/vms/detection` 和画面叠框，不代表已经达到报警条件：

```json
{"type":"detection","jobId":"规则UUID","deviceUuid":"设备UUID","configVersion":1,"algorithmCode":"border","algorithmVersion":"1.0.0","frameId":"帧序号","capturedAt":"2026-08-28T14:00:01.123+08:00","imagePath":"任务目录内相对图片名.jpg","boxes":[{"x":0.10,"y":0.20,"w":0.30,"h":0.40,"score":0.95,"class":0,"label":"person","regionIndex":0}]}
```

### 7.3 报警事件

只有达到 ROI、阈值、持续确认和重复报警规则后才输出 `alarm`：

```json
{"type":"alarm","eventId":"全局唯一事件ID","jobId":"规则UUID","deviceUuid":"设备UUID","configVersion":1,"algorithmCode":"border","algorithmVersion":"1.0.0","frameId":"帧序号","occurredAt":"2026-08-28T14:00:03.123+08:00","alarmLevel":2,"content":"警戒区域内检测到人员","imagePath":"任务目录内相对图片名.jpg","imageSha256":"图片SHA-256","boxes":[{"x":0.10,"y":0.20,"w":0.30,"h":0.40,"score":0.95,"class":0,"label":"person","trackId":"目标跟踪ID","regionIndex":0}],"extra":{}}
```

字段要求：

| 字段 | 要求 |
|---|---|
| `eventId` | 全局唯一；同一事件重试必须保持相同值 |
| `jobId` | 与任务配置一致 |
| `deviceUuid` | 与启动任务一致 |
| `configVersion` | 表示产生事件时使用的规则版本 |
| `algorithmCode/version` | 真实运行的算法和模型版本 |
| `frameId` | 可以定位同一视频帧或推理批次 |
| `occurredAt` | 事件发生时间，ISO 8601并带时区 |
| `imagePath` | 只能是VMS分配目录内的相对路径 |
| `boxes` | 真实检测框，不能写固定演示数据 |
| `content` | 简短中文报警说明，不包含凭据或内部路径 |

VMS/Go按 `eventId` 幂等处理，补充设备名称、IP、区域和中文算法名称后写入 `s_mims_task_data`。AI不得直接写该表。

### 7.4 图片要求

1. 支持JPEG；如提供PNG需提前说明。
2. 文件必须是真实报警帧，不能使用配置底图或固定图片。
3. AI提供原图还是带框图必须明确；建议同时支持原图和带框图。
4. 文件名由事件ID或VMS分配规则生成，禁止目录穿越。
5. AI输出 `imageSha256`，Go/VMS校验文件完整性。
6. 图片写入完成后才能发送对应 `alarm` 消息，避免Go读取到半文件。

## 8. `/vms/detection` 兼容输出

VMS消费AI的 `detection` 消息后，对外提供：

```http
GET /vms/detection?id={deviceUuid}
```

兼容字段：

```json
{
  "uuid": "设备UUID",
  "url": "/vms/view/image/受控图片名.jpg",
  "total": 1,
  "detBox": [
    {
      "x": 0.10,
      "y": 0.20,
      "w": 0.30,
      "h": 0.40,
      "score": 0.95,
      "class": 0
    }
  ]
}
```

该接口只用于兼容读取最近检测结果，不能作为唯一报警传输方式。真实报警必须使用第7.3节带 `eventId/jobId/configVersion/occurredAt` 的事件消息，避免轮询漏报或重复入库。

## 9. `/vms/status` 最低状态要求

VMS应根据AI的真实状态消息返回每个任务：

```json
{
  "total": 1,
  "list": [
    {
      "jobId": "规则UUID",
      "configVersion": 1,
      "deviceId": "设备业务编号",
      "uuid": "设备UUID",
      "channelId": 1,
      "subType": "sub",
      "pushModel": "lan",
      "streamId": "sub-lan--设备UUID",
      "analysis": true,
      "algorithmCode": "border",
      "algorithmVersion": "1.0.0",
      "state": "running",
      "sourceCodec": "h264",
      "fps": 20.0,
      "latencyMs": 45,
      "lastFrameAt": "2026-08-28T14:00:00.123+08:00",
      "lastInferenceAt": "2026-08-28T14:00:00.120+08:00",
      "errorCode": "",
      "errorMessage": ""
    }
  ]
}
```

`analysis=true` 不能只表示进程存在。断流、模型退出或长时间没有推理时必须反映为异常状态。

## 10. 9种算法交付要求

Go传给AI的稳定编码如下：

| 页面名称 | `analysis`编码 | AI部门需要交付 |
|---|---|---|
| 区域入侵 | `border` | 模型、person等类别表、ROI规则、阈值和确认规则 |
| 安全帽检测 | `safehat` | 模型、佩戴/未佩戴类别、最小目标和置信度规则 |
| 大块煤检测 | `block` | 模型、类别、尺寸/面积阈值单位 |
| 堆煤检测 | `heapblock` | 模型、类别、堆煤判定和持续时间 |
| 护帮检测 | `sprag` | 模型、类别和状态判定 |
| 护帮分级 | `sprag_fold` | 模型、等级类别和报警等级映射 |
| 皮带站人 | `belt` | 模型、人员类别、ROI和皮带状态前提 |
| 异物石块 | `impurity` | 模型、异物类别、尺寸和置信度规则 |
| 刮板机检测 | `chain` | 模型、类别和设备状态判定 |

上述中文用途来自现有系统名称，不等于模型验收标准。AI部门必须逐项填写：

1. 模型文件名和SHA-256；
2. `algorithmVersion`；
3. 推理框架和输入尺寸；
4. 类别ID、英文label和中文名称；
5. 是否需要ROI；
6. `illegalThreshold`的准确含义和单位；
7. `sensitivity=1~10`的映射表；
8. NMS、跟踪和重复目标规则；
9. 最小目标像素、推荐码流和最低FPS；
10. 单路GPU显存、延迟和最大并发。

没有模型的算法必须明确写“未提供”，不能返回固定空结果冒充已支持。

## 11. GB28181处理边界

旧VMS确实存在以下接口：

```http
POST   /vms/gbs/video
DELETE /vms/gbs/video
POST   /vms/gbs/photo
```

旧包还能确认：

- GB28181 RTP端口范围 `20000~30000`；
- PS over RTP的 `MP2P/90000`；
- `H264/90000`；
- GB28181视频和抓图处理类型。

当前复现VMS尚未实现SIP注册、SDP生成、PS/RTP接收和上述三个接口，旧包也没有公开完整请求Schema。

本项目按以下边界对接：

1. GB28181设备注册、SIP、SDP、RTP端口和PS解复用由VMS媒体接入层负责。
2. VMS把GB28181视频转换成AI能够读取的标准视频源或解码帧。
3. AI任务中仍通过 `sourceUrl` 接收最终输入，并通过 `originProtocol=gb28181`知道原始来源。
4. AI部门必须说明能否解码GB28181转换后的H.264/H.265视频。
5. 如果要求AI程序直接接收PS/RTP，双方必须另行确认RTP监听、SSRC、payload type、SDP、超时和端口释放协议，不能根据旧包字段猜测。

因此，AI部门本期不负责实现 `/vms/gbs/video` 和 `/vms/gbs/photo` HTTP Controller，但必须配合GB28181转换后的视频解码和推理联调。

## 12. 视频编码、解码和GPU要求

### 12.1 已确认的旧系统事实

旧codec使用：

```text
-c:v libx264
```

所以旧系统确认的是CPU软件H.264编码，不是NVENC硬件编码。旧AI推理依赖Darknet、CUDA和cuDNN。

### 12.2 AI部门必须说明

| 项目 | 必须回答 |
|---|---|
| 输入编码 | 是否支持H.264、H.265，支持哪些profile和分辨率 |
| 视频解码 | CPU、NVDEC还是其他硬件解码 |
| 带框输出 | 是否输出；输出H.264还是H.265 |
| 视频编码 | libx264、NVENC还是其他编码器 |
| 音频 | 复制、AAC转码还是不输出 |
| GPU | 型号、显存、驱动、CUDA、cuDNN或TensorRT版本 |
| 单路性能 | 分辨率、输入FPS、推理FPS、延迟和显存 |
| 单卡并发 | 每种算法实际压测的最大路数 |
| 100路方案 | GPU数量、任务分配、过载保护和故障迁移 |
| 异常恢复 | 断流、H.265不支持、GPU OOM和模型崩溃的处理 |

是否使用NVDEC/NVENC由AI部门根据100多台摄像机的目标并发提出方案，但不能把“旧系统使用硬件编解码”当成已确认事实。

## 13. VDM/NMM特征接口是否需要AI实现

当前存在以下占位接口：

```http
POST /vdm/extraction
GET  /vdm/sample
POST /vdm/match
POST /vdm/matches
```

它们用于特征提取、样本库和相似度比对，不等同于区域入侵、安全帽等视频检测。当前没有真实样本库、向量维度、距离算法和调用页面。

处理结论：

- 本期只做9种视频检测时，AI部门不需要实现这4个接口。
- 如果业务包含人脸识别、人员检索或目标特征比对，AI部门需要另行提供特征模型、向量协议、样本库、阈值和隐私保留规则，再实现这4个接口。
- 未确认特征识别需求前，不得把当前固定空返回算作已完成。

## 14. 图片IMS分析是否需要AI实现

设备存在 `analysisType=3` 后端图片分析配置，但当前工作区没有真实IMS图片识别服务，也没有完整图片任务协议。

处理结论：

- 本期视频分析使用 `analysisType=2`，不要求AI实现IMS。
- 如果业务确认需要定时抓图或单图识别，AI部门需要另行提供图片输入、算法参数和结构化结果协议。
- `POST /webMims/photo` 只是规则配置抓图，不能当作图片AI分析接口。

## 15. 错误和退出要求

AI程序至少区分以下错误：

| 错误码 | 含义 | 是否可重试 |
|---|---|---:|
| `aiInvalidConfig` | 任务字段或ROI不合法 | 否 |
| `aiAlgorithmNotFound` | 算法编码或模型不存在 | 否 |
| `aiModelLoadFailed` | 模型加载失败 | 视原因 |
| `aiSourceUnauthorized` | 摄像机账号或认证失败 | 否，修配置 |
| `aiSourceUnavailable` | 视频源暂时不可达 | 是 |
| `aiUnsupportedCodec` | 输入编码不支持 | 否，改码流或解码器 |
| `aiDecodeFailed` | 视频解码失败 | 是，有限重试 |
| `aiGPUUnavailable` | GPU、驱动或运行时不可用 | 是，运维处理 |
| `aiGPUOutOfMemory` | GPU显存不足 | 是，迁移或降载 |
| `aiOutputFailed` | 图片或RTMP输出失败 | 是 |
| `aiInternalError` | 未分类内部错误 | 是，有限次数 |

错误必须通过状态JSON和进程退出码返回。VMS根据错误映射HTTP状态，不能把失败转换成HTTP 200。

## 16. 安全要求

1. 摄像机密码、NVR密码、完整RTSP地址和服务Token不得进入普通日志。
2. AI不允许通过HTTP请求直接指定任意宿主机模型路径；模型按受控编码和版本映射。
3. `task.json`、模型目录和图片目录使用最小权限。
4. `imagePath`只能位于VMS分配目录内。
5. JSON消息限制最大框数量和 `extra` 大小。
6. AI不直接连接WebMims数据库，也不持有数据库管理员账号。
7. 任务、事件、配置版本和图片哈希用于防重复和追踪。

## 17. AI部门最终交付清单

AI部门交付时必须提供：

1. AI程序或容器镜像，以及版本号和SHA-256。
2. 启动、停止、升级和回滚命令。
3. 对本文 `task.json` 的完整字段支持说明。
4. stdout JSON Lines消息示例和错误示例。
5. 9种算法逐项完成情况；未完成项明确标出。
6. 每种算法的模型文件、版本和类别表。
7. 每种算法的阈值、灵敏度、ROI、确认和重复报警说明。
8. H.264/H.265、RTSP和GB28181转换流的支持范围。
9. GPU、驱动、CUDA、cuDNN、TensorRT/ONNX Runtime等准确版本。
10. 单路、单卡和100路部署压测报告。
11. 测试视频、预期检测框和预期报警结果。
12. 断流、错误密码、模型缺失、GPU OOM和进程崩溃测试结果。
13. 日志位置、指标、故障排查和资源释放说明。

## 18. 端到端验收条件

只有全部满足以下条件，才算AI对接完成：

1. 前端保存一条真实 `behaviorJob` 后，Go能生成正确任务配置。
2. AI收到正确的 `jobId/deviceUuid/configVersion/analysis/ROI/时段/阈值`。
3. AI能读取真实摄像机H.264或H.265视频。
4. AI实际加载指定模型并持续推理。
5. `/vms/status`显示真实FPS、延迟和最后推理时间。
6. 普通检测结果能通过 `/vms/detection?id=`读取。
7. 目标满足ROI和确认时间后产生唯一 `eventId` 的真实报警。
8. 报警图片来自真实事件帧，哈希和事件一致。
9. Go幂等写入报警表，现有 `/ws`向前端发送文本JSON。
10. 前端能显示正确设备、算法、报警时间、图片和检测框。
11. 重复提交同一 `eventId` 不产生第二条报警。
12. 禁用或删除规则后，AI停止推理并释放视频和GPU资源。
13. Go、VMS或AI重启后能按 `configVersion`完成任务对账。
14. GB28181设备如纳入现场范围，转换后视频能完成同样的AI闭环。
15. 100多台摄像机按AI部门提供的容量方案压测，不出现静默丢任务或假在线。
16. 任一失败都返回真实错误，不能固定返回成功、空框或模拟数据。

## 19. AI部门回复时需要确认的事项

请AI部门按以下格式回复：

1. 采用“VMS启动可执行程序”还是“常驻AI服务”。
2. 是否接受本文 `task.json + stdout JSON Lines` 协议。
3. 已经完成的算法编码和版本。
4. 尚未完成的算法及预计交付内容。
5. 是否支持H.264、H.265、RTSP和GB28181转换流。
6. 是否输出带框视频；使用软件还是硬件编解码。
7. 报警图片提供原图、带框图还是两者。
8. 单卡最大并发和100路硬件建议。
9. `illegalThreshold`和`sensitivity`在每种算法中的准确定义。
10. 能否保证停止任务后释放全部GPU、解码和输出资源。
