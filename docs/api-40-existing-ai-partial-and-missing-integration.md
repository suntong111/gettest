# 现有 AI/算法半成品接口与缺失对接清单

> 编写日期：2026-08-28  
> 本文只记录“已经存在但只做了一部分、只剩外壳、当前缺少对接”的接口。  
> 已完整完成且与 AI 对接无缺口的功能不写入本文。  
> 本文没有修改 `api-38`、`api-39`，也没有修改任何代码。

## 1. 先纠正上一份文档中的接口性质

以下接口在旧升级包、当前 Gin、当前 VMS、当前 VDM、当前 Live 中都不存在：

```text
GET    /ai/v1/health/ready
GET    /ai/v1/algorithms
PUT    /ai/v1/jobs/:jobId
POST   /ai/v1/jobs/:jobId/start
POST   /ai/v1/jobs/:jobId/stop
DELETE /ai/v1/jobs/:jobId
GET    /ai/v1/jobs/:jobId/status
```

这些是 `api-39` 中提出的建议接口，不是旧系统原有接口，不能让 AI 人员按“已有接口”直接对接。

本系统能够确认的 AI 主接口是：

```text
WebMims 配置入口：/webMims/behaviorJob
WebMims 点播/分析入口：/webMims/video
VMS 算法进程入口：/vms/analysis
VMS 检测结果读取：/vms/detection
VDM 特征接口：/vdm/extraction、/vdm/sample、/vdm/match、/vdm/matches
```

其中只有 `/vms/analysis` 能确认最终把模型参数传给旧 `codec`；behaviorJob 中的 ROI、时段、灵敏度等参数目前没有传到 VMS 或算法进程。

## 2. 只看这张表即可知道哪里没接完

| 编号 | 所属服务 | 真实接口 | 谁调用 | 当前完成程度 | 实际传给 AI/算法的参数 | 还缺什么 |
|---:|---|---|---|---|---|---|
| 1 | WebMims | `GET /webMims/algorithm` | Vue → Gin | 一半 | 没有调用 AI，只返回中文名称 | 当前丢失旧算法编码、版本和模型对应关系 |
| 2 | WebMims | `POST/PUT/DELETE /webMims/behaviorJob` | Vue → Gin | 一半 | 当前一个参数都没有传给 AI | 规则保存后应启动/更新/停止 VMS 分析任务 |
| 3 | WebMims | `GET /webMims/vms?analysisType=` | Vue → Gin | 一半 | 没有调用 AI，只返回节点地址 | 节点没有算法能力、模型和健康状态 |
| 4 | WebMims | `POST /webMims/video` | Vue → Gin → VMS | AI 部分缺失 | 当前只给 `/vms/video` 传设备和视频参数 | 旧 `analysis` 分支未恢复，当前不会调用 `/vms/analysis` |
| 5 | WebMims | `GET /webMims/position/currentAnalysisDevice` | 旧页面/调度 → WebMims | 当前未实现 | 无 | 旧位置联动选择并启停分析相机的逻辑缺失 |
| 6 | VMS | `POST /vms/analysis` | 旧 WebMims → VMS | 只有进程外壳 | 当前可传视频源字段和 `analysis` 模型名 | 模型白名单为空；没有 ROI、时段、阈值、灵敏度；旧 codec/模型缺失 |
| 7 | VMS | `DELETE /vms/analysis` | 当前建议由 WebMims → VMS | 当前复现扩展 | 设备会话字段和 `analysis` | 当前 WebMims 没调用；旧原厂 DELETE 协议未完整确认 |
| 8 | VMS | `GET /vms/detection?id=` | 旧 WebMims/调用方 → VMS | 旧包有，当前缺失 | 这是读结果，不向 AI 传配置 | 当前 VMS 没实现，算法结果也没有进入 WebMims 报警表 |
| 9 | VDM | `POST /vdm/extraction` | 未找到当前前端调用 | 外壳/假结果 | 当前只读取 `extract` 字符串，但没有调用算法 | 旧正确请求协议、图片输入、特征模型和真实向量都缺失 |
| 10 | VDM | `GET /vdm/sample` | 未找到当前前端调用 | 外壳/假结果 | 不向 AI 传参数 | 没有样本库和真实分页数据 |
| 11 | VDM | `POST /vdm/match` | 未找到当前前端调用 | 外壳/假结果 | 当前请求体完全忽略 | 没有特征输入、阈值、TopK 和比对算法 |
| 12 | VDM | `POST /vdm/matches` | 未找到当前前端调用 | 外壳/假结果 | 当前只收一个文件，未传算法 | 没有目标检测、特征提取、样本库查询和真实结果 |
| 13 | WebMims | AI 报警进入 WebMims 的接口 | AI/VMS → WebMims | 接口不存在 | 无 | 没有可确认的旧 HTTP 接口；当前只能依赖外部程序直接写数据库 |
| 14 | WebMims | AI 报警图片进入 WebMims 的接口 | AI/VMS → WebMims | 接口不存在 | 无 | 旧包有 `/webMims/photos/alarm/` 读取痕迹，但当前没有上传和读取闭环 |

Live 不在上表中，因为 Live 的职责是媒体传输。旧包和当前代码都没有 Live 算法配置接口，不应让 AI 人员在 Live 中开发模型配置 API。

## 3. WebMims：现有但没有接到 AI 的接口

### 3.1 `GET /webMims/algorithm`

#### 接口身份

- 所属：WebMims/Gin。
- 是否旧系统真实存在：是。
- 是否当前复现存在：是。
- 方法：`GET`。
- 调用者：当前 Vue 设备管理“配置规则”弹窗。
- AI 是否会收到请求：不会。

#### 请求参数

无请求参数。

#### 当前响应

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

#### 当前做了什么

只从 `s_mims_algorithm_type.name` 查询中文名称，返回给前端下拉框。

#### 还没有做什么

没有向 AI 请求能力，也没有返回算法模型参数。旧 WebMims 配置中原本有以下映射，当前 Gin 只保留了左侧中文名称：

| 中文名称 | 旧内部编码 |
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

#### 正确的对接位置

这个接口本身不需要把参数传给 AI。它只是前端算法字典入口。需要补的是 WebMims 内部的“中文名称 → 算法编码/模型名”映射，后续在调用真实 `/vms/analysis` 时使用。

### 3.2 `POST /webMims/behaviorJob`

#### 接口身份

- 所属：WebMims/Gin。
- 是否旧系统真实存在：是。
- 是否当前复现存在：是。
- 方法：`POST`。
- 调用者：Vue 设备管理配置规则页面。
- 当前 AI 是否收到参数：完全收不到。

#### 当前请求体

```json
{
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
```

示例值只说明格式，不代表数据库当前真实任务。

#### 这些字段本来应该怎样进入算法

| WebMims 字段 | 算法侧用途 | 当前是否传到 `/vms/analysis` |
|---|---|---:|
| `deviceUuid` | 算法任务和设备唯一标识 | 间接可以作为 VMS `uuid`，但当前未调用 |
| `jobName` | 任务日志和展示名称 | 否 |
| `jobType` | 先映射为 `border/safehat/...`，再选择模型 | 当前只保存中文，否 |
| `areaCoordinate` | ROI 多边形；坐标为 0～1 比例 | 否 |
| `execWeek` | 哪几天运行任务 | 否 |
| `execTime` | 每天哪些时间段运行 | 否 |
| `illegalThreshold` | 违规阈值；具体单位尚未确认 | 否 |
| `illegalConfirm` | 连续违规确认秒数 | 否 |
| `repeatTime` | 同类报警重复间隔秒数 | 否 |
| `sensitivity` | 灵敏度 1～10 | 否 |
| `enable` | 是否启动算法任务 | 否 |

#### 当前做了什么

只校验参数、生成规则 UUID、写入 `s_mims_behavior_job`，然后返回：

```json
{"result":"success"}
```

#### 当前缺失的真实调用

保存成功后，WebMims 目前没有调用实际存在的：

```text
POST /vms/analysis
```

旧 WebMims 二进制中存在 `StartVmsAnalysisVideo`，说明原系统确实有“规则/设备 → VMS 分析”的内部调用，但当前 Gin 没有恢复这段编排。

#### 需要补在哪里

应补在 WebMims 的 behaviorJob Logic/Service 层，不应让 Vue 直接调用 VMS。需要做的转换是：

1. 用 `deviceUuid` 查询设备 IP、账号、密码、厂家、通道、VMS 地址和分析类型。
2. 用 `jobType` 查询旧算法编码，例如“区域入侵”转换为 `border`。
3. 组装 `/vms/analysis` 请求。
4. 处理 VMS 返回的真实成功或失败。
5. 保存“规则已保存但算法未启动”或“算法已启动”的同步状态。

### 3.3 `PUT /webMims/behaviorJob`

- 所属：WebMims/Gin。
- 旧接口：真实存在。
- 当前状态：只更新数据库，未更新算法任务。
- 请求参数：与 POST 相同，额外要求 `uuid`。

当前缺失行为：

- ROI 修改后没有传给算法。
- 时段修改后没有传给算法。
- 灵敏度和阈值修改后没有传给算法。
- `enable` 从 1 改成 0 时，没有停止 `/vms/analysis`。
- 算法类型当前在前端编辑时被禁用，但后端仍应校验映射存在。

旧 VMS `/vms/analysis` 当前恢复的请求只支持模型名和视频源，不支持 ROI 等规则字段。因此这里只恢复调用还不够，VMS/codec 与算法程序之间还要补规则参数通道。

### 3.4 `DELETE /webMims/behaviorJob?id={uuid}`

- 所属：WebMims/Gin。
- 旧接口：真实存在。
- 当前状态：只删除数据库记录。
- 请求参数：查询参数 `id=规则UUID`。

当前缺失行为：删除规则前没有调用停止分析。当前复现 VMS 可调用：

```text
DELETE /vms/analysis
```

但这是当前 VMS 复现扩展，旧原厂 DELETE 协议没有完整文档。WebMims 目前也没有保存足够的运行会话状态来保证停止参数与启动参数完全一致。

### 3.5 `GET /webMims/vms?analysisType={n}`

#### 接口身份

- 所属：WebMims/Gin。
- 旧接口：真实存在。
- 当前接口：存在。
- 调用者：Vue 设备管理页面。
- AI 是否收到请求：不会。

#### 参数

| 参数 | 类型 | 含义 |
|---|---|---|
| `analysisType` | integer | `0` 不分析、`1` 前端分析、`2` 后端视频分析、`3` 后端图片分析 |

#### 当前只做了什么

- 类型 2 等视频场景返回 VMS 地址。
- 类型 3 返回旧 IMS 图片分析地址配置。

#### 缺失部分

返回的只是字符串地址，没有说明该节点支持哪些算法、是否有模型、是否健康、是否有 GPU、还有多少并发。

这个接口也不负责传算法参数。实际算法参数应该由 WebMims 选择节点后调用该节点的 `/vms/analysis`。

### 3.6 `POST /webMims/video`

#### 接口身份

- 所属：WebMims/Gin。
- 旧接口：真实存在。
- 当前接口：存在，但只完成普通点播。
- 调用链：Vue → `/webMims/video` → `/vms/video`。

#### 当前请求体

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "设备UUID"
}
```

当前前端 TypeScript 类型还允许：

```json
{"analysis":"enable"}
```

但当前页面代码中没有找到真正提交 `analysis=enable` 的位置；即使提交，当前 Gin `PlayRequest` 没有这个字段，也会静默忽略。

#### 旧系统的 AI 分支证据

旧 WebMims 二进制可以确认：

- `PostVideoReq` 中存在 `json:"analysis"`。
- 存在 `StartVmsAnalysisVideo`。
- 存在 `StopVmsAnalysisVideo`。
- 存在 `vmsVideoControl`。

所以旧 `/webMims/video` 不只是播放视频，还能够根据 `analysis` 控制 VMS 分析。

#### 当前缺失的调用

| `cmd` | `analysis` | 旧逻辑应做什么 | 当前实际做什么 |
|---|---|---|---|
| `play` | 无 | 普通点播 | 调用 `/vms/video`，已做 |
| `play` | `enable` | 启动分析视频 | 仍只调用 `/vms/video`，AI 参数被忽略 |
| `stop` | `enable` 或已有分析会话 | 停止分析 | 当前 `/webMims/video` 只接受 `cmd=play`，停止链路未恢复 |

这里真正应该对接的主接口仍然是已有的 `POST /vms/analysis`，不是新建 `/ai/v1/jobs`。

### 3.7 `GET /webMims/position/currentAnalysisDevice`

- 所属：旧 WebMims。
- 旧接口：二进制确认真实存在，方法为 GET。
- 当前 Gin：没有实现。
- 用途：根据采煤机位置和位置分析配置，算出当前应运行 AI 的相机。
- 旧内部函数：`caclAnalysisVideoUuidByPosition`、`caclAllAnalysisVideoUuidByOne`、`StartVmsAnalysisVideo`、`StopVmsAnalysisVideo`。

完整查询参数和响应结构没有出现在旧 Swagger，当前也没有旧源码，不能虚构。需要先恢复旧位置调度数据逻辑，再决定它是否继续调用 `/vms/analysis`。

这个接口缺失影响的是“自动换分析相机”，不影响第一阶段手工为固定相机启动算法。

## 4. VMS：真实算法入口只做了进程外壳

### 4.1 `POST /vms/analysis`

#### 接口身份

- 所属：VMS。
- 旧接口：二进制确认真实存在。
- 当前复现：存在。
- 旧调用者：WebMims 的 `StartVmsAnalysisVideo`。
- 当前调用者：当前 Gin 没有调用它。
- 这是当前能够确认的主要算法启动接口。

#### 旧接口能够确认到什么程度

旧二进制能确认：

- 请求类型 `PostAnalysisReq`。
- 响应类型 `PostAnalysisRes`。
- 字段 `analysis`。
- 旧 codec 命令行包含 `-aimodel %s -uuid %s`。
- 成功响应包含 `url/httpFlv/hls`。

旧服务对空 `{}` 也返回固定 `analysis-1111` 播放地址，因此旧实现含硬编码，不能把空请求成功当成算法真正启动。

#### 当前复现接口接受的请求体

```json
{
  "deviceId": "设备业务ID，可为字符串或数字",
  "uuid": "WebMims设备UUID",
  "ip": "摄像机或NVR IP",
  "port": 80,
  "userName": "设备账号",
  "password": "设备密码",
  "manufacturer": "hk",
  "deviceType": "ipc",
  "channelId": 1,
  "subType": "sub",
  "pushModel": "lan",
  "sourceUrl": "受控情况下使用的源地址",
  "analysis": "模型白名单名称"
}
```

#### 当前真正传给旧 codec/算法进程的参数

当前 VMS 最终构造的核心启动参数是：

```text
输入视频源
输出 RTMP 地址
-aimodel <models中analysis对应的本地模型路径>
-uuid <设备标识>
```

其中：

| VMS 请求字段 | 是否影响 codec/算法 |
|---|---:|
| `uuid/deviceId` | 是，用作会话和流标识，并传 `-uuid` |
| `ip/port/userName/password/manufacturer/deviceType/channelId/subType` | 是，用来构造输入视频源 |
| `pushModel` | 是，用来选择输出推流地址 |
| `sourceUrl` | 条件使用，用作输入视频源 |
| `analysis` | 是，先在 `config/devices.json.models` 查本地路径，再传 `-aimodel` |
| ROI/区域 | 没有该字段，完全没传 |
| 执行星期和时段 | 没有该字段，完全没传 |
| `illegalThreshold` | 没有该字段，完全没传 |
| `illegalConfirm` | 没有该字段，完全没传 |
| `repeatTime` | 没有该字段，完全没传 |
| `sensitivity` | 没有该字段，完全没传 |
| `enable` | 没有该字段，靠是否调用启动/停止表达 |

#### 当前为什么仍不能用真实 AI

`vms-server/config/devices.json` 当前内容是：

```json
{
  "devices": {},
  "models": {}
}
```

因此任何 `analysis` 名称都找不到模型。当前还缺：

1. 旧 codec 源码或新的 AI 可执行程序。
2. 9 种算法模型文件、标签和版本。
3. `models` 中“算法名称 → 模型配置路径”的真实白名单。
4. ROI、时段、阈值、灵敏度等规则参数的传递方式。
5. 算法结果返回给 VMS/WebMims 的方式。

#### AI/算法人员实际需要提供什么

如果继续兼容现有 `/vms/analysis`，AI 人员不是去开发一个新的 `/ai/v1`，而是需要提供以下之一：

1. 能被 VMS 启动的新 `codec`/AI 可执行程序，并明确命令行参数；或
2. 修改 VMS 的进程启动适配层，让 `/vms/analysis` 调用新的 AI 程序。

至少要明确：

```text
模型配置参数怎么传
设备/任务UUID怎么传
输入RTSP或媒体流怎么传
输出流是否需要
ROI JSON怎么传
灵敏度、阈值、确认时间、重复报警时间怎么传
检测结果从stdout、WebSocket、HTTP还是消息队列返回
```

当前旧命令行只有 `-aimodel` 和 `-uuid` 的证据，其余算法参数没有现成接口可直接传。

### 4.2 `DELETE /vms/analysis`

#### 接口身份

- 所属：当前复现 VMS。
- 当前接口：真实存在。
- 旧原厂接口：旧二进制能确认 Analysis 控制器，但完整 DELETE 协议没有 Swagger 证据；因此这是当前复现的兼容扩展。

#### 查询参数

```text
deviceId 或 uuid
channelId
subType（或旧 subtype=0/1）
pushModel
analysis
```

这些参数必须与启动时组成同一个会话键。当前 WebMims 没有调用该接口，所以规则禁用或删除不会停止分析进程。

#### 缺失部分

- WebMims 到该接口的调用。
- 规则 UUID 与 VMS 会话的持久化关系。
- 停止失败重试。
- AI 子进程释放模型、GPU、解码器和推流资源的真实确认。

### 4.3 `GET /vms/detection?id={deviceUuid}`

#### 接口身份

- 所属：旧 VMS。
- 旧接口：真实存在并已安全请求验证。
- 当前复现 VMS：没有实现。
- 方法：`GET`。
- 查询参数的准确名字：`id`。不是 `uuid`、`deviceUuid` 或 `deviceId`。

#### 旧服务安全实测响应

```json
{
  "uuid": "audit-nonexistent",
  "url": "",
  "total": 0,
  "detBox": null
}
```

这是使用不存在设备标识得到的真实空结果，不是模拟检测结果。旧二进制类型可以确认非空 `detBox` 的单框字段为 `x/y/w/h/score/class`，但旧包中没有可用于本文展示的真实非空检测样本。

#### 这个接口与 AI 的关系

它不是给 AI 传配置，而是从 VMS 读取算法已经产生的最近检测结果。AI 程序至少要把以下结果交给 VMS，VMS 才能实现该接口：

```text
设备UUID
结果图片URL
目标总数
每个框的 x/y/w/h
置信度 score
类别 class
```

#### 当前缺失部分

1. 当前 VMS 没有 `/vms/detection` 路由。
2. 当前 AI/codec 没有真实输出。
3. 没有结果缓存模型。
4. 旧响应没有时间戳、帧 ID、任务 UUID 和模型版本。
5. 当前 WebMims 没有代码把该结果可靠写入 `s_mims_task_data`。

如果严格复现旧接口，应先实现上述旧字段；新增字段只能作为兼容扩展，不能修改现有字段名。

## 5. VDM：四个真实路由目前都是算法空壳

这四个路由在旧 VDM 二进制中真实存在，但当前复现代码没有算法实现。当前前端代码没有找到对它们的调用，所以开发前还要确认真实调用方。

### 5.1 `POST /vdm/extraction`

#### 旧接口证据

- 路由真实存在。
- 旧类型：`ExtractReq`、`ExtractRes`。
- 旧控制器：`ExtractHandler/postExtractControl`。
- 旧业务函数：`models.PostExtract`。

#### 当前复现请求

当前复现只读取 JSON 中的：

```json
{"extract":"某个字符串"}
```

然后固定返回：

```json
{"data":[]}
```

#### 必须注意

`extract` 是当前复现外壳采用的字段，不是已经完整恢复的旧原厂协议。向旧服务提交 `audit/feature/face` 都返回“不支持”，说明旧正确枚举或完整请求仍未知。

#### 缺失的算法输入/输出

旧二进制只能看到 `url/data` 等字段线索，无法确定完整归属。要真实开发至少还缺：

- 输入是图片 URL、图片 base64 还是 multipart 文件。
- `extract` 的合法类型。
- 特征模型 ID 和版本。
- 输出向量的类型、维度和编码。
- 是否同时返回检测框和类别。

在这些信息未确认前，不能让 AI 人员按当前 `{"extract":"..."}` 开发正式算法。

### 5.2 `GET /vdm/sample?page={page}&pageSize={pageSize}`

- 所属：VDM。
- 旧接口：真实存在。
- 当前参数：`page`、`pageSize`。
- 当前响应：固定 `{"total":0,"data":null}`。
- 是否给 AI 传参：不传，这是查询特征样本库。

当前缺失：样本表、样本新增来源、样本删除/更新接口、特征向量、名称/类别、真实分页查询。旧 VDM SQL 中没有找到可直接使用的特征样本表。

### 5.3 `POST /vdm/match`

- 所属：VDM。
- 旧接口：真实存在。
- 旧类型：`MatchReq`、`MatchRes`、`MatchData`。
- 当前复现：完全不解析请求体。
- 当前响应：固定 `{"total":0,"index":null,"score":null}`。

旧二进制能看到 `id1/id2/cond1/cond2/threshold/topK/index/score` 字段，但不能可靠确定每个字段属于哪个请求结构。因此当前没有一份可以直接交给 AI 开发的真实请求协议。

需要先确认这是“两个特征直接比对”还是“一个特征与样本库比对”，然后才能确定 AI 要接收：

```text
特征1/图片1
特征2/图片2或样本库条件
阈值 threshold
返回数量 topK
```

### 5.4 `POST /vdm/matches`

- 所属：VDM。
- 旧接口：真实存在。
- 当前复现请求：`multipart/form-data`，读取任意字段下的第一个文件，最大 2 MiB。
- 当前复现响应：固定 `{"total":0,"data":[]}`。

当前只验证文件存在，没有把图片交给 AI。真实实现还缺：

1. 固定 multipart 字段名。
2. 图片格式和尺寸限制。
3. `threshold/topK` 参数位置。
4. 图中目标检测。
5. 每个目标的特征提取。
6. 与样本库比对。
7. `MatchesBox` 中框、类别、分数和样本信息的准确响应结构。

## 6. AI 结果进入 WebMims：当前没有可确认的主 HTTP 接口

这是最容易误解的地方。

### 6.1 当前已经存在什么

WebMims 当前只存在“读结果”的接口：

```text
GET /webMims/taskData
GET /ws
```

它们分别从 `s_mims_task_data` 读取报警历史和新增报警。它们不是 AI 上报接口。

### 6.2 旧包能确认什么

旧 WebMims 二进制存在：

```text
models.WsClientRead
models.WsClientReadThread
models.wsClientConnHandler
models.addTaskData
models.addTaskRecord
dbs.DbAddTaskData
```

旧 VMS 二进制存在：

```text
WsMsgSend
DetectionResult
DetectionResultSend
```

这些符号说明旧系统很可能通过 WebSocket/内部连接接收 VMS 检测结果并写入报警表，而不是由前端提交报警。

但是旧包没有源码，二进制中也没有恢复出一个能够准确确认路径、握手参数和消息外层的 WebMims 报警接收 HTTP 接口。因此不能在本文伪造一个接口名字让 AI 人员调用。

### 6.3 当前真正缺什么

需要在两种方案中确认一种：

#### 方案 A：恢复旧 VMS 结果方式

1. 从旧 VMS 进一步恢复 WebSocket 路径和 `WsMsgSend/DetectionResultSend` 消息格式。
2. 在当前 VMS 中实现算法结果缓存和发送。
3. 在当前 WebMims 中实现对应客户端。
4. 收到结果后写入 `s_mims_task_data`。

#### 方案 B：定义新的内部报警接口

这会是新开发，不是原接口复现。只有用户确认方案 B 后，才能确定接口名字和参数，不能先写成已经存在。

无论选哪种，AI 最终至少要提供这些结果字段：

| 字段 | 当前前端/数据库用途 |
|---|---|
| 设备 UUID | 关联设备和 behaviorJob |
| 任务/规则 UUID | 关联任务名称、ROI 和算法类型 |
| 算法类型 | 显示中文报警类型 |
| 报警时间 | 历史排序和实时推送 |
| 报警说明 | 前端 `alarmMsg/content` |
| 图片或图片地址 | 报警预览 |
| `x/y/w/h` | 前端绘制检测框 |
| `score` | 置信度 |
| `class` | 类别 ID |

## 7. 目前需要开发的真实调用链

### 7.1 固定相机后端视频分析

真实已有接口应该按以下链路补齐：

```text
Vue
  POST /webMims/behaviorJob
    ↓ 当前到这里就停止了
WebMims 查询设备和算法编码
  POST http://设备绑定的vmsUrl/vms/analysis
    ↓
VMS 使用 analysis 查模型白名单
  启动新AI/codec程序：输入流 + 模型 + uuid + 规则参数
    ↓
AI 输出 DetectionResult
    ↓ 当前输出通道未恢复
VMS /vms/detection 或旧WebSocket结果通道
    ↓
WebMims 写入 s_mims_task_data
    ↓
GET /ws 向现有前端推 border 文本JSON
```

这条链路不需要新建 `/ai/v1/algorithms` 才能开始。第一步应当围绕已有 `/vms/analysis` 明确新 AI 程序如何被启动以及如何接收完整规则参数。

### 7.2 规则修改、禁用和删除

```text
PUT /webMims/behaviorJob
  -> 更新/重启对应 /vms/analysis 会话

enable: 1 -> 0
  -> DELETE /vms/analysis

DELETE /webMims/behaviorJob
  -> 先 DELETE /vms/analysis
  -> 停止成功后再删除或标记待删除
```

### 7.3 位置联动

```text
位置数据变化
  -> WebMims 根据 positionAnalysis/positionRelation 计算设备
  -> 停止上一台设备 /vms/analysis
  -> 启动下一台设备 /vms/analysis
```

当前只保存了位置配置，计算和启停分析任务尚未恢复。

## 8. `/vms/analysis` 目前还差的算法参数

这是 AI 人员和 Go/VMS 人员下一步最需要确认的表。

| 参数 | 来源接口 | 当前是否到 VMS | 当前是否到算法进程 | 谁需要补 |
|---|---|---:|---:|---|
| 设备 UUID | behaviorJob → device | 否，因 WebMims 未调用 | VMS 支持 `-uuid` | Go/WebMims |
| 摄像机输入源 | device | 否，因 WebMims 未调用 | VMS 支持输入 URL | Go/WebMims |
| 算法编码 | `/webMims/algorithm` 映射 | 否 | VMS 支持 `-aimodel`，但模型表为空 | Go + AI/VMS |
| 模型文件路径 | VMS `models` 白名单 | 配置为空 | 无有效路径 | AI/VMS |
| ROI 多边形 | behaviorJob.areaCoordinate | 否 | 无命令行/IPC 参数 | AI/VMS |
| 执行星期 | behaviorJob.execWeek | 否 | 无 | Go 调度或 AI/VMS |
| 执行时段 | behaviorJob.execTime | 否 | 无 | Go 调度或 AI/VMS |
| 违规阈值 | behaviorJob.illegalThreshold | 否 | 无 | AI 先明确语义，VMS 再传 |
| 确认秒数 | behaviorJob.illegalConfirm | 否 | 无 | AI/VMS |
| 重复报警间隔 | behaviorJob.repeatTime | 否 | 无 | AI/VMS |
| 灵敏度 | behaviorJob.sensitivity | 否 | 无 | AI 先给映射，VMS 再传 |
| 是否启用 | behaviorJob.enable | 否 | 靠启动/停止表达 | Go/WebMims |
| 报警等级 | device.alarmLevel | 否 | 无 | Go 保存结果时使用或传 AI |

## 9. AI 人员现在需要给出的不是新 API，而是这份适配说明

为了继续使用真实已有的 `/vms/analysis`，AI 人员需要先给 Go/VMS 人员以下内容：

1. 新 AI 程序的可执行文件或调用方式。
2. 启动一个任务的真实命令行，例如：

```text
ai_detector --input <rtsp> --model <model> --uuid <deviceUuid> --rule <rule.json>
```

上面只是格式示意，准确参数名由 AI 人员提供，不是当前已有命令。

3. ROI 的接收格式：命令行 JSON、规则文件、stdin、Unix Socket、WebSocket 或其他 IPC。
4. 9 种算法各自的模型文件、内部编码和标签表。
5. `illegalThreshold` 在每种算法中的含义和单位。
6. 灵敏度 1～10 如何映射为置信度、NMS、跟踪或其他参数。
7. `illegalConfirm` 和 `repeatTime` 是由 AI 程序处理，还是由 WebMims 处理。
8. 检测结果如何从 AI 程序返回给 VMS：stdout、文件、共享内存、WebSocket、HTTP 或消息队列。
9. 结果消息中 `uuid/url/total/detBox` 的准确格式。
10. 程序如何停止，收到什么信号后释放 GPU、解码器和推流资源。
11. 模型加载失败、断流、GPU OOM、输入格式错误的退出码和错误文本。

AI 人员提供这些以后，Go/VMS 才能在现有 `/vms/analysis` 后面真正接上新算法程序。

## 10. Go 人员下一步要改的实际位置

本文不执行代码修改，只定位需要修改的位置。

### 10.1 WebMims

| 需要补的功能 | 当前代码位置 | 要调用的真实接口 |
|---|---|---|
| behaviorJob 新增后启动分析 | `internal/behaviorjob/logic.go` 附近增加独立 VMS 编排 | `POST /vms/analysis` |
| behaviorJob 修改后更新分析 | 同上 | 停止并重新 `POST /vms/analysis`，或确认算法支持热更新 |
| behaviorJob 禁用/删除后停止 | 同上 | `DELETE /vms/analysis` |
| 恢复 `/webMims/video` 的 analysis 分支 | `internal/video/model.go`、`logic.go` | `POST/DELETE /vms/analysis` |
| 恢复位置联动 | 当前 systemset/machineposition 之外新增调度 Logic | `POST/DELETE /vms/analysis` |
| 接收检测结果并写报警 | 当前没有对应入口 | 先确认旧 VMS WebSocket，不能先虚构路由 |

### 10.2 VMS

| 需要补的功能 | 当前代码位置 | 说明 |
|---|---|---|
| 模型白名单 | `vms-server/config/devices.json` | 填真实算法名到模型配置路径，禁止伪造 |
| 新 AI 程序启动参数 | `vms-server/internal/live/` 的 Launcher/StartSpec | 在 AI 给出协议后传 ROI、阈值等 |
| 检测结果缓存 | 当前没有模块 | 支持旧 `DetectionResult` |
| 恢复检测接口 | `vms-server/internal/server/router.go` | 实现真实 `GET /vms/detection?id=` |
| 结果发送到 WebMims | 当前没有模块 | 优先恢复旧 WebSocket 格式，恢复不了再确认新协议 |

### 10.3 VDM

只有确认项目确实需要特征库后再改：

| 接口 | 当前代码位置 | 开发前必须取得 |
|---|---|---|
| `/vdm/extraction` | `vdm-server/internal/server/server.go` | 原请求结构、图片来源、模型和向量格式 |
| `/vdm/sample` | 同上 | 样本表结构和样本管理来源 |
| `/vdm/match` | 同上 | MatchReq 准确字段和比对语义 |
| `/vdm/matches` | 同上 | multipart 字段、阈值、TopK、MatchesResult 结构 |

## 11. 建议实际开发顺序

只按现有真实接口开发，顺序如下：

1. AI 人员先给出新算法程序的启动参数、规则输入和结果输出协议。
2. 在 VMS `/vms/analysis` 后面替换/适配新 AI 程序，使一台固定海康相机能真实推理。
3. 扩展 `/vms/analysis` 到 AI 程序的参数通道，至少传 `uuid + algorithm + ROI + sensitivity + illegalThreshold + illegalConfirm + repeatTime`。
4. 在当前 VMS 恢复真实 `GET /vms/detection?id=`，先与旧响应字段兼容。
5. 在 WebMims behaviorJob Logic 中补 `POST/DELETE /vms/analysis` 调用。
6. 恢复 VMS 检测结果到 WebMims 报警表的通道；先继续研究旧 WebSocket，不直接假定新 HTTP 路由。
7. 用现有 `/ws` 和 `/webMims/taskData` 验证前端实时报警和历史报警。
8. 固定相机闭环通过后，再做位置联动切换。
9. 最后确认是否真的需要开发 VDM 四个特征接口。

## 12. 第一阶段完成判定

以下全部满足，才能说现有接口已经接上 AI：

1. `POST /webMims/behaviorJob` 保存区域入侵规则后，日志中能看到调用真实 `POST /vms/analysis`。
2. VMS 请求中的 `analysis` 能映射到真实模型，不再因 `models={}` 返回找不到模型。
3. 新 AI 程序收到真实摄像机流、设备 UUID、算法编码和 ROI。
4. ROI、灵敏度、违规阈值、确认时间和重复报警间隔不是只存在数据库，而是真正到达算法或调度模块。
5. `GET /vms/detection?id=设备UUID` 返回当前帧的真实框，而不是固定空值。
6. 检测结果真实写入 `s_mims_task_data`。
7. 现有 `/ws` 向前端发送真实 `border` 文本消息。
8. 禁用或删除 behaviorJob 后，真实分析进程停止并释放资源。
9. 接口失败时返回真实错误，不能像旧 `analysis-1111` 一样返回假成功。
