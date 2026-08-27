# API 32：首页可见统计、最后报警视频与机器状态记录

完成日期：2026-08-27（Asia/Shanghai）

## 1. 本次完成范围

本批只新增后端只读接口，没有修改前端、数据库结构或已有业务模块：

| 方法 | 路径 | 前端用途 | RBAC |
| --- | --- | --- | --- |
| GET | `/webMims/taskData/todayDataByJobType` | 当天报警总数及类型统计 | 200/800/810 任一 |
| GET | `/webMims/taskData/last7DaysCount` | 最近七天报警折线图 | 200/800/810 任一 |
| GET | `/webMims/deviceClass` | 设备在线统计的类型下拉框 | 200/800/810 任一 |
| GET | `/webMims/device/count` | 全部或指定类型的设备在线统计 | 200/800/810 任一 |
| GET | `/webMims/device/placeDevCount` | 区域设备数和重点区域占比 | 200/800/810 任一 |
| GET | `/webMims/screen/lastAlarmVideo` | 一屏首次加载最后报警视频 | 200/800/810 任一 |
| GET | `/webMims/position/machineStatusRecord` | 组态信息组件显示采煤机启停记录 | 200/800/810 任一 |

权限 200 服务组态编辑页面，800/810 服务主页和监控大屏。未带 Token 返回 418，没有相应页面权限返回 403。

## 2. 前端契约和数据来源

### 2.1 当天报警类型统计

返回：

```json
{"total":0,"list":[]}
```

数据来源是 `s_mims_task_data.createTime/jobType`。只统计当前服务器业务时区当天的真实报警。存在空 `jobType` 时响应使用“未分类”作为派生显示标签，不修改数据库。

### 2.2 最近七天报警统计

返回含今天在内连续七个自然日：

```json
{
  "list": [
    {"date":"2026-08-21","count":0},
    {"date":"2026-08-22","count":0},
    {"date":"2026-08-23","count":0},
    {"date":"2026-08-24","count":0},
    {"date":"2026-08-25","count":0},
    {"date":"2026-08-26","count":0},
    {"date":"2026-08-27","count":0}
  ]
}
```

日期轴由当前自然日派生，数量来自 `s_mims_task_data` 的真实按日聚合。缺少记录的日期补 0，是“该日期真实没有报警”的兼容零值，不是伪造报警。

### 2.3 设备类型

返回：

```json
{"list":[{"name":"ipc","code":"ipc"}]}
```

没有设备类型字典表，因此不写死 IPC/NVR/传感器等候选。接口直接对 `s_mims_device.deviceType` 的非空值去重，`name` 暂时等于真实 `code`。当前数据库只有 `ipc`。

### 2.4 设备在线统计

无 `codeList` 时统计全部设备；`codeList=ipc,nvr` 时按真实 `deviceType` 过滤：

```json
{"totalCount":12,"onlineCount":1,"offlineCount":11}
```

`onlineCount` 是数据库中 `status=online` 的数量，`offlineCount=totalCount-onlineCount`。因此空状态和未知状态按离线处理。当前没有后台 ONVIF 状态轮询器，数值是真实数据库状态，但可能不是摄像机此刻的网络状态。

### 2.5 区域设备统计

数据来自 `s_mims_device.placeId` 与 `bss_place.placeId/keyPlace/name`：

```json
{
  "totalDevCount":12,
  "keyPlaceDevCount":0,
  "keyPlaceDevPercent":0,
  "placeDevList":[
    {"placeName":"堆煤检测","devCount":4},
    {"placeName":"卫生部","devCount":3},
    {"placeName":"一号矿井","devCount":1},
    {"placeName":"二号矿井","devCount":1},
    {"placeName":"食堂","devCount":1},
    {"placeName":"一号储藏仓","devCount":2},
    {"placeName":"测试","devCount":0}
  ]
}
```

`keyPlaceDevCount` 只统计关联到 `keyPlace=1` 区域的设备。当前确有 1 个重点区域，但该区域当前没有设备，所以重点区域设备数是真实的 0。占比由两个真实计数相除。若以后出现空区域或无效区域关联，接口会增加派生分组“未分配”，它不是数据库区域名称。

### 2.6 最后报警视频

数据来源是专用表 `s_mims_screen_last_alarm_video.deviceUuid` 关联 `s_mims_device`。当前表为 0 条，因此真实响应为：

```json
{}
```

接口没有固定返回某台摄像机，也没有用设备列表第一台或最新报警记录冒充“最后报警视频”。后续报警事件生产者应负责原子更新该专用表。

### 2.7 机器状态记录

支持 `page/pageSize`，前端当前请求 `page=1&pageSize=5`。数据来源是 `s_mims_position_machine_record`：

```json
{"total":0,"list":[]}
```

当前表为 0 条。接口没有补造启动、停止时间；真正产生数据仍需定位硬件监听器在机器状态变化时写入 `uuid/status/createTime`。

## 3. 接口真假数据清单

| 接口 | 是否返回假数据 | 当前真实情况 | 派生或兼容值 |
| --- | --- | --- | --- |
| `todayDataByJobType` | 否 | 报警表 0 条，返回 total=0/list=[] | 空 jobType 才显示派生标签“未分类” |
| `last7DaysCount` | 否 | 七天内每天均无报警 | 日期轴由当前日期生成，无记录日期 count=0 |
| `deviceClass` | 否 | 12台设备的 deviceType 均为 ipc | name=code，没有伪造中文类型名 |
| `device/count` | 否 | 12台，数据库状态为1在线/11离线 | offline=total-online；数据库状态尚无实时探测器刷新 |
| `device/placeDevCount` | 否 | 7个真实区域、12台真实设备、重点区域设备0台 | 百分比为派生值；必要时“未分配”是派生分组 |
| `lastAlarmVideo` | 否 | 专用表0条，返回空对象 | 无固定相机、无回退假数据 |
| `machineStatusRecord` | 否 | 状态记录表0条，返回空列表 | 无模拟启动/停止记录 |

运行时代码没有写死设备数量、区域数量、报警数量、设备 UUID、设备 IP、任务、图片或机器状态。

以下内容属于模拟或非现场业务数据，不能误认为硬件已产出：

1. `internal/homepage/logic_test.go` 中的“测试类型”、12/3/0.25、固定日期是单元测试模拟数据，只存在于 `go test`；
2. 本文 JSON 是 2026-08-27 本地数据库联调快照，报警和机器状态为真实空数据，但不代表以后部署环境仍是这些数量；
3. “未分类”和“未分配”是根据真实空字段或失效关联生成的显示分组，不是数据库中创建的业务记录；
4. 最近七天中的日期是时间轴，0 表示数据库在对应日期确实没有记录，不代表伪造了七条报警。

## 4. 新增和修改的代码

### 4.1 新增首页模块（5个 Go 文件）

| 文件 | 内容 |
| --- | --- |
| `internal/homepage/model.go` | 七类响应模型和分页模型 |
| `internal/homepage/repository.go` | 真实报警、设备、区域、报警视频和机器状态 SQL |
| `internal/homepage/logic.go` | 日期轴、codeList、分页和重点区域占比逻辑 |
| `internal/homepage/handler.go` | 7个独立 Gin 方法及中文 Swagger 注释 |
| `internal/homepage/logic_test.go` | 日期补零、类型参数、比例和分页单元测试 |

### 4.2 必要增量修改

| 文件 | 修改 |
| --- | --- |
| `internal/router/router.go` | 新增7条路由，复用200/800/810 RBAC |
| `cmd/server/main.go` | 装配首页 Repository、Logic、Handler |
| `docs/api-30-webmims-frontend-gap-audit.md` | 标记本批完成并重算缺口 |
| `docs/api-31-behavior-job-photo.md` | 记录8092重启和 Ubuntu 重启方式 |

没有修改 `webconfigurationproject-main` 下任何文件；没有修改现有功能模块的方法或数据库数据。

## 5. 测试与正式端口联调

- `go test ./...` 全部通过；
- `go vet ./...` 全部通过；
- 先在临时端口 18093 用真实数据库验证7个接口；
- 临时服务和端口已经关闭；
- 构建当前代码并将 Windows 8092 从 API 31 进程升级到 API 32；
- 当前 8092 PID 为 `26836`，程序为 `.cache/webmims-server-api32.exe`；
- 使用 admin 登录后，经前端代理 `http://localhost:8080/webMims/...` 验证本批7个接口全部 HTTP 200；
- 未带 Token 实测返回418，非法分页和非法 `codeList` 实测返回400；
- 同时复测 API 31 的 `behaviorJobDevice`，已经由404变为200；给定设备 UUID 当前无规则，所以返回真实空列表。

## 6. 仍缺少的真实生产者

本批完成的是读取和聚合接口，以下上游生产能力仍未开发：

1. 算法/VMS 将真实报警写入 `s_mims_task_data`；
2. 报警发生时更新 `s_mims_screen_last_alarm_video`；
3. ONVIF/设备状态服务实时刷新 `s_mims_device.status`；
4. 定位硬件状态变化时写入 `s_mims_position_machine_record`；
5. 普通 `/ws` 把报警和机器位置变化实时推送到页面。

在这些生产者完成前，空列表和数据库现有状态是唯一真实结果，不能用模拟报警、固定相机或模拟启停记录填充。

## 7. 下一批建议

按 API 30 剩余缺口，建议顺序调整为：

1. 普通 JSON WebSocket `/ws`，但需要同时明确报警和定位事件来源；
2. `POST /webMims/upload` 及安全静态文件访问；
3. 取得传感器协议后开发 `detectorList/detector`；
4. 取得电池控制器协议和现场授权规则后开发5个 battery 接口。
