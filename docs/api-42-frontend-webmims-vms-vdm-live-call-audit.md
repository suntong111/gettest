# API 42：前端、WebMims、VMS、VDM、Live 调用关系与缺口审计

> 审计日期：2026-08-28  
> 审计范围：当前本地 Vue 前端、当前 Gin/WebMims、复现版 VMS、复现版 VDM、复现版 Live，以及旧 `webMims_server_Upgrade.tar.gz`、旧 `vms_server_Upgrade.tar.gz` 二进制和配置。  
> 本文目的：明确每个页面实际调用什么接口、接口最终进入哪个服务、旧接口是否有现有调用方，并为下一步是否开发 GB28181、AI、录像等能力提供审核依据。  
> 本次只审计和记录，没有修改前端或任何后端业务代码。

## 1. 证据等级和结论规则

本文使用以下证据等级，避免把二进制字符串或推测写成已确认事实：

| 等级 | 含义 |
|---|---|
| A | 当前源码中存在明确调用语句、路由注册或配置，能够直接确认 |
| B | 旧二进制中存在明确 Controller、Client、Model、路由或命令字符串 |
| C | 根据配置和多个函数关系能够作出的合理推断，但缺少旧源码或真实调用报文 |
| D | 只有孤立字符串，不能确认是否为正式公开接口，不计入已确认能力 |

本文中“前端未使用”表示当前工作区 Vue 源码没有找到调用，不等于外部系统、第三方平台或其他旧客户端一定没有调用。

## 2. 当前浏览器的服务入口

当前 Vue 开发代理只有两个业务前缀：

```text
/webMims -> http://127.0.0.1:8092
/vdm     -> http://127.0.0.1:16662
```

配置文件：

```text
webconfigurationproject-main/vue.config.js
```

因此当前浏览器调用关系为：

```text
Vue
├── /webMims/* -> Gin/WebMims 8092
├── /vdm/*     -> 独立 VDM 16662
├── 普通业务WS -> ws://当前主机:8092/ws
├── 语音PCM WS -> ws://127.0.0.1:16662/ws（开发环境）
└── 视频媒体   -> https://127.0.0.1:29088/live/*.flv
```

当前 Vue 没有配置 `/vms` 代理，也没有源码直接请求 `/vms/*`。VMS 是 Gin 调用的内部服务。

当前 Vue 也没有直接调用 Live 的 `/stat/livestat`、`/control/push` 或 `/control/pull`。浏览器只消费 Live 经 Nginx 暴露的动态 HTTP-FLV 媒体地址。

## 3. 当前主要页面与媒体服务调用总表

| 页面 | 页面名称 | 直接请求 | 间接进入 VMS/VDM/Live | 当前用途 |
|---|---|---|---|---|
| `/#/twoScreen` | 点播监控 | `/webMims/video`、`/webMims/screen/video*`、`/webMims/behaviorJobDevice`、`/vdm/playvoice`、`/vdm/voicefile`、VDM `/ws` | Gin -> VMS `/vms/video` -> Live；语音直接进入 VDM | 手工选择摄像机、播放、规则框、PTZ、对讲、广播、文件广播 |
| `/#/oneScreen` | 四画面护帮监控 | `/webMims/video`、报警和位置接口、普通 `/ws` | Gin -> VMS -> Live | 前后护帮、固定设备、最后报警视频、机头机尾视频 |
| `/#/threeScreen` | 自动跟机监控 | 位置接口、普通 `/ws`、`/webMims/video` | 位置事件触发 Player，再进入 VMS -> Live | 按采煤机位置切换4路摄像机 |
| `/#/fourScreen` | 顺槽支架监控 | 位置接口、普通 `/ws`、`/webMims/video` | 位置事件触发 Player，再进入 VMS -> Live | 按位置切换4路顺槽摄像机 |
| `/#/fiveScreen` | 六画面护帮监控 | `/webMims/video`、报警接口、普通 `/ws` | Gin -> VMS -> Live | 前、后、跟机和3路可选视频，显示报警 |
| `/#/screen` | 组态主页 | 由动态组件决定；`MonitorPlayer`、`Camera` 使用视频、VDM和普通WS | Gin -> VMS -> Live；对讲直接进入 VDM | 组态摄像机弹窗、轮播、指定、报警联动、跟机联动、PTZ和语音 |
| `/#/main/deviceManage` | 设备管理 | `/webMims/device`、`/webMims/vms`、`/webMims/behaviorJob`、`/webMims/algorithm`、`/webMims/photo` | 当前规则 CRUD 不会调用 VMS AI | 设备配置、VMS节点选择、算法规则、ROI底图 |
| `/#/main/systemSet` | 系统设置 | `/vdm/voicefile`及其他WebMims设置接口 | 语音文件直接进入独立 VDM | PCM文件上传、列表和删除 |
| `/#/main/alarmQuery` | 报警查询 | `/webMims/taskData*`和报警图片URL | 不直接调用VMS；数据应由AI结果进入WebMims后展示 | 报警列表、图片和检测框、统计与导出 |

## 4. 视频播放主链路：哪些页面实际使用 VMS 和 Live

### 4.1 前端统一视频入口

当前所有播放器最终调用：

```http
POST /webMims/video
```

前端固定默认参数：

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "设备UUID"
}
```

代码位置：

```text
webconfigurationproject-main/src/api/video/video.ts
webconfigurationproject-main/src/components/player/src/player.vue
```

使用该通用 Player 的页面和组件包括：

- `/twoScreen` 的多窗口播放器；
- `/oneScreen` 的4个视频组件；
- `/threeScreen` 的4个跟机播放器；
- `/fourScreen` 的4个顺槽播放器；
- `/fiveScreen` 的前、后、跟机和可选视频；
- 组态 `/screen` 中的 `MonitorPlayer`；
- 组态 `/screen` 中的 `Camera` 双击弹窗播放器。

### 4.2 Gin 调用 VMS

Gin 收到 `/webMims/video` 后：

1. 按 UUID 查询 `s_mims_device`；
2. 读取设备 IP、账号、密码、厂家、通道、NVR配置和 `vmsUrl`；
3. 调用设备绑定的：

```http
POST http://{vmsUrl}/vms/video
X-Subject-Saas: webMims
```

当前 Gin 唯一实现的是播放分支：

```text
cmd 必须等于 play
```

相关代码：

```text
internal/video/model.go
internal/video/logic.go
internal/video/vms_client.go
internal/video/handler.go
```

### 4.3 VMS 调用 Live

复现 VMS 生成 RTSP 地址并启动 FFmpeg：

```text
摄像机 RTSP -> FFmpeg -> RTMP :11000 -> Live
```

VMS 同时轮询 Live：

```http
GET http://{WSL地址}:11003/stat/livestat
```

只有对应 publisher 出现后，VMS 才向 Gin 返回：

```json
{
  "url": "rtmp://...:11000/live/流名",
  "httpFlv": "https://127.0.0.1:29088/live/流名.flv",
  "hls": "https://127.0.0.1:29088/live/流名.m3u8"
}
```

### 4.4 浏览器实际使用 Live 的哪个输出

Gin 将 VMS 的 `url` 映射为前端字段 `rtmp`。当前页面实际读取：

```text
httpFlv
```

并交给：

```javascript
mpegts.createPlayer({ type: 'flv', url: httpFlv })
```

所以当前页面实际链路为：

```text
Vue /webMims/video
  -> Gin 8092
  -> VMS /vms/video 16634
  -> FFmpeg RTSP拉流并RTMP推流
  -> Live RTMP 11000
  -> Live HTTP-FLV 11001
  -> Nginx HTTPS 29088
  -> Vue mpegts.js
```

HLS地址虽然返回，但当前主页面没有使用 `hls` 字段播放。RTMP地址也没有直接交给浏览器播放。

## 5. 当前“一键停止”和 VMS DELETE 的真实调用情况

前端类型中虽然声明了：

```typescript
cmd?: 'stop' | 'play'
```

但当前 Vue 业务代码没有找到任何实际发送：

```json
{"cmd":"stop"}
```

`twoScreen` 的“一键停止”目前只是把 `/webMims/screen/videoList` 保存为空并重新初始化窗口配置，没有调用 VMS 停流接口。

当前 Gin `/webMims/video` 又明确只接受 `cmd=play`，也没有实现 DELETE 或停止分支。复现 VMS虽然已经有：

```http
DELETE /vms/video
```

但当前 Vue -> Gin 链路不会调用它。

因此当前实际行为是：

```text
一键停止
  -> 清空页面窗口配置
  -> 销毁浏览器播放器
  -X-> 没有通知 Gin/VMS 停止 FFmpeg
```

后果是 VMS 流可能继续运行，直到进程异常退出、服务重启或被其他方式停止。这个问题与 GB28181 无关，是当前普通 RTSP 视频生命周期缺口。

## 6. `twoScreen` 和组态页面中的 VDM 使用关系

### 6.1 使用页面

VDM语音功能明确出现在：

1. `/#/twoScreen` 的 PTZ/语音区域；
2. `/#/screen` 动态组态的 `Camera` 组件；
3. `/#/screen` 动态组态的 `MonitorPlayer` 组件；
4. `/#/main/systemSet` 的音频配置页面。

### 6.2 `/vdm/playvoice`

调用方式：

```http
POST /vdm/playvoice
```

前端使用三种 `method`：

| method | 页面动作 | 后续数据通道 |
|---|---|---|
| `talk` | 单台摄像机语音对讲 | VDM `/ws` 双向PCM |
| `broadcast` | 多设备实时广播 | VDM `/ws` 浏览器向设备发送PCM |
| `filecast` | 多设备播放已上传PCM文件 | VDM服务器读取文件后发送设备 |

页面会把所选设备的以下字段直接交给 VDM：

```json
{
  "ip": "设备IP",
  "port": 80,
  "username": "设备账号",
  "password": "设备密码",
  "manufactor": "厂家",
  "chn": 1
}
```

海康设备进入 VDM 后使用配置的 SDK端口8000，不使用视频 RTSP 554。该链路不经过 Gin、VMS或Live。

### 6.3 VDM `/ws`

HTTP `/vdm/playvoice` 成功后，前端再建立二进制 WebSocket：

```text
开发：ws://127.0.0.1:16662/ws
生产：ws(s)://当前站点/voice/ws
```

该 WebSocket 发送和接收的是 PCM二进制数据，不是 JSON，也不是视频FLV。

### 6.4 `/vdm/voicefile`

当前使用页面：

- 系统设置 -> 音频配置：GET/POST/DELETE文件；
- `twoScreen`和组态 PTZ：GET列表用于文件广播选择；
- 文件广播：`POST /vdm/playvoice`携带 `method=filecast`和 `fileName`。

开发环境 `/vdm`代理直接指向独立VDM 16662，因此页面实际使用的是独立VDM文件目录。

主 Gin也注册了 `/vdm/voicefile`，但在当前 Vue开发代理下不会收到这些请求。这是两套文件目录并存的风险，不能同时写入后假设数据自动同步。

## 7. VDM完整接口与当前页面使用情况

| VDM接口 | 当前页面是否使用 | 使用页面/调用方 | 当前状态 |
|---|---:|---|---|
| `GET /vdm/voicefile` | 是 | 系统设置、twoScreen、组态PTZ | 真实文件列表 |
| `POST /vdm/voicefile` | 是 | 系统设置音频上传 | 真实文件保存 |
| `DELETE /vdm/voicefile` | 是 | 系统设置音频删除 | 真实文件删除 |
| `POST /vdm/playvoice` | 是 | twoScreen、组态Camera/MonitorPlayer | 海康对讲、广播、文件广播 |
| `GET /ws` | 是 | twoScreen和组态PTZ | 语音PCM二进制通道 |
| `POST /vdm/playback` | 否 | 当前Vue没有调用 | 代码存在，历史录像真机闭环尚未完成 |
| `POST /vdm/extraction` | 否 | 当前Vue没有调用 | 占位，不是真实特征提取 |
| `GET /vdm/sample` | 否 | 当前Vue没有调用 | 固定空结果 |
| `POST /vdm/match` | 否 | 当前Vue没有调用 | 固定空结果 |
| `POST /vdm/matches` | 否 | 当前Vue没有调用 | 固定空结果 |
| `/vdm/debug/*` | 否 | 当前Vue没有调用 | 调试能力 |

结论：当前页面真正依赖 VDM 的只有语音文件、`playvoice` 和 PCM `/ws`。历史回放和特征识别接口不是当前页面功能的调用链。

## 8. 普通业务 WebSocket `/ws` 与媒体服务的关系

当前前端还有另一条普通 WebSocket：

```text
开发：ws://当前主机:8092/ws
生产：ws(s)://当前站点/ws
```

它接收 JSON文本事件，主要包括：

- `wst=border`等报警事件；
- `wst=machinePosition`位置事件。

明确使用它的页面：

- `/oneScreen`：位置切换和报警刷新；
- `/threeScreen`：根据 `trace1~4DeviceUuid`切换视频；
- `/fourScreen`：根据 `chute1~4DeviceUuid`切换视频；
- `/fiveScreen`：前后护帮、跟机切换及报警刷新；
- 组态 `MonitorPlayer`：报警模式和跟机模式；
- 组态 `Camera`：接收事件并更新状态。

这条 `/ws`由 Gin 8092提供，不是 VMS `/ws`，也不是VDM PCM `/ws`，更不是 Live视频流。

普通业务WS只负责通知页面“应该播放哪台设备”或“有新报警”，页面收到设备UUID后仍会调用 `/webMims/video`，再进入VMS和Live。

## 9. 设备管理和AI规则页面实际调用了什么

### 9.1 设备管理

页面：

```text
/#/main/deviceManage
```

设备表单使用：

```http
GET/POST/PUT/DELETE /webMims/device
GET /webMims/vms?analysisType={n}
```

`GET /webMims/vms`只返回可选择的 VMS/IMS节点地址，不会检测算法能力，也不会启动VMS任务。

当前前端 `protocolTypes`只有：

```text
onvif
```

当前 Gin设备CRUD也只允许 `protocolType=onvif`。因此当前设备管理页面不能创建或编辑 `protocolType=gb28181`的设备。

这意味着即使现在实现 `/vms/gbs/video`，当前页面也没有设备协议入口把国标设备配置传入该接口。

### 9.2 行为规则 CRUD

页面使用：

```http
GET    /webMims/behaviorJob
POST   /webMims/behaviorJob
PUT    /webMims/behaviorJob
DELETE /webMims/behaviorJob
GET    /webMims/algorithm
POST   /webMims/photo
```

用途：

- 保存任务名称、算法类型、执行星期和时段；
- 保存ROI区域；
- 保存违规阈值、确认时间、重复间隔、灵敏度和启停状态；
- `/webMims/photo`抓取摄像机底图供页面绘制ROI。

当前 Gin `behaviorjob.Logic`只校验并写数据库，不包含 HTTP VMS客户端，也不调用：

```text
POST /vms/analysis
DELETE /vms/analysis
```

所以页面显示“规则保存成功”只代表数据库保存成功，不代表AI任务已经创建、更新或停止。

### 9.3 `/webMims/photo`不是 `/vms/gbs/photo`

当前 `/webMims/photo`：

```text
Gin -> ONVIF Snapshot URI -> 摄像机HTTP抓图 -> /webMims/photos/cap/*
```

它用于规则绘制底图，不执行算法，也不调用GB28181接口。

旧 WebMims 中也存在 `PhotoHandler`、`PostPhoto`、`GetOnvifSnapshotUri`、`ImsPhotoTest`证据，但没有证据表明当前规则底图调用 `/vms/gbs/photo`。

## 10. 报警页面与VMS检测接口的关系

报警页面使用：

```http
GET /webMims/taskData
```

单条数据依赖：

```text
uuid、jobId、jobType、createTime、deviceName、detBox、content、md5
```

页面通过：

```text
BASE_URL + md5
```

读取报警图片，并根据 `detBox`绘制检测框。

当前报警页面没有调用：

```http
GET /vms/detection?id={deviceUuid}
```

因此 `/vms/detection`不是当前Vue报警列表的直接数据源。若后续恢复它，还需要一个后端任务把检测结果转换并写入WebMims报警表，或者由AI主动调用WebMims报警接收接口。

当前复现项目中这条“AI结果 -> 报警表 -> 普通WS -> 页面”的完整真实闭环仍未完成。

## 11. 旧 WebMims 实际调用 VMS 的证据

旧 `webMims_main` 二进制确认存在：

- `controllers.VideoHandler`；
- `models.PostVideo`；
- `models.vmsVideoControl`；
- `clients.PostOnvifVmsVideo`；
- `clients.DeleteOnvifVmsVideo`；
- `models.StartVmsAnalysisVideo`；
- `models.StopVmsAnalysisVideo`；
- `models.caclAnalysisVideoUuidByPosition`；
- `models.caclAllAnalysisVideoUuidByOne`；
- `models.GetCurrentAnalysisDevice`。

旧 WebMims 配置还有：

```text
videoVms=127.0.0.1:6633,...
photoIms=127.0.0.1:6622,...
liveUrl=127.0.0.1:10003,...
```

但对旧 WebMims 二进制提取对外路径后，能够明确找到的 VMS路径只有：

```text
/vms/video
```

没有找到旧 WebMims 调用以下路径的二进制字符串证据：

```text
/vms/gbs/video
/vms/gbs/photo
/vms/detection
/vms/analysis
```

所以目前只能确认：

1. 旧 WebMims 普通点播会调用 VMS `/vms/video`；
2. 旧 WebMims 会执行分析视频的启停调度；
3. 旧 WebMims的分析启停究竟调用 `/vms/video`的 `analysis`分支，还是动态构造 `/vms/analysis`，缺少完整旧源码和抓包，不能写死；
4. 从已找到的字符串看，更像是复用 `/vms/video`并携带 `analysis`字段，但这是推断，不是A级证据；
5. 当前文档中把“旧 WebMims必然调用 `/vms/analysis`”写成确定事实是不严谨的，后续应改为“复现方案选择使用 `/vms/analysis`作为AI主入口”。

## 12. 旧 VMS接口与当前页面/调用方对应关系

| 旧VMS接口/能力 | 当前Vue直接调用 | 当前Gin调用 | 旧WebMims调用证据 | 最可能调用方 | 审核结论 |
|---|---:|---:|---:|---|---|
| `POST /vms/video` | 否 | 是 | 是 | WebMims/Gin | 当前所有监控页面的普通视频主入口 |
| `DELETE /vms/video` | 否 | 否 | 有 `DeleteOnvifVmsVideo` | 旧WebMims | 当前页面停流链路缺失，应优先恢复 |
| `POST /vms/live` | 否 | 否 | 未找到当前调用 | 旧Swagger客户端 | 当前作为兼容入口，不是当前页面主链路 |
| `DELETE /vms/live` | 否 | 否 | 未找到当前调用 | 旧Swagger客户端 | 当前作为兼容入口 |
| `POST /vms/analysis` | 否 | 否 | 旧WebMims无明确路径字符串 | AI调度/WebMims | 当前复现接口只有进程外壳，调用方未接通 |
| `DELETE /vms/analysis` | 否 | 否 | 旧完整协议未确认 | AI调度/WebMims | 当前复现扩展，调用方未接通 |
| `GET /vms/status` | 否 | 否 | 当前新增 | 运维人员 | 只看会话，不是页面业务接口 |
| `GET /vms/detection` | 否 | 否 | 旧WebMims无明确调用路径 | 外部AI/诊断调用方 | 当前页面报警不直接依赖；调用方待确认 |
| `POST /vms/gbs/video` | 否 | 否 | 旧WebMims无调用证据 | 外部GB/SIP平台 | 当前页面、Gin均未接；不能直接列为页面缺口 |
| `DELETE /vms/gbs/video` | 否 | 否 | 旧WebMims无调用证据 | 外部GB/SIP平台 | 同上 |
| `POST /vms/gbs/photo` | 否 | 否 | 旧WebMims无调用证据 | 外部GB/SIP平台 | 不是当前 `/webMims/photo` |
| `/vms/photos/*` | 否 | 否 | 旧VMS有图片目录证据 | GBS/检测结果调用方 | 当前报警页面使用WebMims `md5`路径，不直接使用 |
| `/vms/view/image/*` | 否 | 否 | 旧VMS有URL字符串 | GBS/检测结果调用方 | 当前调用方未确认 |
| VMS `/ws` | 否 | 否 | 只有孤立字符串 | 未确认 | 不计为已确认接口 |

## 13. GB28181接口现在是否影响当前页面

### 13.1 当前页面直接影响：没有

当前 Vue：

- 没有 `/vms/gbs/video`调用；
- 没有 `/vms/gbs/photo`调用；
- 设备协议下拉只有 `onvif`；
- Gin设备CRUD也只允许 `onvif`；
- Gin `/webMims/video`始终组装海康/大华 RTSP直连参数；
- 当前已绑定设备通过 `/vms/video`点播。

所以当前 `twoScreen`、`oneScreen`、`threeScreen`、`fourScreen`、`fiveScreen`和组态Camera的普通播放，不依赖GB28181接口。

### 13.2 什么时候才会使用GB28181接口

至少满足以下任一场景才需要接入：

1. 现场摄像机只允许通过GB28181平台注册，不提供可访问RTSP；
2. 上级国标平台需要把设备媒体下发到本系统；
3. 设备数量和网络架构要求统一由SIP平台调度，而不是VMS直连每台摄像机；
4. AI输入必须来自国标平台而不是摄像机RTSP；
5. 抓图必须从GB28181视频会话取得。

### 13.3 当前缺少的调用方信息

开发GB28181前必须先找到：

- 谁调用 `POST /vms/gbs/video`；
- 谁负责设备注册和目录；
- 谁发送 SIP INVITE/BYE；
- 请求中如何传设备ID、通道ID、SSRC、编码和传输方式；
- VMS生成的SDP返回给谁；
- TCP/UDP、主动/被动模式；
- 端口和会话由谁超时释放。

旧 VMS配置没有平台ID、SIP域、注册密码、SIP端口和注册周期，因此不能确认旧VMS自己负责SIP注册。当前最可信边界是：外部GB/SIP平台负责信令，VMS负责媒体面的SDP、RTP端口、PS/RTP接收和转推。

## 14. Live完整接口与当前调用方

| Live端口/接口 | 当前调用方 | 页面是否直接调用 | 用途 |
|---|---|---:|---|
| RTMP `11000` | VMS启动的FFmpeg | 否 | 接收普通/分析视频推流 |
| HTTP-FLV `11001` | Nginx 29088 | 否 | Live原始FLV分发 |
| HLS `11002` | Nginx 29088 | 否 | m3u8和TS分发 |
| `GET /stat/livestat` `11003` | 当前VMS | 否 | VMS确认publisher真正上线 |
| `/control/push` `11003` | 当前没有业务调用方 | 否 | 将本地RTMP流转推远端 |
| `/control/pull` `11003` | 当前没有业务调用方 | 否 | 从远端RTMP拉流到本地 |
| Nginx `/live/*.flv` `29088` | Vue mpegts.js | 是，使用动态URL | 浏览器实际视频数据 |
| Nginx `/live/*.m3u8` `29088` | 当前页面未使用 | 否 | 备用HLS地址 |
| `/live/record`、`/control/record` | 当前没有 | 否 | 旧录像能力，复现Live未实现 |

LiveGo不是当前摄像机主动拉流程序。当前主链路由VMS/FFmpeg拉RTSP并推RTMP，Live只接收和分发。

## 15. 当前接口链路中已经确认的未完成项

### 15.1 会直接影响当前页面

| 缺口 | 影响页面 | 现象 |
|---|---|---|
| `/webMims/video`没有stop分支 | 所有视频页面 | 页面关闭后VMS可能继续推流 |
| 一键停止只清窗口配置 | `/twoScreen` | 不会调用 `DELETE /vms/video` |
| behaviorJob保存后不调用AI | 设备管理规则页面、报警页面 | 规则存在但无真实推理和报警 |
| 普通WS无真实AI报警来源 | 首页、one/fiveScreen、组态报警组件 | 只能推数据库已有变化，无法形成AI闭环 |
| VDM历史回放未真机闭环 | 当前页面暂未调用 | 将来增加历史录像页面前必须验收 |
| VDM文件目录存在两套 | 系统设置、twoScreen广播 | 部署路由不同可能看到不同文件列表 |

### 15.2 当前页面不调用，但属于旧系统能力缺口

| 缺口 | 当前页面是否依赖 | 开发前需要确认 |
|---|---:|---|
| `/vms/gbs/video` POST/DELETE | 否 | 外部GB/SIP调用方和完整Schema |
| `/vms/gbs/photo` | 否 | 国标抓图使用场景和响应URL |
| `/vms/detection` | 否 | 新AI是否仍采用轮询结果方式 |
| `/vms/photos/*`、`/vms/view/image/*` | 否 | 图片保存和访问归属 |
| Live录像控制 | 否 | 报警录像、手工录像还是历史录像用途 |
| VDM特征接口 | 否 | 是否需要人脸/目标特征库 |

## 16. 本次发现需要修正的既有表述

### 16.1 “旧WebMims调用 `/vms/analysis`”证据不足

旧WebMims确有 `StartVmsAnalysisVideo/StopVmsAnalysisVideo`，但二进制中明确找到的VMS路径只有 `/vms/video`。所以应区分：

- 旧系统确实有分析启停调度：已确认；
- 旧WebMims一定直接调用 `/vms/analysis`：未确认；
- 当前复现计划使用 `/vms/analysis`作为AI主入口：属于当前设计方案。

### 16.2 “VMS负责完整SIP注册”证据不足

旧VMS能确认SDP、RTP端口、PS/RTP和转推，但缺少SIP平台注册参数。应把职责写为：

```text
外部GB/SIP平台：注册、目录、INVITE/BYE
VMS媒体层：SDP媒体参数、RTP端口、PS/RTP接收、解复用、转推
```

最终仍需旧调用方或现场国标平台确认。

### 16.3 `/webMims/photo`和 `/vms/gbs/photo`不是同一个功能

- `/webMims/photo`：当前页面绘制ROI使用的ONVIF底图；
- `/vms/gbs/photo`：旧VMS从GB28181媒体会话抓图；
- 报警图片：由AI结果落入WebMims报警图片路径。

三类图片不能合并描述。

## 17. 审核后建议的开发优先级

### 第一优先：当前页面已经调用或应释放资源的链路

1. 为 `/webMims/video`恢复真实停止语义；
2. Gin调用 `DELETE /vms/video`；
3. `twoScreen`关闭单路和一键停止时完成VMS资源释放；
4. 验证多个页面重复观看同一路流时的引用计数，避免一个页面关闭导致其他页面断流；
5. 保留前端现有响应格式。

这一步如果坚持完全不修改前端，需要Gin根据现有页面请求和连接生命周期设计后端释放策略；但当前页面没有发送stop，单靠后端无法准确知道“一键停止”的业务时刻，需要审核是否允许只补前端现有API调用而不改变页面格式。

### 第二优先：当前规则页面已经存在但AI没有运行

1. 明确旧WebMims分析启停协议；
2. 确认继续使用 `/vms/analysis`作为复现主接口；
3. behaviorJob创建、修改、禁用、删除时编排VMS/AI任务；
4. 把ROI、时段、阈值、确认时间、重复间隔和灵敏度传给AI；
5. AI结果写入报警表并通过普通 `/ws`推送；
6. 报警页面读取真实图片和检测框。

### 第三优先：确认现场确实有GB28181后再开发

1. 获取外部GB/SIP平台和设备清单；
2. 抓取一次旧 `/vms/gbs/video`真实请求和响应；
3. 确认SIP与VMS媒体面的职责；
4. 开发RTP端口池、SDP、PS/RTP、转封装和会话释放；
5. 再接GB抓图和AI解码联调。

当前没有页面、Gin或旧WebMims调用GBS接口的明确证据，不建议在调用方和Schema未知时凭二进制字段直接实现假接口。

## 18. 本次核对的关键文件和附件

### 当前前端

```text
webconfigurationproject-main/vue.config.js
webconfigurationproject-main/src/api/video/video.ts
webconfigurationproject-main/src/components/player/src/player.vue
webconfigurationproject-main/src/views/two-screen/two-screen.vue
webconfigurationproject-main/src/views/two-screen/cpns/player.vue
webconfigurationproject-main/src/views/two-screen/cpns/ptz.vue
webconfigurationproject-main/src/views/one-screen/
webconfigurationproject-main/src/views/three-screen/three-screen.vue
webconfigurationproject-main/src/views/four-screen/four-screen.vue
webconfigurationproject-main/src/views/five-screen/
webconfigurationproject-main/src/plugins/base/Camera/
webconfigurationproject-main/src/plugins/base/MonitorPlayer/
webconfigurationproject-main/src/utils/socket.ts
webconfigurationproject-main/src/utils/socket-intercom.ts
webconfigurationproject-main/src/views/main/device-manage/
webconfigurationproject-main/src/views/main/system-set/cpns/audio-config.vue
```

### 当前 Gin/WebMims

```text
internal/video/
internal/behaviorjob/
internal/vmsnode/
internal/router/router.go
internal/realtime/
```

### 当前独立服务

```text
vms-server/internal/server/router.go
vms-server/internal/live/
vdm-server/internal/server/server.go
vdm-server/internal/voice/
vdm-server/internal/playback/
vdm-server/internal/ws/
live-server/internal/media/server.go
live-server/internal/manage/server.go
live-server/deploy/server.parallel.conf
live-server/deploy/nginx-parallel.conf
```

### 旧包

```text
D:/App/WeixinData/xwechat_files/wxid_g1qhupvwir2v12_0752/msg/file/2026-08/webMims_server_Upgrade.tar.gz
D:/App/WeixinData/xwechat_files/wxid_g1qhupvwir2v12_0752/msg/file/2026-08/vms_server_Upgrade.tar.gz
```

## 19. 最终结论

1. 当前所有监控页面的视频播放都通过 `/webMims/video -> /vms/video -> RTMP Live -> HTTP-FLV`，没有页面直接调用VMS。
2. 当前页面没有调用 `/vms/gbs/video`、`/vms/gbs/photo`或 `/vms/detection`。
3. 旧WebMims能够确认的VMS对外路径只有 `/vms/video`；GBS接口调用方更可能是外部GB/SIP平台，当前尚未找到。
4. 当前页面不能配置GB28181设备，因为前端和Gin设备CRUD只允许 `protocolType=onvif`。
5. 当前最直接的视频缺口不是GB28181，而是页面停止播放没有进入 `DELETE /vms/video`，VMS资源可能不释放。
6. 当前规则页面已经能保存behaviorJob，但没有调用VMS/AI；这是现有页面“看得到配置但没有真实识别”的核心原因。
7. VDM当前页面实际使用的是语音文件、`playvoice`和PCM `/ws`；历史回放和特征接口没有当前页面调用。
8. Live当前只负责RTMP接收、HTTP-FLV/HLS分发和publisher状态；`control/push/pull`及录像能力没有当前业务调用方。
9. 开发GB28181前必须先取得外部调用方和真实Schema，否则只能做出无调用方、无法验收的接口壳。

