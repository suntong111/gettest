# WebMims、VMS、VDM、Live AI 检测与算法配置接口审计

> 审计日期：2026-08-28  
> 审计范围：旧升级包中的可执行文件、配置文件、SQL、旧 Swagger；当前 Gin、`vms-server`、`vdm-server`、`live-server` 复现代码；当前本地 Vue 前端代码。  
> 本文用途：为重新开发 AI 识别后台和算法服务确定兼容接口、配置字段、运行链路及缺口。  
> 本次只新增本文档，没有修改前端、Gin 业务代码或四个服务的代码。

## 1. 先给结论

旧系统的 AI 能力不是主要放在 VDM，而是分成四层：

| 系统 | 实际职责 | 是否是算法配置主入口 | 当前复现情况 |
|---|---|---:|---|
| WebMims | 设备分析方式、分析节点、算法类型、行为规则、区域和报警管理 | 是 | 配置 CRUD 基本存在，但没有把配置同步到 AI/VMS，也没有报警接收接口 |
| VMS | 拉取摄像机视频、启动带模型参数的 `codec`、输出分析视频流、读取检测框 | 是，偏运行控制 | `/vms/analysis` 有兼容层，但模型表为空，旧算法程序和模型文件缺失；旧 `/vms/detection` 未复现 |
| VDM | 特征提取、样本列表、单次比对、批量比对；另有语音和录像能力 | 否，属于特征服务 | 四个特征接口全部是占位返回，不能用于真实识别 |
| Live | RTMP 推拉流、HTTP-FLV、HLS、流状态和 Relay | 否 | 媒体传输可用，不负责模型、规则和识别结果 |

最关键的真实链路应当是：

```text
Vue 配置页面
  -> WebMims 设备/算法/行为规则
  -> AI 任务下发服务（当前缺失）
  -> VMS 或新 AI 服务拉取摄像机视频
  -> 模型推理
  -> 报警事件和图片写入接口（当前缺失）
  -> WebMims 查询 s_mims_task_data
  -> /ws 推送 border 文本消息
  -> Vue 展示报警和检测框
```

因此，新 AI 后台不能只实现推理程序。至少还要实现算法目录、任务配置同步、任务生命周期、识别结果上报、报警图片存储和运行状态六部分。

## 2. 证据等级说明

本文对接口使用以下标记，避免把猜测写成原厂协议：

- **A：已确认**：当前源代码或前端调用能够完整确认，并可明确请求与响应。
- **B：旧包确认**：旧二进制路由、Go 类型、配置或安全的本机请求能够确认，但旧源码不存在。
- **C：部分恢复**：只能确认路由或部分字段，完整私有协议无法从旧包可靠恢复。
- **占位**：接口会返回 JSON，但没有做真实算法、硬件或数据处理。
- **建议新增**：不是旧接口，是为新 AI 后台建议的正式契约，开发前需要审核。

旧升级包中的 Swagger 明显落后于二进制。例如旧 VMS Swagger 只有 `/live`，但二进制实际还有 `/vms/video`、`/vms/analysis` 和 `/vms/detection`。所以本文以“二进制 + 运行响应 + 当前前端 + 当前代码”交叉验证，不能只看 Swagger。

## 3. 旧系统算法目录

旧 WebMims 的 `server.conf` 明确保存了以下中文名称与内部算法编码。中文名称供前端展示，英文编码才适合传给算法服务：

| 前端名称 | 旧算法编码 | 推测用途 |
|---|---|---|
| 区域入侵 | `border` | 判断目标是否进入配置多边形区域 |
| 安全帽检测 | `safehat` | 检测人员是否佩戴安全帽 |
| 大块煤检测 | `block` | 检测大块煤 |
| 堆煤检测 | `heapblock` | 检测堆煤状态 |
| 护帮检测 | `sprag` | 检测护帮状态 |
| 护帮分级 | `sprag_fold` | 护帮状态分类/分级 |
| 皮带站人 | `belt` | 检测皮带区域人员 |
| 异物石块 | `impurity` | 检测异物或石块 |
| 刮板机检测 | `chain` | 检测刮板机相关状态 |

注意事项：

1. “推测用途”来自名称，只能用于业务说明，不能代替模型验收标准。
2. 旧配置能够确认算法编码，但没有提供模型版本、框架、权重、类别表、输入尺寸或阈值单位。
3. 当前 Gin 的 `s_mims_algorithm_type` 和 `GET /webMims/algorithm` 只返回中文名称，**没有返回旧算法编码**。这是新 AI 后台对接前必须补回的数据。
4. 当前规则的 `jobType` 由前端直接保存中文名称。新后台应在服务端做“中文名称/稳定 ID → 算法编码”转换，不要让前端传模型文件路径。

## 4. WebMims：AI 配置与业务编排接口

### 4.1 `GET /webMims/algorithm`：查询算法类型

- 证据：A；旧包也存在同名路由。
- 方法：`GET`
- 当前鉴权：位于报警查询权限组中；设备规则页面也会调用。管理员通常可访问，但独立设备管理角色可能因缺少报警权限而被拒绝，需要后续核对 RBAC。
- 请求参数：无。
- 当前响应：

```json
{
  "total": 9,
  "list": [
    "区域入侵",
    "安全帽检测",
    "大块煤检测",
    "堆煤检测",
    "护帮检测",
    "护帮分级",
    "皮带站人",
    "异物石块",
    "刮板机检测"
  ]
}
```

- 数据来源：`s_mims_algorithm_type.name`，按 `sortOrder, uuid` 排序。
- 前端用途：设备管理“配置规则”弹窗中的任务类型下拉框。
- 当前缺口：
  - 只有 GET，没有算法新增、修改、删除和启停接口。
  - 只返回名称，没有 `code`、版本、标签、模型文件、默认阈值、运行后端等信息。
  - 行为规则保存时没有校验 `jobType` 是否真实存在于算法目录。
  - 旧系统的 9 组中文名到英文编码映射没有保存在当前响应中。

### 4.2 `GET /webMims/vms?analysisType={n}`：查询分析节点

- 证据：A。
- 方法：`GET`
- 查询参数：

| 参数 | 类型 | 必填 | 含义 |
|---|---|---:|---|
| `analysisType` | integer | 是 | `0` 不分析、`1` 前端分析、`2` 后端视频分析、`3` 后端图片分析 |

- 响应：

```json
{
  "total": 1,
  "vmsUrlList": ["127.0.0.1:16634"]
}
```

- 当前来源：
  - `analysisType=3`：读取 `PHOTO_IMS_URLS`，这是图片分析 IMS 节点列表。
  - 其他整数：读取 `s_mims_vms_node.vmsUrl`，这是视频 VMS 节点列表。
- 前端用途：设备表单选择“分析地址”。只有选择 `2` 时允许填写通道号；其他类型前端会把 `channelNum` 置为 0。
- 当前缺口：只是地址下拉框，没有节点健康、负载、模型能力、GPU、并发上限、版本和心跳；也没有根据算法能力选择节点。
- `analysisType=1` 虽名为“前端分析”，当前 Vue 中没有找到浏览器模型加载或推理实现。
- `analysisType=3` 只返回旧 IMS 地址。当前工作区没有复现 IMS 图片算法服务；`POST /webMims/photo` 只是抓取规则底图，并不会把图片送去识别。

### 4.3 `GET/POST/PUT/DELETE /webMims/device`：设备分析属性

设备 CRUD 不是纯算法接口，但它决定哪台相机如何进入 AI 后台。AI 相关字段如下：

| 字段 | 类型 | 含义 | 新 AI 后台使用方式 |
|---|---|---|---|
| `uuid` | string | WebMims 设备 UUID | 应作为稳定设备主键和任务关联键 |
| `deviceId` | string | 厂商或业务设备编号 | 兼容字段，不应替代 UUID |
| `ip` | string | 摄像机/NVR 地址 | 建议由媒体接入层读取，不直接下发给模型容器 |
| `port` | integer | 设备管理/ONVIF 端口 | 不等于 RTSP 端口；海康视频拉流当前固定使用 554 |
| `userName/password` | string | 摄像机凭据 | 属于敏感信息，不应记录到 AI 日志或由浏览器直接发送给算法容器 |
| `manufacturer` | string | `hk`、`dh` 等 | 决定 RTSP/SDK 接入方式 |
| `deviceType` | string | `ipc`、`nvr` 等 | 决定直连还是 NVR 通道 |
| `channelNum` | integer | 后端视频分析通道号 | 新后台应明确从 0 还是 1 开始；当前不同层存在 0/1 默认差异 |
| `vmsUrl` | string | 绑定分析节点 | 当前只是字符串地址，没有节点外键 |
| `analysisType` | integer | 分析方式 0～3 | 新后台决定是否创建视频任务或图片任务 |
| `nvrIp/nvrPassword/nvrChannel` | mixed | NVR 代理连接信息 | 存在 NVR 时优先走 NVR 源 |
| `alarmLevel` | integer | 默认报警等级 1～4 | 应带入报警事件，允许规则级覆盖时需明确优先级 |
| `jobUuId` | string | 已绑定行为规则 UUID | 当前前端和后端都按“一设备一规则”设计 |

重要限制：当前数据结构是单个 `jobUuId`，当前后端也强制一台设备只能有一条行为规则。如果新 AI 后台希望一台相机同时运行“区域入侵 + 安全帽”等多个算法，现有前端和表结构不能直接满足，需要单独评审一对多改造。

### 4.4 `GET /webMims/behaviorJob`：查询算法任务规则

- 证据：A；旧包存在对应 CRUD。
- 方法：`GET`
- 查询参数：`id`，可选，规则 UUID。前端编辑时传 `id=row.jobUuId`。
- 响应：

```json
{
  "total": 1,
  "jobInfoList": [
    {
      "uuid": "规则UUID",
      "deviceUuid": "设备UUID",
      "jobName": "任务名称",
      "jobType": "区域入侵",
      "areaCoordinate": "{\"region\":[{\"enable\":1,\"point\":[{\"x\":0.1,\"y\":0.2},{\"x\":0.8,\"y\":0.2},{\"x\":0.8,\"y\":0.8}]}]}",
      "execWeek": "1,2,3,4,5,6,7",
      "execTime": ["00:00:00~23:59:59"],
      "illegalThreshold": 0,
      "illegalConfirm": 3,
      "repeatTime": 30,
      "sensitivity": 5,
      "enable": 1
    }
  ]
}
```

上面的值只用于说明格式，不是当前数据库真实任务。

字段含义：

| 字段 | 类型 | 必填 | 作用和约束 |
|---|---|---:|---|
| `uuid` | string | 更新时是 | 规则 UUID；新增由 Gin 生成 |
| `deviceUuid` | string | 是 | 关联 `s_mims_device.uuid` |
| `jobName` | string | 是 | 用户可读任务名称 |
| `jobType` | string | 是 | 当前保存算法中文名称；新后台应转换为稳定算法编码 |
| `areaCoordinate` | JSON 字符串 | 是 | 外层 `{region:[...]}`；每个区域含 `enable` 和 `point` |
| `region[].enable` | integer | 是 | `1` 启用该区域，`0` 禁用 |
| `region[].point[].x/y` | number | 是 | 相对图像宽高的 0～1 比例坐标；前端向下截断到两位小数 |
| `execWeek` | string | 是 | `1`～`7` 的逗号串；当前默认全周，星期起点需在新后台统一验证 |
| `execTime` | string[] | 是 | 每项格式 `HH:mm:ss~HH:mm:ss` |
| `illegalThreshold` | integer | 是 | UI 名为“违规阈值”，当前只校验 `>=0`；具体单位和算法语义尚未定义 |
| `illegalConfirm` | integer | 是 | 违规持续确认时间，UI 单位秒，`>=0` |
| `repeatTime` | integer | 是 | 重复报警最小间隔，UI 单位秒，`>=0` |
| `sensitivity` | integer | 是 | 灵敏度 1～10；需要由各算法定义到置信度/检测参数的映射 |
| `enable` | integer | 是 | `0` 停用，`1` 启用 |

### 4.5 `POST /webMims/behaviorJob`：新增算法任务规则

- 证据：A。
- 方法：`POST`
- `Content-Type`：`application/json`
- 请求体：上一节全部字段，新增时不需要 `uuid`。
- 成功响应：`{"result":"success"}`。
- 当前真实行为：校验设备存在、字段格式和一设备一规则约束后写入 `s_mims_behavior_job`。
- 当前没有做的事：没有向 VMS/AI 后台下发任务，没有加载模型，没有启动流，没有验证算法编码和模型能力。

### 4.6 `PUT /webMims/behaviorJob`：修改算法任务规则

- 证据：A。
- 方法：`PUT`
- 请求体：与新增相同，但 `uuid` 必填。
- 成功响应：`{"result":"success"}`。
- 当前真实行为：只更新数据库。
- 当前缺口：修改 `enable`、ROI、时段、灵敏度后，运行中的 AI 任务不会收到热更新或重启通知。

### 4.7 `DELETE /webMims/behaviorJob?id={uuid}`：删除算法任务规则

- 证据：A。
- 方法：`DELETE`
- 查询参数：`id`，规则 UUID，必填。
- 成功响应：`{"result":"success"}`。
- 当前真实行为：只删除数据库记录。
- 当前缺口：删除前不会先停止 AI 任务，也没有任务停止确认和失败补偿。

### 4.8 `GET /webMims/behaviorJobDevice?id={deviceUuid}`：按设备读取规则/ROI

- 证据：A。
- 方法：`GET`
- 查询参数：`id`，设备 UUID，必填。
- 响应：同 `GET /webMims/behaviorJob` 的 `{total, jobInfoList}`。
- 前端用途：监控页面播放相机时读取规则框并叠加显示。
- AI 用途：新后台也可以用它获取设备规则，但更推荐 WebMims 主动下发带版本号的完整任务快照，避免算法服务持续轮询。

### 4.9 `POST /webMims/photo`：取得规则绘制底图

- 证据：A。
- 方法：`POST`
- 请求体：`{"uuid":"设备UUID"}`。
- 响应：`{"url":"/webMims/photos/cap/随机文件名.jpg"}`。
- 后续读取：`GET /webMims/photos/cap/:name`，返回真实图片二进制。
- 用途：规则配置页面在实时抓图上绘制 ROI，不是 AI 报警图上传接口。
- 当前行为：通过现有 ONVIF 设备信息真实抓图并保存，不是模拟图片。

### 4.10 `POST /webMims/video`：普通点播与旧 AI 启停入口

- 证据：A/B。
- 当前前端请求模型：

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "设备UUID",
  "analysis": "enable"
}
```

`analysis` 在前端类型中是可选字段，但当前前端代码没有找到实际传入它的调用点。旧 WebMims 二进制中能确认：

- `PostVideo`；
- `StartVmsAnalysisVideo`；
- `StopVmsAnalysisVideo`；
- 请求模型中存在 `json:"analysis"`。

当前 Gin 的 `PlayRequest` 只有 `cmd/subType/pushModel/uuid`，Go JSON 会静默忽略 `analysis`。当前 Gin 也只调用 `/vms/video`，不会调用 `/vms/analysis`。所以旧系统“点播时同时启停分析”的路径在复现版中尚未恢复。

### 4.11 `GET /webMims/position/currentAnalysisDevice`：位置联动分析设备

- 证据：B/C，旧二进制确认路由和 `GetCurrentAnalysisDevice`，当前 Gin 未实现，当前前端也没有直接调用。
- 方法：旧控制器名为 `getCurrentAnalysisDeviceControl`，可确认是 `GET`。
- 用途：结合采煤机位置、位置分析表和设备关系，计算当前应当运行分析的相机；旧二进制还能确认 `caclAnalysisVideoUuidByPosition`、`caclAllAnalysisVideoUuidByOne`、`StartVmsAnalysisVideo`、`StopVmsAnalysisVideo`。
- 完整参数/响应：旧包没有源码且 Swagger 未记录，不能可靠恢复，禁止凭空定义成原厂协议。
- 新后台建议：不要继续依赖该不透明接口，应增加明确的“位置事件 → 任务调度”契约，并记录为什么切换相机、启动了哪条任务以及切换版本。

### 4.12 位置联动 AI 配置接口

这组接口不配置模型本身，但旧 WebMims 会用它们决定采煤机移动后由哪台相机执行 AI，因此属于算法调度配置，不能遗漏。

#### `GET/POST /webMims/position/autoPositionSwitch`

- 证据：A/B。
- `GET`：读取唯一定位开关配置。
- `POST`：保存完整配置。
- 请求/响应字段：

| 字段 | 类型 | 含义 |
|---|---|---|
| `uuid` | string | 单例配置 UUID |
| `positionListenPort` | integer | 外部采煤机位置数据监听端口 |
| `autoSwitch` | integer | 是否按位置自动切换相机 |
| `freePreset` | integer | 空闲时使用的预置位 |
| `workingDirection` | integer | 工作方向；枚举语义需现场确认 |
| `backSpragEnable` | integer | 是否启用后护帮相关逻辑 |

当前接口只保存开关配置；复现 Gin 没有实现旧版自动启停 VMS 分析任务的完整调度器。

#### `GET /webMims/position/devicePosition`

- 响应：`{"total":n,"infoList":[{"uuid":"...","position":1,"deviceIp":"..."}]}`。
- 用途：把位置编号映射到摄像机 IP。

#### `GET /webMims/position/positionAnalysis`

- 响应：`{"total":n,"infoList":[{"uuid":"...","position":1,"deviceId":"分析设备编号"}]}`。
- 用途：把位置编号映射到应运行 AI 的设备编号，这是位置联动算法调度的直接配置。

#### `GET /webMims/position/positionRelation`

- 响应：`{"total":n,"infoList":[...]}`，行字段来自现场设备关联表。
- 当前前端至少展示 `position/leftFrontSprag/leftFrontSpragPreset/leftBackSprag/leftBackSpragPreset`；旧二进制还能确认右前、右后、跟机和顺槽等更多字段。
- 用途：按采煤机位置选相机和预置位。

#### 三个 Excel 导入接口

| 方法和路径 | multipart 字段 | 用途 |
|---|---|---|
| `POST /mims/position/uploadDevicePosition` | `uploadfile` | 全量导入位置与摄像机 IP |
| `POST /mims/position/uploadPositionAnalysis` | `uploadfile` | 全量导入位置与分析设备编号 |
| `POST /mims/position/uploadPositionRelation` | `uploadfile` | 全量导入相机/预置位关联 |

成功响应为 `{"msg":"上传成功","total":导入行数}`。这里的路径前缀是 `/mims`，不是 `/webMims`；前端已经按该旧路径调用。新 AI 后台若保留位置联动，应消费结构化配置快照，不应自行读取 Excel。

## 5. VMS：视频 AI 运行与检测结果接口

### 5.1 旧 `POST /vms/analysis`

- 证据：B/C。
- 二进制类型：`PostAnalysisReq`、`PostAnalysisRes`，可确认字段 `analysis`；旧 `codec` 启动字符串包含 `-aimodel %s -uuid %s`。
- 方法：`POST`。
- 响应字段：`url`、`httpFlv`、`hls`。
- 安全实测：向旧服务提交空 `{}` 仍返回固定流 `analysis-1111` 的三种播放地址；随后没有出现 publisher 或残留 codec 进程。
- 结论：旧接口存在明显硬编码/占位行为，空请求成功不能证明算法启动。新后台不得照搬其“任何请求都成功”的逻辑。

### 5.2 当前 `POST /vms/analysis`：启动分析任务

- 证据：A。
- 方法：`POST`
- 可选鉴权：部署配置启用时请求头必须带 `X-Subject-Saas`。
- 请求体：

```json
{
  "deviceId": "设备业务ID，可为字符串或数字",
  "uuid": "设备UUID",
  "ip": "摄像机或NVR IP",
  "port": 80,
  "userName": "设备账号",
  "password": "设备密码",
  "manufacturer": "hk",
  "deviceType": "ipc",
  "channelId": 1,
  "subType": "sub",
  "pushModel": "lan",
  "sourceUrl": "仅在明确允许时使用的源地址",
  "analysis": "受控模型名称"
}
```

字段说明：

| 字段 | 规则 |
|---|---|
| `deviceId/uuid` | 流标识优先使用 `uuid`；至少要有可用标识 |
| `channelId` | 当前通用分析规范要求 `>=1`，缺省时归一为 1 |
| `subType` | `main` 或 `sub`；兼容旧字段 `subtype=0/1` |
| `pushModel` | `lan` 或 `wan`，缺省为 `lan` |
| `analysis` | 必填；只能是 `vms-server/config/devices.json.models` 中的键，不能直接传任意本地模型路径 |
| `ip/port/userName/password/...` | 传入直连信息时由 VMS 生成 RTSP；也可从受控 `devices` 映射解析源 |

海康 RTSP 规则：当前复现 VMS 不使用设备表中的 80/443 作为视频端口，而固定使用 RTSP 554，路径为 `/Streaming/Channels/{channel}{01|02}`；`01` 主码流，`02` 辅码流。海康 SDK 8000 属于 VDM 语音设备登录，不是 VMS 视频拉流端口。

成功响应：

```json
{
  "url": "rtmp://.../live/sub-lan--设备UUID",
  "httpFlv": "http(s)://.../live/sub-lan--设备UUID.flv",
  "hls": "http(s)://.../live/sub-lan--设备UUID.m3u8"
}
```

当前真实实现会：

1. 将 `analysis` 映射到白名单中的本地模型配置路径；
2. 解析真实输入流；
3. 启动独立 `codec` 子进程并传入模型路径；
4. 可选等待 Live publisher 真正出现；
5. 记录会话用于停止和状态查询。

当前无法真实使用的原因：

- `vms-server/config/devices.json` 当前是 `{"devices":{},"models":{}}`；
- 旧 `codec` 源码不存在；
- 旧模型 cfg/weights、标签表和路径映射不存在；
- 旧 `codec` 依赖 Darknet、x264、CUDA 10、cuDNN 7，不能把两个 `.so` 当成完整算法；
- 当前主 Gin 没有调用该接口。

### 5.3 当前 `DELETE /vms/analysis`：停止分析任务

- 证据：A；这是当前复现扩展，旧二进制只明确确认分析控制器，旧完整 DELETE 协议未公开。
- 方法：`DELETE`
- 查询参数：

| 参数 | 必填 | 含义 |
|---|---:|---|
| `deviceId` 或 `uuid` | 是 | 与启动任务相同的设备标识 |
| `channelId` | 否 | 缺省 1 |
| `subType` | 是 | `main/sub`；也兼容 `subtype=0/1` |
| `pushModel` | 否 | 缺省 `lan` |
| `analysis` | 是 | 与启动时相同的模型名称 |

- 成功响应：`{}`。
- 注意：停止键包含设备、通道、码流、网络模型和实际模型路径，参数不一致会返回任务不存在。

### 5.4 `GET /vms/status`：查看运行会话

- 证据：A，当前复现运维接口。
- 方法：`GET`
- 响应：

```json
{
  "total": 1,
  "list": [
    {
      "deviceId": "...",
      "uuid": "...",
      "channelId": 1,
      "subType": "sub",
      "pushModel": "lan",
      "streamId": "sub-lan--设备UUID",
      "analysis": true
    }
  ]
}
```

不会返回源 URL、账号或密码。该接口只显示进程会话，不代表模型推理正确，也没有 FPS、延迟、GPU、丢帧、模型版本和最后结果时间。

### 5.5 旧 `GET /vms/detection?id={deviceUuid}`：读取检测结果

- 证据：B，旧二进制和本机安全请求已确认。
- 方法：`GET`
- 查询参数：`id`，设备 UUID。传 `uuid/deviceUuid/deviceId` 均不被接受，旧接口实际读取的是 `id`。
- 旧响应：

```json
{
  "uuid": "设备UUID",
  "url": "",
  "total": 0,
  "detBox": null
}
```

- 检测框类型在旧 VMS 二进制中可确认包含 `x/y/w/h/score/class`。
- 用途：按设备读取最近检测结果和结果图地址。
- 当前状态：复现 VMS **没有实现** `/vms/detection`。
- 协议缺口：旧接口没有时间戳、帧 ID、任务 ID、算法 ID、模型版本和结果序号，无法避免取到旧帧；不适合作为新 AI 后台唯一的报警输出协议。

## 6. VDM：特征提取与比对接口

VDM 的这组接口可能用于人脸或通用特征库，不等同于 VMS 的视频目标检测。旧包可以确认类型名 `ExtractReq/ExtractRes/GetSampleReq/SampleData/MatchReq/MatchRes/MatchData/MatchesResult/MatchesBox`，以及部分字段 `url/data/name/index/score/total/topK/threshold/id1/id2/cond1/cond2/x/y/w/h/class`，但类型与字段的完整对应关系无法从无源码二进制可靠还原。

### 6.1 `POST /vdm/extraction`

- 证据：B/C；旧路由和 `ExtractReq/ExtractRes` 已确认。
- 方法：`POST`
- 旧完整请求协议：未公开。向旧服务提交 `extract` 为 `audit/feature/face` 均返回 `extrace not support`，因此不能宣称 `extract` 是旧协议的正确字段或枚举。
- 当前复现请求：读取任意 JSON map，要求非空字符串 `extract`。
- 当前复现响应：`{"data":[]}`。
- 当前状态：**占位假接口**。没有读取图片、没有加载特征模型、没有生成向量。

### 6.2 `GET /vdm/sample?page={page}&pageSize={pageSize}`

- 证据：A/B。
- 方法：`GET`
- 参数：`page`、`pageSize`，整数；当前要求 `page>=0`、`pageSize>0`。
- 旧服务安全实测响应：`{"total":0,"data":null}`。
- 当前复现响应：同样始终为空。
- 当前状态：**占位假接口**。VDM SQL 中也没有找到与这组特征样本对应的真实表结构。

### 6.3 `POST /vdm/match`

- 证据：A/B。
- 方法：`POST`
- 旧类型线索：`MatchReq/MatchRes/MatchData`，二进制可见 `id1/id2/cond1/cond2/threshold/topK/index/score` 等字段，但无法可靠确认哪些字段属于本请求。
- 旧服务对空 `{}` 的响应：`{"total":0,"index":null,"score":null}`。
- 当前复现响应：不解析请求体，固定返回相同空结果。
- 当前状态：**占位假接口**。

### 6.4 `POST /vdm/matches`

- 证据：A/B。
- 方法：`POST`
- 当前复现请求：`multipart/form-data`，读取第一个文件，限制 2 MiB；字段名未强制。
- 当前复现响应：`{"total":0,"data":[]}`。
- 旧类型线索：`MatchesResult/MatchesBox`，检测框可能含 `x/y/w/h/class`，并可能使用 `topK/threshold`。
- 当前状态：**占位假接口**。没有解码图片、检测目标、提取特征或查询样本库。

### 6.5 对新 AI 后台的处理建议

- 如果新后台只做区域入侵、安全帽等视频目标检测，不需要兼容这四个 VDM 特征接口，可将其列为独立二期。
- 如果要做人脸/人员/目标特征检索，需要先取得原调用方、样本数据结构、向量维度、距离度量、阈值语义和隐私保留规则，再设计真实接口。
- 不应继续保留“固定空数组但返回 200”的行为；未实现应返回明确的 `501 Not Implemented` 或能力列表中标记不支持。

## 7. Live：AI 媒体输入输出相关接口

Live 没有算法配置、模型加载或识别结果接口。它只负责承载 VMS/新 AI 服务的媒体流。

### 7.1 `GET /stat/livestat?room={streamKey}`

- 证据：A/B。
- 方法：`GET`
- 可选参数：`room`，只查看一个流键；不传则列出全部。
- 响应：`{"publishers":[],"players":[]}`。旧空状态返回的是 `null`，当前复现为了前端稳定返回空数组。
- publisher 字段：`key/url/clients/streamId/videoBytes/videoSpeed/audioBytes/audioSpeed`。
- 用途：确认 AI/VMS 是否真的向 Live 发布流；不能证明推理模型正常。

### 7.2 `GET /control/push` 和 `GET /control/pull`

当前复现的管理路由没有限制 HTTP 方法，实际按查询参数控制 RTMP Relay：

| 参数 | 必填 | 值 | 含义 |
|---|---:|---|---|
| `oper` | 是 | `start/stop` | 启动或停止 |
| `app` | 是 | 如 `live` | RTMP application |
| `name` | 是 | 流名称 | 本地流键 |
| `url` | 是 | RTMP URL | 远端源或目标 |

- `/control/push`：本地流转推到远端。
- `/control/pull`：远端流拉到本地。
- AI 用途：新算法服务可以拉取 Live 中的标准流，或把带框结果流推回 Live。
- 安全要求：`url` 可能含密钥，必须避免出现在日志；生产部署应增加鉴权和目标白名单。

### 7.3 旧 `/live/record`、`/control/record`

旧二进制能看到路由字符串，但当前复现没有实现，且与算法配置无直接关系。若新 AI 需要报警前后录像，应单独设计事件录像接口，不能把这些未恢复路由当作可用能力。

## 8. AI 报警结果在 WebMims 中的消费接口

以下接口不是算法配置，但决定新后台输出什么数据才能被现有前端显示。

### 8.1 `GET /webMims/taskData`

- 用途：报警列表、首页报警组件等读取真实报警。
- 查询参数：`page/pageSize/startTime/endTime/jobType/deviceName/placeId/confirm/alarmLevel`。
- 响应外层：`{"total":n,"taskDataList":[...]}`。
- 单条前端依赖字段：

| 字段 | 类型 | 来源/含义 |
|---|---|---|
| `uuid` | string | 报警 UUID |
| `jobId` | string | 行为规则 UUID |
| `jobType` | string | 算法类型 |
| `createTime` | string | 报警时间 |
| `status/confirm` | string | 报警处理状态 |
| `alarmLevel` | integer | 1～4 |
| `placeId` | string | 区域 ID |
| `deviceIp/deviceName` | string | 设备快照信息 |
| `detBox` | array | `x/y/w/h/score/class` 检测框 |
| `content` | string | 报警说明 |
| `md5` | string | 报警图片标识 |

### 8.2 `GET /ws` 的 `border` 文本消息

当前前端对 `e.data` 直接 `JSON.parse`，所以必须发送 UTF-8 文本 JSON，不能发送 Blob 或二进制帧。

```json
{
  "wst": "border",
  "data": {
    "deviceUuid": "设备UUID",
    "deviceIp": "设备IP",
    "deviceName": "设备名称",
    "jobName": "任务名称",
    "jobType": "区域入侵",
    "alarmTime": "2026-08-28 10:20:30",
    "alarmMsg": "报警说明",
    "areaCoordinate": "{\"region\":[]}",
    "total": 1,
    "image": "",
    "data": [{"x":0.1,"y":0.2,"w":0.3,"h":0.4,"score":0.95,"class":0}],
    "md5": "图片标识"
  }
}
```

当前 Gin 每秒轮询 `s_mims_task_data` 新记录，再关联 `s_mims_behavior_job` 生成该消息。`image` 当前固定为空，报警图并没有真实读取和编码。

### 8.3 当前最严重的结果链路缺口

当前没有以下任何一个真实入口：

- `POST /webMims/taskData` 或专用 AI 报警接收接口；
- 报警图片上传接口；
- `/webMims/photos/alarm/:...` 当前静态读取实现；
- 事件幂等键、帧 ID、任务配置版本、模型版本；
- AI 服务认证、签名、重放保护和限流。

也就是说，Gin 只会“读报警”，新 AI 后台目前没有受支持的方式“写报警”。直接让 AI 程序写 MySQL 虽然能让页面显示，但会把数据库 schema 与算法进程强耦合，不建议作为新架构。

### 8.4 其他报警消费与统计接口

这些接口不需要新 AI 服务直接调用，但新 AI 写入的事件必须能被它们正确统计：

| 方法和路径 | 用途 | 主要输入/输出 |
|---|---|---|
| `PUT /webMims/taskData` | 人工确认、恢复、误报处理 | 请求含 `uuid/cmd/confirmUser/processUser/suggestion/alarmLevel` |
| `GET /webMims/taskDataExport` | 导出当前筛选结果 XLSX | 使用与报警列表相同筛选条件 |
| `GET /webMims/taskData/chartShows` | 日/周/月报警趋势 | `period=day/week/month`，返回 `taskChartList` |
| `GET /webMims/taskData/todayAlarmLevel` | 今日各报警等级计数 | 返回今日总数及等级统计 |
| `GET /webMims/taskData/bigDataAnalysis` | 当前筛选结果文字汇总 | 返回 `{"content":"..."}`；不是模型推理接口 |
| `GET /webMims/taskData/todayDataByJobType` | 首页按算法类型统计今日报警 | 读取 `s_mims_task_data.jobType` |
| `GET /webMims/taskData/last7DaysCount` | 首页最近七天统计 | 读取真实报警时间聚合 |
| `GET /webMims/screen/lastAlarmVideo` | 首页读取最近报警设备/视频信息 | 依赖真实报警和设备关联 |

旧二进制还存在 `/webMims/photos/alarm/` 静态路径，但当前 Gin 没有实现。新报警图片接口落地后需要恢复等价的安全读取能力。

## 9. 当前真实、占位和缺失能力总表

| 接口/能力 | 当前状态 | 是否真实数据 | 结论 |
|---|---|---:|---|
| `GET /webMims/algorithm` | 已实现 | 是，来自字典表 | 缺算法编码和详细配置 |
| 设备 `analysisType/vmsUrl` CRUD | 已实现 | 是 | 只保存，不下发 |
| `GET /webMims/vms` | 已实现 | 是/配置项 | 缺节点能力和健康状态 |
| behaviorJob CRUD | 已实现 | 是 | 只写数据库，不同步 AI |
| `GET /webMims/behaviorJobDevice` | 已实现 | 是 | 可供前端叠加 ROI |
| 位置联动配置和 Excel 导入 | 已实现配置读写 | 是 | 旧自动调度分析任务仍缺失 |
| `POST /webMims/photo` | 已实现 | 是，真实抓图 | 仅规则底图，不是报警图 |
| `POST /webMims/video` 的 `analysis` | 未恢复 | 否 | 当前字段被 Gin 忽略 |
| `/webMims/position/currentAnalysisDevice` | 未实现 | 否 | 旧位置联动调度缺失 |
| 当前 `/vms/analysis` | 兼容层 | 只有配置齐全后才可能真实 | 当前模型白名单为空 |
| 旧 `/vms/analysis` | 有硬编码行为 | 否/不可信 | 空请求返回 `analysis-1111` |
| `/vms/detection` | 旧包存在，当前缺失 | 当前无 | 新协议应增加时间和版本字段 |
| VDM extraction/sample/match/matches | 占位 | 否 | 全部固定空结果 |
| Live 流和状态 | 已实现 | 是 | 只负责媒体平面 |
| AI 报警写入 | 缺失 | 无 | 新后台首要接口 |
| 报警图片上传/读取 | 缺失 | 无 | 当前 WS `image` 为空 |
| WebMims → AI 任务同步 | 缺失 | 无 | CRUD 与运行完全断开 |

## 10. 建议的新 AI 后台接口契约（待审核，不是旧接口）

建议新服务使用独立前缀 `/ai/v1`，不要把新私有协议伪装成已经恢复的 `/vms` 或 `/vdm` 原厂协议。

### 10.1 算法目录

#### `GET /ai/v1/algorithms`

返回 AI 服务实际支持的算法能力：

```json
{
  "total": 1,
  "list": [{
    "id": "algo-border",
    "code": "border",
    "name": "区域入侵",
    "version": "1.0.0",
    "framework": "onnxruntime",
    "labels": [{"id":0,"name":"person"}],
    "supportsRoi": true,
    "supportsVideo": true,
    "supportsImage": false,
    "defaultConfidence": 0.5,
    "enabled": true,
    "checksum": "sha256:..."
  }]
}
```

#### `POST /ai/v1/algorithms`、`PUT /ai/v1/algorithms/:id`、`DELETE /ai/v1/algorithms/:id`

仅管理员使用。模型文件应通过受控上传/对象存储引用和校验和登记，HTTP 请求不得传任意宿主机文件路径。删除前必须检查是否有任务引用。

### 10.2 任务同步

#### `PUT /ai/v1/jobs/:jobId`

幂等创建或更新一条完整任务：

```json
{
  "jobId": "行为规则UUID",
  "configVersion": 12,
  "device": {
    "uuid": "设备UUID",
    "manufacturer": "hk",
    "deviceType": "ipc",
    "channelId": 1,
    "streamProfile": "sub",
    "sourceRef": "受控媒体源引用"
  },
  "algorithm": {
    "id": "algo-border",
    "code": "border",
    "version": "1.0.0"
  },
  "schedule": {
    "timezone": "Asia/Shanghai",
    "weekDays": [1,2,3,4,5,6,7],
    "timeRanges": ["00:00:00~23:59:59"]
  },
  "roi": [{
    "enable": 1,
    "points": [{"x":0.1,"y":0.2},{"x":0.8,"y":0.2},{"x":0.8,"y":0.8}]
  }],
  "parameters": {
    "illegalThreshold": 0,
    "confirmSeconds": 3,
    "repeatSeconds": 30,
    "sensitivity": 5,
    "confidence": 0.5
  },
  "enabled": true
}
```

必须返回已接受的 `configVersion`。旧版本重试不能覆盖新版本。

#### `DELETE /ai/v1/jobs/:jobId`

幂等停止并删除任务。成功前应完成媒体会话和模型资源释放；失败时 WebMims 应保留待重试状态，不能只删数据库。

#### `POST /ai/v1/jobs/:jobId/start`、`POST /ai/v1/jobs/:jobId/stop`

用于运维或调度控制。配置 CRUD 与运行状态要分开；`enable=0` 可由 WebMims 转换为 stop，但仍保留配置。

#### `GET /ai/v1/jobs/:jobId/status`

建议返回：`state`、`configVersion`、`algorithmVersion`、`streamConnected`、`lastFrameAt`、`lastInferenceAt`、`fps`、`latencyMs`、`restartCount`、`lastErrorCode/lastErrorMessage`。

### 10.3 报警事件上报

#### `POST /webMims/internal/ai/events`

建议由 WebMims 提供内部接收接口，AI 后台调用：

```json
{
  "eventId": "全局唯一幂等ID",
  "jobId": "行为规则UUID",
  "deviceUuid": "设备UUID",
  "algorithmCode": "border",
  "algorithmVersion": "1.0.0",
  "configVersion": 12,
  "frameId": "摄像头或服务帧序号",
  "occurredAt": "2026-08-28T10:20:30.123+08:00",
  "alarmLevel": 2,
  "content": "警戒区内检测到人员",
  "boxes": [{
    "x": 0.1,
    "y": 0.2,
    "w": 0.3,
    "h": 0.4,
    "score": 0.95,
    "class": 0,
    "label": "person"
  }],
  "imageId": "报警图片对象ID",
  "imageSha256": "...",
  "extra": {}
}
```

接口要求：

- `eventId` 唯一索引，重复提交返回同一结果；
- 校验 job、device、algorithm、configVersion 的关联；
- 服务端补充 `deviceIp/deviceName/placeId/jobType/jobName` 快照；
- 将兼容字段写入 `s_mims_task_data`，再由现有 `/ws` 推送；
- 使用服务间认证、时间戳、签名或 mTLS；
- 限制单次框数量和 `extra` 大小。

### 10.4 报警图片

#### `POST /webMims/internal/ai/images`

- `multipart/form-data`；建议字段 `file/eventId/deviceUuid/capturedAt/sha256`。
- 只允许 JPEG/PNG，校验文件头、尺寸、像素上限和大小；文件名由服务端生成。
- 返回 `imageId` 和受控读取地址，不直接信任客户端路径。
- 应补前端兼容读取路由，如 `GET /webMims/photos/alarm/:imageId`。

### 10.5 服务健康与能力

- `GET /ai/v1/health/live`：进程存活。
- `GET /ai/v1/health/ready`：模型、GPU、数据库/队列和媒体依赖可用。
- `GET /ai/v1/capabilities`：GPU、最大并发、支持协议、算法和模型版本。
- `GET /ai/v1/metrics`：Prometheus 指标，生产环境需限制访问。

## 11. 兼容现有前端时必须保持的格式

1. 前端不需要修改时，`GET /webMims/algorithm` 仍必须保留 `{total,list:string[]}`。详细算法对象可以另开管理接口，或额外返回兼容字段但不能改变 `list` 类型。
2. behaviorJob 的 `areaCoordinate` 必须继续是 JSON 字符串，而不是直接对象；前端会执行 `JSON.parse`。
3. `execWeek` 继续返回逗号字符串，`execTime` 返回字符串数组。
4. `/ws` 必须发送文本 JSON；`wst` 为 `border`，目标框放在 `data.data`。
5. `GET /webMims/taskData` 的目标框字段名是 `detBox`，而 WebSocket 中字段名是 `data`；两者不要混淆。
6. 检测框坐标应统一为相对比例。建议规定左上角 `x/y`、宽高 `w/h` 均为 0～1，并在接口层拒绝越界值。
7. 当前前端以中文 `jobType` 展示；新后台内部必须使用稳定 `algorithmCode`，WebMims 负责映射。

## 12. 开发顺序建议

建议按以下顺序实施，先闭环再扩展：

1. 补齐算法表的 `code/version/enabled` 等字段并保留旧 9 组映射；先不改变前端响应。
2. 定义并实现 WebMims → 新 AI 后台的幂等任务同步接口，覆盖新增、修改、启停、删除和失败重试。
3. 实现新 AI 后台的真实视频接入、模型白名单、任务状态和健康检查。
4. 实现 AI → WebMims 的报警事件和报警图片内部接口，打通 `s_mims_task_data`、图片读取和 `/ws`。
5. 用一台海康相机完成区域入侵端到端测试：配置 ROI → 启动任务 → 真实目标框 → 报警图 → 页面实时推送 → 历史查询。
6. 再接其余 8 种算法，并逐个明确 `illegalThreshold`、`sensitivity`、类别表和验收标准。
7. 最后决定是否需要恢复 VDM 特征库四接口和位置联动 `currentAnalysisDevice`。

## 13. 审核前必须确认的问题

1. 一台相机是否允许同时运行多个算法？现有前端和后端是一设备一规则。
2. 9 种算法各自的模型文件、版本、类别表、输入尺寸和硬件要求是什么？
3. `illegalThreshold` 对每种算法分别表示数量、面积、距离还是其他值？单位是什么？
4. `sensitivity=1～10` 如何映射到置信度、NMS、跟踪或持续时间参数？
5. 报警图片保存多少天，是否需要报警前后录像，谁负责清理？
6. 新 AI 后台直接拉摄像机，还是统一从 VMS/Live 取流？建议凭据只交给媒体接入层。
7. 后端视频分析 `channelNum` 的起始值到底是 0 还是 1？海康与 NVR 通道如何统一？
8. 位置联动是否仍是正式需求；若是，需要提供位置分析表的真实业务规则。
9. VDM 特征接口是否有真实调用方和样本库；若没有，不应阻塞视频 AI 第一阶段。
10. 服务间认证采用 mTLS、签名 Token 还是内网 API Key；不能裸开放模型控制和报警写入接口。

## 14. 本次审计发现的假数据和假接口

- 旧 VMS `POST /vms/analysis` 对空 `{}` 返回固定 `analysis-1111` 地址，不能视为真实 AI 成功。
- 当前 `vms-server/config/devices.json.models` 为空，当前 `/vms/analysis` 没有可用真实模型配置。
- 当前 VDM `/vdm/extraction` 固定返回空 `data`。
- 当前 VDM `/vdm/sample` 固定返回 0 条。
- 当前 VDM `/vdm/match` 固定返回空 index/score。
- 当前 VDM `/vdm/matches` 只检查上传文件，固定返回空结果。
- 当前 WebSocket 报警中的 `image` 固定为空字符串。
- 当前 Gin 没有模拟报警写入，但也没有真实 AI 报警接收入口；`s_mims_task_data` 是否有数据完全依赖外部程序直接写库。
- 前端 `socket.ts` 中有一段注释掉的模拟报警示例，不会执行，不是当前运行数据。

## 15. 主要证据位置

- 旧算法映射：`.vendor-inspection/full-audit-20260828/webmims/payload/webMims_server/conf/server.conf`
- 旧 WebMims 路由和符号：`.vendor-inspection/full-audit-20260828/webmims/binary.strings.txt`
- 旧 VMS 路由、模型类型和 codec 参数：`.vendor-inspection/full-audit-20260828/vms/binary.strings.txt`
- 旧 VDM 特征接口类型：`.vendor-inspection/full-audit-20260828/vdm/binary.strings.txt`
- 当前 WebMims 规则：`internal/behaviorjob/`
- 当前算法类型查询：`internal/alarmquery/handler_statistics.go`、`internal/alarmquery/repository.go`
- 当前 VMS 节点：`internal/vmsnode/`
- 当前报警和 WebSocket：`internal/alarmquery/`、`internal/realtime/`
- 当前 VMS 分析兼容层：`vms-server/internal/live/`、`vms-server/config/devices.json`
- 当前 VDM 占位接口：`vdm-server/internal/server/server.go`
- 当前 Live 管理接口：`live-server/internal/manage/server.go`
- 当前前端规则表单：`webconfigurationproject-main/src/views/main/device-manage/config/form.config.ts`
- 当前前端 API：`webconfigurationproject-main/src/api/main/device-manage/config-rules.ts`、`webconfigurationproject-main/src/api/main/alarm-query/`
- 当前前端 WebSocket：`webconfigurationproject-main/src/utils/socket.ts`
