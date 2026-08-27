# API 19：设备管理 CRUD 复现

## 1. 本次完成范围

本次只修改 Gin 后端和文档，没有修改 `webconfigurationproject-main` 下的任何 Vue 文件，也没有修改数据库字段。

已完成设备管理页面实际调用的四个接口：

| 方法 | 路径 | 用途 | 权限 |
| --- | --- | --- | --- |
| `GET` | `/webMims/device` | 分页查询设备 | `300` 设备管理 |
| `POST` | `/webMims/device` | 新增设备 | `300` 设备管理 |
| `PUT` | `/webMims/device` | 修改设备 | `300` 设备管理 |
| `DELETE` | `/webMims/device?id={uuid}` | 删除设备 | `300` 设备管理 |

同一页面使用的 `GET /webMims/vms` 也与以上接口共用权限 `300`。未登录或 token 失效返回 HTTP 418，没有设备管理权限返回 HTTP 403。

`/webMims/vms` 在原系统中是读取配置文件中的 VMS/IMS 节点候选项，并不是数据库资源管理页面，所以只有 GET，不应为它伪造 POST/PUT/DELETE。该接口的原包证据和实现见 `api-18-vms-node-list.md`。

## 2. 原 `webMims_main` 对照结果

在已部署到本地 Ubuntu 的原始升级包上，以复制的 `webMimsdb` 进行了黑盒 CRUD 请求，确认原程序行为如下：

1. `POST`、`PUT`、`DELETE` 成功响应均为 `{"result":"success"}`；
2. 新增设备时原程序生成 UUID，并写入 `createTime/modifyTime`；
3. 无法连接的 ONVIF 地址不会阻止新增，设备仍会保存为 `offline`；
4. 修改设备时保留运行状态，更新设备连接信息；
5. 删除参数名为 `id`，值是设备 `uuid`；
6. 原程序实测没有保存请求中的 `alarmLevel`，但当前数据库已有该字段，当前 Vue 表单又将其设为必填。

本次复现保持原接口成功响应和“硬件离线仍可保存”的行为。UUID 改用标准 UUID v4；`alarmLevel` 按当前前端和现有数据库真实保存。这两点是明确的兼容修正，不是伪造数据。

## 3. MVC 文件及职责

设备模块严格收敛为 5 个 Go 文件：

| 文件 | 作用 |
| --- | --- |
| `internal/device/model.go` | 设备响应、分页条件和新增/修改表单模型 |
| `internal/device/repository.go` | 设备关联查询、区域检查、引用检查和数据库 CRUD |
| `internal/device/logic.go` | 参数规则、UUID、区域校验和删除保护 |
| `internal/device/handler.go` | 四个独立 Gin 方法、HTTP 响应、Swagger 注释和 zap 日志 |
| `internal/device/errors.go` | 设备模块业务错误 |

其他修改：

- `internal/router/router.go`：注册四个设备路由，将设备 CRUD 和 `/webMims/vms` 统一挂到权限 `300`；
- `cmd/server/main.go`：新增 `device.Logic` 装配，使调用链变为 `Handler -> Logic -> Repository -> MySQL`。

所有本次新增或修改的方法均添加了中文注释，四个接口方法添加了 Gin/Swagger 注释。

## 4. 数据库写入和关联

没有新增表或字段。主表仍为 `s_mims_device`：

| JSON 字段 | 数据库字段 | 处理方式 |
| --- | --- | --- |
| `uuid` | `uuid` | 新增时后端生成标准 UUID v4；修改时必填 |
| `deviceId` | `deviceId` | 允许为空，等待真实 ONVIF/VMS 注册结果 |
| `channelNum` | `channelNum` | 原样保存 |
| `protocolType` | `protocolType` | 当前前端只允许 `onvif` |
| `ip/port` | `ip/port` | ONVIF 设备连接地址 |
| `userName/password` | 同名字段 | 原样保存，日志绝不记录密码 |
| `deviceName/deviceType/manufacturer` | 同名字段 | 原样保存 |
| `vmsUrl` | `vmsUrl` | VMS HTTP 节点，例如 `127.0.0.1:6633`，不是 RTSP 地址 |
| `analysisType` | `analysisType` | 允许 0～3 |
| `nvrIp/nvrPassword/nvrChannel` | 同名字段 | NVR 可选配置 |
| `alarmLevel` | `alarmLevel` | 按当前 Vue 规则保存 1～4 |
| `placeId` | `placeId` | 保存前检查 `bss_place` 是否存在 |
| 无前端输入 | `status` | 新增时写入 `offline` |
| 无前端输入 | `createTime/modifyTime` | 数据库 `NOW()`；修改只刷新 `modifyTime` |

查询继续关联：

- `bss_place.name -> placeName`；
- `s_mims_behavior_job.uuid -> jobUuId`。

设备 IP 不做唯一校验。NVR 的多个通道可能共用一个 IP，如果强制唯一会破坏真实设备数据。

删除前会统计以下真实引用；只要任一引用存在就返回 HTTP 409，不删除主表：

- `s_mims_behavior_job.deviceUuid`；
- `s_mims_screen_video.deviceUuid`；
- `s_mims_screen_head_tail_video.headDeviceUuid/tailDeviceUuid`；
- `s_mims_screen_last_alarm_video.deviceUuid`。

数据库本身没有这些外键约束，因此该检查由 Logic 和 Repository 明确完成。

## 5. 请求与响应

### 5.1 新增

```http
POST /webMims/device
token: {jwt}
Content-Type: application/json
```

```json
{
  "channelNum": 1,
  "protocolType": "onvif",
  "ip": "192.168.1.65",
  "port": 80,
  "userName": "admin",
  "password": "设备密码",
  "deviceName": "65号摄像机",
  "deviceType": "ipc",
  "manufacturer": "hk",
  "vmsUrl": "127.0.0.1:6633",
  "analysisType": 2,
  "nvrIp": "",
  "nvrPassword": "",
  "nvrChannel": 0,
  "alarmLevel": 2,
  "placeId": "区域ID"
}
```

成功：

```json
{"result":"success"}
```

### 5.2 修改

`PUT /webMims/device` 使用相同 JSON，并额外要求 `uuid`。接口不接收前端覆盖 `status`，避免把实际离线设备伪造为在线。

当前 Vue 在 `jobUuId` 非空时会阻止修改。后端也会再次查询 `s_mims_behavior_job`；设备已配置规则时返回 HTTP 409，避免绕过页面直接修改任务依赖的设备连接参数。

### 5.3 删除

```http
DELETE /webMims/device?id={设备UUID}
token: {jwt}
```

成功同样返回 `{"result":"success"}`。

错误响应：

| HTTP | 场景 |
| --- | --- |
| 400 | JSON、IP、端口、枚举、VMS 地址或区域参数不正确 |
| 404 | 修改/删除的设备不存在 |
| 409 | 修改的设备已配置规则，或删除的设备仍被任务/监控画面引用 |
| 418 | token 缺失或失效 |
| 403 | 用户没有权限 `300` |
| 500 | 数据库或服务内部异常 |

## 6. zap 日志

每个接口都有独立业务日志：

- 列表成功：操作者、总数、返回数量、过滤条件；
- 新增成功：操作者、设备 UUID、名称、IP、分析类型；
- 修改成功：操作者、设备 UUID、名称、IP、分析类型；
- 删除成功：操作者、设备 UUID；
- 参数或业务冲突：Warn；
- 数据库异常：Error。

日志不记录 `password`、`nvrPassword`、JWT 或完整请求体。通用请求日志仍记录方法、路径、状态、耗时和 request ID。

## 7. 没有、写死和伪造的数据

### 当前没有的数据或能力

- `deviceId` 的真实生成/映射规则仍未确认；新增时不伪造，保持空字符串；
- 没有后台 ONVIF 在线状态轮询任务，`status` 暂不会自动从 `offline` 更新为 `online`；
- 没有在新增时调用 ONVIF 获取设备信息、Profile 或 RTSP 地址；
- 没有在设备修改后通知 VMS 清除旧注册或停止旧流；
- 没有可确认的“当前正在播放流”持久表，因此删除保护只能覆盖现有四类数据库引用；
- 真实摄像机的 ONVIF 端口、厂商命令差异仍需硬件联调。

### 固定规则，但不是伪造业务数据

- 新设备 `status='offline'`：这是安全初始状态，也与原包离线新增实测一致；
- 成功响应 `result='success'`：是原接口协议；
- 设备类型、厂商、协议、分析类型和报警等级允许值：直接来自未修改的 Vue 常量；
- 权限编号 `300`：来自现有设备管理 RBAC 定义。

### 本次未伪造

- 未生成虚假 `deviceId`；
- 未把不可达摄像机标成在线；
- 未生成 RTSP、RTMP、FLV 或 HLS 地址；
- 未增加演示设备、区域或任务；
- 接口联调创建的临时设备已通过 DELETE 删除，数据库残留为 0。

## 8. 后期硬件/VMS 对接方法

设备 CRUD 只负责管理连接资料，真正硬件链路应独立实现，避免一次表单保存被摄像机网络超时卡死：

1. 新增设备保存为 `offline`；
2. 独立状态服务读取 `ip/port/userName/password/protocolType`；
3. 使用 ONVIF `GetDeviceInformation/GetCapabilities/GetProfiles` 探测设备；
4. 探测成功后保存真实 `deviceId` 并更新 `status='online'`，失败保持 `offline`；
5. PTZ 接口按 UUID 读取同一套 ONVIF 连接字段，直接调用摄像机；
6. 点播接口按 UUID 读取 `deviceId/channelNum/vmsUrl`，调用 `POST http://{vmsUrl}/vms/live`；
7. VMS 从设备获取 RTSP/GB28181 流并推送到 `live_server`，Gin 只在 VMS 确认成功后返回 `{rtmp,httpFlv,hls}`；
8. 修改设备连接字段后，应让状态服务重新探测，并让 VMS 失效旧设备会话；
9. 设备删除前除现有数据库引用外，后续还应询问 VMS 是否存在活动流并先停止流。

ZLMediaKit 只能作为另一种媒体后端。原升级包已证明的主要链路是原 `vms_server -> live_server`，不能仅凭线上 URL 格式就认定其内部是 ZLMediaKit。

## 9. 实际验证

2026-08-24 在当前本地 MySQL 和临时端口 `127.0.0.1:18092` 验证：

- `go test ./...` 全部通过；
- 未带 token 查询设备返回 HTTP 418；
- admin 登录后拥有权限 `300`；
- POST 返回 `success`，生成标准 UUID，写入 `status=offline`、`alarmLevel=2`；
- GET 能查到新增设备及区域名称；
- PUT 返回 `success`，IP、通道和 `alarmLevel=3` 均真实更新；
- DELETE 返回 `success`；
- 最终用测试关键字查询 `total=0`，无测试设备残留。

验证完成后已停止 `8092` 上修改前的旧 Gin 进程，并用当前代码重新启动。当前 `http://127.0.0.1:8092` 已加载四个设备路由；再次验证未带 token 为 418，admin 带 token 查询为 200、真实总数为 10。

## 10. 下一步

按照 `api-17` 的逐个审核顺序，下一个应实现 `POST /webMims/ptz`。它需要读取本次设备表保存的 ONVIF 参数并实现按下移动、松开停止；在没有真实摄像机时不能伪造 PTZ 成功。
