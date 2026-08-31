# AI/算法、VMS、ZLMediaKit、NMM 接口与流映射总表

> **纠正说明（2026-08-31）：** 本文第7节混合了现有字段和建议字段，不能作为原版接口依据。请以严格对照升级包和运行实测后的 [api-48-original-ai-zlm-nmm-interface-and-runtime-audit.md](./api-48-original-ai-zlm-nmm-interface-and-runtime-audit.md) 为准。

## 1. 文档目的与结论

本文重新依据以下材料核对，不把设计建议写成已经实现：

- 当前 Gin、Vue、`vms-server`、`live-server1`、`nmm-server`、`vdm-server` 源码；
- 原版 `vms_server_Upgrade.tar.gz`、`live_server_Upgrade.tar.gz`、`webMims_server_Upgrade.tar.gz`、`nmm_server_Upgrade.tar.gz`、`vdm_server_Upgrade(1).tar.gz` 中的配置、SQL和Swagger；
- 原始 `webMimsdb.sql` 表结构；
- 当前 ZLMediaKit 实际部署方式。

先给出最重要的结论：

1. 当前普通视频链路已经是“摄像机 RTSP → ZLM → HTTP-FLV → 前端”，前端不接触RTSP，也不经过Go转发视频字节。
2. 当前行为规则 CRUD 已实现，但保存规则后没有调用AI服务，AI任务不会自动创建。
3. 当前 `/vms/analysis` 只是未接通的兼容外壳：Gin没有调用，模型映射为空，未启动AI程序，也没有事件回调。
4. AI部门不能只拿一个固定ZLM地址。每个任务必须取得唯一的 `jobId`、`cameraUuid`、`inputRtspUrl` 和 `outputRtspUrl`。
5. AI推回ZLM后，ZLM按照输出流名生成HTTP-FLV。Go只管理“任务与流名的映射”，不搬运视频数据。
6. 当前代码尚未正确完成“AI输出流 → 前端”：`/vms/analysis` 的 `httpFlv` 仍指向原始流；同一相机多算法还可能发生输出流名冲突。
7. 推荐由Go/WebMims负责业务任务和唯一映射，由AI部门提供任务控制接口并调用ZLM RTSP推拉流。AI检测事件再回调Go入库。
8. NMM双IP是网络存活切换状态，不是两路AI视频；当前监测默认关闭，`active` 尚未接入VMS/ZLM选流。

## 2. 四个系统各自负责什么

| 系统 | 应负责 | 不应负责 |
|---|---|---|
| Vue前端 | 配置设备和算法规则；请求播放；读取 `httpFlv`；展示报警与ROI | 不保存摄像机密码；不直接拉RTSP；不决定AI输出流名 |
| Go/WebMims | 保存规则；生成 `jobId`；读取设备；选择VMS；为AI生成任务配置；保存任务与流映射；接收AI事件；继续向前端返回原字段 | 不转发视频帧；不运行模型；不让前端直接访问ZLM secret |
| VMS | 把设备信息转换成受控RTSP源；创建/停止ZLM拉流；查询媒体存活；生成输入/输出媒体地址 | 不应把模型路径当成AI任务；不应代替AI管理算法版本和推理线程 |
| ZLMediaKit | 拉摄像机RTSP；接收AI推回RTSP；按同一流名输出RTSP、HTTP-FLV、HLS、RTMP | 不理解 `cameraUuid` 和算法业务；不保存规则；不判断报警 |
| AI程序 | 接收Go任务；拉取 `inputRtspUrl`；执行算法；推送到 `outputRtspUrl`；上报状态、检测和报警 | 不自行猜摄像机属于哪个任务；不直接修改WebMims数据库 |

## 3. 当前普通视频链路：已经实现

### 3.1 前端请求

前端 `src/api/video/video.ts` 调用：

```http
POST /webMims/video
token: <登录JWT>
Content-Type: application/json

{
  "cmd": "play",
  "uuid": "摄像机UUID",
  "subType": "sub",
  "pushModel": "lan"
}
```

| 字段 | 来源 | 含义 |
|---|---|---|
| `uuid` | `s_mims_device.uuid` | 摄像机稳定标识，不是IP |
| `subType` | 前端播放器 | `main`主码流或`sub`辅码流 |
| `pushModel` | 前端默认 | `lan`内网或`wan`外网地址组 |
| `cmd` | 前端固定 | 当前只接受`play` |

### 3.2 Gin调用VMS

Gin在 `internal/video/logic.go` 查询设备表，向设备的 `vmsUrl` 调用：

```http
POST /vms/video
X-Subject-Saas: webMims

{
  "uuid": "摄像机UUID",
  "ip": "设备IP或NVR IP",
  "port": 80,
  "userName": "设备账号",
  "password": "设备或NVR密码",
  "manufacturer": "hk或dh",
  "deviceType": "ipc或nvr",
  "channelId": 0,
  "subType": "sub",
  "pushModel": "lan"
}
```

摄像机密码只在Go到VMS的内网请求中使用，不返回前端，不写普通日志。

### 3.3 VMS调用ZLM

VMS根据厂商生成真实摄像机RTSP地址，然后调用 `live-server1` 控制层：

```http
POST http://127.0.0.1:19003/control/pull

{
  "app": "live",
  "name": "sub-lan--<cameraUuid>",
  "url": "rtsp://摄像机源地址"
}
```

`live-server1`再通过ZLM `addStreamProxy`创建单路拉流代理。

### 3.4 返回前端

VMS和Gin保持原前端字段：

```json
{
  "rtmp": "rtmp://媒体服务器/live/sub-lan--cameraUuid",
  "httpFlv": "https://媒体服务器:39088/live/sub-lan--cameraUuid.flv",
  "hls": "https://媒体服务器:39088/live/sub-lan--cameraUuid.m3u8"
}
```

前端实际只解构 `httpFlv`，交给mpegts.js播放。Go返回的是URL，不是视频数据；浏览器随后直接向媒体代理端口请求FLV。

## 4. 当前AI/算法相关接口真实状态

### 4.1 WebMims行为规则接口

| 方法与路径 | 当前用途 | 主要字段 | 是否调用AI |
|---|---|---|---|
| `GET /webMims/behaviorJob?id={jobUuid}` | 查询一条或全部规则 | `uuid/deviceUuid/jobName/jobType/...` | 否 |
| `POST /webMims/behaviorJob` | 新增规则 | 规则完整字段 | 否，只写数据库 |
| `PUT /webMims/behaviorJob` | 修改规则 | 规则完整字段，含`uuid` | 否，只写数据库 |
| `DELETE /webMims/behaviorJob?id={jobUuid}` | 删除规则 | `id` | 否，只删数据库 |
| `GET /webMims/behaviorJobDevice?id={cameraUuid}` | 播放器读取该相机ROI | 设备UUID | 否 |
| `POST /webMims/photo` | 配规则时从ONVIF抓图 | `uuid` | 否 |
| `GET /webMims/photos/cap/{name}` | 读取抓拍图 | 随机文件名 | 否 |

规则当前字段：

| 字段 | 类型 | 作用 |
|---|---|---|
| `uuid` | string | 规则UUID；后续应直接作为 `jobId` |
| `deviceUuid` | string | 绑定摄像机UUID |
| `jobName` | string | 用户可读任务名称 |
| `jobType` | string | 当前是中文算法名称，必须映射为稳定算法编码 |
| `areaCoordinate` | JSON字符串 | ROI，结构为 `{"region":[...]}` |
| `execWeek` | string | `1,2,...,7` |
| `execTime` | string[] | `HH:mm:ss~HH:mm:ss` |
| `illegalThreshold` | integer | 非法阈值 |
| `illegalConfirm` | integer | 确认时间/次数，语义需与AI部门确认 |
| `repeatTime` | integer | 重复报警间隔 |
| `sensitivity` | integer | 1到10 |
| `enable` | integer | 0停用，1启用 |

当前数据库限制为一台设备一条规则。前端设备模型只有一个 `jobUuId`，尚不支持一台相机同时配置多个算法。

还要注意：当前新增规则接口虽然在Go内部生成规则 `uuid`，但响应只有成功结果，不会直接把该UUID作为 `jobId` 返回给调用方。若后续由创建规则动作立即触发AI任务，Go应在同一事务/编排流程中使用刚生成的UUID，不能让AI或前端再生成另一套ID。

### 4.2 算法列表与分析节点

| 接口 | 当前行为 | 缺口 |
|---|---|---|
| `GET /webMims/algorithm` | 从已有报警数据/配置返回前端算法名称 | 不是AI真实能力发现；没有版本、模型状态和参数Schema |
| `GET /webMims/vms?analysisType=...` | 类型3返回IMS配置，其余从`s_mims_vms_node`返回VMS地址 | 只用于设备表单选节点，不会创建AI任务 |

当前配置保留9组中文名到旧编码的历史关系，例如区域入侵`border`、安全帽`safehat`、大块煤`block`。这些可以作为迁移种子，但最终编码和版本必须由AI部门确认，不能只靠中文字符串猜测。

### 4.3 报警读取接口

| 接口 | 当前作用 | 是否是AI写入入口 |
|---|---|---|
| `GET /webMims/taskData` | 查询报警历史 | 否 |
| `PUT /webMims/taskData` | 人工确认、恢复、误报处理 | 否 |

SQL中的 `s_mims_task_data` 已有 `jobId/jobType/status/boxes/content/md5` 等结果字段，因此后续可以用 `jobId` 关联行为规则和摄像机；但当前没有面向AI的写入接口，也没有 `eventId/configVersion/algorithmVersion` 等幂等和追溯字段，不能把“表里有jobId”等同于“AI回调已经接通”。
| `GET /webMims/taskDataExport` | 导出报警 | 否 |
| `GET /webMims/taskData/chartShows` | 图表统计 | 否 |
| `GET /webMims/taskData/todayAlarmLevel` | 今日等级统计 | 否 |
| `GET /webMims/taskData/bigDataAnalysis` | 对现有数据生成摘要 | 否，不是模型推理 |

当前项目没有AI检测/报警事件写入接口。这意味着即使AI已经能推回视频，报警也不会自动进入 `taskData`。

## 5. 当前VMS接口：哪些在用，哪些没用

### 5.1 当前 `vms-server` 路由

| 接口 | 当前调用者 | 状态 | 说明 |
|---|---|---|---|
| `POST /vms/video` | Gin `/webMims/video` | 正式在用 | 普通视频主链路 |
| `DELETE /vms/video` | 当前前端未直接调用 | 已实现、基本未用 | 精确停止直连视频会话 |
| `POST /vms/live` | 当前Gin未调用 | 兼容接口 | 对应原版Swagger `/vms/live` |
| `DELETE /vms/live` | 当前Gin未调用 | 兼容接口 | 原版停止视频 |
| `POST /vms/analysis` | 当前Gin未调用 | 外壳，不可投产 | 见第6节 |
| `DELETE /vms/analysis` | 当前Gin未调用 | 外壳，不可投产 | 只按当前会话键停止 |
| `GET /vms/status` | 运维/健康检查 | 已实现 | 只返回内存会话摘要，不含AI状态详情 |
| `GET /vms/debug/test` | 运维 | 已实现为空200 | 不是业务接口 |
| `PUT /vms/debug/log` | 原版Swagger存在 | 当前VMS未复现 | 当前路由没有该PUT |
| `GET /vms/detection?id=` | 旧二进制/旧文档证据 | 当前VMS没有路由 | 不能给前端或AI使用 |

原版升级包内公开Swagger只明确列出 `/vms/live`、`/vms/debug/test`、`/vms/debug/log`；`/vms/video`和`/vms/analysis`属于当前复现/二进制行为扩展，不能说它们都有原版公开Swagger合同。

## 6. 当前 `/vms/analysis` 为什么还不能交给AI

当前请求模型只有普通设备字段加：

```json
{
  "deviceId": "...",
  "uuid": "cameraUuid",
  "channelId": 1,
  "subType": "sub",
  "pushModel": "lan",
  "analysis": "border"
}
```

当前存在以下硬缺口：

1. `vms-server/config/devices.json` 的 `models` 当前为空，调用任意算法都会返回“未配置分析模型”。
2. `analysis`被解析成VMS本地“模型路径”，但ZLM启动器并没有启动AI程序；该路径只参与内存会话key。
3. 没有 `jobId`、`configVersion`、算法版本、ROI、阈值、时段等任务字段。
4. 返回的 `inputRtspUrl` 是原始ZLM代理流，`outputRtspUrl` 是拼接出的AI推流目标。
5. 返回中的 `httpFlv` 仍是原始 `sub-lan--cameraUuid`，不是AI输出 `ai-sub-lan--cameraUuid`。
6. 输出流名没有 `jobId` 或算法编码，同一摄像机多个算法会得到相同 `outputRtspUrl`，无法准确区分。
7. VMS健康检查只检查输入publisher，不检查AI输出publisher。
8. `/vms/status`只返回 `analysis: true/false`，不能说明AI正在推理或推流。

因此，当前不能把 `/vms/analysis` 的响应直接当成完整AI对接合同。

## 7. 推荐的唯一映射规则

### 7.1 四个必须稳定的标识

| 标识 | 生成方 | 唯一范围 | 用途 |
|---|---|---|---|
| `cameraUuid` | WebMims设备表 | 一台逻辑摄像机 | 查询设备、前端窗口、报警归属 |
| `jobId` | Go创建行为规则时生成 | 一个算法任务 | AI线程、配置版本、状态、报警和输出流主键 |
| `inputStreamName` | Go/VMS确定 | 一个源流 | ZLM中摄像机输入publisher |
| `outputStreamName` | Go确定 | 一个AI任务 | ZLM中AI输出publisher |

推荐流名：

```text
inputStreamName  = source-{cameraUuid}-{subType}
outputStreamName = ai-{jobId}
```

为兼容当前普通视频，也可以继续使用：

```text
inputStreamName = sub-lan--{cameraUuid}
```

但AI输出必须包含 `jobId`，不能继续只用 `ai-{cameraStreamName}`。

### 7.2 为什么能准确对应摄像机

不是ZLM识别画面内容，也不是AI推流后Go再猜。准确性来自Go保存的映射：

```text
jobId
  -> cameraUuid
  -> algorithmCode
  -> inputStreamName
  -> outputStreamName
  -> inputRtspUrl
  -> outputRtspUrl
  -> outputHttpFlv
```

AI只能把任务 `jobId` 的结果推到该任务下发的 `outputRtspUrl`。ZLM收到 `/live/ai-{jobId}` 后，HTTP-FLV自然是同一流名：

```text
rtsp://ZLM:8554/live/ai-{jobId}
https://媒体出口:39088/live/ai-{jobId}.flv
```

Go通过 `jobId -> cameraUuid` 映射知道这条AI视频属于哪台摄像机，前端通过原有 `httpFlv` 字段播放，不需要理解RTSP或ZLM API。

## 8. AI任务应该由谁提供接口

推荐责任边界：

- Go/WebMims是业务主控方，负责规则、设备、权限和流名。
- AI部门提供“任务控制HTTP接口”，Go主动调用。
- Go把两个RTSP URL和算法参数下发给AI。
- AI自己从ZLM拉输入RTSP，并向ZLM推输出RTSP。
- AI通过状态/事件回调把结构化结果交给Go。
- ZLM不调用Go来询问任务归属。

### 8.1 AI部门应提供给Go的接口（当前不存在，待双方确认）

| 方法 | 建议路径 | 调用方 | 用途 |
|---|---|---|---|
| `GET` | `/ai/v1/algorithms` | Go→AI | 获取真实算法编码、版本和参数能力 |
| `PUT` | `/ai/v1/jobs/{jobId}` | Go→AI | 幂等创建或完整更新任务 |
| `POST` | `/ai/v1/jobs/{jobId}/start` | Go→AI | 启动任务 |
| `POST` | `/ai/v1/jobs/{jobId}/stop` | Go→AI | 停止但保留配置 |
| `DELETE` | `/ai/v1/jobs/{jobId}` | Go→AI | 删除任务 |
| `GET` | `/ai/v1/jobs/{jobId}/status` | Go→AI | 查询任务、拉流、推流和推理状态 |

建议 `PUT /ai/v1/jobs/{jobId}` 请求：

```json
{
  "jobId": "behaviorJob.uuid",
  "configVersion": 1,
  "cameraUuid": "s_mims_device.uuid",
  "cameraName": "仅展示",
  "algorithmCode": "border",
  "algorithmVersion": "由AI部门返回或确认",
  "inputStreamName": "sub-lan--cameraUuid",
  "outputStreamName": "ai-jobId",
  "inputRtspUrl": "rtsp://ZLM:8554/live/sub-lan--cameraUuid",
  "outputRtspUrl": "rtsp://ZLM:8554/live/ai-jobId",
  "outputHttpFlv": "https://媒体出口:39088/live/ai-jobId.flv",
  "roi": [],
  "schedule": {
    "weekdays": [1,2,3,4,5],
    "ranges": ["08:00:00~18:00:00"]
  },
  "parameters": {
    "illegalThreshold": 1,
    "illegalConfirm": 3,
    "repeatTime": 60,
    "sensitivity": 5
  },
  "enabled": true
}
```

摄像机账号密码不下发给AI。AI只拿ZLM内部RTSP地址。

### 8.2 Go应提供给AI的回调接口（当前不存在，待开发）

| 方法 | 建议路径 | 调用方 | 用途 |
|---|---|---|---|
| `POST` | `/internal/ai/v1/status` | AI→Go | 上报任务状态、拉推流状态、算法版本 |
| `POST` | `/internal/ai/v1/detections` | AI→Go | 可选，上报普通检测框 |
| `POST` | `/internal/ai/v1/alarms` | AI→Go | 上报需要入库的报警事件 |

报警事件至少携带：

```json
{
  "eventId": "AI生成的全局唯一ID",
  "jobId": "规则UUID",
  "cameraUuid": "摄像机UUID",
  "configVersion": 1,
  "algorithmCode": "border",
  "algorithmVersion": "1.0.0",
  "frameId": "帧ID",
  "occurredAt": "带时区时间",
  "alarmLevel": 2,
  "content": "报警说明",
  "imageUrlOrId": "受控图片引用",
  "boxes": [
    {"x":0.1,"y":0.2,"w":0.3,"h":0.4,"score":0.95,"label":"person"}
  ]
}
```

Go必须用 `eventId` 幂等去重，并校验 `jobId` 确实属于 `cameraUuid`。

## 9. AI推拉流到前端的完整时序

```text
前端保存 behaviorJob
  ↓
Go生成 jobId，保存规则
  ↓
Go/VMS让ZLM建立摄像机输入流 inputStreamName
  ↓
Go得到 inputRtspUrl，并按jobId生成 outputStreamName/outputRtspUrl
  ↓
Go调用AI任务接口，下发jobId、cameraUuid、算法参数和两个RTSP URL
  ↓
AI从 inputRtspUrl 拉流、推理
  ↓
AI把带框/处理后视频推到 outputRtspUrl
  ↓
ZLM按 outputStreamName 注册publisher并自动提供HTTP-FLV
  ↓
Go检查 outputStreamName 已经存在后，返回 outputHttpFlv
  ↓
前端仍只调用播放器 play(httpFlv)
```

关键点：AI视频不经过Go进程；Go只传递URL、保存映射、检查publisher。

## 10. 前端如何保持不变

现有前端只认：

```json
{"rtmp":"...","httpFlv":"...","hls":"..."}
```

如果要求现有页面自动展示AI输出，推荐由Go保持 `/webMims/video` 请求和响应字段不变，在服务端选择：

1. 设备没有启用AI任务：返回原始摄像机流 `httpFlv`；
2. 设备有启用任务且AI输出publisher已就绪：返回该 `jobId` 对应的 `outputHttpFlv`；
3. AI任务存在但输出未就绪：返回明确状态，不能把不存在的FLV地址作为成功；
4. 一台设备未来允许多算法时，现有请求没有 `jobId`，无法选择具体算法结果。届时必须增加可选 `jobId` 或单独的AI结果播放接口，不能靠cameraUuid猜。

当前一机一规则约束下，可以用 `cameraUuid -> 唯一启用jobId` 保持前端请求不变。若解除一机一规则，前端或播放配置必须明确选择jobId。

## 11. ZLM需要哪些接口

AI部门正常运行时不需要ZLM REST secret，只需要Go下发的两个RTSP URL。

Go/VMS内部使用：

| 接口 | 用途 | 是否给AI |
|---|---|---|
| `POST /control/pull` | 创建摄像机RTSP拉流代理 | 否 |
| `DELETE /control/pull` | 删除单路代理 | 否 |
| `GET /stat/livestat?room=live/{stream}` | 检查publisher是否真实存在 | 否 |
| `POST /control/push` | 让ZLM主动向外推流 | 通常不需要 |
| `DELETE /control/push` | 停止主动推流 | 通常不需要 |

AI推向 `rtsp://ZLM:8554/live/ai-{jobId}` 时，ZLM原生RTSP服务器直接接收，不需要AI再调用Go或ZLM REST创建publisher。生产必须配置推流鉴权或ZLM hook，防止任意程序冒用其他 `jobId` 流名。

## 12. NMM双IP到底是什么

### 12.1 数据字段

`s_mims_standby_ip` 和前端系统设置包含：

| 字段 | 含义 |
|---|---|
| `ip1/ip2` | 同一对象的主、备网络地址 |
| `onvifPort1/onvifPort2` | 两套ONVIF管理端口 |
| `sdkPort1/sdkPort2` | 两套厂商SDK端口 |
| `rtspPort1/rtspPort2` | 两套RTSP端口 |
| `rtspUrl1/rtspUrl2` | 两套RTSP路径/地址 |
| `active` | 0都不可达，1选择IP1，2选择IP2 |

关键限制：该表只有自身的 `uuid`，当前SQL和Go代码中没有外键或明确字段把它关联到 `s_mims_device.uuid`。也没有证据能确认两张表的UUID必然相同。因此目前只能确认NMM在监测“一条双IP配置”，不能确认VMS能据此定位到“哪台摄像机”。

### 12.2 当前NMM如何使用

当前 `nmm-server/internal/logic/service.go` 的可选监测循环：

1. 读取 `uuid/ip1/ip2/active`；
2. 先ping `ip1`，成功写 `active=1`；
3. 否则ping `ip2`，成功写 `active=2`；
4. 两者都失败写 `active=0`。

当前配置 `nmm-server/config/server.json` 中监测是 `enabled:false`，所以默认不会自动更新。

### 12.3 哪个接口能看到

```http
GET /webMims/device/standbyIp
```

返回上述全部字段，供系统设置页面展示。上传配置使用：

```http
POST /webMims/device/uploadStandbyIp
```

### 12.4 当前没有接到哪里

当前普通 `/webMims/video`、VMS源解析和AI任务下发都没有查询 `s_mims_standby_ip.active`。因此现在 `active=1/2` 不会自动让VMS或AI切换RTSP地址。

若双IP确实对应摄像机/NVR，必须先增加明确的 `deviceUuid`（或经过确认的设备关联表/唯一约束），再由Go在生成VMS请求前按 `deviceUuid` 读取 `active`，选择同一组的IP、端口和RTSP URL；切换后保持 `cameraUuid/jobId/outputStreamName`不变，仅替换输入源。未建立关联前不能直接接入选流。NMM只负责探测和写状态，不负责推拉视频。

## 13. NMM/VDM接口与AI视频的关系

当前复现NMM保留的接口：

| 接口 | 当前状态 | 与本次AI视频关系 |
|---|---|---|
| `/vdm/voicefile` | 文件列表/上传/删除已实现 | 无关 |
| `/vdm/playvoice` | 只解析请求，占位返回 | 无关 |
| `/vdm/playback` | 空结果占位 | 无关 |
| `/vdm/extraction` | 明确返回不支持 | 可能是旧特征提取，不是RTSP视频AI |
| `/vdm/sample` | 空样本列表 | 旧特征库能力，当前不可用 |
| `/vdm/match` | 空匹配结果 | 旧特征匹配，当前不可用 |
| `/vdm/matches` | 空批量匹配 | 旧特征匹配，当前不可用 |

不能把这些空接口当成人脸识别AI已经接通。VDM主要是录像、语音和厂商SDK链路；其历史录像PS数据也不能因ZLM迁移直接删除FFmpeg/转换能力。

## 14. 必须新增或修改的Go位置（设计边界，尚未实施）

| 位置 | 建议职责 |
|---|---|
| `internal/behaviorjob/logic.go` | 规则事务成功后生成/更新AI任务；处理失败状态与补偿 |
| 新增 `internal/ai/*` | AI客户端、任务模型、状态/报警回调、签名鉴权、幂等处理 |
| 新增AI任务映射表 | 保存jobId、cameraUuid、版本、输入/输出流名、AI节点和状态 |
| `vms-server/internal/live/model.go` | 分析请求增加jobId和明确的输入/输出流名，或把AI调度完全移出VMS |
| `vms-server/internal/live/zlmediakit_launcher.go` | 分别检查输入和AI输出publisher；不能只检查源流 |
| `vms-server/internal/live/service.go` | AI输出HTTP-FLV必须按outputStreamName生成 |
| `internal/video/logic.go` | 一机一规则阶段按启用job选择原流或AI输出流 |
| `nmm-server/internal/logic/service.go` | 如启用双IP监测，完善TCP/端口级健康检查而非只ping |
| 视频源选择逻辑 | 根据standby active选择IP1/IP2组合；切换不改变业务ID |

建议AI任务表至少包含：

```text
job_id, camera_uuid, config_version, algorithm_code, algorithm_version,
ai_node, input_stream_name, output_stream_name,
input_rtsp_url, output_rtsp_url, output_http_flv,
desired_state, actual_state, last_heartbeat_at, last_error
```

URL中可能包含内部拓扑，摄像机源URL可能包含密码。生产表应加密敏感字段，普通日志只记录流名和ID。

## 15. 推荐开发顺序

1. 与AI部门确认算法编码、版本、参数、编解码能力及任务控制接口。
2. 固定 `jobId=c_behavior_job.uuid` 和 `outputStreamName=ai-{jobId}`。
3. 建立Go侧AI任务映射表和AI客户端，不先改前端。
4. 修复VMS/ZLM对AI输出流的HTTP-FLV生成与publisher检查。
5. 打通“保存规则 → AI创建任务 → RTSP拉流 → RTSP推流 → ZLM输出FLV”。
6. 保持 `/webMims/video` 三个返回字段，先在一机一规则约束下返回AI输出。
7. 新增AI状态、检测、报警回调和幂等入库。
8. 最后再决定是否开放一机多算法；开放前必须让播放请求可指定jobId。
9. 双IP作为独立网络容灾任务验收，不能与AI任务接口混为一体。

## 16. 联调验收清单

- 同一个 `jobId` 重试创建不会产生第二个AI线程；
- 两台相机、两个job不会交叉推到对方流名；
- 同一相机两个job的输出流名不同；
- AI输入断开后状态变为异常，恢复后使用原jobId和输出流名；
- AI没有推流时Go不返回假成功FLV；
- ZLM中能同时看到输入publisher和 `ai-{jobId}` 输出publisher；
- 前端拿到的 `httpFlv` 与该job的outputStreamName一致；
- 报警中的jobId和cameraUuid能反查到同一规则；
- 重复eventId只入库一次；
- 双IP切换只替换输入源，不改变jobId、cameraUuid和前端播放地址；
- 摄像机密码、ZLM secret、AI token不出现在浏览器响应和普通日志。

## 17. 给AI部门的最简交付说明

Go提供给AI的不是一个公共ZLM地址，而是每个任务一份完整配置。AI必须保存并原样使用：

```text
jobId
cameraUuid
configVersion
algorithmCode / algorithmVersion
inputRtspUrl
outputRtspUrl
ROI / 时段 / 阈值
```

AI的工作：从 `inputRtspUrl` 拉流，按任务执行算法，把处理后视频推到 `outputRtspUrl`，并携带同一 `jobId + cameraUuid` 回报状态和报警。

Go的工作：生成这些ID和URL、调用AI任务接口、保存映射、验证ZLM输出publisher、把对应 `outputHttpFlv` 通过原前端字段返回。

ZLM的工作：只按流名收发和转换媒体。它不会自动理解哪个视频属于哪台摄像机；准确对应关系由Go下发并保存的 `jobId/cameraUuid/outputStreamName`保证。
