# API-11：系统设置页面接口、RBAC、日志与数据真实性审计

## 1. 开发结论

页面：`http://localhost:8080/#/main/systemSet`

本次没有修改 `webconfigurationproject-main` 中任何前端文件，也没有修改数据库字段。后端按前端已有 URL、HTTP 方法、字段名和响应结构实现。

系统设置页面有 12 个标签。标题设置和视频播放配置已经分别由独立模块实现；本次新增 `internal/systemset` 独立 MVC 模块，补齐其他需要后端的功能。

“页面配置”标签是例外：现有 Vue 只使用浏览器 localStorage 的 `refresh-time`、`play-delay`、`genji-stream`，完全没有调用 HTTP 接口。因此后端不能在不修改前端的前提下接管该标签，本次没有虚构一个前端不会调用的接口。

## 2. 页面接口清单

全部接口要求有效 JWT 和系统设置权限 `500`。

| 标签/功能 | 方法 | 前端现有 URL | 本次结果 |
| --- | --- | --- | --- |
| 机头机尾相机 | GET | `/webMims/screen/headTailVideo` | 已实现 |
| 机头机尾相机 | POST | `/webMims/screen/headTailVideo` | 已实现 upsert |
| 视频播放配置 | GET/POST | `/webMims/screen/videoSplit` | 已有独立模块，复核可用 |
| 标题设置 | GET/PUT | `/webMims/screen/title` | 已有独立模块，复核可用 |
| 相机定位开关 | GET/POST | `/webMims/position/autoPositionSwitch` | 已实现 |
| 设备位置信息 | GET | `/webMims/position/devicePosition` | 已实现 |
| 设备位置上传 | POST | `/mims/position/uploadDevicePosition` | 已实现 XLSX 事务导入 |
| 备用 IP | GET | `/webMims/device/standbyIp` | 已实现 |
| 备用 IP 上传 | POST | `/webMims/device/uploadStandbyIp` | 已实现 XLSX 事务导入 |
| 设备关联信息 | GET | `/webMims/position/positionRelation` | 已实现完整字段查询 |
| 设备关联上传 | POST | `/mims/position/uploadPositionRelation` | 已实现 XLSX 事务导入 |
| 位置分析信息 | GET | `/webMims/position/positionAnalysis` | 已实现 |
| 位置分析上传 | POST | `/mims/position/uploadPositionAnalysis` | 已实现 XLSX 事务导入 |
| 广播文件 | GET/POST/DELETE | `/vdm/voicefile` | Gin 已实现磁盘 CRUD；本地代理限制见第 10 节 |
| 企业信息 | GET/POST | `/webMims/screen/companyInfo` | 已实现 |
| 系统使用说明 | GET | `/webMims/manualFile` | 已实现真实文件下载；当前文件缺失返回 404 |
| 页面配置 | 无 | 无 | 前端仅 localStorage，不存在后端调用 |

## 3. MVC 代码位置

新增目录：`internal/systemset`

| 层 | 文件 | 内容 |
| --- | --- | --- |
| Model | `model_config.go` | 机头机尾、定位开关、企业信息模型 |
| Model | `model_list.go` | 设备位置、分析、备用 IP、广播和通用关联模型 |
| Model | `errors.go` | 参数、缺失、单例冲突错误 |
| Repository | `repository.go` | 所有真实表查询、单例保存、事务导入 |
| Logic | `logic.go` | 字段校验、设备关联校验、旧中文解码、XLSX 解析和表头白名单 |
| Controller | `handler_config.go` | 3组单例配置的独立 GET/POST 方法 |
| Controller | `handler_list.go` | 4个独立列表方法 |
| Controller | `handler_upload.go` | 4个独立上传入口和公共上传流程 |
| Controller | `handler_file.go` | 广播文件 CRUD、系统说明下载 |
| Controller 公共部分 | `handler.go` | 超时、错误响应、操作者读取 |

装配和路由修改：

- `cmd/server/main.go`
- `internal/router/router.go`

每个方法都有中文职责注释；每个 Gin Handler 都有 `@Summary`、`@Tags`、参数和 `@Router` 注释。每条路由也有中文说明。

## 4. 单例配置接口

### 4.1 机头机尾 `/screen/headTailVideo`

数据库表：`s_mims_screen_head_tail_video`。

```json
{
  "uuid": "6f92fd4d-b7e7-4e9e-be4a-b500ec574181",
  "headDeviceUuid": "73cc80bc-0efc-456f-a997-3d5163c",
  "headSubType": "sub",
  "headDeviceIp": "192.168.1.65",
  "tailDeviceUuid": "caffa1a9-f2d3-480f-b7aa-1bd9489",
  "tailSubType": "sub",
  "tailDeviceIp": "192.168.1.67",
  "pollInterval": 60
}
```

用户提供了正在运行系统的配置，并已确认两个设备 UUID 在本地设备表真实存在，IP 分别完全对应 `.65` 和 `.67`。因此该配置已作为真实业务配置写入本地表，不是测试伪数据。首次 POST 可保留调用方提供的 UUID；未提供时后端生成 UUID，以后 POST 更新同一条。保存前会验证两个设备 UUID 都存在于 `s_mims_device`，码流只能为 `main`/`sub`，轮询时间为 1～86400 秒。成功返回：

```json
{"uuid":"配置UUID"}
```

`headDeviceIp` 和 `tailDeviceIp` 不属于 `s_mims_screen_head_tail_video` 字段。GET 使用 `headDeviceUuid`、`tailDeviceUuid` 两次 LEFT JOIN `s_mims_device.uuid`，实时读取 `s_mims_device.ip`。这样没有修改数据库字段，也不会重复存储可能过期的 IP。

### 4.2 相机定位开关 `/position/autoPositionSwitch`

数据库表：`s_mims_position_auto_switch`。当前真实值：

```json
{
  "uuid": "1bd195a2-15bd-42f1-be5e-714939712c26",
  "positionListenPort": 8218,
  "autoSwitch": 1,
  "freePreset": 1,
  "workingDirection": 0,
  "backSpragEnable": 1
}
```

POST 保留 UUID，只更新前端五个字段。开关和方向只能为 0/1，端口不超过 65535，预置位不能为负数。

### 4.3 企业信息 `/screen/companyInfo`

数据库表：`s_mims_screen_company_info`。当前有一条真实记录，UUID 为 `ae793d72-3514-4461-a6a4-77bc5b22d6d8`。数据库内容使用历史无反斜杠 `uXXXX` 编码，后端查询时解码为正常中文；例如企业名称当前返回“xx有限公司”、负责人返回“李四”。

POST 只更新 `name`、`address`、`code`、`person`、`overview`，保留真实 UUID，并按数据库 varchar 长度校验。

本次只用查询出的原值执行保存验证，没有改变企业内容。

## 5. 列表返回格式

设备位置、设备关联、位置分析、备用 IP 均返回前端要求的相同外层结构：

```json
{
  "total": 0,
  "infoList": []
}
```

字段与表的对应关系：

| 功能 | 数据库表 | 主要字段 |
| --- | --- | --- |
| 设备位置 | `s_mims_position_device` | `uuid, position, deviceIp` |
| 设备关联 | `s_mims_position_relation` | `uuid, position` 以及左右护帮、跟机、溜槽摄像头和预置位等全部字段 |
| 位置分析 | `s_mims_position_analysis` | `uuid, position, deviceId` |
| 备用 IP | `s_mims_standby_ip` | 两组 IP、ONVIF/SDK/RTSP 端口、RTSP 地址、active |

当前这四张表全部为 0 条，因此四个空数组是数据库真实结果，不是写死返回。

## 6. XLSX 上传规则

前端四个上传按钮都使用字段名 `uploadfile`，限制 `.xlsx` 和 2MB；后端重复执行相同安全校验。

导入行为：

1. 只解析首个工作表；
2. 第一行为表头；
3. 只接受对应表的中英文白名单字段；
4. 不执行 Excel 公式；
5. 每行生成真实 UUID v4；
6. 在事务中删除该配置表旧数据并插入全部新行；
7. 任一表头、格式或 SQL 错误会回滚，旧数据不丢失；
8. 空数据文件会把目标配置表清空，因此上传前需要人工确认文件内容。

当前没有用户提供的业务 XLSX 文件，本次没有伪造模板并写入空表。接口已完成，但真实导入内容仍缺少，需要用户提供正式数据文件。

## 7. 广播文件 CRUD

Gin 文件目录：`data/voice`。

- GET 返回 `{total, voiceFileList}`；单项为 `{fileName, desc}`，两个值都来自真实文件名；
- POST 接收 `uploadfile`，只允许 `.pcm`、最大 2MB；
- 同名文件不覆盖，返回参数错误；
- DELETE 使用前端 `id={fileName}`，拒绝目录穿越并只删除 PCM；
- 所有文件操作记录操作者、文件名和大小日志。

当前目录没有 PCM 文件，因此真实返回：

```json
{"total":0,"voiceFileList":[]}
```

数据库没有广播文件表，文件描述、上传人、时间、时长和校验值均无法持久化。这些属于缺失能力，后端没有伪造。

## 8. 系统使用说明

GET `/webMims/manualFile` 会依次查找：

- `data/manual/system-manual.pdf`
- `data/manual/system-manual.docx`
- `data/manual/system-manual.doc`

找到真实文件才下载；当前项目没有任何说明文件，因此返回 HTTP 404：

```json
{"msg":"配置或文件不存在"}
```

没有生成假说明文档，也没有返回空文件。要让按钮可用，还缺少一份正式说明文件。

## 9. RBAC 和 zap 日志

- 本模块所有18条路由统一要求权限 `500`；
- 缺少或无效 token 返回 HTTP 418；
- 有效用户没有 `500` 返回 HTTP 403；
- 所有查询记录操作者、配置 UUID 或返回数量；
- 所有保存记录操作者和关键业务字段；
- 上传记录文件名、类型和导入行数；
- 广播上传/删除记录文件名和大小；
- 参数错误、单例冲突、缺失文件、数据库错误均有 zap 日志；
- 全局请求日志继续记录方法、路径、状态码、耗时和客户端地址，不记录完整 token。

## 10. 本地 Vue `/vdm` 代理限制

`webconfigurationproject-main/vue.config.js` 中现有配置把：

```text
/webMims → http://127.0.0.1:8092
/vdm     → https://192.168.1.186:28087
```

因此本地浏览器通过 `localhost:8080/vdm/voicefile` 时，会被前端开发服务器转发到外部 VDM 硬件服务，而不是 Gin 8092。Gin 的 `/vdm/voicefile` 已实现并通过 `localhost:8092` 验证，但在“不修改前端”的要求下，不能改变这个代理目标。

这是当前广播标签仍可能超时的明确外部依赖，不是 Gin 路由缺失。生产环境需要由网关把 `/vdm/voicefile` 路由到 Gin，或者以后得到授权再修改本地代理；本次没有修改前端。

## 11. 写死、伪造和缺失数据汇总

### 写死规则

| 内容 | 来源 |
| --- | --- |
| RBAC `500` | 系统设置菜单现有权限 |
| PCM 最大 2MB | 前端上传组件现有限制 |
| XLSX 最大 2MB | 前端上传组件现有限制 |
| `main/sub` | 现有点播接口码流协议 |
| 说明文件三个固定名称 | 后端受控目录约定，数据库没有文件配置字段 |
| Excel 整表替换 | 页面没有单行新增、修改、删除按钮，只有上传 |

### 伪造数据

本次没有向任何系统设置表插入伪造数据，没有创建假设备、假企业、假PCM、假说明文档或假Excel记录。接口文档中的非真实 UUID 仅为协议示例。

### 当前缺失

1. 机头机尾配置现已有真实数据；两台设备当前状态均为 offline，接口不伪造在线状态，也不阻止保存布局配置。
2. 设备位置表为空，缺少正式 XLSX 数据。
3. 设备关联表为空，缺少正式 XLSX 数据。
4. 位置分析表为空，缺少正式 XLSX 数据。
5. 备用 IP 表为空，缺少正式 XLSX 数据。
6. 广播目录为空，且没有广播元数据表。
7. 系统说明文件不存在。
8. 页面配置只保存在每台浏览器 localStorage，数据库没有表，无法跨电脑或跨用户统一。
9. 单例表没有数据库唯一约束；后端发现多条时返回409，不猜测使用哪条。
10. 各配置表普遍缺少创建时间、修改时间、创建人、修改人、版本和审计历史。
11. `/vdm` 本地代理仍指向外部硬件服务。

## 12. 实际验证

- `gofmt`：通过；
- `go test ./...`：通过；
- 新版 Gin 已运行于8092；
- 通过8080代理验证全部 `/webMims` GET 接口均由原404变为正确200；
- 机头机尾接口返回用户提供的真实 UUID、两个设备 UUID、两个关联 IP、码流和60秒轮询时间；
- 定位开关返回数据库真实值，并使用原值POST成功；
- 企业信息正确解码中文，并使用原值POST成功；
- 四个列表均返回 `total=0, infoList=[]`；
- 不存在设备的机头机尾保存返回HTTP400；
- 无 token 请求返回HTTP418；
- 系统说明缺失返回HTTP404；
- 通过8092直接验证广播列表返回真实空数组；
- 8080 `/vdm` 请求因现有外部代理超时，已明确记录；
- 前端文件未修改；
- 数据库字段未修改，真实业务内容未被测试数据覆盖。

## 13. 2026-08-22：补全机头机尾设备 IP 和真实配置

最初本地 `s_mims_screen_head_tail_video` 为空，所以接口只能如实返回空字段；同时初版响应模型遗漏了在用网站返回的 `headDeviceIp`、`tailDeviceIp`。

本次修复内容：

- `HeadTailConfig` 增加 `headDeviceIp`、`tailDeviceIp` JSON 字段；
- Repository 使用机头、机尾 UUID 分别关联 `s_mims_device`；
- IP 始终从设备表实时查询，不向机头机尾表增加重复字段；
- 首次保存支持保留用户提供的真实配置 UUID；
- 用户给出的两个设备 UUID 和 IP 已逐一通过本地设备接口核对；
- 将用户给出的运行配置写入原空表；
- 通过 `http://localhost:8080` POST、GET 验证，最终返回的8个字段与用户提供的运行数据完全一致；
- zap 保存日志记录操作者、配置 UUID、机头 UUID、机尾 UUID；
- `go test ./...` 通过，前端和数据库结构均未修改。
