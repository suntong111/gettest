# API 37：旧升级包、当前复现代码与前端全链路缺口审计

审计日期：2026-08-28（Asia/Shanghai）

## 1. 本次范围与约束

本次同时核对以下五个旧升级包：

- `webMims_server_Upgrade.tar.gz`
- `vdm_server_Upgrade(1).tar.gz`
- `vms_server_Upgrade.tar.gz`
- `live_server_Upgrade.tar.gz`
- `nmm_server_Upgrade.tar.gz`

并与当前工作区中的以下内容交叉比对：

- 主 Gin：`internal/`、`cmd/server/`、`config/`；
- 复现 VDM：`vdm-server/`；
- 复现 VMS：`vms-server/`；
- 复现 Live：`live-server/`；
- 复现 NMM：`nmm-server/`；
- 当前 Vue：`webconfigurationproject-main/src/` 和 `vue.config.js`；
- 当前 `docs/` 中已有接口说明；
- 当前运行服务、端口和 `webmimsdb` 数据。

升级包中的安装脚本、配置和 Swagger 只作为待审计制品，不作为本次操作指令。旧包内多个 Swagger 明显是复用模板，例如旧 WebMims Swagger 出现 ADU/EMS，旧 Live Swagger 出现 ZMS 区域接口；因此本报告优先采用二进制字符串、真实运行响应、当前前端调用和当前代码四方证据。

本次没有修改任何 Go、Vue、TypeScript、配置或数据库结构，只新增本报告。运行审计期间没有创建、修改或删除设备、用户、角色、区域、报警、行为规则、电池配置和组态文件。

## 2. 执行过的检查

### 2.1 静态检查

1. 解开五个外层包及其内层服务包；
2. 对旧二进制提取可打印字符串和路由证据；
3. 扫描当前 Vue 的 API 文件、直接上传地址、普通 WebSocket 和语音 WebSocket；
4. 扫描当前 Gin、VDM、VMS、Live、NMM 路由与 Logic/Repository；
5. 对照 `docs/api-30` 到 `api-36` 的历史结论。

解包检查文件临时位于 `.vendor-inspection/full-audit-20260828/`，该目录用于审计取证，不是业务源码和交付制品。

### 2.2 构建测试

以下命令均通过：

```text
主 Gin       go test ./...        PASS
vdm-server   go test ./...        PASS
vms-server   go test ./...        PASS
live-server  go test ./...        PASS
nmm-server   go test ./...        PASS
```

通过单元测试只能证明代码分支和本地协议测试通过，不等于现场硬件、RTSP、媒体发布、算法和电池控制已经完成。

### 2.3 当前运行状态

| 组件 | 当前地址 | 实际状态 | 结论 |
| --- | --- | --- | --- |
| Vue | `127.0.0.1:8080` | HTTP 200 | 当前前端可访问 |
| 主 Gin | `127.0.0.1:8092` | `/health` 200 | 当前开发版在 Windows 运行 |
| 复现 VMS | `127.0.0.1:16634` | `/vms/status` 200，任务为空 | 服务在线，但本次视频点播失败 |
| 复现 VDM | `127.0.0.1:16662/16663` | systemd active | 海康语音服务在线 |
| 复现 Live | WSL `11000～11003` | systemd active；publisher/player 均为空 | 服务在线，无活动媒体流 |
| 复现 NMM | `127.0.0.1:16666` | `/health` 200 | 服务在线，但多数是旧占位语义 |
| 旧 WebMims | WSL `8092` | inactive | 与 Windows Gin 端口冲突，未同时启动 |
| 旧 VMS | WSL `6633` | active | 仍有部分数据库设备指向它 |
| 旧 VDM | WSL `6662/6663` | 进程在线 | 仅用于对照，不是前端当前目标 |
| 旧 Live | WSL `10000～10003` | active | 与复现 Live 并行 |
| 旧 NMM | WSL `6666` | active | 仅用于对照 |

当前 Vue 开发代理确认如下：

```text
/webMims/* -> http://127.0.0.1:8092
/vdm/*     -> http://127.0.0.1:16662
普通 JSON WS -> ws://当前 hostname:8092/ws
语音 PCM WS  -> ws://127.0.0.1:16662/ws（开发环境）
```

## 3. 总结论

当前并不是“接口全部完成”。更准确的结论是：

1. 当前 Vue 明确调用的 HTTP 路径基本都已经注册，不再存在大面积 404；
2. 用户、角色、权限、区域、设备、标题、分屏、日志、报警查询、行为规则等数据库 CRUD 骨架已经存在；
3. 视频、报警来源、定位来源、设备在线状态、传感器、电池和部分文件资源仍未形成真实生产闭环；
4. 当前数据库明确存在 10 条 mock 数据，并且接口会把 6 条模拟传感器直接返回给前端；
5. 电池实时状态和放电控制明确返回 501，没有冒充硬件成功，这一点是正确的；
6. VDM 海康对讲已有真机成功证据，但大华、自研板卡、NVR通道映射和历史录像成功回放仍不完整；
7. VMS/Live 代码不是假成功模式，但当前运行联调真实失败为 502，页面此刻不能稳定播放；
8. NMM 的 `playvoice/playback/sample/match` 仍是旧程序的空结果兼容，不应当作为真实功能使用；
9. 旧二进制中还存在若干当前复现版没有实现的接口，但其中一部分当前 Vue 不调用，应与“当前页面缺口”分开排期。

## 4. 当前前端接口逐组审计

说明：`完成`表示当前路由、返回格式和真实数据操作已核对；`部分完成`表示接口存在但缺生产者、文件、下游服务或硬件闭环；`未完成`表示明确 501、占位空结果或旧能力未复现。

### 4.1 登录、RBAC、用户与区域

| 接口 | 状态 | 本次结果 | 数据真实性 |
| --- | --- | --- | --- |
| `GET /webMims/login` | 完成 | admin 登录 200，返回 token/rightId | 查询真实用户、角色和权限表 |
| `GET/POST/PUT/DELETE /webMims/user` | 完成 | GET 200；写接口空参数均 400 | 真实 `bss_user` CRUD |
| `GET/POST/PUT/DELETE /webMims/role` | 完成 | GET 200；写接口空参数均 400 | 真实 `bss_role` CRUD |
| `GET /webMims/right` | 完成 | 200 | 真实 `bss_right` |
| `GET/POST/PUT/DELETE /webMims/place` | 完成 | GET 200；写接口空参数均 400 | 真实 `bss_place` CRUD |

注意：数据库中存在名称带“测试”的用户、角色和区域，它们没有 `dataSource` 标记。本报告只能判定为疑似开发测试数据，不能未经业务确认直接删除。

### 4.2 设备、VMS 节点与硬件控制

| 接口 | 状态 | 本次结果 | 还差什么 |
| --- | --- | --- | --- |
| `GET/POST/PUT/DELETE /webMims/device` | 完成 | GET 200，共 12 台；写接口空参数 400 | 设备状态刷新器未完成 |
| `GET /webMims/vms?analysisType=2` | 完成 | 200，返回 `127.0.0.1:16634` | 节点真实可用性未在列表接口检测 |
| `GET /webMims/vms?analysisType=3` | 部分完成 | 200，返回 3 个配置节点 | 没有确认 3 个 IMS 是否存在和可用 |
| `POST /webMims/ptz` | 部分完成 | 代码真实调用 ONVIF；历史真机成功过 | 当前 `haikang` 记录端口为 554，ONVIF 本次无法连接 |
| `GET /webMims/preset` | 部分完成 | 本次真机返回 502 | 同一 `port` 被 ONVIF/设备服务和 RTSP 混用 |
| `POST /webMims/preset` | 部分完成 | 参数校验存在；不重复执行现场转动 | 依赖 GET 预置位和 ONVIF 成功 |
| `POST /webMims/auxiliary` | 部分完成 | 真实调用 ONVIF Device 命令 | 已测海康型号拒绝该辅助命令，缺厂商能力映射 |
| `POST /webMims/photo` | 部分完成 | 代码真实抓取摄像机快照并落盘 | 依赖正确 ONVIF/HTTP 端口；本次未制造审计图片 |
| `GET /webMims/photos/cap/:name` | 完成骨架 | 安全随机文件名静态读取 | 当前没有可用抓图文件 |

当前 12 台设备中：

- 3 台的 `vmsUrl` 指向复现 VMS `127.0.0.1:16634`；
- 9 台仍指向旧 VMS `127.0.0.1:6633`；
- 指向 16634 的 3 台中有 1 台厂家为 `other`，当前 VMS 视频逻辑不会把它当海康或大华；
- 所以不能说 12 台都已经走复现 VMS。

### 4.3 视频播放：当前高优先级未闭环

`POST /webMims/video` 本次对两条海康记录均真实返回：

```text
HTTP 502
{"code":50201,"message":"vms failed to start video"}
```

复现 VMS 日志显示：

```text
codec process started
media publisher timeout
```

复现 Live `GET /stat/livestat` 同时显示：

```json
{"publishers":[],"players":[]}
```

因此当前不是前端格式问题，也不是后端伪造成功；失败点在 `VMS -> codec -> 复现 Live` 发布链路。VMS 进程在 WSL 网络调整前启动，WSL 重启后仍沿用旧的推流/状态目标是当前最可疑原因。应先用 `vms-server/deploy/start-with-reproduced-live.ps1` 重启 VMS，让脚本重新读取当前 WSL 地址，再检查 RTMP 11000 和状态 11003。若仍失败，需要让 VMS 保留一份脱敏后的 FFmpeg stderr；当前 runner 将 stdout/stderr 写入空设备，现场只能看到 publisher timeout，看不到 RTSP 或 RTMP 的根因。

另外，数据库单一 `port` 字段无法同时准确表达：

- ONVIF/HTTP 端口，常见为 80 或 443；
- RTSP 端口，常见为 554；
- 海康 SDK 端口，当前 VDM 配置为 8000。

VMS 已对海康拉流单独使用 554，VDM 已对海康 SDK 单独使用配置 8000；但主 Gin 的 PTZ、预置位、辅助命令和抓图仍直接使用数据库 `port`。后续多设备接入前，需要明确字段或厂家端口策略，不能要求每换一台相机手工改路由。

### 4.4 报警、统计与实时 WebSocket

| 接口 | 状态 | 本次结果 | 还差什么 |
| --- | --- | --- | --- |
| `GET/PUT /webMims/taskData` | 部分完成 | 查询 200、0 条；PUT 参数校验正常 | 缺算法/设备写入真实报警的生产者 |
| `GET /webMims/taskDataExport` | 完成 | 200，生成真实空结果 XLSX | 有报警后再做数据验收 |
| `GET /webMims/taskData/chartShows` | 完成查询 | 200，空数组 | 同上 |
| `GET /webMims/taskData/todayAlarmLevel` | 完成查询 | 200，全 0 | 同上 |
| `GET /webMims/taskData/bigDataAnalysis` | 部分完成 | 返回本地固定模板统计说明 | 不是大模型分析；未配置 AI 服务 |
| `GET /webMims/algorithm` | 完成 | 200，9 个数据库字典项 | 需与现场算法服务名称对表 |
| `GET /webMims/taskData/todayDataByJobType` | 完成查询 | 200，0 条 | 缺报警生产者 |
| `GET /webMims/taskData/last7DaysCount` | 完成查询 | 200，7 天均为 0 | 日期轴是派生结果，不是假报警 |
| `GET /ws` | 部分完成 | WebSocket 可升级为 Open，发送文本 JSON | 当前无报警/定位变化，无法产生页面事件 |

普通 `/ws` 只轮询 `s_mims_task_data` 新增记录和采煤机状态变化。当前报警表 0 条，定位只有一条 2025 年旧记录且没有采集器更新，所以连接成功后没有事件是符合当前数据状态的，但不能称为实时业务闭环。

本次客户端主动关闭时，服务端未完成标准 close handshake。浏览器通常仍能重连，但应补充 WebSocket 优雅关闭测试和实现检查。

### 4.5 行为规则

| 接口 | 状态 | 本次结果 | 数据真实性 |
| --- | --- | --- | --- |
| `GET/POST/PUT/DELETE /webMims/behaviorJob` | 完成 CRUD 骨架 | GET 200，共 3 条；写接口参数校验正常 | 3 条现存记录核心字段均为 NULL |
| `GET /webMims/behaviorJobDevice?id=...` | 完成查询 | 对 `173-2` 返回 200、空列表，不是 404 | 没有对应有效规则 |

当前 3 条行为规则只保存了 `uuid/deviceUuid`，`jobName/jobType/enable/阈值/灵敏度/区域` 均为空。它们没有 mock 标记，不能断言是谁创建的，但业务上属于不完整的旧骨架记录，不能作为“行为规则已经配置完成”的证据。

### 4.6 大屏、系统设置和文件

| 接口组 | 状态 | 本次结果 | 还差什么 |
| --- | --- | --- | --- |
| `/webMims/screen/title` CRUD | 完成 | GET 200，写接口参数校验正常 | 内容需业务验收 |
| `/webMims/screen/videoSplit` GET/POST | 完成 | GET 200 | 无缺口 |
| `/webMims/screen/userSplit` GET/POST | 完成 | admin 配置 200 | 无缺口 |
| `/webMims/screen/video` CRUD、`videoList` | 完成配置 CRUD | `twoScreen` 当前空；数据库全表 1 条 | 这只是窗口配置，不负责停止 VMS 流 |
| `/webMims/screen/headTailVideo` | 完成配置 | 200 | 引用设备当前是否在线未验证 |
| `/webMims/position/autoPositionSwitch` | 存在缺陷 | GET 200 | 空 `{}` 被接受并写零值，见第 8 节 |
| `/webMims/screen/companyInfo` | 完成接口、数据疑似模板 | 返回 `xx有限公司/XX省...` | 必须替换为现场真实企业资料 |
| `/webMims/position/devicePosition` | 部分完成 | 200，0 条 | 缺现场导入数据 |
| `/webMims/position/positionRelation` | 部分完成 | 200，0 条 | 缺现场导入数据 |
| `/webMims/position/positionAnalysis` | 部分完成 | 200，0 条 | 缺现场导入数据 |
| `/webMims/device/standbyIp` | 部分完成 | 200，0 条 | 缺现场备用 IP 清单 |
| 4 个 Excel 上传接口 | 完成导入骨架 | 无文件时 400 | 本次不制造导入数据；需用现场模板验收 |
| `GET/POST /webMims/screenConfigFile` | 部分完成 | 指定区域读取 404 | 数据库区域没有可用组态文件 |
| `POST /webMims/upload` | 完成安全上传骨架 | 无文件 400；SVG 仍禁止 | 没有上传真实素材 |
| `GET /webMims/photos/screen/:name` | 完成静态访问骨架 | 无文件时 404 | 依赖真实上传素材 |
| `GET /webMims/manualFile` | 未交付资源 | 404 | `data/manual` 缺 PDF/DOCX/DOC |
| `GET /webMims/screen/lastAlarmVideo` | 部分完成 | 返回 `{}` | 关联表 0 条且缺报警联动写入器 |
| `GET /webMims/position/machineStatusRecord` | 部分完成 | 200，0 条 | 缺定位状态变化写入器 |
| `GET /webMims/position/machinePosition` | 部分完成 | 返回 `outTime` | 仅有 2025 年旧定位记录，关联表为空 |

### 4.7 传感器和电池：明确含模拟数据/未实现硬件

当前数据库计数：

| 表 | 数量 | 明确 mock | 其他 |
| --- | ---: | ---: | ---: |
| `s_mims_detector` | 6 | 6 | 0 |
| `s_mims_battery` | 3 | 2 | 1 条 unknown、未验证 |
| `s_mims_battery_status` | 2 | 2 | 0 |
| `s_mims_battery_command` | 0 | 0 | 0 |

明确的 10 条模拟数据为：

- 传感器：`111`、`112`、`113`、`mock-detector-004`、`mock-detector-005`、`mock-detector-006`；
- 电池配置：`mock-battery-001`、`mock-battery-002`；
- 电池状态：`mock-battery-status-001`、`mock-battery-status-002`。

它们使用 `192.0.2.0/24` 保留测试网段且 `dataSource=mock`，标记本身是清楚的。但当前接口行为仍需注意：

| 接口 | 状态 | 本次结果 |
| --- | --- | --- |
| `GET /webMims/detectorList` | 模拟展示 | 直接返回 6 条模拟传感器 |
| `GET /webMims/detector?uuid=111` | 模拟展示 | 返回模拟温度 15.2 |
| `GET /webMims/battery?deviceIp=192.0.2.21` | 模拟展示 | 返回 mock 电池配置 |
| `GET /webMims/battery?deviceIp=192.168.1.119` | 未验证配置 | 返回一条来源 unknown 的“佐安”配置 |
| `GET /webMims/battery/status` | 未完成但安全 | HTTP 501：电池控制器协议尚未接入 |
| `POST /webMims/battery/fangDian` | 未完成但安全 | 有效请求也只写拒绝审计并返回 501，不发送硬件命令 |

结论：传感器页面现在展示的是假数据；电池状态和放电没有假装成功。上线前应清理或隔离这 10 条 mock，并在取得传感器/电池协议和真实设备清单后实现采集器。

### 4.8 日志和广播文件

| 接口 | 状态 | 本次结果 |
| --- | --- | --- |
| `GET /webMims/syslog` | 完成 | 200，查询真实审计日志 |
| `GET /webMims/syslogExport` | 完成 | 200，XLSX |
| Gin `GET/POST/DELETE /vdm/voicefile` | 部分完成 | 列表 200、当前 0 条；上传无文件 400 | Gin 和独立 VDM 各自有文件目录，需统一最终数据源 |

本次 HTTP 审计会正常增加 `sys_log` 访问记录；这些是真实审计轨迹，不是伪造业务数据。

## 5. VDM 复现完整度

### 5.1 已真实完成

- `/vdm/playvoice` 不再固定返回空 format；
- 海康设备统一使用 VDM 配置 `hikvisionSdkPort=8000`，没有把所有厂家端口写死成 8000；
- 2026-08-28 当前服务日志已有海康 `POST /vdm/playvoice` 和随后 `/ws` 会话记录；此前真机测试返回 `{"format":"g711a"}`，静音 PCM 发送和关闭释放完成；
- 前端发送的是 PCM 二进制帧，VDM WebSocket 不再把二进制 Blob 当 JSON 文本返回；
- 历史录像代码已接海康 SDK 回调并交给 FFmpeg 做 FLV 转封装，失败时不返回只有 FLV 头的假成功。

### 5.2 仍未完成或未验证

| 能力/接口 | 当前情况 |
| --- | --- |
| 大华语音、广播、回放 | Driver 明确返回 unsupported，未接大华 SDK |
| 自研板卡 | 没有厂商 Driver 和协议 |
| 海康 NVR 对讲通道 | 只有基础 channel 归一化，缺现场 NVR voice channel 对照 |
| `/vdm/playback` | 代码存在，但没有用一段确认存在的设备录像完成 URL、FLV 内容和释放的真机闭环 |
| `/vdm/extraction` | 传 `extract` 后固定返回 `{"data":[]}`，是占位空结果 |
| `/vdm/sample` | 固定 total=0/data=null，是占位空结果 |
| `/vdm/match` | 固定 total=0/index=null/score=null，是占位空结果 |
| `/vdm/matches` | 上传后固定空结果，是占位空结果 |
| 广播/filecast | 硬件会话代码存在，但当前语音文件列表为 0，未完成现场多设备广播验收 |

旧 VDM `POST /vdm/playback` 即使空请求也返回一个播放 URL；本次实测 URL 没有对应有效设备和时间，属于旧程序的假成功行为。当前复现 VDM 改为 400 是正确修复，不应为了表面兼容恢复旧 bug。

## 6. VMS 与 Live 复现完整度

### 6.1 当前实现

复现 VMS 已有：

- `POST/DELETE /vms/live`；
- `POST/DELETE /vms/video`；
- `POST/DELETE /vms/analysis`；
- `GET /vms/status`；
- 只有媒体 publisher 真正出现后才返回播放地址。

复现 Live 已有：

- RTMP 11000；
- HTTP-FLV 11001；
- HLS 11002；
- `/stat/livestat`、`/control/push`、`/control/pull` 11003；
- Nginx 29088 媒体出口配置。

### 6.2 当前缺口

1. 本次端到端视频真实失败为 publisher timeout，必须先重启 VMS 刷新 WSL 目标再复测；
2. `vms-server/config/devices.json` 的 `devices` 和 `models` 均为空；普通视频依靠请求字段，AI 分析没有真实模型映射；
3. 旧 `codec` 的 Darknet/CUDA/cuDNN 算法实现没有源码，当前不能宣称复现了原 AI 推理；
4. 当前 VMS 将 FFmpeg stderr 丢弃，运维诊断信息不足；
5. 复现 Live 未实现旧二进制中的录像控制能力。

## 7. NMM 复现完整度

旧 NMM 与旧 VDM 暴露了高度相似的 `/vdm/*` 路由，但旧 NMM 本身多数就是占位响应。当前复现 NMM忠实保留了这一点：

| 接口 | 当前复现 NMM 实测 | 是否真实功能 |
| --- | --- | --- |
| `GET /vdm/voicefile` | 空列表 | 仅本地文件目录 |
| `POST /vdm/playvoice` | `{"format":""}` | 否 |
| `POST /vdm/playback` | `{"url":"","format":""}` | 否 |
| `GET /vdm/sample` | 空集合 | 否 |
| `POST /vdm/match` | 空集合 | 否 |
| `/vdm/extraction` | 明确不支持 | 否 |
| 备用 IP 监测 | 默认 disabled | 未接现场 MySQL/探测规则 |

因此 NMM 16666 只能称为“旧空响应兼容服务”，不能代理当前前端的语音功能，也不能列为硬件功能已完成。

## 8. 本次发现的新代码缺陷

### 8.1 `autoPositionSwitch` 空对象可覆盖配置

本次用空参数验证写路由时，其他写接口均返回 400，但：

```text
POST /webMims/position/autoPositionSwitch
Body: {}
HTTP 200
```

它把单例配置写成全 0。原因是 Model 没有 required 校验，Logic 又把 0 视为有效值。发现后已立即使用测试前读取的原值恢复，并再次 GET 核对为：

```text
positionListenPort=8218
autoSwitch=1
freePreset=1
workingDirection=0
backSpragEnable=1
```

当前最终数据库值与测试前一致。后续应把“字段缺失”和“明确提交 0”区分开，不能只按 Go 零值校验。

### 8.2 CORS 允许头与实际 token 头不一致

RBAC 中间件读取请求头 `token`，当前 Vue 也发送 `token`；但 CORS 响应只声明：

```text
Content-Type, x-token, X-Request-ID
```

同源 Vue 代理暂时不触发跨域预检，所以当前页面能用。若以后浏览器跨域直连 8092，`token` 可能被预检拦截。应补入允许头或统一名称。

### 8.3 文件型数据源分散

主 Gin `/vdm/voicefile` 读取 `data/voice`，独立 VDM 读取自己的 `data/voice` 和元数据文件。当前两边都为空，但一旦上传，两个列表可能不一致。必须决定语音文件由独立 VDM 单独管理，还是主 Gin 代理 VDM，不能长期维护两份目录。

## 9. 旧二进制存在、当前复现缺失的接口

以下来自旧二进制字符串证据。方法在无 Swagger/黑盒证据时不强行猜测。

### 9.1 旧 WebMims 能力差异

| 旧路径 | 当前复现 | 当前 Vue 是否调用 | 建议 |
| --- | --- | --- | --- |
| `/webMims/osd` | 404 | 否 | 有 OSD 需求时再恢复原请求/响应和硬件协议 |
| `/webMims/position/currentAnalysisDevice` | 404 | 否 | 与定位/算法联动一起设计 |
| `/webMims/user/info` | 404 | 当前 API 文件未实际调用 | 暂缓 |
| `/webMims/user/pwd` | 404 | 当前 API 文件未实际调用 | 有修改密码页面时开发 |
| `/webMims/photos/alarm/` | 404 | 报警图片字段可能间接使用 | 与真实报警图片落盘链路一起开发 |
| `/webMims/position/uploadDevicePosition` 等旧前缀 | 当前只实现前端使用的 `/mims/position/...` | Vue 调用 `/mims` | 如需兼容旧客户端可增加别名，不能替换现有路径 |

### 9.2 旧 VMS 能力差异

| 旧路径/能力 | 当前复现 | 当前 Vue 是否直接调用 |
| --- | --- | --- |
| `/vms/detection` | 404 | 否 |
| `/vms/gbs/photo` | 404 | 否 |
| `/vms/gbs/video` | 404 | 否 |
| `/vms/photos/` | 未实现 | 否 |
| `/vms/view/image/` | 未实现 | 否 |
| VMS `/ws` | 404 | 否 |
| GB28181/RTP 20000～30000 | 未复现 | 否 |

这些是“旧服务能力复现缺口”，不是当前 twoScreen 页面的直接 404。应先确认现场是否使用 GB28181 和 VMS 算法输出，再决定是否开发。

### 9.3 旧 Live 能力差异

| 旧路径/能力 | 当前复现 |
| --- | --- |
| `/live/record` | 404 |
| `/control/record` 字符串能力 | 404 |
| 录像文件生命周期 | 未复现 |

### 9.4 旧 VDM/NMM 算法接口

`extraction/sample/match/matches` 虽然路径已注册，但当前只返回固定空集合，仍属于未开发，不得计入完成数。

## 10. 当前明确的假数据、模板数据和空数据

### 10.1 可以确定为 mock

- 6 条 `s_mims_detector`，全部 `dataSource=mock`；
- 2 条 `s_mims_battery`，UUID 以 `mock-battery-` 开头；
- 2 条 `s_mims_battery_status`，全部 `dataSource=mock`；
- `/vdm/extraction/sample/match/matches` 的固定空响应；
- NMM `playvoice/playback/sample/match` 的固定空响应。

### 10.2 高度疑似模板或测试，但缺少来源标记

- 企业信息 `xx有限公司/XX省XX市...`；
- 名称中含“测试”的用户、角色、区域；
- 3 条只有 deviceUuid、其他规则字段全空的行为规则；
- 定位表 UUID `aaaaaaaa122` 的 2025 年旧记录。

这些需要业务确认后才能清理，不能仅凭名称直接删除。

### 10.3 真实空数据，不是假数据

- `s_mims_task_data=0`，所以报警表和统计为 0；
- `s_mims_position_machine_record=0`；
- `s_mims_position_device/relation/analysis=0`；
- `s_mims_standby_ip=0`；
- `s_mims_screen_last_alarm_video=0`；
- 复现 Live 当前 publisher/player 为空；
- VDM/主 Gin 当前语音文件为空。

`last7DaysCount` 返回七个日期和 0，是用真实查询结果补齐时间轴，不是伪造七条报警。

## 11. 建议下一步开发顺序

### P0：先恢复当前页面最核心的视频链路

1. 用启动脚本重启 VMS 16634，刷新 WSL Live 的 RTMP/状态地址；
2. 依次验证 FFmpeg 能读海康 RTSP、能推到 11000、11003 出现 publisher、29088 能读 FLV/HLS；
3. 若仍失败，增加受控 FFmpeg stderr 诊断，不记录摄像机密码；
4. 验证完成后关闭 VMS 会话和 Live publisher，避免残留进程；
5. 明确设备的 ONVIF、RTSP、SDK 三种端口策略，保证 100 多台设备无需逐台改 WSL 路由。

### P1：补真实事件生产者

1. 接入算法/VMS 报警写入 `s_mims_task_data`，同时落真实报警图片；
2. 接入定位硬件，更新 `s_mims_position_machine` 并写状态变化记录；
3. 接入设备在线探测器，刷新 `s_mims_device.status`；
4. 用真实事件验证 `/ws` 的 `border` 和 `machinePosition` 文本帧；
5. 完成 `lastAlarmVideo` 关联维护。

### P2：清理模拟硬件数据并接协议

1. 取得传感器厂商、型号、Modbus/TCP/串口协议和真实清单；
2. 实现采集器后替换 6 条 mock 传感器；
3. 核验唯一 unknown 电池配置是否为现场真实设备；
4. 取得电池状态协议后实现 `battery/status`；
5. 明确审批、互斥、超时、设备确认和急停规则后再实现 `fangDian`；
6. 在此之前保持 501，不能返回模拟成功。

### P3：补配置资源和输入校验

1. 修复 `autoPositionSwitch` 缺字段仍能写入的问题；
2. 统一 CORS token 请求头；
3. 导入真实位置、位置关系、分析区域和备用 IP；
4. 提供系统手册文件；
5. 保存真实区域组态文件和素材；
6. 决定语音文件由主 Gin 还是独立 VDM 统一管理。

### P4：扩展 VDM 厂商和录像能力

1. 取得大华 SDK 头文件、so、语音示例和回放示例；
2. 取得自研板卡协议；
3. 明确海康 NVR 通道到 SDK voice channel 的映射；
4. 用确认存在录像的时间段完成 `/vdm/playback` 真机验收；
5. 有真实特征服务后再实现 `extraction/sample/match/matches`，否则应继续明确标为未实现。

### P5：按现场需要补旧服务能力

只有确认现场仍使用时，再开发 VMS GB28181、VMS detection/photo/video、Live record、WebMims OSD 和 currentAnalysisDevice。它们目前不是当前 Vue 的首要调用路径，不应排在视频、报警、定位和真实硬件采集之前。

## 12. 本次实际变更与恢复说明

本次业务代码和前端变更：无。

新增文件：

```text
docs/api-37-full-package-frontend-runtime-gap-audit.md
```

运行验证产生的正常副作用：

- `sys_log` 增加本次真实 HTTP 审计记录；
- 视频测试启动过 codec，但因 publisher timeout 自动失败，最终 VMS session 和 Live publisher 均为空；
- 空 JSON 暴露 `autoPositionSwitch` 校验缺陷，配置曾短暂变为 0，已经按测试前值完整恢复并 GET 复核；
- 没有新增模拟业务数据，没有执行云台转动、辅助开关、广播、放电、用户/角色/设备/区域删除或真实文件上传。

本报告应作为 `docs/api-30-webmims-frontend-gap-audit.md` 在 2026-08-28 的最新运行态补充；`api-30` 中“传感器只有 3 条”等历史快照已被后续 API35 数据库变更替代，不能继续当作当前数量。
