# AI/算法部门接口、字段、推拉流和前端绑定审核稿

> 状态：**待项目后端与AI部门共同审核，尚未实施**  
> 依据：原版五个升级包中的Swagger、配置、SQL和二进制字符串证据，以及当前Gin、Vue、VMS、live-server1、NMM、VDM源码。  
> 原则：本文严格区分“原版已有”“当前已实现”“AI部门提供”“双方待确认”。待确认内容不得当成现有接口开发。

## 1. 一页结论

| 问题 | 准确结论 |
|---|---|
| 原版ZIP有没有完整AI任务HTTP接口？ | **没有发现**创建、更新、停止、状态查询、报警回调的完整接口 |
| 原版有没有算法配置数据？ | 有，行为规则表包含设备、算法、ROI、阈值和执行时间 |
| 原版有没有AI RTSP输入/输出字段？ | 原版公开Swagger没有；当前复现VMS增加了`inputRtspUrl/outputRtspUrl` |
| AI视频是否经过Go传输？ | 不经过；AI从ZLM拉RTSP，再将处理结果以RTSP推回ZLM |
| Go负责什么？ | 设备/规则管理、创建媒体源、调用AI任务接口、保存绑定、检查输出流、给前端返回HTTP-FLV |
| AI部门负责什么？ | 提供任务控制协议、拉输入RTSP、执行算法、推输出RTSP、回报状态和报警 |
| 当前普通视频如何对应摄像机？ | 前端传设备`uuid`，Go生成含`uuid`的唯一流名并返回HTTP-FLV |
| 当前AI结果视频是否已自动回到前端？ | **没有**；`/webMims/video`目前返回普通源流，不选择AI输出流 |
| 200台摄像机AI视频是否已经完整绑定？ | **没有**；需要审核确定规则UUID与AI输出流名的唯一映射 |

## 2. 字段名称纠正

| 概念 | 原版/当前真实字段 | 禁止误写 |
|---|---|---|
| 摄像机唯一标识 | 设备表和播放请求为`uuid`；行为规则引用为`deviceUuid` | 原版没有`cameraUuid`字段 |
| 算法规则唯一标识 | `s_mims_behavior_job.uuid` | 不要无依据另生成第二套任务ID |
| 报警关联规则 | `s_mims_task_data.jobId` | 该字段存在不代表AI回调已实现 |
| 前端设备返回的规则ID | `jobUuId`（历史拼写） | 不能擅自改名导致前端不兼容 |
| 普通视频流名 | 内部生成`subType-pushModel--uuid` | 不是JSON字段`inputStreamName` |
| AI输出流名 | 当前仅内部临时生成`ai-普通流名` | 原版没有`outputStreamName`字段 |

## 3. 原版和当前真实接口总表

| 接口 | 所属方 | 证据级别 | 当前调用方 | 是否直接对接AI |
|---|---|---|---|---|
| `POST /webMims/behaviorJob` | Go/WebMims | 原版数据结构、当前已实现 | 算法配置页面 | 否，只写规则 |
| `GET/PUT/DELETE /webMims/behaviorJob` | Go/WebMims | 当前已实现 | 算法配置页面 | 否 |
| `GET /webMims/behaviorJobDevice` | Go/WebMims | 当前已实现 | 前端按设备查询ROI/规则 | 否 |
| `GET /webMims/algorithm` | Go/WebMims | 原版配置、当前已实现 | 算法选择页面 | 否 |
| `POST /webMims/photo` | Go/WebMims | 当前已实现 | ROI配置抓图 | 否 |
| `GET /webMims/taskData` | Go/WebMims | 原版表、当前已实现 | 报警日志页面 | 否，只查询数据库 |
| `PUT /webMims/taskData` | Go/WebMims | 当前已实现 | 人工处置报警 | 否 |
| `POST /webMims/video` | Go/WebMims | 当前已实现并实测 | 双画面等播放器 | 否，当前播放普通源流 |
| `POST /vms/video` | VMS | 当前已实现并由Go调用 | 根Gin | 否，负责摄像机媒体源 |
| `POST /vms/analysis` | 当前复现VMS | 非原版公开Swagger | 当前无正式调用方 | 只准备地址，未调用AI |
| `POST /control/pull` | live-server1/ZLM兼容层 | 当前已实现 | VMS | 否，用于ZLM拉摄像机RTSP |
| `POST /control/push` | live-server1/ZLM兼容层 | 当前已实现 | 当前无AI业务调用 | 否，是ZLM主动转推控制 |
| `GET /stat/livestat` | live-server1/ZLM兼容层 | 原版行为、当前已实现 | VMS/运维 | 否，查询publisher |

## 4. Go已有算法规则接口

### 4.1 新增规则

```http
POST /webMims/behaviorJob
Content-Type: application/json
token: <登录令牌>
```

请求字段：

| 字段 | 类型 | 来源 | 准确用途 | 是否需要传AI |
|---|---|---|---|---|
| `deviceUuid` | string | 设备表`uuid` | 规则属于哪台摄像机 | 是 |
| `jobName` | string | 前端填写 | 用户可读任务名 | 可选，由AI确认 |
| `jobType` | string | 算法选择 | 当前算法类型/名称 | 是，编码需确认 |
| `areaCoordinate` | string | 前端画框 | ROI JSON字符串 | 是，格式需确认 |
| `execWeek` | string | 前端 | 执行星期 | 是 |
| `execTime` | string数组 | 前端 | 执行时间段 | 是 |
| `illegalThreshold` | integer | 前端 | 非法阈值 | 是，单位需确认 |
| `illegalConfirm` | integer | 前端 | 确认参数 | 是，语义需确认 |
| `repeatTime` | integer | 前端 | 重复报警间隔 | 是，单位需确认 |
| `sensitivity` | integer | 前端 | 灵敏度 | 是 |
| `enable` | integer | 前端 | `0`停用、`1`启用 | 是 |

Go保存时生成真实字段：

```text
s_mims_behavior_job.uuid
```

当前接口只返回操作成功，不会把AI任务下发给算法硬件。

### 4.2 查询、修改和删除

```http
GET    /webMims/behaviorJob?id=<规则uuid>
PUT    /webMims/behaviorJob
DELETE /webMims/behaviorJob?id=<规则uuid>
GET    /webMims/behaviorJobDevice?id=<设备uuid>
```

其中规则`uuid`已经能作为后续AI任务关联主键，但是否对AI字段命名为`jobId`，必须共同审核。

## 5. 算法编码

原版WebMims配置中存在以下中文名称和历史编码：

| 中文名称 | 历史编码 |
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

这些是原版配置证据，不代表AI新程序一定接受相同编码。AI部门必须书面确认最终编码、版本及每种算法支持的参数。

## 6. 前端普通视频接口和绑定

### 6.1 前端请求

```http
POST /webMims/video
```

```json
{
  "cmd": "play",
  "uuid": "设备表uuid",
  "subType": "sub",
  "pushModel": "lan"
}
```

### 6.2 Go传给VMS

```json
{
  "uuid": "设备表uuid",
  "ip": "摄像机或NVR地址",
  "port": 554,
  "userName": "设备用户名",
  "password": "设备密码",
  "manufacturer": "hk或dh",
  "subType": "sub",
  "channelId": 2,
  "pushModel": "lan",
  "deviceType": "ipc或nvr"
}
```

### 6.3 返回前端

```json
{
  "rtmp": "rtmp://媒体服务/live/sub-lan--设备uuid",
  "httpFlv": "https://媒体服务/live/sub-lan--设备uuid.flv",
  "hls": "https://媒体服务/live/sub-lan--设备uuid.m3u8"
}
```

### 6.4 为什么不会播放成另一台摄像机

真实普通流名规则：

```text
streamName = subType + "-" + pushModel + "--" + uuid
```

匹配链：

```text
前端窗口选择设备uuid
→ /webMims/video携带相同uuid
→ Go按uuid查询设备和地点
→ VMS把uuid写入唯一流名
→ ZLM发布同名RTSP/HTTP-FLV
→ 返回该窗口请求对应的httpFlv
```

不是识别视频内容，也不存在名为`video`的匹配字段。

## 7. 地点、页面和设备的关系

### 7.1 地点与设备

设备表保存：

| 字段 | 作用 |
|---|---|
| `uuid` | 摄像机业务唯一标识 |
| `deviceName` | 页面树上的设备名称，例如173-2 |
| `placeId` | 关联地点 |
| `analysisType` | 分析节点类型选择，不等于算法任务 |
| `vmsUrl` | 该设备使用的VMS地址 |

地点接口：

```http
GET /webMims/place
```

设备接口返回`placeId/placeName`，双画面页面先按地点组织设备树，再由具体设备`uuid`发起播放。

地点只负责页面分组，不参与ZLM流匹配。真正区分视频的是设备`uuid`。

### 7.2 涉及页面

| 页面/功能 | 使用接口 | 与AI关系 |
|---|---|---|
| 双画面`/#/twoScreen` | `/webMims/device`、`/webMims/video`、PTZ/辅助控制 | 当前播放普通视频 |
| 设备管理 | `/webMims/device`、`/webMims/vms` | 配置设备和分析节点 |
| 行为/算法配置 | `/webMims/behaviorJob`、`/webMims/photo`、`/webMims/algorithm` | 保存规则，尚未下发AI |
| 报警日志 | `/webMims/taskData`及统计接口 | 查询数据库报警，尚无AI写入接口 |
| 主页/监控大屏 | `/webMims/screen/video`等配置 + `/webMims/video` | 根据配置设备UUID播放普通流 |

## 8. 当前ZLM推拉流接口

### 8.1 VMS让ZLM拉摄像机RTSP

```http
POST /control/pull
```

```json
{
  "app": "live",
  "name": "sub-lan--设备uuid",
  "url": "rtsp://用户名:密码@摄像机/码流路径"
}
```

当前返回：

```json
{
  "status": "started",
  "key": "ZLM代理标识",
  "inputRtspUrl": "rtsp://ZLM:8554/live/sub-lan--设备uuid",
  "rtmpUrl": "rtmp://ZLM/live/sub-lan--设备uuid"
}
```

接口实现方：**Go项目的live-server1**。  
调用方：**VMS**。  
AI部门不需要调用该控制接口，只需要使用返回的输入RTSP地址。

### 8.2 查询流是否真实存在

```http
GET /stat/livestat?room=live/流名
```

接口实现方：**live-server1**。  
调用方：**VMS/Go健康检查**。  
用途：确认ZLM中是否存在publisher，不能只根据URL字符串判断成功。

### 8.3 ZLM主动转推

```http
POST /control/push
```

```json
{
  "app": "live",
  "name": "已有流名",
  "url": "rtsp://目标服务器/目标流名"
}
```

这是ZLM向外推已有流的控制接口。AI将结果推回本项目时，不要求调用它；AI可以直接向分配的ZLM RTSP地址推流。

## 9. 当前 `/vms/analysis` 能做什么

该接口属于当前复现代码，不在原版公开Swagger中：

```http
POST /vms/analysis
```

它接受普通VMS字段，另加：

```json
{
  "analysis": "受控模型名称"
}
```

可能额外返回：

```json
{
  "inputRtspUrl": "rtsp://ZLM:8554/live/sub-lan--设备uuid",
  "outputRtspUrl": "rtsp://ZLM:8554/live/ai-sub-lan--设备uuid"
}
```

但当前：

- 根Gin没有调用它；
- AI部门没有调用它；
- 模型配置为空；
- 没有启动AI程序；
- 没有验证AI输出publisher；
- 返回的`httpFlv`仍是普通源流。

因此该接口不能直接作为正式AI对接接口交付。

## 10. 原版ZIP中缺少的AI接口

升级包没有找到以下真实接口路径和完整字段：

| 能力 | 当前证据结论 | 应由谁提供 |
|---|---|---|
| 创建AI任务 | 不存在 | AI部门提供接口协议，Go调用 |
| 更新AI任务 | 不存在 | AI部门提供 |
| 停止AI任务 | 不存在 | AI部门提供 |
| 查询AI状态 | 不存在 | AI部门提供，或双方确认回调 |
| AI拉流失败通知 | 不存在 | AI部门提供状态字段/回调 |
| AI推流就绪通知 | 不存在 | AI部门提供状态，Go同时查ZLM |
| AI报警上报 | 不存在 | Go提供接收接口，双方确认字段 |
| AI输出视频选择 | 不存在 | Go实现并保持前端返回字段 |

本文不能给这些接口编造URL。AI部门需要先给出真实接口文档，或者双方审核后再确定路径。

## 11. 双方职责边界

### 11.1 Go后端负责

| 工作 | 当前状态 |
|---|---|
| 保存设备`uuid/placeId` | 已完成 |
| 保存规则`uuid/deviceUuid`和算法参数 | 已完成 |
| 通过VMS让ZLM拉摄像机RTSP | 已完成 |
| 生成/取得输入RTSP地址 | 基础能力已有 |
| 为每条算法规则分配唯一输出流 | 未完成 |
| 调用AI任务接口 | 未完成，等待AI协议 |
| 保存规则与AI输出流映射 | 未完成 |
| 检查AI输出publisher | 未完成 |
| 接收AI报警并写`s_mims_task_data` | 未完成 |
| 向前端返回AI结果HTTP-FLV | 未完成 |

### 11.2 AI部门负责

| 工作 | AI部门需要提交的内容 |
|---|---|
| 接受任务 | 创建/更新/停止/查询接口和认证方式 |
| 拉取输入 | 使用Go下发的完整`inputRtspUrl` |
| 执行算法 | 算法编码、版本、参数含义和资源上限 |
| 推送结果 | 推到Go为该任务分配的完整`outputRtspUrl` |
| 状态回报 | 拉流、模型、推流、异常和恢复状态字段 |
| 报警回报 | 规则ID、设备ID、时间、类型、框、置信度、图片等最终格式 |
| 重启恢复 | 说明任务是否持久化、是否需要Go重新下发 |

## 12. 200台AI结果视频如何绑定

### 12.1 当前普通流绑定已经成立

```text
设备uuid
→ subType-pushModel--设备uuid
→ RTSP/HTTP-FLV同名流
```

### 12.2 当前AI输出绑定不完整

当前代码临时使用：

```text
ai-subType-pushModel--设备uuid
```

这能区分摄像机，但不能区分同一摄像机上的多个算法任务。两种算法会争用同一输出流名。

### 12.3 建议审核的最小绑定，不是原版已实现

为避免新增第二套无意义ID，建议优先复用现有规则主键：

```text
AI任务业务主键 = s_mims_behavior_job.uuid
设备归属       = s_mims_behavior_job.deviceUuid
输出流名       = ai-{行为规则uuid}
```

示例仅用于审核：

```text
规则uuid：af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb
设备uuid：caffa1a9-f2d3-480f-b7aa-1bd9489
输入流：sub-lan--caffa1a9-f2d3-480f-b7aa-1bd9489
输出流：ai-af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb
```

绑定表至少需要保存：

| 使用现有字段/值 | 用途 |
|---|---|
| 行为规则`uuid` | 唯一算法任务 |
| `deviceUuid` | 对应摄像机和页面设备 |
| `jobType`或确认后的算法编码 | 区分算法 |
| 实际输入流名/RTSP地址 | AI拉流 |
| 实际输出流名/RTSP地址 | AI推流 |
| 输出HTTP-FLV地址 | Go返回前端 |
| AI运行状态 | 运维和故障恢复 |

上述输出命名和映射表属于建议，必须审核后才能开发。

## 13. AI推流后怎样展示到前端

媒体路径：

```text
摄像机RTSP
→ ZLM源publisher
→ AI从inputRtspUrl拉流
→ AI处理
→ AI向outputRtspUrl推RTSP
→ ZLM产生对应输出publisher
→ ZLM按同一输出流名生成HTTP-FLV
→ Go返回httpFlv
→ 前端播放器播放
```

业务匹配路径：

```text
前端窗口的设备uuid
→ Go查询该设备启用的行为规则
→ 得到行为规则uuid
→ 查询该规则绑定的AI输出流
→ 检查ZLM输出publisher存在
→ 返回该输出流的httpFlv
```

AI不直接把视频二进制传给Go，也不直接控制前端。Go只负责绑定关系和返回媒体地址。

当前 `/webMims/video` 尚未执行上述AI选择，它仍返回普通源流。若保持前端不变，后端以后需要在该接口内部按已审核规则决定返回普通流还是AI结果流，并继续保持：

```json
{
  "rtmp": "...",
  "httpFlv": "...",
  "hls": "..."
}
```

## 14. AI部门必须确认的字段清单

以下不是本项目声称已有的字段，而是AI部门必须回答的对接问题：

1. 是否接受行为规则`uuid`作为AI任务唯一ID？
2. AI接口中该字段最终叫`uuid`还是`jobId`？
3. 是否同时要求传`deviceUuid`？
4. 最终算法编码是否沿用`border/safehat/...`？
5. `areaCoordinate`接收原字符串还是解析后坐标数组？坐标是像素还是比例？
6. `execWeek/execTime`由AI执行还是Go负责启停？
7. 阈值、确认参数、重复时间、灵敏度的单位和范围是什么？
8. AI任务创建、更新、停止、查询的真实URL、方法和认证是什么？
9. AI是否可以按Go指定的完整RTSP URL推流？
10. 推流协议和编码要求是什么，例如H.264/H.265、音频、分辨率和帧率？
11. AI状态由Go轮询还是AI回调？
12. 报警回传的真实字段、图片方式和幂等标识是什么？
13. AI节点重启后是否保留任务，还是由Go重新下发全部启用规则？
14. 单个AI节点最大并发流数以及200路如何分配？
15. 同一摄像机是否允许同时运行多个算法？
16. AI输出视频是持续推流，还是只在报警期间推流？

## 15. 审核后才允许开发的内容

| 开发项 | 前置确认 |
|---|---|
| Go调用AI任务接口 | AI部门给出真实协议 |
| 任务/输出流映射持久化 | 确认使用规则`uuid`及流名规则 |
| AI报警接收接口 | 确认报警字段和幂等规则 |
| `/webMims/video`返回AI流 | 确认页面何时播放原流、何时播放AI流 |
| 多算法支持 | 确认前端如何选择具体规则 |
| 200路调度和恢复 | 确认AI节点容量、状态和重启策略 |

审核未完成前，不应擅自新增AI接口路径或修改前端字段。

## 16. 证据、发现和调用路径

| Evidence | Finding |
|---|---|
| 原版VMS Swagger只公开`/live` | 原版没有可直接照抄的完整AI任务接口 |
| 原版WebMims规则表和算法配置 | 算法配置字段真实存在，可以复用 |
| 当前`internal/video`和VMS流名代码 | 普通视频依靠设备`uuid`唯一匹配 |
| 当前`/vms/analysis`和ZLM启动器 | RTSP地址准备存在，但AI调度和结果回送未完成 |
| 当前Vue页面及API调用 | 地点用于树分组，设备`uuid`用于播放；前端只消费`httpFlv` |

当前已验证调用路径：

```text
地点placeId → 设备uuid → /webMims/video
→ /vms/video → /control/pull
→ ZLM普通publisher → HTTP-FLV → 前端窗口
```

待双方审核后实现的路径：

```text
行为规则uuid/deviceUuid
→ Go调用AI部门任务接口
→ AI拉输入RTSP并推输出RTSP
→ Go验证输出publisher并保存绑定
→ /webMims/video返回AI结果httpFlv
→ 对应设备窗口播放
```

## 17. 待审核接口草案：先明确调用方向

> 本节是根据现有真实字段整理的**待审核开发草案**，不是原版ZIP已有接口。接口路径、认证和新增字段必须由Go后端与AI部门签字确认后才能实现。

| 调用方向 | HTTP服务由谁编写 | 客户端由谁编写 | 传输内容 |
|---|---|---|---|
| Go → AI | AI部门提供任务接口 | Go后端调用 | 任务配置、输入RTSP、输出RTSP |
| AI → Go | Go后端提供回调接口 | AI部门调用 | 任务状态、异常、报警JSON |
| AI → ZLM | ZLM已有RTSP服务 | AI部门推流 | 处理后的视频码流，不经过Go |
| Go → ZLM | live-server1/ZLM已有接口 | VMS/Go调用 | 创建输入代理、查询输出publisher |
| 前端 → Go | 继续使用现有接口 | Vue调用 | 设备`uuid`和播放参数 |
| Go → 前端 | 现有响应契约 | Go返回 | `rtmp/httpFlv/hls`，不返回视频字节 |

## 18. AI部门需要提供、Go负责调用的接口

### 18.1 创建或完整更新AI任务

接口服务端：**AI部门编写**。  
接口客户端：**Go后端编写**。  
建议使用幂等接口，重复下发同一个规则UUID不能启动第二个重复任务。

```http
PUT /ai/jobs/{jobId}
Content-Type: application/json
Authorization: <双方确认的服务认证>
```

路径字段：

| 字段 | 类型 | 必填 | 来源 | 说明 |
|---|---|---|---|---|
| `jobId` | string | 是 | `s_mims_behavior_job.uuid` | 建议直接复用现有规则UUID；字段名待AI确认 |

请求体：

| 字段 | 类型 | 必填 | 现有/新增 | 来源与说明 |
|---|---|---|---|---|
| `jobId` | string | 是 | 复用现有值 | 与路径一致，规则`uuid` |
| `deviceUuid` | string | 是 | 现有字段 | `s_mims_behavior_job.deviceUuid` |
| `jobName` | string | 否 | 现有字段 | 任务显示名称 |
| `jobType` | string | 是 | 现有字段 | 算法类型；最终编码由AI确认 |
| `areaCoordinate` | string | 是 | 现有字段 | 当前数据库保存的ROI JSON字符串；AI确认是否原样接收 |
| `execWeek` | string | 是 | 现有字段 | 当前格式如`1,2,3,4,5` |
| `execTime` | string[] | 是 | 现有字段 | 当前时间段，如`["08:00:00~18:00:00"]` |
| `illegalThreshold` | integer | 是 | 现有字段 | 语义和范围由AI确认 |
| `illegalConfirm` | integer | 是 | 现有字段 | 语义和单位由AI确认 |
| `repeatTime` | integer | 是 | 现有字段 | 重复报警间隔，单位由AI确认 |
| `sensitivity` | integer | 是 | 现有字段 | 当前前端范围需与AI核对 |
| `enable` | integer | 是 | 现有字段 | `0`停用、`1`启用 |
| `inputRtspUrl` | string | 是 | 对接新增字段 | Go/VMS从ZLM取得，AI从此地址拉流 |
| `outputRtspUrl` | string | 是 | 对接新增字段 | Go分配，AI只能向此地址推处理后视频 |
| `statusCallbackUrl` | string | 是 | 对接新增字段 | Go提供的任务状态回调完整URL |
| `alarmCallbackUrl` | string | 是 | 对接新增字段 | Go提供的报警回调完整URL |

审核示例：

```json
{
  "jobId": "af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb",
  "deviceUuid": "caffa1a9-f2d3-480f-b7aa-1bd9489",
  "jobName": "一号储藏仓区域入侵",
  "jobType": "border",
  "areaCoordinate": "{\"region\":[...]}",
  "execWeek": "1,2,3,4,5,6,7",
  "execTime": ["00:00:00~23:59:59"],
  "illegalThreshold": 1,
  "illegalConfirm": 3,
  "repeatTime": 60,
  "sensitivity": 5,
  "enable": 1,
  "inputRtspUrl": "rtsp://<ZLM>:8554/live/sub-lan--caffa1a9-f2d3-480f-b7aa-1bd9489",
  "outputRtspUrl": "rtsp://<ZLM>:8554/live/ai-af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb",
  "statusCallbackUrl": "http://<Go后端>/webMims/ai/task/status",
  "alarmCallbackUrl": "http://<Go后端>/webMims/ai/alarm"
}
```

AI接口建议响应：

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `jobId` | string | 是 | 必须与请求一致 |
| `status` | string | 是 | 建议值：`accepted/running/rejected`，最终枚举由AI确认 |
| `message` | string | 否 | 拒绝或异常原因 |

```json
{
  "jobId": "af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb",
  "status": "accepted",
  "message": ""
}
```

Go收到`accepted`只能表示AI接受配置，不能立即认定视频可播放。Go还必须等待状态回调并查询ZLM输出publisher。

### 18.2 停止AI任务

接口服务端：**AI部门编写**。  
调用方：**Go后端**。

```http
POST /ai/jobs/{jobId}/stop
```

建议不重复传整套设备密码和RTSP，只使用已经建立的`jobId`。

响应字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `jobId` | string | 被停止的规则UUID |
| `status` | string | `stopping/stopped/notFound`，最终枚举由AI确认 |
| `message` | string | 可选说明 |

### 18.3 删除AI任务

接口服务端：**AI部门编写**。  
调用方：**Go后端**。

```http
DELETE /ai/jobs/{jobId}
```

该接口用于规则被删除后的资源清理。删除操作必须幂等：任务已经不存在时也应返回可识别结果，不能让Go无限重试。

### 18.4 查询AI任务状态

接口服务端：**AI部门编写**。  
调用方：**Go后端**，用于启动恢复、回调丢失和运维查询。

```http
GET /ai/jobs/{jobId}/status
```

建议返回字段：

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `jobId` | string | 是 | 规则UUID |
| `deviceUuid` | string | 是 | 摄像机UUID，用于交叉校验 |
| `status` | string | 是 | 任务总体状态，枚举由AI确认 |
| `inputStatus` | string | 是 | 输入RTSP拉流状态 |
| `inferenceStatus` | string | 是 | 模型推理状态 |
| `outputStatus` | string | 是 | 输出RTSP推流状态 |
| `message` | string | 否 | 异常原因 |
| `updatedAt` | string | 是 | ISO 8601时间 |

## 19. Go需要编写、提供给AI调用的接口

### 19.1 AI任务状态回调

接口服务端：**Go后端编写**。  
调用方：**AI部门程序**。

```http
POST /webMims/ai/task/status
Content-Type: application/json
Authorization: <双方确认的服务认证>
```

请求字段：

| 字段 | 类型 | 必填 | 现有/新增 | 用途 |
|---|---|---|---|---|
| `jobId` | string | 是 | 复用规则UUID | 定位算法任务 |
| `deviceUuid` | string | 是 | 现有字段 | 防止任务与摄像机串绑 |
| `status` | string | 是 | 新增状态字段 | 总体状态 |
| `inputStatus` | string | 是 | 新增状态字段 | AI是否成功拉输入RTSP |
| `inferenceStatus` | string | 是 | 新增状态字段 | 模型是否正常推理 |
| `outputStatus` | string | 是 | 新增状态字段 | AI是否正在推输出RTSP |
| `message` | string | 否 | 新增字段 | 错误原因，不得包含设备密码 |
| `timestamp` | string | 是 | 新增字段 | ISO 8601时间 |

示例：

```json
{
  "jobId": "af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb",
  "deviceUuid": "caffa1a9-f2d3-480f-b7aa-1bd9489",
  "status": "running",
  "inputStatus": "connected",
  "inferenceStatus": "running",
  "outputStatus": "publishing",
  "message": "",
  "timestamp": "2026-08-31T14:30:00+08:00"
}
```

Go收到后必须：

1. 校验`jobId`确实存在；
2. 校验该规则的`deviceUuid`与回调一致；
3. 更新任务运行状态；
4. 当`outputStatus=publishing`时再查询ZLM `/stat/livestat`；
5. 只有ZLM存在预期输出publisher，才把AI视频标记为可播放。

Go建议响应：

```json
{
  "accepted": true,
  "message": ""
}
```

### 19.2 AI报警回调

接口服务端：**Go后端编写**。  
调用方：**AI部门程序**。  
持久化目标：现有`s_mims_task_data`。

```http
POST /webMims/ai/alarm
Content-Type: application/json
Authorization: <双方确认的服务认证>
```

建议请求字段优先复用现有报警模型：

| 字段 | 类型 | 必填 | 现有/新增 | 对应关系 |
|---|---|---|---|---|
| `eventId` | string | 是 | 对接新增 | AI生成的报警幂等ID，防止重复入库 |
| `jobId` | string | 是 | 现有报警字段 | 对应行为规则`uuid` |
| `deviceUuid` | string | 是 | 对接新增 | Go据此校验设备归属；数据库可由规则反查 |
| `jobType` | string | 是 | 现有报警字段 | 算法类型 |
| `createTime` | string | 是 | 现有报警字段 | 报警发生时间，格式由双方确认 |
| `alarmLevel` | integer | 是 | 现有报警字段 | 报警等级 |
| `boxes` | object[] | 否 | 现有存储字段 | 检测框列表 |
| `content` | string | 否 | 现有报警字段 | 报警描述 |
| `md5` | string | 否 | 现有报警字段 | 关联图片/文件MD5；上传方式另行确认 |

`boxes`单项沿用当前Go模型：

| 字段 | 类型 | 说明 |
|---|---|---|
| `x` | number | 左上角X，像素或比例需AI确认 |
| `y` | number | 左上角Y |
| `w` | number | 宽度 |
| `h` | number | 高度 |
| `score` | number | 置信度 |
| `class` | integer | 类别编号 |

示例：

```json
{
  "eventId": "AI节点生成的唯一报警ID",
  "jobId": "af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb",
  "deviceUuid": "caffa1a9-f2d3-480f-b7aa-1bd9489",
  "jobType": "border",
  "createTime": "2026-08-31 14:30:01",
  "alarmLevel": 3,
  "boxes": [
    {"x": 0.12, "y": 0.18, "w": 0.25, "h": 0.40, "score": 0.96, "class": 1}
  ],
  "content": "区域入侵",
  "md5": ""
}
```

Go收到后必须：

1. 以`eventId`幂等去重；
2. 校验`jobId → deviceUuid`数据库关系；
3. 不信任AI传来的地点和设备名称，由Go通过`deviceUuid`查询`placeId/deviceName/deviceIp`；
4. 将结果转换为现有`s_mims_task_data`字段；
5. 通过现有`/webMims/taskData`和WebSocket向页面展示；
6. 返回接收结果，不返回视频数据。

### 19.3 AI图片或证据文件上传

原版ZIP没有找到可确认的AI报警图片上传协议。审核时必须在以下方式中选定一种，不能同时猜测实现：

1. AI先上传文件到Go，再在报警中传返回的`md5`；
2. AI在报警请求中传受限大小的图片；
3. AI提供内部文件URL，Go受控下载。

确定方式前，Go只应先接收结构化报警字段，不能声称图片链路已完成。

## 20. AI处理后的视频到底怎样“返回”给Go

### 20.1 正确理解

AI不会通过HTTP响应把视频返回Go，也不应该把HTTP-FLV地址计算后返回Go。完整步骤是：

```text
1. Go创建ZLM输入流，得到inputRtspUrl
2. Go按规则uuid确定唯一outputStreamName
3. Go自己生成outputRtspUrl
4. Go调用AI任务接口，把两个RTSP地址交给AI
5. AI从inputRtspUrl持续拉视频
6. AI处理视频
7. AI通过RTSP持续推到outputRtspUrl
8. AI通过状态回调告诉Go“正在推流”
9. Go查询ZLM，确认outputStreamName的publisher真实存在
10. Go用同一个outputStreamName生成HTTP-FLV地址
11. 前端请求播放时，Go返回这个httpFlv
12. 浏览器直接从Nginx/ZLM读取FLV，视频字节不经过Go
```

### 20.2 为什么Go能生成正确的HTTP-FLV

同一个ZLM媒体流使用同一个`app + streamName`，协议地址只改变协议和后缀：

```text
AI推流： rtsp://<ZLM>:8554/live/ai-{规则uuid}
前端播放：https://<媒体入口>:39088/live/ai-{规则uuid}.flv
```

因此不是AI“返回httpFlv”，而是Go已经知道自己分配的输出流名，可以确定对应HTTP-FLV地址。AI只需要按原样推到`outputRtspUrl`，不能自行改流名。

### 20.3 Go不能只相信AI状态

AI返回`outputStatus=publishing`只能作为状态证据。Go还需要查询ZLM确认：

```text
app = live
stream = ai-{规则uuid}
publisher存在
```

两项同时满足才认为AI结果视频可播放：

```text
AI状态为publishing
AND
ZLM存在预期publisher
```

## 21. Go返回前端的方式

### 21.1 保持前端现有请求不变

```http
POST /webMims/video
```

```json
{
  "cmd": "play",
  "uuid": "设备uuid",
  "subType": "sub",
  "pushModel": "lan"
}
```

### 21.2 Go内部需要增加的判断

```text
按uuid查询设备
→ 查询该设备是否有唯一启用的行为规则
→ 查询该规则AI任务状态
→ 查询ZLM AI输出publisher
→ AI输出可用：返回AI输出httpFlv
→ AI输出不可用：返回普通源流，还是明确报错，由业务审核决定
```

前端响应字段仍保持：

```json
{
  "rtmp": "rtmp://<ZLM>/live/ai-{规则uuid}",
  "httpFlv": "https://<媒体入口>:39088/live/ai-{规则uuid}.flv",
  "hls": "https://<媒体入口>:39088/live/ai-{规则uuid}.m3u8"
}
```

### 21.3 必须审核的前端选择问题

当前数据库和前端接近“一台设备一条规则”，可以通过`deviceUuid → 唯一启用规则uuid`自动选择AI流。若未来一台摄像机允许多个算法，现有`/webMims/video`请求只有设备`uuid`，无法知道用户要看哪个算法结果。

开放一机多算法前必须选择：

1. 前端播放请求增加规则UUID；或
2. 规定每台设备只有一个“展示算法”；或
3. 新增AI结果列表供用户选择。

该决定会影响前端，未审核前不能擅自实现。

## 22. 本轮接口审核清单

| 编号 | 需要确认 | Go意见 |
|---|---|---|
| A1 | AI是否提供`PUT/STOP/DELETE/STATUS`四类任务接口 | 必须提供或给出等价协议 |
| A2 | 是否用行为规则`uuid`作为`jobId` | 建议复用，不再生成第二套ID |
| A3 | AI是否严格使用Go下发的`outputRtspUrl` | 必须，否则无法稳定绑定 |
| A4 | 状态字段和枚举 | AI部门确认 |
| A5 | 报警字段和图片传输方式 | 双方确认 |
| A6 | Go是否提供状态和报警两个回调 | 建议提供 |
| A7 | AI结果不可用时前端返回原视频还是报错 | 产品/项目方确认 |
| A8 | 是否允许一台摄像机多个算法 | 决定前端是否要增加规则选择 |
| A9 | RTSP编码、分辨率、帧率和鉴权 | AI与媒体双方确认 |
| A10 | AI节点重启和200路任务恢复 | AI部门提供容量和恢复说明 |

## 23. 补充澄清：`outputRtspUrl`从哪里来、通过哪个接口交给AI

### 23.1 当前`POST /webMims/video`没有RTSP字段

当前前端调用：

```http
POST /webMims/video
```

返回值只有现有前端契约：

```json
{
  "rtmp": "rtmp://192.168.3.9:11935/live/sub-lan--设备uuid",
  "httpFlv": "https://127.0.0.1:39088/live/sub-lan--设备uuid.flv",
  "hls": "https://127.0.0.1:39088/live/sub-lan--设备uuid.m3u8"
}
```

这个接口的接收者是Vue播放器，不是AI程序。浏览器不能直接使用RTSP，所以这里不应该增加`inputRtspUrl/outputRtspUrl`，现有前端也不需要改。

当前这三个地址中的流名是普通源流：

```text
sub-lan--设备uuid
```

因此当前`/webMims/video`返回的是摄像机普通视频，不是AI处理后视频。

### 23.2 当前代码中RTSP地址实际出现在哪里

当前复现VMS存在：

```http
POST /vms/analysis
```

它在启动源流代理后，可以返回：

```json
{
  "url": "rtmp://媒体服务器/live/sub-lan--设备uuid",
  "httpFlv": "https://媒体入口/live/sub-lan--设备uuid.flv",
  "hls": "https://媒体入口/live/sub-lan--设备uuid.m3u8",
  "inputRtspUrl": "rtsp://媒体服务器:8554/live/sub-lan--设备uuid",
  "outputRtspUrl": "rtsp://媒体服务器:8554/live/ai-sub-lan--设备uuid"
}
```

但必须明确：这只是当前VMS内部已有的分析兼容接口。当前主Gin没有用它调用真实AI服务，AI部门也没有接入它；其AI输出流名还没有按`jobId`区分，返回的`httpFlv`也仍是普通源流。因此它不能直接作为200路AI正式协议使用。

### 23.3 “Go分配outputRtspUrl”不是上传视频，也不是调用`/webMims/video`

这里的“分配”实际是Go按双方确认的固定规则生成一个唯一流名，然后拼成完整RTSP地址。例如：

```text
规则uuid/jobId = af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb
outputStreamName = ai-af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb
outputRtspUrl = rtsp://192.168.3.9:8554/live/ai-af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb
```

这一步只是生成并保存字符串关系：

```text
jobId
  ↔ deviceUuid
  ↔ outputStreamName
  ↔ outputRtspUrl
```

它不是让ZLM提前产生视频。只有AI程序真正连接该RTSP地址并开始推送视频后，ZLM中才会出现对应publisher。

### 23.4 哪个接口把`outputRtspUrl`交给AI

不是`/webMims/video`。审核草案建议由Go调用AI部门提供的任务接口：

```http
PUT /ai/jobs/{jobId}
```

Go发送给AI的请求中包含：

```json
{
  "jobId": "af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb",
  "deviceUuid": "设备uuid",
  "jobType": "双方确认的算法编码",
  "inputRtspUrl": "rtsp://192.168.3.9:8554/live/sub-lan--设备uuid",
  "outputRtspUrl": "rtsp://192.168.3.9:8554/live/ai-af7a28c6-f9b5-46f8-94c3-61ce8e6fa4fb",
  "statusCallbackUrl": "Go提供的任务状态回调地址",
  "alarmCallbackUrl": "Go提供的报警回调地址"
}
```

该接口目前是待双方审核的新协议，不是当前项目已经存在的接口。服务端由AI部门实现，Go实现调用方。

### 23.5 AI怎样把视频推到该地址

AI程序收到任务后：

1. 用RTSP客户端读取`inputRtspUrl`；
2. 解码并运行算法；
3. 将处理后画面重新编码；
4. 用AI程序自身的RTSP推流能力连接`outputRtspUrl`；
5. 持续向ZLM发送视频码流。

具体使用AI厂商SDK、GStreamer还是其他推流组件，由AI部门实现。Go不替AI传输视频，也不从AI的HTTP响应接收视频。

### 23.6 AI推流后前端怎样拿到它

ZLM收到：

```text
rtsp://192.168.3.9:8554/live/ai-{jobId}
```

后，同一条媒体流可以通过媒体代理访问：

```text
https://127.0.0.1:39088/live/ai-{jobId}.flv
```

Go通过自己保存的`deviceUuid → jobId → outputStreamName`关系知道该地址属于哪台摄像机。前端再次调用现有：

```http
POST /webMims/video
```

Go在确认该设备启用了对应AI任务、AI状态正常且ZLM输出publisher真实存在后，才可以把响应改为：

```json
{
  "rtmp": "rtmp://192.168.3.9:11935/live/ai-{jobId}",
  "httpFlv": "https://127.0.0.1:39088/live/ai-{jobId}.flv",
  "hls": "https://127.0.0.1:39088/live/ai-{jobId}.m3u8"
}
```

前端仍然只读取`httpFlv`，不需要知道`outputRtspUrl`。

### 23.7 当前已实现与尚未实现的最终边界

| 能力 | 当前状态 |
|---|---|
| `/webMims/video`返回普通流三字段 | 已实现并能播放 |
| VMS生成普通源流`inputRtspUrl` | 分析兼容接口中已有 |
| VMS临时拼接`outputRtspUrl` | 已有，但只按普通流名拼接，不满足正式多任务绑定 |
| Go调用AI任务服务 | 未实现，AI接口也尚未确定 |
| AI拉输入RTSP并推输出RTSP | 未接入、未验证 |
| `jobId/deviceUuid/outputStreamName`持久绑定 | 未实现 |
| Go验证AI输出publisher | 未实现 |
| `/webMims/video`自动返回AI结果流 | 未实现；当前仍返回普通源流 |

所以现在看到的`rtmp/httpFlv/hls`响应完全正常，但它只能证明普通摄像机视频链路正常，不能证明AI推拉流链路已经完成。
