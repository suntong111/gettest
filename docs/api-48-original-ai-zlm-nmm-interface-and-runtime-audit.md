# 原版 AI、ZLM、GB28181、NMM 接口与当前运行审计

> 审计日期：2026-08-31  
> 性质：原升级包静态取证 + 当前源码调用链核对 + localhost 实测  
> 结论限制：本文只把能由升级包、SQL、源码或HTTP响应证明的内容写成“现有”。没有证据的AI接口和字段不会补写成原版能力。

## 1. 先纠正 api-47 的字段结论

`api-47` 第7.1节把现有字段和建议字段混在了一张表中，容易让人误以为原版已经实现完整AI任务绑定。严格结论如下：

| api-47写法 | 原版/当前是否真实存在 | 正确名称与证据 | 结论 |
|---|---|---|---|
| `cameraUuid` | 否 | 设备表、前端和Go实际使用 `uuid`；行为规则引用字段是 `deviceUuid` | `cameraUuid`只能作为概念名，不能称为现有接口字段 |
| `jobId` | 部分存在 | 行为规则主键是 `s_mims_behavior_job.uuid`；报警表字段是 `s_mims_task_data.jobId`；前端设备列表返回历史拼写 `jobUuId` | 数据库有关联字段，但没有AI任务下发接口 |
| `inputStreamName` | 否 | 当前代码内部方法为 `StreamName()`，实际值是 `subType-pushModel--uuid` | 不是原版JSON请求/响应字段 |
| `outputStreamName` | 否 | 当前ZLM启动器内部临时生成 `ai-` + 源流名 | 不是原版字段，也没有数据库持久化 |

因此，原版和当前代码中真正可以确认的稳定关系只有：

```text
s_mims_device.uuid
  ├─ s_mims_behavior_job.deviceUuid
  ├─ 前端播放请求 uuid
  └─ 普通视频流名 subType-pushModel--uuid

s_mims_behavior_job.uuid
  └─ s_mims_task_data.jobId
```

不存在以下已经完成的关系：

```text
jobId -> AI进程 -> AI输出RTSP流名 -> 前端视频窗口
```

## 2. 执行摘要

1. 原版升级包没有发现“创建AI任务、停止AI任务、查询AI状态、AI报警回调”HTTP接口。
2. 原版WebMims已有算法配置和报警数据表，但它们不能证明AI硬件已经被调度。
3. 原版VMS配置含GB28181的IP和RTP端口范围；公开Swagger没有GB28181接口，当前复现也只保留配置，尚未实现SIP注册、INVITE或RTP收流。
4. 当前普通视频依靠 `uuid` 生成唯一流名，所以不同摄像机的普通视频不会串流。
5. 当前AI分析没有完成200路任务映射：没有AI服务调用、没有输出publisher确认、没有将AI结果接回 `/webMims/video`。
6. NMM原版名称容易误导：其公开路径实际是 `/vdm/*`，主要是语音文件、语音/回放以及旧特征接口，不是网络管理API，也不是AI视频调度器。
7. 当前复现NMM额外加入了可选双IP ping监测，但默认关闭，且没有接入VMS选源。
8. 173-2的普通视频链路已经按真实端口复测通过；先前记录的404是把39088错误改写到ZLM内部18080造成的误判，不是前端播放失败。

## 3. 原版升级包证据范围

本次核对以下五个用户提供的升级包：

| 包 | SHA-256 |
|---|---|
| `live_server_Upgrade.tar.gz` | `570F6FB803FC832CE3AE3A672C4334AB7A31F902577F31331FDE1CA63DE6F316` |
| `nmm_server_Upgrade.tar.gz` | `A5AAC5FC02EACC252F731E32AA54ACC3C2D637200C43143EC73847F39655AC68` |
| `vdm_server_Upgrade(1).tar.gz` | `755917DFCAC0E252355AF690C76D6C7C563C73CF7EB0B2BF1B455A80FA0A8EAF` |
| `vms_server_Upgrade.tar.gz` | `1B23F4554FD94287931DF88AD47BFBFDD83331592043B4BD4D4C3F9237FE1102` |
| `webMims_server_Upgrade.tar.gz` | `281F76C5215B90F30AF506B43EF412F11FF769870AFB1D7310E83CC82BB993A8` |

解包证据保存在 `work/ai-interface-audit-20260831/evidence/archives/`。没有执行升级包中的Linux程序。

## 4. 原版能证明的接口

### 4.1 原版VMS公开Swagger

基础路径是 `/vms`。

| 方法 | 路径 | 原版Swagger字段 | 用途 |
|---|---|---|---|
| `GET` | `/vms/debug/test` | `level`查询参数（Swagger残留） | 版本/存活检查 |
| `PUT` | `/vms/debug/log` | `level` | 日志级别 |
| `POST` | `/vms/live` | `deviceId:int`、`channelId:int`、`subtype:int` | 打开原视频 |
| `DELETE` | `/vms/live` | `deviceId`、`channelId`、`subtype` | 停止原视频 |

原版Swagger没有 `/vms/analysis`，也没有 `jobId`、`cameraUuid`、`inputStreamName`、`outputStreamName`。

当前项目依据原二进制和既有前端补充复现了 `/vms/video`；它不是上述Swagger公开模型的一部分。

### 4.2 当前WebMims实际调用VMS的字段

前端调用：

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "设备表uuid"
}
```

Go查询设备表后调用 `POST /vms/video`：

| 字段 | 来源 |
|---|---|
| `uuid` | `s_mims_device.uuid` |
| `ip` | IPC使用设备IP；NVR设备使用`nvrIp` |
| `port` | 设备表`port` |
| `userName` | 设备表用户名 |
| `password` | IPC密码或NVR密码 |
| `manufacturer` | 归一为`hk`或`dh` |
| `subType` | 前端`main/sub` |
| `channelId` | IPC为0；NVR使用`nvrChannel` |
| `pushModel` | 前端`lan/wan` |
| `deviceType` | `ipc/nvr` |

VMS向Go返回：

```json
{
  "url": "rtmp://.../live/sub-lan--uuid",
  "httpFlv": "https://.../live/sub-lan--uuid.flv",
  "hls": "https://.../live/sub-lan--uuid.m3u8"
}
```

Go再保持原前端字段：

```json
{
  "rtmp": "...",
  "httpFlv": "...",
  "hls": "..."
}
```

### 4.3 原版Live接口

原版Swagger公开：

| 方法 | 路径 | 字段 |
|---|---|---|
| `POST` | `/zms/region` | `regionId/name/ip/port` |
| `PUT` | `/zms/debug/release` | `model` |
| `PUT` | `/zms/debug/log` | `level` |
| `GET` | `/zms/debug/test` | 无业务字段 |

原版二进制和已完成的原版行为复现还能证明管理口：

| 方法 | 路径 | 字段 | 原版语义 |
|---|---|---|---|
| `GET` | `/stat/livestat?room=live/流名` | `room`可选 | 查询publisher/player |
| `GET` | `/control/pull` | `oper/app/name/url` | RTMP拉流Relay |
| `GET` | `/control/push` | `oper/app/name/url` | RTMP转推Relay |

原版这两个控制接口是RTMP Relay，不是AI任务接口，也不是RTSP AI推拉流协议。

### 4.4 当前live-server1的ZLM兼容接口

当前为了ZLM实现的是：

| 方法 | 路径 | JSON字段 | 返回/作用 |
|---|---|---|---|
| `POST` | `/control/pull` | `app/name/url` | `status/key/inputRtspUrl/rtmpUrl` |
| `DELETE` | `/control/pull` | `app/name` | 停止单条拉流代理 |
| `POST` | `/control/push` | `app/name/url` | 把现有流推向RTSP或RTMP目标 |
| `DELETE` | `/control/push` | `app/name` | 停止单条转推 |
| `GET` | `/stat/livestat?room=...` | `room`可选 | 查询ZLM媒体列表 |

这里的字段是当前ZLM兼容层字段，不得写成原版AI字段。

## 5. 算法配置和报警的真实字段

### 5.1 行为规则 `s_mims_behavior_job`

| 字段 | 当前用途 |
|---|---|
| `uuid` | 行为规则主键；可以被报警表`jobId`引用 |
| `deviceUuid` | 对应设备表`uuid` |
| `jobName` | 任务显示名 |
| `jobType` | 当前算法类型/名称 |
| `areaCoordinate` | ROI JSON字符串 |
| `execWeek` | 执行星期 |
| `execTime` | 执行时间段 |
| `illegalThreshold` | 阈值 |
| `illegalConfirm` | 确认参数 |
| `repeatTime` | 重复报警间隔 |
| `sensitivity` | 灵敏度 |
| `enable` | 是否启用 |

接口只有CRUD和抓图：

| 方法 | 路径 | 当前作用 |
|---|---|---|
| `GET/POST/PUT/DELETE` | `/webMims/behaviorJob` | 查询/保存/修改/删除数据库规则 |
| `GET` | `/webMims/behaviorJobDevice?id=设备uuid` | 按设备查询规则 |
| `POST` | `/webMims/photo` | ONVIF抓图供ROI配置 |
| `GET` | `/webMims/photos/cap/{name}` | 读取抓图 |
| `GET` | `/webMims/algorithm` | 返回已有算法类型列表 |

这些接口目前都没有调用AI硬件。

### 5.2 报警结果 `s_mims_task_data`

已确认字段包括 `uuid/jobId/jobType/createTime/status/boxes/content/md5` 等。现有接口：

| 方法 | 路径 | 当前作用 |
|---|---|---|
| `GET` | `/webMims/taskData` | 查询报警 |
| `PUT` | `/webMims/taskData` | 人工处置报警 |
| `GET` | `/webMims/taskDataExport` | 导出 |
| `GET` | `/webMims/taskData/chartShows` | 图表统计 |
| `GET` | `/webMims/taskData/todayAlarmLevel` | 当日报警等级 |
| `GET` | `/webMims/taskData/bigDataAnalysis` | 当前是本地确定性摘要，不是外部AI推理 |

没有发现AI写入报警的HTTP接口。若AI部门需要回传报警，接口必须由双方后续确认；不能把文档中的建议路径写成现有接口。

## 6. 当前AI推拉流到底有没有完成

### 6.1 当前 `/vms/analysis` 的真实字段

当前复现代码接受普通VMS字段，再增加：

```json
{
  "analysis": "devices.json中已登记的模型名称"
}
```

成功响应可以额外包含：

```json
{
  "inputRtspUrl": "rtsp://ZLM/live/sub-lan--uuid",
  "outputRtspUrl": "rtsp://ZLM/live/ai-sub-lan--uuid"
}
```

但当前有四个硬缺口：

1. `vms-server/config/devices.json` 的 `models` 当前为空，实际模型无法解析。
2. VMS没有调用任何AI硬件任务接口，也没有启动AI进程。
3. VMS只检查输入流publisher，没有检查AI输出publisher。
4. 返回的 `httpFlv` 仍由普通源流名生成，不是 `ai-...` 的结果流。

所以 `/vms/analysis` 目前只能看作RTSP地址准备接口，不能看作完整AI联调接口。

### 6.2 200台相机为什么普通视频不会串

普通视频的真实唯一流名由Go/VMS按下面规则生成：

```text
streamName = subType + "-" + pushModel + "--" + uuid
```

例如173-2：

```text
sub-lan--3809b4ca-6660-42e6-baeb-8a64220
```

ZLM将同一个 `app=live + streamName` 映射为多种协议：

```text
rtsp://ZLM:8554/live/sub-lan--uuid
https://媒体入口/live/sub-lan--uuid.flv
```

前端不是按视频内容匹配，也不是使用`video`字段匹配。流程是：窗口选中设备 → 发送该设备`uuid` → Go生成含uuid的流名 → 返回同一流名的`httpFlv` → 该窗口播放返回地址。

### 6.3 AI结果目前为什么还不能保证不串

当前AI输出只是内部推导：

```text
ai-sub-lan--uuid
```

这对“一台相机只有一个固定AI结果”可以区分摄像机，但存在以下问题：

- 没有AI任务接口把输入、输出地址下发给AI；
- 没有持久化 `行为规则uuid -> AI输出流名`；
- 同一摄像机同时跑两个算法时，两者会争用相同输出流名；
- `/webMims/video` 没有选择AI结果流的逻辑；
- 前端只认识普通`httpFlv`，当前不会自动切到AI结果。

因此当前项目没有完成“200台摄像机各自分析后准确回到对应窗口”。

## 7. AI部门和Go后端现在各自应提供什么

严格按现状：双方目前都没有可直接使用的AI任务HTTP协议。

已经存在、可以给AI部门的只有媒体地址规则：

| 数据 | 当前来源 | 是否已有标准AI字段 |
|---|---|---|
| 摄像机业务标识 | `s_mims_device.uuid` | 有，但字段名是`uuid` |
| 算法规则标识 | `s_mims_behavior_job.uuid` | 有，但不是已下发的AI `jobId` |
| 源RTSP地址 | ZLM输入代理地址 | `/vms/analysis`可返回，但当前模型配置为空 |
| AI输出RTSP地址 | 当前VMS临时推导 | 可返回，但没有AI进程使用 |

若开始真正对接，最小协议必须由双方书面确认，至少覆盖：任务创建/更新、停止、状态查询、报警上报。字段应优先复用现有 `uuid/deviceUuid/jobType/areaCoordinate/...`，不要无证据另造同义字段。是否把行为规则`uuid`对外命名为`jobId`，必须由AI部门确认后再实现。

AI视频本身不经过Go传输：AI从ZLM拉RTSP并推RTSP回ZLM；Go只保存业务ID与流名映射，并向前端返回ZLM的HTTP-FLV地址。

## 8. GB28181能力核对

原版VMS配置确实包含：

```json
{
  "gb28181": {
    "internalIp": "...",
    "publicIp": "...",
    "rtpPortBegin": 20000,
    "rtpPortEnd": 30000
  }
}
```

原版二进制还出现 `/vms/gbs/video`、`/gbs/photo` 字符串证据，但公开Swagger没有描述其方法、请求结构或返回结构，不能凭字符串编造字段。

当前项目情况：

- `vms-server/internal/config/config.go` 只保留上述配置结构；
- 没有SIP注册、设备目录、INVITE、RTP端口分配或PS解复用实现；
- `live-server1` 的ZLM部署开放RTP代理能力和端口范围，但没有Go层GB28181业务接口；
- `vdm-server` 海康SDK头文件包含GB28181能力常量，只代表厂商SDK支持项，不等于当前代码调用了它。

结论：当前可以说“ZLM和配置为GB28181/RTP预留基础”，不能说“GB28181接口已复现并跑通”。

## 9. NMM到底干什么

### 9.1 原版NMM公开接口

原版程序监听6666，但路径前缀是 `/vdm`，没有 `/nmm/*`：

| 方法 | 路径 | 原版/复现响应语义 | 前端是否使用 |
|---|---|---|---|
| `GET/POST/DELETE` | `/vdm/voicefile` | PCM文件列表、上传、删除 | 前端系统设置使用；当前根Gin也实现了CRUD |
| `POST` | `/vdm/playvoice` | 原版对任意设备主要返回空`format` | 前端广播/对讲会调用，但实际硬件应走VDM |
| `POST` | `/vdm/playback` | 原版返回空URL和format | 当前有效历史回放应走VDM实现 |
| `POST` | `/vdm/extraction` | 原版返回不支持 | 前端未发现调用 |
| `GET` | `/vdm/sample` | 空样本列表 | 前端未发现调用 |
| `POST` | `/vdm/match` | 空匹配结果 | 前端未发现调用 |
| `POST` | `/vdm/matches` | 批量匹配占位/参数错误 | 前端未发现调用 |

NMM不是AI视频服务，不拉摄像机RTSP，不向ZLM推流，也不决定前端播放哪一路。

### 9.2 当前哪些地方真正用到NMM接口

- Vue调用 `/vdm/voicefile` 管理广播文件；当前由根Gin响应，不转发到NMM。
- Vue调用 `/vdm/playvoice` 做对讲/广播；应由当前VDM硬件服务响应。
- 根Gin没有NMM HTTP客户端，也没有把请求转发到6666/16666。
- Nginx若把整个`/vdm`切到NMM，真实对讲和历史回放会退化为原版空结果。

### 9.3 双IP不是原版公开NMM接口

双IP表字段包括：

```text
uuid, ip1, ip2,
onvifPort1, onvifPort2,
sdkPort1, sdkPort2,
rtspPort1, rtspPort2,
rtspUrl1, rtspUrl2,
active
```

当前使用位置：

- `GET /webMims/device/standbyIp`：根Gin读取并给系统设置页面展示；
- `POST /webMims/device/uploadStandbyIp`：上传配置；
- 复现NMM的可选监测循环只读取`uuid/ip1/ip2/active`，先ping IP1，再ping IP2，写`active=1/2/0`；默认关闭。

当前没有任何VMS、ZLM或AI代码读取`active`。双IP表也没有明确的`deviceUuid`外键，不能安全地据此给某台相机切源。

## 10. 当前VMS接口使用状态

| 接口 | 当前调用方 | 状态 |
|---|---|---|
| `POST /vms/video` | 根Gin `/webMims/video` | 正在使用 |
| `DELETE /vms/video` | 当前前端未发现稳定调用 | 已实现，调用不足 |
| `POST/DELETE /vms/live` | 兼容接口 | 当前根Gin不调用 |
| `POST/DELETE /vms/analysis` | 无前端/根Gin调用 | 实验性地址准备，AI未接通 |
| `GET /vms/status` | 运维/诊断 | 需要`X-Subject-Saas` |
| `GET /vms/debug/test` | 健康检查 | 可用 |

## 11. 本地运行实测

### 11.1 页面与视频

在 `http://localhost:8080/#/twoScreen` 使用用户提供账号进入页面：

- 页面可以打开，监控树可列出12台设备；
- 173-2在“二号矿井”下；
- 页面已有一个`readyState=4`的视频元素；
- 自动化双击173-2时控制台出现两次未处理的`AxiosError`；双击会连续触发事件，不能据此判定正在播放的FLV失败；
- 直接调用173-2的 `POST /webMims/video` 返回200；
- 返回流名为 `sub-lan--3809b4ca-6660-42e6-baeb-8a64220`；
- 按真实链路请求 `19001/live/该流名.flv` 返回200，5秒内收到约412KB FLV数据；
- `19003/stat/livestat`能查到同名publisher，实测`videoSpeed=62381`、`clients=4`。

端口关系是：浏览器访问HTTPS 39088，Nginx再代理到HTTP-FLV兼容口19001；19001从ZLM读取媒体。ZLM的18080是内部HTTP/API端口，不是这套部署中用于替代19001的等价测试地址。直接把39088改成18080得到404属于测试方法错误。

### 11.2 只读接口实测

以下GET接口返回200：设备、区域、行为规则、报警查询与统计、算法列表、设备统计、最后报警视频、位置状态、探测器、机头机尾、定位开关、企业信息、位置三表、双IP、语音文件、日志、屏幕标题、分屏配置、屏幕视频、采煤机位置。

发现的问题：

| 接口 | 实测 | 判断 |
|---|---|---|
| `/webMims/manualFile` | 404 | 路由存在于代码，但当前部署/代理未提供成功响应或文件不存在 |
| `/webMims/screen/userSplit` | 400 | 缺少接口必填查询参数；不是服务崩溃 |
| `/webMims/video`（173-2） | 200；19001 FLV为200且持续收到数据 | 普通视频链路通过；前端能显示符合实测 |
| `/vms/status`（无SaaS头） | 401 | 鉴权按设计生效 |
| ZLM API使用错误secret | `code=-100` | ZLM API鉴权生效，不能据此读取媒体列表 |

### 11.3 构建和自动化测试

| 模块 | 结果 |
|---|---|
| 根Gin | `go test ./...`通过 |
| `vms-server` | 通过 |
| `live-server1` | 通过 |
| 原Live复现 | 通过 |
| `nmm-server` | 通过 |
| `vdm-server` | 通过 |
| Vue前端 | `npm run build`成功；0错误、44个lint警告、存在大包体警告 |

首次Go测试失败是Windows默认Go缓存目录无权限；把`GOCACHE`改到项目审计目录后全部通过，不是代码失败。

## 12. Evidence → Finding → Path

| Evidence | 观察 | Finding |
|---|---|---|
| E-01 | 原版五个升级包哈希、解包文件、Swagger和配置 | 原版公开接口范围可追溯 |
| E-02 | 原版VMS Swagger只有`/live`，配置含GB28181段 | GB28181有配置证据，无公开完整接口证据 |
| E-03 | 当前路由、model、service和前端API源码 | 普通视频以`uuid`构造流名；AI映射未完成 |
| E-04 | NMM原版实测记录、当前NMM/VDM路由及Vue调用点 | NMM主要为`/vdm/*`兼容占位，未接入AI视频 |
| E-05 | localhost登录、GET矩阵、173-2点播、19001 FLV和19003状态检查 | 网站多数读取接口可用，173-2普通视频publisher与FLV数据正常 |
| E-06 | 六个Go模块测试和Vue构建 | 静态测试通过不等于摄像机/ZLM端到端通过 |

调用路径P-01（当前普通视频）：

```text
前端窗口选择设备uuid
  -> POST /webMims/video
  -> Go查s_mims_device
  -> POST /vms/video
  -> VMS按subType-pushModel--uuid创建ZLM代理
  -> 返回同流名httpFlv
  -> 前端播放器加载
```

调用路径P-02（期望AI视频，当前在中间断开）：

```text
行为规则uuid/deviceUuid
  -> [缺少：Go调用AI任务接口]
  -> AI拉inputRtspUrl
  -> AI推outputRtspUrl
  -> ZLM产生AI输出publisher
  -> [缺少：Go选择AI结果并返回对应httpFlv]
  -> 前端对应设备窗口
```

## 13. 最终回答

- 47中的四个字段不全对：只有`jobId`在报警表中真实存在；设备实际字段是`uuid/deviceUuid`；两个streamName只是建议/内部概念。
- 当前普通视频靠`uuid`进入唯一流名完成设备匹配，不靠视频内容、不靠`video`字段。
- 当前AI结果视频没有完成任务绑定和前端回送，无法保证200路AI分析准确展示。
- 原版没有可以照抄的完整AI任务接口；后续接口必须由AI部门与Go后端共同确认，不能继续以“原版已有”名义新增。
- GB28181目前只有配置、二进制路径字符串和ZLM RTP基础能力，未形成已验证业务接口。
- NMM不负责AI视频；当前网站也没有真正通过HTTP对接NMM服务。
- 当前项目自动化测试、前端构建和173-2普通视频链路均通过；这不等于尚未接入的AI输出视频链路已经完成。
