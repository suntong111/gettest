# API 20：设备 ONVIF 云台控制

## 1. 本次结果

本次只复现一个接口：

```text
POST /webMims/ptz
```

接口已经在当前 Gin 项目内完成，前端和数据库字段均未修改。它不是独立服务，也不监听新端口：前端仍请求 Gin `8092`，Gin 根据现有设备表连接摄像机自己的 ONVIF 端口。

```text
Vue -> Gin :8092 /webMims/ptz
    -> s_mims_device
    -> 当前 Gin 内嵌 use-go/onvif
    -> http://设备IP:port/onvif/device_service
    -> Media.GetProfiles
    -> PTZ.ContinuousMove / PTZ.Stop
```

PTZ 不经过 VMS `6633`、RTSP `554`、live_server、ZLMediaKit、`libdarknet.so`、`libx264.so.161` 或海康 HCNetSDK。

## 2. 原程序证据和客户端选择

原 `webMims_main` 内部包含：

```text
github.com/yakovlevdmv/goonvif
Media.GetProfiles
PTZ.ContinuousMove
PTZ.Stop
models.SetDevicePtz
models.PtzOnvifControl
```

原 `vms_main` 没有这组 PTZ 调用，因此原结构也是 webMims 进程直接连接摄像机，不是调用另一个 ONVIF 服务端口。

原 `yakovlevdmv/goonvif` 的确切提交版本无法从二进制恢复，当前实现使用它的维护增强分支：

```text
github.com/use-go/onvif v0.0.9
```

这是当前项目的 Go 依赖，编译进同一个 `webmims-api.exe`，不是另一个项目、类、进程或端口。海康 Linux HCNetSDK ZIP 未使用。

## 3. 前端请求和响应

前端现有请求保持不变：

```json
{
  "uuid": "73cc80bc-0efc-456f-a997-3d5163c",
  "cmd": "up",
  "step": false,
  "speed": 4,
  "stop": false
}
```

支持命令：`up、down、left、right、zoomIn、zoomOut`。

成功响应：

```http
HTTP/1.1 200 OK
Content-Type: application/json

{}
```

前端按下按钮发送 `stop=false`，松开或鼠标移出发送 `stop=true`，无需修改 Vue。

## 4. 原行为复现

速度使用从原二进制恢复的公式：

```go
onvifSpeed := float64(speed+1) * 0.1
```

| 前端档位 | ONVIF速度 |
| ---: | ---: |
| 1 | 0.2 |
| 4 | 0.5 |
| 7 | 0.8 |

| cmd | Pan X | Tilt Y | Zoom X |
| --- | ---: | ---: | ---: |
| `up` | 0 | `+speed` | 0 |
| `down` | 0 | `-speed` | 0 |
| `left` | `-speed` | 0 | 0 |
| `right` | `+speed` | 0 | 0 |
| `zoomIn` | 0 | 0 | `+speed` |
| `zoomOut` | 0 | 0 | `-speed` |

动作语义：

- `step=false, stop=false`：发送 `ContinuousMove`；
- `step=false, stop=true`：发送 `Stop`；
- `step=true`：发送 `ContinuousMove`，等待约100毫秒，再发送 `Stop`。

停止平移方向时只停止 `PanTilt`，停止变焦方向时只停止 `Zoom`。

## 5. 数据库字段对应

接口只执行参数化查询，不插入、不更新、不删除：

```sql
SELECT uuid, COALESCE(protocolType,''), COALESCE(manufacturer,''), COALESCE(ip,''),
       COALESCE(port,0), COALESCE(userName,''), COALESCE(password,'')
FROM s_mims_device
WHERE uuid = ?;
```

| 现有字段 | PTZ用途 |
| --- | --- |
| `uuid` | 查找前端选中的设备 |
| `protocolType` | 必须为 `onvif` |
| `manufacturer` | 前端现有 `hk/dh/zn/rtsp/other`，用于兼容模式和日志 |
| `ip` | 摄像机或NVR的ONVIF地址 |
| `port` | ONVIF HTTP端口，不是VMS、RTSP或海康SDK端口 |
| `userName/password` | ONVIF WS-Security鉴权 |

ProfileToken 和服务 XAddr 来自摄像机实时响应，只缓存在 Gin 内存中用于降低松开按钮时的停止延迟，不写数据库。连接字段变化后缓存自动重建；日志不记录密码或摘要。

### 5.1 海康、大华和其他固件兼容

兼容配置不新增表，也不增加字段。前端设备管理已经把厂家写入现有 `s_mims_device.manufacturer`：

| 前端值 | 含义 | 后端处理 |
| --- | --- | --- |
| `hk` | 海康 | 标准ONVIF，兼容 `hik/hikvision/海康` 历史值 |
| `dh` | 大华 | 标准ONVIF，兼容 `dahua/大华` 历史值 |
| `zn` | 佐安 | 标准ONVIF |
| `rtsp` | RTSP类设备 | 只有 `protocolType=onvif` 且设备支持PTZ时调用 |
| `other` | 第三方 | 通用ONVIF，未知历史值也归入此类 |

代码层已完成以下跨固件兼容：

1. 使用 `GetCapabilities` 返回的Media和PTZ服务XAddr，不写死海康或大华路径；
2. 多Profile时优先选择真正绑定 `PTZConfiguration` 的Profile；
3. 旧固件未返回PTZConfiguration时，回退到第一个有效ProfileToken；
4. 平移/俯仰只序列化 `PanTilt`，变焦只序列化 `Zoom`；
5. 不发送空Timeout和无关轴，避免严格固件返回参数错误；
6. Profile或服务地址失效时，清缓存、重新发现并自动重试一次；
7. 厂家或连接字段变化时自动重建会话；
8. 不识别的厂家仍按标准ONVIF处理，不切换到海康SDK。

当前数据库只读核对：`hk/onvif` 4台、`other/onvif` 7台，没有 `dh` 真实记录。因此大华目前完成的是代码与响应布局模拟兼容，不是大华实机固件认证。

## 6. Gin MVC和修改文件

PTZ生产代码严格控制为5个文件：

| 文件 | 作用 |
| --- | --- |
| `internal/ptz/model.go` | 请求、连接、速度模型和业务错误 |
| `internal/ptz/repository.go` | 按UUID读取现有设备表 |
| `internal/ptz/onvif_client.go` | ONVIF发现、鉴权、Profile、移动、停止和会话缓存 |
| `internal/ptz/logic.go` | 校验、速度公式、方向和step编排 |
| `internal/ptz/handler.go` | Gin接口、Swagger中文说明、错误响应和zap日志 |

测试文件 `internal/ptz/ptz_test.go` 不参与生产运行，验证速度公式及SOAP调用顺序。

现有文件修改：

| 文件 | 修改内容 |
| --- | --- |
| `config/config.go` | 新增 `ONVIF_REQUEST_TIMEOUT`，默认每次SOAP请求5秒 |
| `cmd/server/main.go` | 装配PTZ Repository、Client、Logic、Handler和RBAC |
| `internal/router/router.go` | 注册 `POST /webMims/ptz` |
| `internal/logmanage/audit.go` | 审计操作名称增加“云台控制” |
| `go.mod/go.sum` | 增加 `github.com/use-go/onvif v0.0.9` |
| `docs/api-17-original-ptz-video-reproduction-plan.md` | 更新PTZ语义和实施进度 |

所有新增方法均有中文注释，Handler包含Gin/Swagger接口注释。

## 7. RBAC和错误响应

允许拥有 `200`（区域组态）、`800`（主页大屏）、`810`（监控大屏）任一权限的登录用户调用。

| HTTP | 场景 | 响应msg |
| ---: | --- | --- |
| 400 | JSON、cmd或speed不合法 | `云台命令或速度参数不合法` |
| 404 | UUID不存在 | `设备不存在` |
| 409 | 协议不是ONVIF | `该设备未配置ONVIF协议` |
| 422 | IP、端口或鉴权不完整 | `设备ONVIF连接信息不完整` |
| 502 | 连接、鉴权、Profile、SOAP Fault或PTZ失败 | 对应ONVIF失败信息 |
| 504 | 请求Context超时 | `设备ONVIF请求超时` |
| 418/403 | 登录失效/无权限 | 沿用现有RBAC格式 |

接口不会在摄像机离线时返回伪造的200。

## 8. zap和审计日志

业务日志记录：

```text
operator、device_uuid、manufacturer、cmd、speed、step、stop、onvif_speed、duration、result/error
```

通用请求日志同时记录方法、路径、状态、响应字节和耗时；`sys_log`审计名称为“云台控制”。明确不记录设备密码、Authorization/WS-Security头、完整SOAP报文或完整JWT。

本地真实失败日志已验证：海康设备 `c8ad5e8f-b678-456d-8e24-6bf26e060f3e` 配置状态为 `offline`，地址为 `190.168.1.100:80`。测试只发送安全的 `stop=true`；首次5秒连接失败后自动重新发现一次，总计约10秒返回502。没有发送移动命令，也没有把失败冒充成功。

## 9. 测试和构建

执行：

```text
go test ./internal/... ./cmd/... ./config
go build ./cmd/server
```

结果全部通过。SOAP模拟器验证了：

```text
GetCapabilities -> GetProfiles -> ContinuousMove失败
-> 清理会话并重新GetCapabilities/GetProfiles
-> ContinuousMove成功 -> Stop
```

兼容测试还覆盖：海康式多Profile优先PTZ Profile、大华旧式缺PTZConfiguration时回退有效Token、SOAP只发送当前控制轴、厂家别名归一化。

模拟数据 `device-1`、`profile-1` 只存在于 `_test.go`，不进入数据库或正式接口响应。

| HTTP实际验证场景 | 结果 |
| --- | ---: |
| 无Token | 418 |
| `speed=8` | 400 |
| UUID不存在 | 404 |
| 数据库离线海康设备，只发Stop并重试发现一次 | 502，约10秒 |

## 10. 哪些数据没有、哪些是固定或模拟的

没有的数据/证据：

- 没有一台当前可连接并允许联调的真实ONVIF摄像机；
- 没有真实摄像机返回的Capabilities、ProfileToken和PTZ能力范围；
- 没有证明数据库 `190.168.1.100:80` 是正确现场地址；
- 没有海康、大华真实设备完成实机固件认证；代码级兼容和两类响应布局模拟已完成；
- 无法恢复老 `yakovlevdmv/goonvif` 的准确提交版本。

固定但有证据的规则：

- 六个cmd和speed 1到7来自现有Vue；
- `(speed+1)*0.1` 和100毫秒step来自原二进制；
- RBAC编号来自三个实际消费PTZ组件的页面权限。

厂家兼容使用现有 `manufacturer` 字段，不新增兼容字段或厂家表。以后只有拿到明确型号的非标准响应证据时，才增加受控后端quirk配置，不能把SOAP报文或SDK运行状态塞进设备表。

仅测试模拟：测试服务器、`device-1`、`profile-1` 和SOAP成功响应。正式代码没有写死设备UUID、IP、用户名、密码、ProfileToken或成功结果。

## 11. 后期真实硬件对接

以海康摄像机为例：

1. 在摄像机管理页面启用ONVIF；
2. 创建允许PTZ控制的ONVIF用户；
3. 确认ONVIF端口，常见为80，但以设备配置为准；
4. 将真实连接参数保存到现有设备表，协议设为 `onvif`；
5. 确保Gin主机能访问该IP和端口；
6. 先发送 `stop=true` 验证Capabilities和Profile；
7. 再用 `speed=1` 短时间测试方向和变焦；
8. 检查zap日志和摄像机实际动作；
9. 如果某设备ONVIF PTZ不兼容，再增加厂商适配器，不改前端协议。

## 12. 下一项

按API 17顺序，下一个接口是 `GET /webMims/preset`。它应复用同一ONVIF连接和Profile，实时调用 `GetPresets`，不能写死或伪造预置位。必须等本接口审核通过后再实施。
