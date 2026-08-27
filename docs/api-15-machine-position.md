# API 15：采煤机位置与联动摄像机

## 1. 接口用途

```http
GET /webMims/position/machinePosition
```

该接口用于页面首次加载时取得：

- 采煤机最新位置；
- 运行方向；
- 定位数据是否超时；
- 当前前护帮、后护帮相机；
- 1～4 路跟机相机；
- 1～4 路顺槽支架相机。

它不是 ZLMediaKit、RTSP 或视频转码接口。它只负责“当前位置应该选择哪些摄像机”。前端拿到设备 UUID 后，再调用 `POST /webMims/video`，后者才负责 RTSP 和媒体服务点播。

```text
定位硬件 -> machinePosition -> 选择设备 UUID -> /webMims/video -> RTSP/ZLMediaKit -> HTTP-FLV
```

## 2. 页面是否存在

页面和组件都存在，不是缺少 Vue 页面：

- `/oneScreen`：前护帮、报警等联动；
- `/threeScreen`：跟机相机联动；
- `/fourScreen`：顺槽支架相机联动；
- `/fiveScreen`：前/后护帮和跟机联动；
- 组态 `Status` 组件：显示位置、方向和状态；
- 组态 `MonitorPlayer` 组件：按位置消息切换跟机设备。

前端首次加载调用 GET，后续实时变化依赖 WebSocket 的 `wst="machinePosition"` 消息。本次未修改任何前端文件。

## 3. 前端契约

响应严格保持：

```json
{
  "machinePosition": 1,
  "direction": 1,
  "machineStatus": "outTime",
  "spragPosition": 2,
  "spragDeviceUuid": "设备UUID",
  "spragDeviceIp": "192.168.1.67",
  "spragDeviceStatus": "offline",
  "backSpragPosition": 4,
  "backSpragDeviceUuid": "设备UUID",
  "backSpragDeviceIp": "192.168.1.65",
  "backSpragDeviceStatus": "offline",
  "trace1DeviceUuid": "设备UUID",
  "trace2DeviceUuid": "",
  "trace3DeviceUuid": "",
  "trace4DeviceUuid": "",
  "chute1DeviceUuid": "",
  "chute2DeviceUuid": "",
  "chute3DeviceUuid": "",
  "chute4DeviceUuid": ""
}
```

不增加 `data`、`list` 或 `msg` 外层。

## 4. 数据库关联

### 4.1 定位状态

`s_mims_position_machine`：

| 字段 | 返回字段 | 规则 |
| --- | --- | --- |
| `position` | `machinePosition` | 最新 `receiveTime` 的位置 |
| `direction` | `direction` | 约定 0 停止、1 向左、2 向右 |
| `receiveTime` | `machineStatus` | 距当前不超过 5 秒为 `normal`，否则 `outTime` |

### 4.2 位置关系

`s_mims_position_relation.position` 与煤机位置匹配。方向为 2 时使用 `right*` 字段，其余使用 `left*` 字段：

- `FrontSprag` → `spragPosition`；
- `BackSprag` → `backSpragPosition`；
- `Trace1～4` → `trace1DeviceUuid～trace4DeviceUuid`；
- `Chute1～4` → `chute1DeviceUuid～chute4DeviceUuid`。

这些字段保存的是设备“位置编号”，不是设备 UUID。

### 4.3 位置到摄像机

```text
s_mims_position_relation 的相机位置编号
  -> s_mims_position_device.position
  -> s_mims_position_device.deviceIp
  -> s_mims_device.ip
  -> s_mims_device.uuid/status
```

设备不存在或关系未配置时返回空字符串，不伪造 UUID。

## 5. 本地数据库真实状态

### 有数据

`s_mims_position_machine` 当前 1 条：

```text
uuid=aaaaaaaa122
position=1
direction=0
receiveTime=2025-09-12 17:08:02
```

因此当前真实状态必然是 `machineStatus="outTime"`。

`s_mims_position_auto_switch` 当前配置：

```text
positionListenPort=8218
autoSwitch=1
freePreset=1
workingDirection=0
backSpragEnable=1
```

### 缺少数据

- `s_mims_position_relation`：0 条；
- `s_mims_position_device`：0 条；
- `s_mims_position_analysis`：0 条；
- `s_mims_position_machine_record`：0 条。

所以本地当前不能关联出正式响应中的位置 2、位置 4以及相关设备 UUID。正式响应提供了目标格式，但不能在没有关系表数据时作为数据库真实值写死。

## 6. 当前真实响应

在现有数据库下，接口应返回：

```json
{
  "machinePosition": 1,
  "direction": 0,
  "machineStatus": "outTime",
  "spragPosition": 0,
  "spragDeviceUuid": "",
  "spragDeviceIp": "",
  "spragDeviceStatus": "",
  "backSpragPosition": 0,
  "backSpragDeviceUuid": "",
  "backSpragDeviceIp": "",
  "backSpragDeviceStatus": "",
  "trace1DeviceUuid": "",
  "trace2DeviceUuid": "",
  "trace3DeviceUuid": "",
  "trace4DeviceUuid": "",
  "chute1DeviceUuid": "",
  "chute2DeviceUuid": "",
  "chute3DeviceUuid": "",
  "chute4DeviceUuid": ""
}
```

## 7. CRUD 范围

现有前端对 `machinePosition` 只有 GET，没有 POST、PUT、DELETE按钮或 API：

- 位置是硬件实时状态，不应允许普通页面手工新增或删除；
- 位置关系、设备位置和位置分析由系统设置页面的 Excel 上传接口维护；
- 本次只实现前端实际调用的独立 GET；
- 未编造页面不会调用的 CRUD。

硬件写入接口不能在协议未知时直接开放，否则会产生伪造位置。后续明确硬件协议后，应做独立接入模块，不与这个查询 Controller 混写。

## 8. RBAC

GET 允许以下任一权限：

| 权限 | 用途 |
| --- | --- |
| `810` | 一屏、三屏、四屏、五屏监控页面 |
| `800` | 主页组态 Status/MonitorPlayer 组件 |

缺少 token 或 token 失效返回 418；没有权限返回 403。

## 9. MVC 代码位置

独立目录 `internal/machineposition`：

| 层 | 文件 | 职责 |
| --- | --- | --- |
| Model | `model_response.go` | 严格前端响应模型 |
| Model | `model_entity.go` | 定位、关系、摄像机数据库模型 |
| Repository | `repository.go` | 四张表的查询和关联 |
| Logic | `logic.go` | 5 秒超时、方向关系、设备组装 |
| Controller 公共 | `handler.go` | 超时、错误、操作者 |
| Controller GET | `handler_get.go` | 独立 Gin 方法和 Swagger 中文注释 |
| 错误 | `errors.go` | 独立业务错误 |
| 路由 | `internal/router/router.go` | GET 路由与 RBAC |
| 装配 | `cmd/server/main.go` | Repository、Logic、Handler 注入 |

所有方法均有中文职责注释，Gin 方法有 `@Summary/@Tags/@Success/@Failure/@Router` 注释。

## 10. zap 与审计日志

成功日志记录：

- 操作者；
- 采煤机位置；
- 方向；
- `normal/outTime`；
- 前、后护帮设备 UUID。

全局日志记录方法、路径、状态码、IP和耗时。`sys_log` 操作名称增加“采煤机位置查询”。日志不记录设备密码。

## 11. 后期硬件接入方式

现有配置的 `positionListenPort=8218` 强烈表明原系统可能通过 TCP/UDP 端口监听定位硬件，但当前仓库没有报文协议、校验方式、字节序、设备编号或断线规则，因此目前无法安全实现真实监听。

拿到硬件协议后建议新增独立 `internal/positioningateway`：

1. 监听配置表中的 8218 端口，或提供只对内网开放的硬件回调接口；
2. 校验报文长度、帧头、设备编号、CRC/签名和位置范围；
3. 解析 `position/direction/deviceTime`；
4. 在事务中更新 `s_mims_position_machine.position/direction/receiveTime=NOW()`；
5. 启停变化写入 `s_mims_position_machine_record`；
6. 调用与 GET 相同的 Logic 组装完整响应；
7. 通过 `/ws` 广播：

```json
{
  "wst": "machinePosition",
  "data": {
    "machinePosition": 1,
    "direction": 1,
    "machineStatus": "normal"
  }
}
```

8. 前端收到消息后自动切换设备 UUID，再调用 `/webMims/video`；
9. ZLMediaKit 仅参与最后的视频 RTSP 转换，不参与定位报文接收。

硬件接入前必须确认：TCP 还是 UDP、报文示例、CRC规则、方向编码、位置范围、发送周期、断线阈值以及是否有多台采煤机。

## 12. 伪造、写死与差异记录

### 没有伪造

- 没有把正式示例的 `direction=1` 覆盖数据库真实的 `direction=0`；
- 没有写死前护帮位置 2、后护帮位置 4；
- 没有写死 `caffa...` 或 `73cc...` 设备 UUID；
- 没有伪造硬件最新上报时间；
- 没有虚构 ZLMediaKit 与定位硬件直接关联。

### 固定业务规则

- 超过 5 秒未收到定位数据为 `outTime`，来源是现有前端 socket 注释；
- 方向 2 选 right 关系，其余选 left；
- 空关系返回 0 和空字符串，保证前端字段稳定。

### 与正式响应的当前差异

差异全部来自本地关系配置为空和硬件数据陈旧；补齐 `positionRelation/devicePosition` 并接入实时定位硬件后，接口可自然得到正式格式，无需修改前端或 Handler。
