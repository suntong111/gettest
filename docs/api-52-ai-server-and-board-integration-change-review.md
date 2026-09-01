# AI服务器与外接AI开发板对接改造审核稿

> 编写日期：2026-09-01  
> 文档性质：代码修改前审核稿  
> 本轮范围：只新增本文档；没有修改WebMims、VMS、ZLM、前端或`ai-server`代码  
> 重要限制：AI部门尚未提供正式HTTP接口文档，因此本文不会虚构AI接口路径、请求字段、响应字段或鉴权方式。

## 1. 审核结论

AI部门最新回复确认了两种不同的视频分析方式：

1. **服务器分析**：Go把分析流地址、算法配置和输出流信息通过HTTP发送给AI部门部署在服务器上的程序；AI程序拉取RTSP、执行分析，再把结果视频输出到ZLM。
2. **外接AI开发板分析**：开发板提供已经分析过的RTSP结果流；Go/VMS只负责让ZLM拉取该RTSP，前端仍播放ZLM生成的HTTP-FLV。

两种模式不能继续混在当前`analysisType`中。现有`analysisType`表达的是“不分析/前端分析/后端视频分析/后端图片分析”，并不表达“服务器还是开发板”。

当前`ai-server`的`GET /ai/tasks`设计是假设AI设备主动向Go拉任务，与AI部门现在确认的“Go调用AI程序”方向不一致。审核通过后应调整，不能直接作为正式接口交付AI部门。

## 2. 已确认、建议和待确认信息

| 分类 | 内容 | 当前结论 |
|---|---|---|
| 已确认事实 | 服务器AI程序由AI部门提供 | Go需要调用其HTTP接口 |
| 已确认事实 | 服务器分析使用RTSP输入和结果视频 | 视频不经过Go字节转发 |
| 已确认事实 | 外接开发板提供分析结果RTSP | ZLM负责拉取和协议转换 |
| 已确认事实 | 前端继续调用`POST /webMims/video` | 返回字段保持`rtmp/httpFlv/hls` |
| 已确认事实 | 行为规则保存在`s_mims_behavior_job` | 当前CRUD只写数据库，没有调用AI |
| 修改建议 | 增加“分析执行来源”配置 | 必须独立于`analysisType` |
| 修改建议 | 独立`ai-server`负责两种适配 | 服务器HTTP适配、开发板RTSP适配 |
| 待AI确认 | AI程序HTTP路径、字段、响应和鉴权 | 未确认前不得写死 |
| 待AI确认 | 开发板RTSP地址的获取方式 | 可能是固定配置，也可能由HTTP返回 |
| 待AI确认 | 报警、图片和识别结果协议 | RTSP不能承载完整业务事件 |

## 3. 当前项目中的真实字段

### 3.1 设备和分析类型

当前设备业务主键是：

```text
s_mims_device.uuid
```

前端播放请求也使用这个`uuid`：

```json
{
  "cmd": "play",
  "pushModel": "lan",
  "subType": "sub",
  "uuid": "设备表uuid"
}
```

当前`analysisType`的既有语义是：

| 值 | 当前含义 |
|---:|---|
| `0` | 不分析 |
| `1` | 前端分析 |
| `2` | 后端视频分析 |
| `3` | 后端图片分析 |

不能擅自改成：

```text
2 = 服务器分析
3 = AI开发板分析
```

否则会破坏现有“后端图片分析”的含义，并影响`GET /webMims/vms?analysisType=3`等现有逻辑。

### 3.2 行为规则

当前`s_mims_behavior_job`已经存在以下可复用字段：

| 字段 | 当前真实用途 |
|---|---|
| `uuid` | 行为规则主键 |
| `deviceUuid` | 关联`s_mims_device.uuid` |
| `jobName` | 规则显示名称 |
| `jobType` | 算法/行为类型 |
| `areaCoordinate` | ROI坐标字符串 |
| `execWeek` | 执行星期 |
| `execTime` | 执行时间段 |
| `illegalThreshold` | 违规阈值 |
| `illegalConfirm` | 违规确认参数 |
| `repeatTime` | 重复报警间隔 |
| `sensitivity` | 灵敏度 |
| `enable` | 是否启用 |

这些字段可以作为Go内部组装任务的数据来源，但**不能直接认定AI部门HTTP接口也使用相同JSON字段名和类型**。外部请求必须以AI部门正式接口文档为准，在`ai-server`适配层完成字段转换。

### 3.3 报警关联

当前可证明的关联是：

```text
s_mims_behavior_job.uuid
  → s_mims_task_data.jobId
```

因此，若AI部门允许调用方传递业务标识，优先把行为规则`uuid`作为对接值；但外部字段究竟叫`jobId`、`taskId`还是其他名称，必须按AI部门协议转换，不能提前写成事实。

## 4. 两种分析模式的正确调用链

### 4.1 服务器分析

```mermaid
sequenceDiagram
    participant UI as Web前端
    participant WEB as WebMims Go
    participant AIS as 独立ai-server
    participant VMS as vms-server
    participant ZLM as ZLMediaKit
    participant ALG as AI部门服务器程序

    UI->>WEB: 保存设备分析类型和行为规则
    WEB->>AIS: 通知创建或更新分析任务
    AIS->>VMS: 准备摄像机输入RTSP
    VMS->>ZLM: 建立摄像机RTSP拉流代理
    AIS->>ALG: 按AI正式HTTP协议下发地址和配置
    ALG->>ZLM: 拉取输入RTSP
    ALG->>ZLM: 推送分析结果RTSP
    UI->>WEB: POST /webMims/video
    WEB->>AIS: 查询该设备当前可展示的分析结果
    WEB-->>UI: 返回对应HTTP-FLV地址
```

关键点：

- AI部门提供HTTP服务端，`ai-server`实现HTTP客户端。
- `ai-server`不把摄像机账号和密码发送给AI；AI只获得ZLM输入RTSP。
- 输出结果应进入ZLM的唯一媒体路径。
- Go只管理配置、状态和地址，不转发视频数据。

### 4.2 外接AI开发板分析

```mermaid
sequenceDiagram
    participant UI as Web前端
    participant WEB as WebMims Go
    participant AIS as 独立ai-server
    participant VMS as vms-server/live-server1
    participant ZLM as ZLMediaKit
    participant BOARD as 外接AI开发板

    UI->>WEB: 保存设备和开发板分析配置
    WEB->>AIS: 通知创建或更新分析任务
    AIS->>VMS: 登记开发板分析结果RTSP
    VMS->>ZLM: 创建单路RTSP拉流代理
    ZLM->>BOARD: 拉取开发板结果RTSP
    UI->>WEB: POST /webMims/video
    WEB->>AIS: 查询该设备对应的结果流
    WEB-->>UI: 返回ZLM HTTP-FLV地址
```

关键点：

- 如果开发板RTSP是固定地址，Go保存地址并让ZLM拉取即可。
- 如果RTSP需要调用开发板HTTP接口才能取得或启动，则仍由AI部门提供接口，`ai-server`调用。
- 不是Go使用`net/http`读取RTSP，更不是Go把视频响应给浏览器。
- 一台开发板断线时只重建对应流代理，不重启整个ZLM。

## 5. 前端如何播放且不串流

现有前端只提交设备`uuid`，并读取：

```json
{
  "rtmp": "...",
  "httpFlv": "...",
  "hls": "..."
}
```

因此匹配必须在后端完成：

```text
前端窗口选择device.uuid
→ /webMims/video查询该设备
→ 查询该设备是否启用后端视频分析
→ 查询该设备唯一可展示的启用规则/结果流绑定
→ 结果流可用：返回AI结果HTTP-FLV
→ 结果流不可用或未启用：返回普通摄像机HTTP-FLV
```

不能通过图像内容、正则表达式或“最近出现的ZLM流”猜测对应关系。必须保存明确绑定：

```text
设备uuid
→ 行为规则uuid
→ 分析执行来源
→ AI节点或开发板
→ ZLM应用名和流名
```

当前前端请求没有携带行为规则`uuid`。如果同一摄像机同时存在多个可展示的AI结果，后端无法知道用户希望播放哪个。因此，在不改前端的前提下必须确定一条业务约束：

> 每台摄像机同一时间只能有一个“用于视频展示”的AI结果流；其他算法可以产生报警，但不能同时争夺`/webMims/video`返回值。

如果业务要求用户在多个算法结果视频之间切换，就必须扩展前端请求字段，这与“前端不改”冲突，需另行审核。

## 6. 不推AI流时如何处理

不能只根据数据库`enable=1`就返回AI地址。配置启用不等于AI结果流已经存在。

建议选择规则：

| 配置和媒体状态 | `/webMims/video`行为 |
|---|---|
| `analysisType!=2` | 返回普通流 |
| 没有启用的展示规则 | 返回普通流 |
| 服务器AI任务未启动或失败 | 返回普通流，并记录AI状态 |
| 开发板RTSP不可达 | 返回普通流，并记录开发板状态 |
| AI结果publisher已存在 | 返回AI结果流 |
| AI结果刚启动、尚未ready | 本次返回普通流；后续点播再选择AI流 |

不建议每次点播固定轮询15秒。任务状态应由`ai-server`维护，ZLM媒体注册/注销事件或精确媒体查询只用于确认结果流是否真实存在。

## 7. AI部门接口的边界

### 7.1 服务器AI程序必须由AI部门提供

AI部门至少需要给出以下真实协议，Go再按原样实现客户端：

| 能力 | 是否必须 | 需要AI部门确认的内容 |
|---|---:|---|
| 创建/启动分析 | 是 | URL、方法、请求JSON、响应JSON |
| 修改分析配置 | 是 | 全量覆盖还是部分更新 |
| 停止分析 | 是 | 使用什么任务标识、是否幂等 |
| 删除任务 | 建议 | 进程和资源如何释放 |
| 查询任务状态 | 建议 | 输入拉流、推理、输出推流状态 |
| 服务鉴权 | 是 | Token、签名、IP白名单或无鉴权 |
| 错误码 | 是 | 参数错误、拉流失败、模型失败等 |

本文不指定`PUT /ai/jobs/{id}`等路径，因为那只是旧文档中的建议草案，并非AI部门已经提供的真实接口。

### 7.2 外接AI开发板需要确认

| 问题 | 影响 |
|---|---|
| 分析RTSP是固定配置还是动态返回 | 决定保存配置还是调用HTTP获取 |
| RTSP中是否包含账号密码 | 决定安全存储和日志脱敏 |
| 一台板对应一台还是多台相机 | 决定节点与设备映射 |
| 每路结果如何区分 | 决定ZLM流名映射 |
| 是否提供算法启停HTTP接口 | 决定是否需要板端HTTP客户端 |
| 重启后RTSP地址是否变化 | 决定恢复和重新注册逻辑 |

### 7.3 报警结果不能只走RTSP

RTSP负责结果视频。以下内容需要AI部门另行提供HTTP、WebSocket或消息队列协议：

- 行为规则标识；
- 摄像机标识；
- 报警时间；
- 算法类型；
- 检测框坐标；
- 置信度；
- 报警文字；
- 报警图片或图片下载地址。

当前`GET /webMims/taskData`只负责查询数据库报警，不是AI上报入口；根项目`/ws`负责把已经入库的报警通知前端，也不是AI任务接口。

## 8. 审核通过后建议修改的位置

### 8.1 独立`ai-server`

当前目录保持独立服务，不放回根项目`internal`：

```text
ai-server/
├─ cmd/ai/
├─ config/
├─ docs/
└─ internal/
```

建议调整：

| 当前文件/目录 | 审核后的修改方向 |
|---|---|
| `ai-server/internal/server/router.go` | 删除或停用未经确认的AI主动拉任务路由；增加供WebMims内部调用的任务编排路由 |
| `ai-server/internal/task/handler.go` | 改为接收WebMims的创建、更新、停止通知 |
| `ai-server/internal/task/service.go` | 按分析执行来源选择服务器AI适配器或开发板适配器 |
| `ai-server/internal/task/repository.go` | 读取真实设备、规则、节点和结果流绑定 |
| `ai-server/internal/task/vms_client.go` | 只负责向VMS/ZLM准备或停止媒体流 |
| 新增服务器AI适配目录 | 按AI部门正式HTTP文档实现客户端，字段转换集中在此处 |
| 新增开发板适配目录 | 登记板端RTSP并调用ZLM拉流代理；若有HTTP控制协议也集中在此处 |
| `ai-server/docs/swagger.yaml` | 只描述本服务真实对外/内部路由；不能继续把草案当正式AI协议 |

### 8.2 根WebMims Go

前端不改，但根后端需要接通编排：

| 位置 | 建议修改 |
|---|---|
| `internal/behaviorjob` | 规则创建、修改、启停、删除成功后通知`ai-server`同步任务 |
| `internal/device` | 保存分析执行来源和节点选择；不能复用`analysisType`冒充 |
| `internal/video/logic.go` | 点播时选择普通结果或AI结果，返回字段保持不变 |
| `internal/realtime`及报警模块 | AI事件入库后继续复用现有`/ws`通知前端 |
| `cmd/server/main.go` | 注入`ai-server`内部客户端及配置，不运行AI算法 |

### 8.3 VMS、live-server1和ZLM

| 位置 | 建议修改 |
|---|---|
| `vms-server/internal/live` | 把“准备普通输入RTSP”和“登记外部结果RTSP”拆成明确能力 |
| `live-server1` | 继续复用单流拉流代理、停止和状态查询，不因一台设备断线重启ZLM |
| ZLM配置 | 保持RTSP输入和HTTP-FLV输出；为服务器AI开放受控RTSP推流入口 |

### 8.4 数据库存储

当前表没有明确字段区分服务器AI和开发板，也没有可靠持久化结果流绑定。审核后需要先确定存储方式：

- 方案A：新增独立分析节点表和任务运行表，保留现有设备/规则表语义；
- 方案B：复用现有节点表中能够证明语义相符的字段，再增加最少的缺失字段。

推荐方案A，因为不会污染`analysisType`，也能保存200路任务的节点、状态、流名和错误。但表名和列名必须在审核数据库及AI正式协议后确定，本文不提前编造建表SQL。

## 9. 明确不修改的内容

本次后续开发仍应遵守：

- 不修改Vue现有`POST /webMims/video`调用方式；
- 不修改响应字段`rtmp/httpFlv/hls`；
- 不让Go转发RTSP或FLV视频字节；
- 不把摄像机账号密码交给AI程序；
- 不把一台相机断线处理成重启整个ZLM；
- 不把AI部门未确认的字段写进正式Swagger；
- 不删除普通流回退能力。

## 10. 开发顺序

1. AI部门提供服务器程序HTTP接口文档，以及开发板RTSP/控制协议。
2. 对照真实协议确认字段映射和鉴权，不直接沿用旧草案字段。
3. 确认数据库如何表达“服务器/开发板”和结果流绑定。
4. 修改独立`ai-server`，先完成两个适配器和单元测试。
5. 修改行为规则保存后的任务同步。
6. 修改`/webMims/video`的普通流/AI流选择，保持前端合同不变。
7. 接通报警回调、数据库入库和现有WebSocket通知。
8. 分别以服务器AI、外接开发板、AI离线和网络重连场景测试。
9. 最后进行200路容量、重启恢复和单路断线测试。

## 11. 本次审核需要确认的事项

开始修改代码前，需要确认：

1. 是否接受“服务器AI”和“外接开发板”使用独立执行来源配置，不改写`analysisType`语义；
2. 是否接受每台摄像机同时只选择一个AI结果用于现有播放器展示；
3. AI结果不可用时是否自动回退普通流；
4. 是否保留独立`ai-server`作为WebMims与不同AI程序之间的适配层；
5. 是否等待AI部门正式HTTP文档后再实现服务器AI客户端；
6. 外接开发板RTSP地址由后台配置还是通过开发板HTTP接口获取；
7. 报警协议由AI主动回调Go，还是Go从AI程序订阅；
8. 是否允许新增独立分析节点/运行状态表。

## 12. 证据、结论与调用路径

### Evidence

| ID | 不可变观察 | 来源 |
|---|---|---|
| E-001 | 现有设备分析类型为0至3，类型3仍表示后端图片分析 | `internal/device/model.go`、`internal/vmsnode/logic.go`、`docs/api-01-device-list.md` |
| E-002 | 当前规则真实字段来自`s_mims_behavior_job` | `internal/behaviorjob/model.go`、`internal/behaviorjob/repository.go` |
| E-003 | 当前播放器只提交设备`uuid`并接收三个播放地址 | `internal/video/model.go`、`internal/video/logic.go` |
| E-004 | 当前`/vms/analysis`只是当前复现扩展，原版公开Swagger没有该接口 | `vms-server/internal/live/handler.go`、`docs/api-48-original-ai-zlm-nmm-interface-and-runtime-audit.md` |
| E-005 | 当前`ai-server`提供`GET /ai/tasks`让AI主动拉取 | `ai-server/internal/server/router.go` |
| E-006 | AI部门最新说明区分服务器程序分析和外接开发板RTSP分析 | 用户提供的AI部门原话，2026-09-01 |

### Findings

| ID | 结论 | 证据 | 置信度 |
|---|---|---|---|
| F-001 | 不能使用现有`analysisType`区分服务器与开发板 | E-001、E-006 | 高 |
| F-002 | 当前`GET /ai/tasks`调用方向与服务器AI确认模式不一致 | E-005、E-006 | 高 |
| F-003 | 当前前端合同只能自动选择一个设备级展示结果 | E-003 | 高 |
| F-004 | AI正式HTTP字段尚未确认，旧草案不能直接实现 | E-004、E-006 | 高 |
| F-005 | 两种模式都应由ZLM承担媒体转发，Go只承担编排 | E-003、E-006 | 中；需AI协议和实机联调验证 |

### Path

```text
P-001 服务器分析调用路径
行为规则(E-002)
→ WebMims通知ai-server
→ ai-server调用AI部门HTTP接口(E-006)
→ AI向ZLM输出RTSP
→ /webMims/video按设备选择HTTP-FLV(E-003)

P-002 开发板分析调用路径
设备分析配置(E-001)
→ ai-server登记开发板RTSP(E-006)
→ ZLM建立单路拉流代理
→ /webMims/video按设备选择HTTP-FLV(E-003)
```

## 13. 本轮变更记录

本轮只新增：

```text
docs/api-52-ai-server-and-board-integration-change-review.md
```

没有修改：

- 根WebMims Go业务代码；
- `ai-server`代码和Swagger；
- `vms-server`；
- `live-server1`和ZLM；
- Vue前端；
- Nginx；
- 数据库结构和数据；
- Windows或Ubuntu服务。
