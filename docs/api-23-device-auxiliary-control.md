# API 23：摄像机雨刷与灯光辅助控制

## 1. 本次结论

本次只复现一个接口：

```text
POST /webMims/auxiliary
```

前端没有修改，数据库字段没有修改。接口已按原 `webMims` 二进制的调用方式实现为：

```text
Vue
  -> Gin POST /webMims/auxiliary
  -> 按 uuid 查询 s_mims_device
  -> use-go/onvif
  -> ONVIF Device.SendAuxiliaryCommand
  -> 摄像机 Device 服务
```

该接口不经过 VMS、ZLMediaKit、RTSP 或海康 HCNetSDK，也不需要 PTZ `ProfileToken`。

## 2. 原程序和前端证据

原 `webMims_main` 二进制中已确认以下符号和报文标签：

```text
Device.SendAuxiliaryCommand
clients.SetOnvifAuxiliaryCommand
models.PostAuxiliaryCommandSet
xml:"tds:SendAuxiliaryCommand"
xml:"tds:AuxiliaryCommand"
```

其中 `tds` 是 ONVIF Device WSDL 命名空间，证明原程序调用 Device 服务，而不是 PTZ 服务。

现有 Vue 在三处使用相同协议，实际只发送：

```json
{"uuid":"设备UUID","cmd":"tt:Wiper|on"}
```

四个已证实命令为：

```text
tt:Wiper|on
tt:Wiper|off
tt:IRLamper|on
tt:IRLamper|off
```

Vue 只在 HTTP 成功后切换本地按钮状态，不读取响应字段。因此成功响应严格保持原页面可接受的空对象：

```json
{}
```

## 3. 请求、响应与错误

### 3.1 请求

```http
POST /webMims/auxiliary
token: 登录返回的JWT
Content-Type: application/json
```

```json
{
  "uuid": "93c2b7fa-55d2-4ae7-a614-543f1d9e1983",
  "cmd": "tt:Wiper|off"
}
```

### 3.2 成功响应

```http
HTTP/1.1 200 OK
```

```json
{}
```

只有摄像机真实接受 ONVIF 命令时才返回 200，不会伪造成功。

### 3.3 错误响应

| HTTP | 场景 |
| --- | --- |
| 400 | JSON、UUID 或命令不合法；命令不在四项白名单 |
| 403 | 当前用户没有 `200/800/810` 中任一权限 |
| 404 | UUID 在设备表中不存在 |
| 409 | 设备不是 ONVIF 协议 |
| 418 | token 缺失、失效或用户失效 |
| 422 | IP、端口、用户名或密码不完整 |
| 502 | 摄像机拒绝/不支持辅助命令或 ONVIF 调用失败 |
| 504 | ONVIF 请求超时 |

## 4. MVC 与代码变更

`auxiliary` 生产模块严格为 5 个 Go 文件：

| 层 | 文件 | 职责 |
| --- | --- | --- |
| Model | `internal/auxiliary/model.go` | 请求、设备连接、结果和模块错误 |
| Repository | `internal/auxiliary/repository.go` | 按 UUID 读取设备连接字段 |
| Logic | `internal/auxiliary/logic.go` | 参数白名单、协议和连接校验、硬件调用编排 |
| ONVIF 适配 | `internal/auxiliary/onvif_client.go` | 复用共享 ONVIF Client，并隔离底层错误 |
| Controller | `internal/auxiliary/handler.go` | Gin、超时、返回格式、Swagger 注释和 zap 日志 |

共享代码的必要修改：

| 文件 | 修改 |
| --- | --- |
| `internal/ptz/onvif_client.go` | 增加 `AuxiliaryCommander` 和 `SendAuxiliaryCommand`；直接调用 Device 服务，不获取 ProfileToken |
| `internal/router/router.go` | 注册 `POST /webMims/auxiliary` 和独立 RBAC |
| `cmd/server/main.go` | 装配 Repository、Logic、适配器和 Handler |
| `internal/auxiliary/auxiliary_test.go` | 验证四项白名单和厂家归一化 |
| `internal/ptz/ptz_test.go` | 用本地 SOAP 服务验证 Device 路由、命令内容及不存在 ProfileToken |
| `internal/ptz/hardware_probe_test.go` | 提供只在环境变量存在时运行的真实硬件辅助命令探测，不保存密码 |

所有新增公开类型、方法和内部方法均有中文注释；Controller 有完整 Gin/Swagger 注释。

## 5. 数据库字段对应

Repository 只查询现有 `s_mims_device`，没有新增或修改字段：

| 接口含义 | 数据库字段 | 用途 |
| --- | --- | --- |
| 设备标识 | `uuid` | 定位设备记录 |
| 协议 | `protocolType` | 必须为 `onvif` |
| 厂家 | `manufacturer` | 日志和兼容性归一化，不改变报文 |
| 摄像机地址 | `ip` | ONVIF Device 地址 |
| ONVIF 端口 | `port` | 与 IP 组成 Device 服务入口 |
| 用户 | `userName` | WS-Security/Digest 认证 |
| 密码 | `password` | WS-Security/Digest 认证，禁止写日志 |

辅助开关状态没有写入数据库。真实状态由摄像机持有，而且原接口没有查询雨刷/灯光状态的证据；如果把按钮状态写数据库，会产生设备已拒绝命令但数据库显示开启的假状态。

## 6. 哪些数据是真实、固定、缺失或伪造

### 6.1 真实数据

- `uuid`、`cmd` 来自现有 Vue 请求；
- IP、端口、协议、厂家、用户名和密码来自现有设备表；
- HTTP 200/502 取决于摄像机真实 ONVIF 响应；
- 操作者来自 token 和 RBAC；
- 真机 SOAP Fault 来自 `192.168.100.120`。

### 6.2 固定协议值

- 四个命令字符串是原 Vue 已写明、原接口需要透传的协议值；
- 成功响应 `{}` 是前端合同，不是伪造业务数据；
- 权限集合 `200/800/810` 对应区域组态、主页和监控大屏的现有调用范围。

### 6.3 伪造数据

本接口没有伪造数据，没有写死摄像机成功，也没有写死雨刷或灯光状态。

### 6.4 仍缺少的数据或能力

- 当前数据库没有雨刷/灯光实时状态字段，原程序也没有状态查询接口证据；
- 当前 Vue 的按钮状态是页面内存状态，刷新页面后可能与硬件不同；
- 尚无一台真实支持 `tt:Wiper|...` 或 `tt:IRLamper|...` 的摄像机完成 HTTP 200 验证；
- 尚未取得大华、佐安和其他海康型号的辅助命令能力清单；
- 当前提供的海康摄像机明确不支持该命令，不能据此宣称所有海康都不支持；
- 海康 ISAPI、HCNetSDK 或厂商私有命令不是原接口已证实的实现，本次没有擅自增加回退路径。

## 7. RBAC 与 zap 日志

接口允许拥有 `200`、`800`、`810` 中任一权限的登录用户调用。

每次请求同时产生通用 HTTP 日志和辅助控制业务日志。业务日志记录：

```text
operator
device_uuid
cmd
manufacturer
duration
成功或归一化后的失败类型
```

日志不会记录设备密码、JWT、SOAP 鉴权头或带凭据 URL。已验证日志事件：

```text
auxiliary validation failed
auxiliary control failed
auxiliary control succeeded（仅硬件真实成功时）
```

## 8. 测试结果

### 8.1 自动测试

```text
go test ./...
```

全量通过。覆盖内容包括：

- 四个命令全部进入白名单；
- 其他命令和大小写变体被拒绝；
- 厂家历史值归一化；
- SOAP 请求发往 Device 服务；
- SOAP 中包含真实 AuxiliaryCommand；
- SOAP 中不包含 PTZ ProfileToken；
- 路由和服务可构建启动。

### 8.2 Gin 与真实海康测试

设备：数据库 UUID `93c2b7fa-55d2-4ae7-a614-543f1d9e1983`，IP `192.168.100.120`。账号密码只从数据库读取，未写入文档或日志。

| 用例 | 结果 |
| --- | --- |
| 不带 token | 418 |
| `tt:Reboot|on` | 400，白名单拦截，未发送给设备 |
| `tt:Wiper|on` | 502 |
| `tt:Wiper|off` | 502 |
| `tt:IRLamper|on` | 502 |
| `tt:IRLamper|off` | 502 |

进一步直读摄像机 SOAP Fault 得到：

```text
ter:InvalidArgVal
ter:AuxiliaryDataNotSupported
The requested AuxiliaryCommand is not supported.
```

所以该真机失败原因是当前型号不支持原命令，不是账号认证失败、ONVIF 未开启、端口错误或 Gin 路由错误。四次测试最终均补发了 `off`，但设备同样明确拒绝，不存在遗留的成功开启动作。

## 9. 后期硬件对接方式

1. 通过设备管理页把摄像机真实 `ip/port/userName/password/protocolType=onvif` 保存到现有设备表；
2. 使用该设备 UUID 调用本接口；
3. 只有摄像机接受 `Device.SendAuxiliaryCommand` 才会返回 200；
4. 新型号接入前先运行环境变量控制的 `TestHardwareAuxiliaryProbe`，不得把密码写入代码；
5. 若某厂家只支持 PTZ Auxiliary、ISAPI 或 SDK，需要先取得原系统/设备协议证据，再新增明确的厂家适配器并单独审核，不能静默把一种协议改成另一种协议；
6. 若未来需要展示真实开关状态，应新增硬件状态查询方案，不应把 Vue 本地状态直接持久化。

## 10. 下一项

按 `api-17-original-ptz-video-reproduction-plan.md` 的既定顺序，下一项是完成独立 VMS 的 `POST /vms/live` 协议联调，确认 `deviceId/channelId/subtype`、鉴权和真实成功响应；审核通过后才修改 Gin 的 `POST /webMims/video`。本次没有改视频接口。
