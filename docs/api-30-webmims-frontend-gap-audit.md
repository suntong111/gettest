# API 30：旧 WebMims、当前 Gin、接口文档与前端缺口审计

审计日期：2026-08-27（Asia/Shanghai）

## 1. 结论

当前 Gin 已注册 92 条路由（含 `/health`），已有文档覆盖登录、设备、用户角色、区域、报警查询、标题、分屏、窗口配置、系统设置、日志、组态文件、定位、PTZ、预置位、辅助控制、视频点播、行为规则、首页、普通 WebSocket、组态图片、传感器读取和电池配置等模块。

按“当前前端确实会调用”为准，路径已经全部注册；但电池实时状态和维护放电因缺少协议与现场授权规则仅返回 HTTP 501，不能算真实硬件功能完成。传感器两条接口已经读取现有表，但当前 3 条记录是模拟/未验证数据，尚无真实采集器。

其中 `/vdm/playvoice` 和语音二进制 WebSocket 属于独立 `vdm-server`，不应重新写进 Gin；`/bss/right` 只在前端 API 文件中定义但当前没有调用方，也不计入本轮必须开发清单。

## 2. 审计依据和边界

### 2.1 旧升级包

审计文件：

```text
D:/App/WeixinData/xwechat_files/wxid_g1qhupvwir2v12_0752/msg/file/2026-08/webMims_server_Upgrade.tar.gz
```

只做了离线解包和静态检查，没有执行包内 `install.sh`、服务脚本或二进制。包内脚本属于制品自身说明，不是本次操作指令。

内层主要证据：

- `webMims_server/bin/webMims_main`：Linux amd64、已 stripped 的 Go 二进制；
- `conf/server.conf`：原服务监听 8092；
- `conf/server.sql`：包含 `s_mss_behavior_job`、`s_mss_task_data` 两张初始化表；
- 二进制保留了原源码文件名，包括 `behavior/device/login/place/position/screen/task/user/video/zutai` Controller、`router.go` 和对应 Model；
- 二进制字符串中可以确认旧路由路径是否存在，但无法仅凭 stripped 字符串对所有路径恢复完整 HTTP 方法和参数。

包内 `conf/server.json` 和 `conf/view/debug/server.json` 的标题是 `ADU RESTful API`、`basePath=/ems/`，内容是 group、phone、dispatch 等 ADU 接口，不是 WebMims 的完整 Swagger。因此本审计没有把这些 ADU 路径误算成 WebMims 待开发接口。

### 2.2 当前 Gin

实际路由以 `internal/router/router.go` 为准，而不是只看 Markdown 中的“已完成”文字。本轮新增路由均已注册；其中两条电池硬件路由用 501 明确表示协议未接入，没有伪造 200。

### 2.3 当前前端

以 `webconfigurationproject-main/src/api`、页面组件及插件组件中的真实调用为准。仅定义但未被任何组件引用的 API，单列为低优先级候选，不冒充当前页面阻塞项。

### 2.4 当前 docs

检查范围现已更新到 `docs/api-32`。现有文档中：

- `api-17` 已明确记录 `/webMims/behaviorJob`、`POST /webMims/photo`、`/webMims/battery*` 缺失；
- `api-26` 实测记录 `GET /webMims/behaviorJobDevice` 返回 404；
- 首页统计见 API32；普通 `/ws`、组态图片、传感器和电池扩展见 API34；
- `api-06` 的 `chartShows/todayAlarmLevel/bigDataAnalysis` 已实现，但不能代替当前首页调用的 `todayDataByJobType/last7DaysCount`，URL 和响应字段均不同；
- `api-15` 的 `machinePosition` 已实现，但不能代替 `machineStatusRecord`。
- `api-31` 已完成行为规则和真实 ONVIF 抓图链路；
- `api-32` 已完成首页统计、最后报警视频和机器状态记录读取接口。

## 3. 当前已开发功能概览

| 功能域 | 当前 Gin 状态 |
| --- | --- |
| 登录 | `GET /webMims/login` 已实现 |
| 设备与 VMS 节点 | 设备 GET/POST/PUT/DELETE、`GET /webMims/vms` 已实现 |
| PTZ/预置位/辅助控制 | `/ptz`、GET/POST `/preset`、`/auxiliary` 已实现 |
| 视频点播 | `POST /webMims/video` 已对接独立 VMS |
| 用户、角色、权限 | user/role CRUD、right 查询已实现并有 RBAC |
| 区域 | place CRUD 已实现 |
| 报警管理页 | taskData 查询、处理、导出及三组统计接口已实现 |
| 大屏配置 | title、videoSplit、userSplit、screen/video CRUD、videoList 已实现 |
| 系统设置 | 机头机尾、定位开关、企业信息、位置配置、备用 IP、Excel 上传、说明文件已实现 |
| 广播文件 | `/vdm/voicefile` Gin 兼容 CRUD 已实现；独立 VDM 也有真实实现 |
| 日志 | syslog 查询和导出已实现 |
| 组态文件 | screenConfigFile GET/POST 已实现 |
| 采煤机当前位置 | `GET /webMims/position/machinePosition` 已实现 |
| 语音对讲 | 独立 `vdm-server` 实现，不属于 Gin 缺口 |
| 行为规则与抓图 | behaviorJob CRUD、behaviorJobDevice、真实 ONVIF photo 已实现；现场抓图仍依赖 Gin 主机到摄像机 ONVIF 网络 |
| 首页可见数据 | 7个统计、最后报警视频和机器状态记录接口已实现；空数据和上游生产者缺口见 API 32 |

## 4. 旧 WebMims 二进制能够确认的功能

旧二进制中能确认以下与当前前端相关的路径字符串：

```text
/webMims/behaviorJob
/webMims/behaviorJobDevice
/webMims/photo
/webMims/taskData/todayDataByJobType
/webMims/taskData/last7DaysCount
/webMims/device/count
/webMims/position/machineStatusRecord
/webMims/screen/lastAlarmVideo
/webMims/upload
/ws
```

这说明分析规则、旧首页统计、最后报警视频、状态记录、组态图片和普通实时消息在旧 WebMims 中确实存在，不是根据页面名称猜出来的接口。

以下路径由当前前端调用，但在本次旧升级包二进制中未找到：

```text
/webMims/deviceClass
/webMims/device/placeDevCount
/webMims/detectorList
/webMims/detector
/webMims/battery
/webMims/battery/status
/webMims/battery/fangDian
```

它们可能来自比该升级包更新的 WebMims/硬件扩展版本。开发时必须以前端契约和实际数据库/硬件资料为准，不能假设这个旧包可以提供完整实现依据。

## 5. 当前前端实际调用接口状态

### 5.1 分析规则与抓图（已于 API 31 完成）

| 方法与路径 | 前端用途 | 旧包证据 | 当前缺口 |
| --- | --- | --- | --- |
| `GET /webMims/behaviorJob` | 设备管理读取规则 | 路径存在 | 已实现，读取真实规则表 |
| `POST /webMims/behaviorJob` | 新增分析规则 | 路径存在 | 已实现，事务校验设备和重复规则 |
| `PUT /webMims/behaviorJob` | 修改规则 | 路径存在 | 已实现完整字段更新 |
| `DELETE /webMims/behaviorJob` | 删除规则 | 路径存在 | 已实现；当前 Gin 没有算法任务运行器需要释放 |
| `GET /webMims/behaviorJobDevice` | 一屏、二屏、五屏绘制检测区域 | 路径存在 | 已实现并用真实旧规则联调 200 |
| `POST /webMims/photo` | 配置规则前获取摄像机抓拍图 | 路径存在，旧包有 IMS/ONVIF Client | 已实现 ONVIF Snapshot；现场成功仍差 Gin 到相机 80 端口网络 |

前端要求：

- 规则列表返回 `{jobInfoList:[...]}`；
- `areaCoordinate` 是形如 `{"region":[]}` 的 JSON 字符串；
- 规则字段至少包括 `jobName/jobType/deviceUuid/execWeek/execTime/illegalThreshold/illegalConfirm/repeatTime/sensitivity/enable`；
- 抓图返回 `{url:"可访问的图片路径"}`；
- `behaviorJobDevice?id={deviceUuid}` 供播放器读取同一设备的规则框。

数据情况：当前 Gin 已补齐 `s_mims_behavior_job` 的完整 CRUD Logic；本地原有 3 条旧任务的 `jobType` 等业务字段仍为空。本次只在读取时转换 NULL，未把算法字典的 9 条名称伪造成任务。

具体代码、真实数据、抓图安全限制和联调结果见 `docs/api-31-behavior-job-photo.md`。本批没有修改或补造现有 3 条空任务。

### 5.2 普通业务 WebSocket（已于 API34 完成后端）

| 方法与路径 | 前端用途 | 旧包证据 | 当前缺口 |
| --- | --- | --- | --- |
| `GET /ws`（WebSocket Upgrade） | 报警、采煤机位置和页面自动切换 | 路径、`ws_model.go`、`border`、`machinePosition` 字符串存在 | 已实现，报警来自新写入报警表，定位来自既有定位 Logic 的真实变化 |

它不是 VDM 的 PCM WebSocket。当前普通 Socket 会对每一帧执行 `JSON.parse`，至少消费：

```json
{"wst":"border","data":{"deviceUuid":"..."}}
{"wst":"machinePosition","data":{"machinePosition":1,"direction":1,"machineStatus":"normal"}}
```

`internal/realtime` 已实现独立连接中心、启动游标、慢客户端有界队列和两类真实事件源，没有把 VDM PCM 转入普通 Socket。开发前端仍写死 `ws://192.168.1.186:81/ws`，部署层还需确认 81 端口反向代理到 Gin 8092，详见 API34。

### 5.3 首页统计（已于 API 32 完成）

| 方法与路径 | 前端消费字段 | 旧包证据 | 当前缺口 |
| --- | --- | --- | --- |
| `GET /webMims/taskData/todayDataByJobType` | `{total,list:[{jobType,count}]}` | 路径存在 | 已实现，聚合真实报警表 |
| `GET /webMims/taskData/last7DaysCount` | `{list:[{date,count}]}` | 路径存在 | 已实现，返回连续7日真实计数 |
| `GET /webMims/deviceClass` | `{list:[{name,code}]}` | 本旧包中无路径 | 已实现，从真实 `deviceType` 去重，不写死字典 |
| `GET /webMims/device/count` | `{totalCount,onlineCount,offlineCount}`，支持 `codeList` | 路径存在 | 已实现，按真实设备表状态聚合 |
| `GET /webMims/device/placeDevCount` | `{totalDevCount,keyPlaceDevCount,keyPlaceDevPercent,placeDevList}` | 本旧包中无路径 | 已实现，重点区域依据 `bss_place.keyPlace=1` |

这些接口已严格适配组态 `Statistic` 插件。设备类型来源确认是 `s_mims_device.deviceType`，数据库没有独立类型字典；重点区域来源确认是 `bss_place.keyPlace=1`。当前真假数据和实时状态限制见 `docs/api-32-homepage-visible-data.md`。

### 5.4 报警视频与采煤机状态记录（已于 API 32 完成）

| 方法与路径 | 前端消费字段 | 旧包证据 | 当前缺口 |
| --- | --- | --- | --- |
| `GET /webMims/screen/lastAlarmVideo` | `deviceUuid/deviceName/deviceIp` | 路径存在 | 已实现，读取专用最后报警视频表；当前空对象 |
| `GET /webMims/position/machineStatusRecord` | `{total,list:[{uuid,status,createTime}]}` | 路径存在 | 已实现真实分页查询；当前空列表 |

`lastAlarmVideo` 从现有 `s_mims_screen_last_alarm_video` 专用表关联真实设备，当前表为空时稳定返回 `{}`，没有固定相机或列表第一台回退。

`machineStatusRecord` 查询现有 `s_mims_position_machine_record`；当前表为空，因此返回 `total=0/list=[]`。真正产生记录仍依赖尚未接入的定位硬件监听模块。

### 5.5 组态图片上传（已于 API34 完成）

| 方法与路径 | 前端用途 | 旧包证据 | 当前缺口 |
| --- | --- | --- | --- |
| `POST /webMims/upload` | 组态编辑器上传传感器图标等图片 | 路径存在 | 已实现，并增加 `GET /webMims/photos/screen/:name` |

后端按前端 `uploadfile` 和 `res.data` 契约实现，限制 10MiB、校验真实文件头、随机命名并防止目录穿越。SVG 因可执行脚本风险明确返回 415，不把客户端白名单当安全依据。

### 5.6 传感器（API34 已完成数据库快照读取，真实采集仍缺协议）

| 方法与路径 | 前端消费字段 | 旧包证据 | 当前缺口 |
| --- | --- | --- | --- |
| `GET /webMims/detectorList` | `{list:[{uuid,name}]}` | 本旧包中无路径 | 已读取现有 `s_mims_detector` |
| `GET /webMims/detector?uuid=...` | `{uuid,name,status,value}` | 本旧包中无路径 | 已读取数据库快照；仍无实时采集器和协议 |

数据库再次核验确认该表存在，但当前 `111/112/113` 三条记录具有连续演示编号、错误 Unicode 名称且没有更新时间，判定为模拟/未验证数据。接口没有再制造随机数，真假明细见 API34。

### 5.7 蓄电池（API34 已完成配置 CRUD，状态与放电仍缺协议）

| 方法与路径 | 前端用途 | 旧包证据 | 当前缺口 |
| --- | --- | --- | --- |
| `GET /webMims/battery/status` | 按 `deviceUuid` 查询实时状态 | 本旧包中无路径 | 路由已注册但返回 501；无状态采集器 |
| `GET /webMims/battery` | 按 `deviceIp` 查询配置 | 本旧包中无路径 | 已读取现有空配置表 |
| `POST /webMims/battery` | 保存电池 IP/端口/编号/类型/速率/维护周期 | 本旧包中无路径 | 已实现校验和事务 upsert |
| `DELETE /webMims/battery` | 按 `id` 清除配置 | 本旧包中无路径 | 已实现，只删除配置 |
| `POST /webMims/battery/fangDian` | 发送维护放电命令 | 本旧包中无路径 | 路由已注册但安全返回 501；无协议和授权规则 |

实时状态页面使用字段：`batteryIp/status/batteryPort/deviceName/batteryId/dianLiang/batteryType/dianYa/batteryBps/dianLiu/outV1/outV2/dischargeTime`。

维护放电是有物理影响的写操作，不能只为了消除 404 模拟成功。API34 已将缺协议响应固定为 501；取得控制器协议、超时/重试、设备确认、并发互斥、操作审计和现场授权规则后才能改为真实执行。

## 6. 前端存在但当前不列入必须开发的候选

| 路径 | 原因 |
| --- | --- |
| `GET /bss/right?page=1&pageSize=100` | `allRightsRequest` 有定义，但当前源码没有调用方；而且属于 BSS 命名空间，不应未经确认塞进 WebMims Gin |
| `GET /webMims/manualFile` | API 文件中的函数被注释，但页面组件直接拼 URL 下载；Gin 已实现，不缺路由，只缺正式说明文件 |
| `/vdm/playvoice`、语音 `/ws` | 已由独立 VDM 承担；不能与普通 JSON `/ws` 混用 |
| `DELETE /webMims/video` | 当前 Vue 没有调用；docs 已建议以后确认停止时机和参数，再对接 VMS `DELETE /vms/video` |

## 7. 旧包存在、当前前端未调用的兼容候选

旧二进制还包含以下路径字符串，但当前前端没有实际调用：

```text
/webMims/debug
/webMims/user/info
/webMims/user/pwd
/webMims/osd
/webMims/position/currentAnalysisDevice
/webMims/position/uploadDevicePosition
/webMims/position/uploadPositionRelation
/webMims/position/uploadPositionAnalysis
```

当前前端的三个位置上传地址是 `/mims/position/upload*`，Gin 已按当前前端实现。是否额外增加旧 `/webMims/position/upload*` 别名，应等真实外部调用方确认；不要仅因二进制里有路径就扩大公开 API。

旧包还包含 `/webMims/photos/alarm`、`photos/cap`、`photos/screen` 等文件目录字符串。这些更像静态文件目录，不能仅凭字符串认定为独立 REST 接口。

## 8. 推荐开发批次

### 批次 1：分析规则与抓图（已完成）

1. `behaviorJob` GET/POST/PUT/DELETE 已完成；
2. `behaviorJobDevice` GET 已完成；
3. `photo` POST 和抓图文件 GET 已完成；
4. 独立完成文档为 `api-31-behavior-job-photo.md`。

现场遗留项只有 Gin 运行主机到 `.120:554/80` 的 ONVIF 网络可达性及相机 ONVIF 开启状态，不再是 Gin 路由或响应格式缺失。

### 批次 2：首页可见数据（已完成）

1. `todayDataByJobType`；
2. `last7DaysCount`；
3. `device/count`；
4. `deviceClass`；
5. `device/placeDevCount`；
6. `lastAlarmVideo`；
7. `machineStatusRecord`。

以上7个接口已完成，独立记录为 `docs/api-32-homepage-visible-data.md`。设备类型使用真实 `deviceType` 去重，重点区域规则已确认使用 `keyPlace=1`。

### 批次 3：普通 JSON WebSocket（后端已完成）

`/ws` 连接管理及报警、定位两个真实事件源已完成。旧前端不能携带 token，因此当前使用同源/回环/私网 Origin 限制；生产网关鉴权和 81 端口转发仍需部署确认。

### 批次 4：组态图片（已完成）

安全上传、受控目录和 `/webMims/photos/screen/:name` 静态读取已实现并完成 POST/GET 联调。

### 批次 5：外部硬件扩展（部分完成）

1. 传感器清单及数据库快照读取已完成，真实采集未完成；
2. 电池配置 CRUD 已完成，状态采集和维护放电未完成。

剩余硬件部分必须在获得协议和真实设备后开发。当前状态与放电明确返回 501，没有假成功。

## 9. 开发完成判定

每个批次应同时满足：

- 路由真实注册，不以 Markdown 的“已完成”代替代码；
- 请求方法、参数和响应外层严格匹配现有前端；
- 独立 Model、Repository、Logic、Handler，方法有中文注释和 Gin Swagger 注释；
- 读取真实数据库或硬件数据，没有数据时返回明确空结果，不写死演示数据；
- 写接口具备 RBAC、参数校验、事务、zap 审计和敏感字段保护；
- 单元测试覆盖成功、参数错误、无权限、数据缺失和冲突；
- 经 `localhost` 前端页面联调，浏览器 Network 不再出现对应 404；
- 新增对应 `docs/api-xx-*.md`，记录数据来源、缺失数据和硬件后续接法。

## 10. 最终数量汇总

| 分类 | 数量 |
| --- | ---: |
| 当前 Gin 路由（含 health） | 92 |
| 当前前端明确调用但 Gin 未注册的 HTTP 接口 | 0 |
| 当前前端依赖但 Gin 未注册的普通 WebSocket | 0 |
| 已注册但因硬件协议返回 501 的接口 | 2 |
| 前端仅定义未使用的 `/bss/right` | 1（不计入必须开发） |
| 旧包路径存在但当前前端未调用的兼容候选 | 8 |

下一项优先确认 `192.168.1.186:81/ws` 到 Gin 8092 的部署转发；随后取得传感器和电池协议，替换模拟传感器记录、补实时采集，并在现场授权规则明确后实现维护放电。
