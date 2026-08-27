# 接口 06：报警查询、处理、统计、导出与 RBAC

## 1. 开发结论

对接页面：`http://localhost:8080/#/main/alarmQuery`

本次严格按照现有 Vue 页面反向对接，没有修改 `webconfigurationproject-main` 中的任何文件，也没有修改数据库表和字段。

报警数据由硬件或算法写入 `s_mims_task_data`，页面没有新增报警、删除报警的按钮或 API。因此后端没有伪造前端不会调用的 POST、DELETE 接口，而是实现页面真实使用的 7 个独立功能：

| 功能 | 方法 | URL | 权限 |
| --- | --- | --- | --- |
| 报警列表 | GET | `/webMims/taskData` | `600` 报警查询 |
| 报警处理 | PUT | `/webMims/taskData` | `600` 并且 `900` 报警处理 |
| 报警 Excel 导出 | GET | `/webMims/taskDataExport` | `600` |
| 报警趋势图 | GET | `/webMims/taskData/chartShows` | `600` |
| 当日报警等级统计 | GET | `/webMims/taskData/todayAlarmLevel` | `600` |
| 大数据分析摘要 | GET | `/webMims/taskData/bigDataAnalysis` | `600` |
| 报警算法类型 | GET | `/webMims/algorithm` | `600` |

## 2. 前端契约来源

本次逐一核对以下现有前端文件：

```text
webconfigurationproject-main/src/api/main/alarm-query/alarm-query.ts
webconfigurationproject-main/src/api/main/alarm-query/type.ts
webconfigurationproject-main/src/views/main/alarm-query/alarm-query.vue
webconfigurationproject-main/src/views/main/alarm-query/cpns/list.vue
webconfigurationproject-main/src/views/main/alarm-query/cpns/statistics.vue
webconfigurationproject-main/src/views/main/alarm-query/config/form.config.ts
webconfigurationproject-main/src/views/main/alarm-query/config/columns.config.ts
webconfigurationproject-main/src/views/main/alarm-query/cpns/handle-alarm/cpns/handle-alarm-cpn.vue
```

返回字段不增加 `{code,data}` 包装，全部保持前端直接解构的结构。

## 3. 严格 MVC 和文件拆分

本页面使用独立包 `internal/alarmquery`，没有把代码写入用户管理、区域管理或设备管理模块。

### 3.1 Model 层

| 文件 | 职责 |
| --- | --- |
| `internal/alarmquery/model_alarm.go` | 报警响应、检测框和数据库中间模型 |
| `internal/alarmquery/model_request.go` | 列表筛选、报警处理、图表筛选请求模型 |
| `internal/alarmquery/model_statistics.go` | 图表和今日等级统计响应模型 |
| `internal/alarmquery/errors.go` | 本模块独立业务错误 |

### 3.2 Repository 层

| 文件 | 方法 | 职责 |
| --- | --- | --- |
| `repository.go` | `CountAlarms` | 统计筛选后的报警总数 |
| `repository.go` | `ListAlarms` | 分页读取报警记录 |
| `repository.go` | `AllAlarms` | 为统计、分析和导出读取筛选记录 |
| `repository.go` | `UpdateAlarmResult` | 只更新报警处理字段 |
| `repository.go` | `ListAlgorithmTypes` | 按确认顺序读取独立算法类型字典 |
| `repository.go` | `queryAlarms` | 统一数据库字段扫描 |
| `repository.go` | `buildWhere` | 构造参数化筛选 SQL |

Repository 只负责 SQL 和字段扫描，不引用 Gin，不处理 HTTP 响应。

### 3.3 Logic 层

| 文件 | 方法 | 独立业务功能 |
| --- | --- | --- |
| `logic.go` | `ListAlarms` | 参数校验、分页查询、boxes 转 detBox |
| `logic.go` | `HandleAlarm` | cmd 转换和报警等级校验 |
| `logic.go` | `ExportAlarms` | 查询导出数据并生成 XLSX |
| `logic.go` | `ChartShows` | 按日、周、月聚合报警类型 |
| `logic.go` | `TodayAlarmLevel` | 计算当日总数及 1～4 级数量 |
| `logic.go` | `BigDataAnalysis` | 形成确定性报警分析摘要 |
| `logic.go` | `AlgorithmTypes` | 获取报警类型下拉数据 |
| `logic_export.go` | `buildAlarmWorkbook` | 生成标准 XLSX ZIP/XML 结构 |

Logic 不绑定 Gin Context，不直接拼 HTTP JSON，便于后续单独维护和测试。

### 3.4 Handler 层

每个功能都使用独立 Handler 方法，并按职责拆分文件：

| 文件 | Gin 方法 |
| --- | --- |
| `handler_list.go` | `List` |
| `handler_handle.go` | `Handle` |
| `handler_export.go` | `Export` |
| `handler_statistics.go` | `ChartShows`、`TodayAlarmLevel`、`BigDataAnalysis`、`AlgorithmTypes` |
| `handler.go` | Controller 初始化、超时、统一错误映射、操作者提取 |

Handler 只负责 HTTP 参数绑定、调用 Logic、写响应和业务日志。

## 4. 方法和 Gin 注释

`internal/alarmquery` 中每个方法上方都写有职责注释，包括私有辅助方法，例如：

- `normalizeFilter`：分页和筛选条件校验；
- `normalizeTime`：前端日期格式转换；
- `decodeRecords`：boxes JSON 转 detBox；
- `topCount`：高频类型和主机统计；
- `queryAlarms`：统一字段扫描；
- `buildWhere`：参数化 SQL；
- `excelColumn`：Excel 列名转换。

每一个 Gin 接口方法还增加了 Swagger 兼容注释：

```text
@Summary
@Tags
@Param
@Success
@Failure
@Router
```

`internal/router/router.go` 中每条 Gin 路由上方也写有方法、URL、权限和用途说明。

## 5. 数据库字段对应

数据库表：`webmimsdb.s_mims_task_data`。

| 前端字段 | 数据库字段 | 后端处理 |
| --- | --- | --- |
| `uuid` | `uuid` | 报警唯一 ID |
| `jobId` | `jobId` | 任务 ID |
| `jobType` | `jobType` | 报警/算法类型 |
| `createTime` | `createTime` | 格式化为 `yyyy-MM-dd HH:mm:ss` |
| `status` | `status` | 原样返回 |
| `confirm` | `confirm` | `yes`、`no`、`false` |
| `confirmUser` | `confirmUser` | 处理人 |
| `processUser` | `processUser` | 被处理人 |
| `suggestion` | `suggestion` | 处理意见 |
| `confirmTime` | `confirmTime` | 处理时间 |
| `alarmLevel` | `alarmLevel` | 1重大、2高、3中、4低 |
| `placeId` | `placeId` | 区域 ID |
| `deviceIp` | `deviceIp` | 报警设备 IP |
| `deviceName` | `deviceName` | 报警主机名称 |
| `detBox` | `boxes` | 数据库 JSON 字符串解码为数组 |
| `content` | `content` | 报警内容 |
| `md5` | `md5` | 前端图片路径/标识 |

数据库空字段通过 `COALESCE` 返回稳定空值；`taskDataList` 永远返回数组，`detBox` 没有数据时返回 `[]`，不会返回 `null`。

## 6. GET `/webMims/taskData`：报警列表

请求示例：

```http
GET /webMims/taskData?page=1&pageSize=7&startTime=2026-08-01&endTime=2026-08-22&jobType=安全帽检测&deviceName=一号摄像机&placeId=区域UUID&confirm=no&alarmLevel=2
token: <JWT>
```

支持筛选：

| 参数 | 说明 |
| --- | --- |
| `page` | 页码，默认 1 |
| `pageSize` | 默认 7，允许 1～10000 |
| `startTime` | 开始时间，支持日期、数据库时间、ISO 时间 |
| `endTime` | 结束时间；只传日期时自动包含当天 23:59:59 |
| `jobType` | 报警类型精确筛选 |
| `deviceName` | 报警主机精确筛选 |
| `placeId` | 所属区域筛选 |
| `confirm` | `yes`、`no` 或 `false` |
| `alarmLevel` | 1～4 |

成功响应：

```json
{
  "total": 1,
  "taskDataList": [
    {
      "uuid": "报警UUID",
      "jobId": "任务UUID",
      "jobType": "安全帽检测",
      "createTime": "2026-08-22 09:20:00",
      "status": "alarm",
      "confirm": "no",
      "confirmUser": "",
      "processUser": "",
      "suggestion": "",
      "confirmTime": "",
      "alarmLevel": 2,
      "placeId": "区域UUID",
      "deviceIp": "192.168.1.10",
      "deviceName": "一号摄像机",
      "detBox": [
        {"x": 10, "y": 20, "w": 30, "h": 40, "score": 0.95, "class": 1}
      ],
      "content": "未佩戴安全帽",
      "md5": "/alarm/image.jpg"
    }
  ]
}
```

## 7. PUT `/webMims/taskData`：报警处理

此接口先通过报警查询权限 `600`，再额外检查报警处理权限 `900`。

```http
PUT /webMims/taskData
Content-Type: application/json
token: <JWT>

{
  "uuid": "报警UUID",
  "cmd": "confirm",
  "confirmUser": "admin",
  "processUser": "张三",
  "suggestion": "已现场处理",
  "alarmLevel": 1
}
```

前端命令映射：

| `cmd` | 数据库存储 `confirm` | 页面含义 |
| --- | --- | --- |
| `confirm` | `yes` | 已处理 |
| `recover` | `no` | 恢复为未处理 |
| `false` | `false` | 误报 |

同时更新：`confirmUser`、`processUser`、`suggestion`、`alarmLevel`、`confirmTime=NOW()`。

成功响应：

```json
{"msg":"操作成功"}
```

只有 `600`、没有 `900` 时返回 HTTP 403。

## 8. GET `/webMims/taskDataExport`：Excel 导出

请求参数与报警列表筛选一致，但导出全部匹配数据，不受当前页 7 条限制。

```http
GET /webMims/taskDataExport?startTime=2026-08-01&endTime=2026-08-22
token: <JWT>
```

响应：

```text
Content-Type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
Content-Disposition: attachment; filename="alarm-history-yyyyMMddHHmmss.xlsx"
```

后端生成真实 XLSX，不是把 CSV 文本伪装成 `.xlsx`。表格包含报警时间、主机、类型、内容、等级、处理结果、处理人、被处理人、处理意见、区域 ID、图片标识。

## 9. GET `/webMims/taskData/chartShows`：趋势图

```http
GET /webMims/taskData/chartShows?period=day
token: <JWT>
```

`period` 支持：

- `day`：按日；
- `week`：按 ISO 周；
- `month`：按月。

成功响应：

```json
{
  "taskChartList": [
    {
      "period": "2026-08-22",
      "jobTypeList": [
        {"jobType": "安全帽检测", "count": 3},
        {"jobType": "烟火检测", "count": 1}
      ]
    }
  ]
}
```

字段结构严格配合前端 `use-bar-chart.js`。

## 10. GET `/webMims/taskData/todayAlarmLevel`：今日统计

```json
{
  "todayAlarmCount": 10,
  "alarmLevel1Count": 1,
  "alarmLevel2Count": 2,
  "alarmLevel3Count": 3,
  "alarmLevel4Count": 4
}
```

对应页面的当日报警总数、重大、高、中、低四个风险统计框。

## 11. GET `/webMims/taskData/bigDataAnalysis`：分析摘要

该接口复用页面筛选条件，统计：

- 报警总量；
- 已处理数量；
- 处理率；
- 最高频报警类型；
- 报警最多的主机。

成功响应：

```json
{
  "content": "共分析 10 条报警；已处理 6 条，处理率 60.0%；最高频报警类型为……"
}
```

当前项目没有配置外部大模型服务，因此使用可复现的本地数据统计生成摘要，不发送数据库报警数据到外部服务。没有数据时返回：`当前查询条件下暂无报警数据，无法形成趋势分析。`

## 12. GET `/webMims/algorithm`：报警类型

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

类型现在来自独立字典表：

```sql
s_mims_algorithm_type.name
ORDER BY sortOrder
```

开发前数据库没有算法字典表，旧实现只能合并任务配置和历史报警中的 `jobType`。这会造成没有任务/报警数据时下拉框为空，也会把历史脏值当成字典。现在算法类型与业务任务、报警历史分离。

## 13. RBAC

所有接口先验证 JWT 和当前数据库用户，再实时查询角色权限。

| 权限 | 用途 |
| --- | --- |
| `600` | 打开报警查询页面、列表、导出、统计、分析 |
| `900` | 修改报警处理结果；必须同时已经通过 `600` |

| 场景 | 状态码 | 响应 |
| --- | --- | --- |
| token 缺失、过期、伪造或用户不存在 | 418 | `登录状态失效，请重新登录` |
| 没有 `600` | 403 | `无权执行此操作` |
| 有 `600` 但没有 `900`，调用 PUT | 403 | `无权执行此操作` |

## 14. zap 日志

7 个接口全部记录全局 HTTP 日志：方法、路径、查询参数、状态码、响应大小、客户端 IP、请求 ID 和耗时。

业务日志分别记录：

- 列表总数和返回数量；
- 报警 UUID、处理命令、等级、操作者 userId；
- 导出操作者和文件字节数；
- 图表周期和数据点数量；
- 今日报警总数；
- 分析执行人；
- 算法类型返回数量；
- boxes JSON 异常；
- 参数错误、数据库错误和 RBAC 拒绝。

完整 JWT 不进入业务日志。

## 15. 本地验证

验证日期：2026-08-22。

- `gofmt`：通过；
- `go test ./...`：通过；
- `go vet ./...`：通过；
- Gin 成功注册 7 条报警相关路由；
- 全部接口通过 `http://localhost:8080/webMims/...` 前端代理验证；
- 列表返回 `total=1`、`taskDataList`、`detBox`；
- `detBox.score=0.95` 正确解码；
- 报警处理成功，`confirm` 更新为 `yes`，处理意见正确；
- 按日图表返回 1 个数据点和正确 `jobType`；
- 今日总数和重大风险数量正确；
- 分析摘要正确识别 1 条测试报警；
- 算法类型列表包含测试报警类型；
- 导出 HTTP 200，MIME 正确，文件头为 XLSX/ZIP 的 `PK`，测试文件 1983 字节；
- 二次解压校验包含 5 个标准 XLSX 条目，`workbook.xml`、`sheet1.xml` 存在且工作表 XML 可解析；
- 只有 `600` 的临时用户查询返回 HTTP 200；
- 只有 `600`、没有 `900` 的临时用户处理报警返回 HTTP 403；
- 临时报警按唯一 UUID 删除，剩余 0；
- 临时 RBAC 用户和角色均已删除，没有留下联调数据。

## 16. 数据真实性审计：哪些数据没有、哪些是临时伪造、哪些是写死规则

审计时间：2026-08-22。以下结论来自对本地 `webmimsdb` 的再次直接查询，不是根据接口示例推测。

### 16.1 当前数据库真实数据量

| 数据 | 当前数量 | 结论 |
| --- | ---: | --- |
| `s_mims_task_data` 报警记录 | 0 | 当前没有任何真实报警历史 |
| `s_mims_behavior_job` 行为任务 | 3 | 有任务记录，但 3 条的 `jobType` 全部是 `NULL` |
| `s_mims_device` 设备 | 10 | 有真实设备基础数据，可供报警主机下拉使用 |
| `bss_place` 区域 | 7 | 有真实区域基础数据，可供区域下拉使用 |

因为报警表当前是 0 行，对报警字段进行空值数量统计时 MySQL 的 `SUM(...)` 返回 `NULL`，不能解读为“字段完整”；准确含义是没有任何报警行可以检查。

### 16.2 当前各接口实际会返回什么

| 接口 | 当前真实返回状态 | 原因 |
| --- | --- | --- |
| `GET /webMims/taskData` | `total=0`、`taskDataList=[]` | `s_mims_task_data` 没有数据 |
| `GET /webMims/taskData/chartShows` | `taskChartList=[]` | 没有报警可按日、周、月聚合 |
| `GET /webMims/taskData/todayAlarmLevel` | 五个统计数字全部为 `0` | 当日没有报警记录 |
| `GET /webMims/taskData/bigDataAnalysis` | `当前查询条件下暂无报警数据，无法形成趋势分析。` | 没有可分析记录 |
| `GET /webMims/taskDataExport` | 可以下载有效 XLSX，但只有表头 | 没有报警明细行 |
| `GET /webMims/algorithm` | `total=9`、返回9条确认算法 | 独立算法字典表已有真实配置 |
| `PUT /webMims/taskData` | 对任意不存在的 UUID 返回 404 | 当前没有可处理的报警记录 |

因此目前页面可以正常加载，但报警表、图表和报警类型下拉会是空的。这不是返回格式问题，而是源数据库缺少报警和算法类型数据。

> 2026-08-22更新：报警明细和图表仍因没有报警记录而为空，但算法类型下拉已由独立字典表补齐，不再为空。

### 16.3 2026-08-22：真实算法类型字典补录

### 原查询位置

旧接口位于 `internal/alarmquery/repository.go` 的 `ListAlgorithmTypes`，查询：

- `s_mims_behavior_job.jobType`；
- `s_mims_task_data.jobType`；
- 两者执行 UNION。

本地行为任务表只有3条且 `jobType` 均为NULL，报警表0条，因此旧接口真实返回空数组。

### 为什么没有向旧表插9条数据

算法名称是字典配置，不是行为任务或报警事件。如果向 `s_mims_behavior_job` 插入9条只有名称的记录，会制造9个虚假任务；如果写入 `s_mims_task_data`，会制造9条虚假报警。两种做法都会污染业务数据。

因此新增独立表 `s_mims_algorithm_type`：

| 字段 | 用途 |
| --- | --- |
| `uuid varchar(64)` | UUID主键 |
| `name varchar(64)` | 算法名称，唯一 |
| `sortOrder int` | 线上确认顺序，唯一 |

没有修改 `s_mims_behavior_job`、`s_mims_task_data` 的现有字段或数据。

### 写入的数据

通过 `cmd/import-algorithm-types` 幂等写入用户提供的9条真实配置。名称和排序都有唯一约束，重复执行不会产生重复算法。

### 后端修改

- Repository改为只查询 `s_mims_algorithm_type`；
- 按`sortOrder, uuid`稳定排序；
- Handler补充线上响应中的`total`；
- 保留权限600和zap返回数量日志；
- 没有写死JSON数组，所有名称均从数据库读取。

### 实际验证

通过 `http://localhost:8080/webMims/algorithm` 前端代理验证，返回`total=9`，名称和顺序与用户提供的线上响应逐项一致；`go test ./...`通过，新版Gin运行于8092。

### 16.4 文档和联调中使用过的临时伪造数据

第 15 节的完整接口验证使用过一条专门构造的临时报警，字段包括：

```text
uuid       = codex_alarm_test_<时间戳>
jobId      = job-test
jobType    = 安全帽检测
status     = alarm
confirm    = no
alarmLevel = 2
deviceIp   = 192.168.1.10
deviceName = Codex临时摄像机
content    = 未佩戴安全帽
md5        = /test/alarm.jpg
boxes      = [{x:10,y:20,w:30,h:40,score:0.95,class:1}]
```

这条记录是为了验证 JSON 字段、`detBox`、报警处理、统计、分析和 Excel 导出而临时插入的，不是硬件产生的真实报警。验证结束后已按唯一 UUID 删除，数据库剩余测试报警数量为 0。

联调时还临时创建过：

- 一个带权限 `600`、不带权限 `900` 的角色；
- 一个使用该角色的临时用户。

它们只用于验证“可查询但不能处理报警”的 RBAC 行为，验证结束后也已删除。

第 6～12 节出现的报警 UUID、一号摄像机、张三、安全帽检测、烟火检测、数量 10 等 JSON 内容均是接口格式示例，不代表本地数据库现在存在这些业务数据。

### 16.5 后端中明确写死的规则

以下内容是根据现有前端字段、权限表和业务按钮固定编码的规则，不是从报警数据库动态读取的内容：

| 固定规则 | 代码行为 | 固定原因 |
| --- | --- | --- |
| 查询权限 | `600` | 前端导航和 `bss_right` 定义“报警查询”为 600 |
| 处理权限 | `900` | 前端按钮和 `bss_right` 定义“报警处理”为 900 |
| `cmd=confirm` | 保存 `confirm=yes` | 前端“处理”按钮语义 |
| `cmd=recover` | 保存 `confirm=no` | 前端“恢复”按钮语义 |
| `cmd=false` | 保存 `confirm=false` | 前端“误报”按钮语义 |
| 报警等级范围 | 1～4 | 前端 `alarmLevels` 固定为重大、高、中、低四级 |
| 默认列表分页 | `page=1&pageSize=7` | `list.vue` 当前分页配置 |
| 图表周期 | `day`、`week`、`month` | `statistics.vue` 当前三个按钮 |
| Excel 中文表头 | 报警时间、主机、类型等 11 列 | 前端导出名称和页面展示字段确定 |
| 成功和错误文字 | 如“操作成功”“报警参数错误” | 配合前端现有消息处理方式 |

这些固定规则属于接口协议和业务枚举，不是伪造业务数据。

### 16.6 “大数据分析”目前不是外部 AI 结果

当前没有配置大模型地址、API Key、模型名称或其他 AI 服务。因此：

- `/webMims/taskData/bigDataAnalysis` 没有把数据发送给大模型；
- 返回文字由本地 Logic 使用固定模板生成；
- 模板中的报警总量、已处理数量、处理率、高频类型和高频主机来自数据库实时计算；
- “建议优先复核高频类型与高频主机”是写死的建议句；
- 没有数据时的提示文字也是写死的兜底文本。

所以该接口当前准确名称应理解为“本地统计摘要”，不是生成式 AI 分析。如果后续要求真正 AI 分析，还缺少外部或本地模型服务配置、调用协议、超时重试、敏感数据边界和失败降级规则。

### 16.7 当前缺少哪些真实数据和上游能力

要让报警查询页面展示真实内容，至少还缺少以下数据或上游流程：

1. **真实报警写入链路**：硬件、VMS 或算法服务需要把事件写入 `s_mims_task_data`；Gin 当前只负责查询和处理，没有伪造报警的生产接口。
2. **任务类型数据**：现有 3 条 `s_mims_behavior_job.jobType` 都是 `NULL`，需要任务配置来源补齐真实算法类型，否则报警类型下拉为空。
3. **报警与任务关联**：需要真实 `jobId`，通常应对应 `s_mims_behavior_job.uuid`。
4. **报警时间和状态**：需要 `createTime`、`status`、初始 `confirm`。
5. **报警等级**：需要上游写入 1～4 的 `alarmLevel`，否则等级筛选和等级统计没有依据。
6. **设备和区域关联**：报警行需要写入真实 `deviceIp`、`deviceName`、`placeId`。设备表和区域表已有基础数据，但报警表目前没有引用它们的记录。
7. **检测框**：视觉报警需要在 `boxes` 中写入合法 JSON 数组，至少包含 `x`、`y`、`w`、`h`、`score`、`class`。
8. **报警内容**：需要真实 `content`，否则表格只能显示空内容。
9. **报警图片及访问能力**：需要真实 `md5` 或图片路径，并且对应图片文件/图片 HTTP 路由必须存在。联调使用的 `/test/alarm.jpg` 只是字符串，没有创建图片文件。
10. **真实处理结果**：`confirmUser`、`processUser`、`suggestion`、`confirmTime` 只有用户执行处理后才会产生，初始为空属于正常情况。
11. **真正的 AI 分析服务**：如产品要求由大模型生成结论，需要另行明确模型来源、接口和数据安全要求。

### 16.8 哪些不是伪造的

以下内容来自当前真实项目或数据库，不属于伪造：

- `s_mims_task_data` 的表结构和字段名称；
- `boxes → detBox` 的前端字段转换要求；
- 前端实际调用的 7 个 URL、HTTP 方法、查询字段和响应字段；
- 权限表中的 `600` 报警查询和 `900` 报警处理；
- 当前设备数量 10、区域数量 7、行为任务数量 3；
- 当前报警数量 0、所有行为任务 `jobType` 为空的审计结果；
- XLSX 生成能力及其 ZIP/XML 结构验证结果；
- RBAC、分页、筛选、处理、统计和导出代码本身。

后续如果硬件或算法开始写入真实报警，上述列表、统计、导出和处理接口会直接读取这些真实数据，不需要修改前端返回格式。
