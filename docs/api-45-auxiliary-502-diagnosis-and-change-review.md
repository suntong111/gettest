# `/webMims/auxiliary` 502 诊断与待确认修改方案

## 1. 本次边界

本次只排查并记录原因，没有修改前端、Gin 业务代码、VMS、`live-server1`、ZLMediaKit、Nginx、数据库或 Ubuntu 服务，也没有再次向摄像机发送雨刷/灯光动作。

浏览器现象：

```text
POST http://localhost:8080/webMims/auxiliary 502 (Bad Gateway)
{"msg":"设备ONVIF辅助控制失败"}
```

用户粘贴的控制台信息没有包含 Request Payload，所以仅凭该片段不能区分本次点击的是雨刷还是红外灯；现有前端只可能发送以下四条命令，二者在当前海康真机上的失败根因相同：

```text
tt:Wiper|on
tt:Wiper|off
tt:IRLamper|on
tt:IRLamper|off
```

## 2. 结论

该 502 与 ZLMediaKit、`live-server1`、RTSP、FFmpeg 和视频播放链路无关。

实际调用链是：

```text
twoScreen 前端
  -> POST /webMims/auxiliary
  -> Gin 查询 s_mims_device 的 ONVIF 连接信息
  -> ONVIF Device.SendAuxiliaryCommand
  -> 摄像机 SOAP Fault
  -> Gin 映射为 HTTP 502
```

当前实现是按原版二进制证据复现的 ONVIF Device 服务调用。此前已经对 `192.168.100.120` 海康真机执行过四条命令验证，设备对四条命令都返回：

```text
ter:InvalidArgVal
ter:AuxiliaryDataNotSupported
The requested AuxiliaryCommand is not supported.
```

因此已确认的直接原因是：这台摄像机不支持 ONVIF Device 服务的 `SendAuxiliaryCommand`/当前 AuxiliaryData。不是登录鉴权失败、ONVIF 端口错误、Gin 路由错误，也不是本次 ZLM 媒体层切换造成的故障。

注意：这只能证明当前型号/固件不接受该 ONVIF 命令，不能推导为所有海康设备都不支持雨刷或补光灯。

## 3. 为什么页面只显示通用错误

当前底层已经保留摄像机 SOAP Fault，但在辅助控制适配层被归一化成 `ErrONVIFRequest`：

- `internal/ptz/onvif_client.go:179-203`：真实调用 `Device.SendAuxiliaryCommand`，底层错误包含 SOAP Fault；
- `internal/auxiliary/onvif_client.go:24-35`：非超时错误统一转换成 `ErrONVIFRequest`，具体的 `AuxiliaryDataNotSupported` 信息在这里丢失；
- `internal/auxiliary/handler.go:79-80`：`ErrONVIFRequest` 固定返回 502 和 `设备ONVIF辅助控制失败`。

所以 502 本身符合当前错误映射，但可观测性不足，页面无法区分“设备不支持”和“网络/协议调用失败”。

## 4. 前端合同核对

现有前端 `webconfigurationproject-main/src/views/two-screen/cpns/ptz.vue:653-685`：

- 请求字段保持 `{uuid, cmd}`；
- 雨刷仍使用 `tt:Wiper|on/off`；
- 灯光仍使用 `tt:IRLamper|on/off`；
- 只有 HTTP 成功后才切换本地按钮状态。

待确认方案不会修改上述前端文件，不会修改请求字段，也不会修改成功响应 `{}`。不能在设备拒绝命令时伪造 HTTP 200，否则页面会显示“已打开”，但硬件并未动作。

## 5. 本地现有海康 SDK 证据

`vdm-server/third_party/hikvision/include/HCNetSDK.h` 已包含海康官方控制能力：

- `LIGHT_PWRON = 2`；
- `WIPER_PWRON = 3`；
- `NET_DVR_PTZControl_Other(...)`；
- 补光灯和雨刷的配置能力常量。

`vdm-server` 已经在 Ubuntu/Linux 通过 CGO 加载 HCNetSDK，并且已有统一的海康登录、SDK 端口 `8000`、错误码和注销生命周期。数据库中的 `port=80` 是 HTTP/ONVIF 端口，不能直接作为海康 SDK 登录端口；VDM 现有 `hardware.hikvisionSdkPort=8000` 正好负责该端口适配。

这说明最合理的海康兼容位置是现有 VDM 硬件层，不应把 HCNetSDK 再复制一份到 Gin，更不应放进 ZLM/VMS。

## 6. 建议修改方案（等待确认，尚未实施）

建议分两步，先做无动作的能力发现，再做厂家控制；只有真机明确支持时才返回成功。

### 6.1 第一步：增加 ONVIF PTZ Auxiliary 能力发现

先通过 ONVIF PTZ `GetNodes`/Profile 查询设备公布的 `AuxiliaryCommands`。如果设备公布匹配命令，则通过 PTZ 服务和 ProfileToken 发送；如果没有公布，则不盲发，进入海康 SDK 适配。

预计修改：

| 文件 | 待改内容 |
| --- | --- |
| `internal/ptz/onvif_client.go` | 增加只读 PTZ Auxiliary 能力发现和带 ProfileToken 的发送方法；保留现有 Device 调用作为原版兼容路径 |
| `internal/ptz/ptz_test.go` | 增加能力列表、ProfileToken、SOAP Fault 和无能力时不发送的测试 |
| `internal/auxiliary/model.go` | 增加“设备明确不支持辅助命令”的类型化错误，不改前端请求/成功结构 |
| `internal/auxiliary/onvif_client.go` | 保留错误链，不再把所有 SOAP Fault 无差别压成一个错误 |
| `internal/auxiliary/auxiliary_test.go` | 增加 unsupported、timeout、普通上游故障的映射测试 |

### 6.2 第二步：海康 HCNetSDK 厂家适配

当前海康真机若没有 ONVIF PTZ Auxiliary 能力，则由 Gin 内部调用本机 VDM 的受限内部接口，VDM 使用已有 HCNetSDK 登录并调用雨刷/灯光命令。前端仍只调用原来的 `/webMims/auxiliary`。

预计修改/新增：

| 文件 | 待改内容 |
| --- | --- |
| `vdm-server/internal/device/driver.go` | 新增独立 `AuxiliaryController` 能力和 Manager 路由；继续把海康 SDK 端口归一化为配置的 8000 |
| `vdm-server/internal/device/hikvision_bridge.h` | 声明最小雨刷/灯光控制桥接函数 |
| `vdm-server/internal/device/hikvision_bridge_linux.cc` | 封装 `NET_DVR_PTZControl_Other`，命令只允许 `LIGHT_PWRON/WIPER_PWRON`，返回真实 SDK 错误码 |
| `vdm-server/internal/device/hikvision_linux.go` | 登录、调用、注销；确保成功或失败都释放登录句柄，不记录密码 |
| `vdm-server/internal/device/hikvision_stub.go` | 非 Linux/未启用 SDK 构建返回明确的 unavailable，不伪造成功 |
| `vdm-server/internal/device/driver_test.go` | 验证厂家路由、8000 端口适配、on/off 映射和错误释放 |
| `vdm-server/internal/server/server.go` | 增加仅供 Gin 调用的辅助控制内部路由，限制方法、请求体大小及命令白名单 |
| `vdm-server/internal/server/server_test.go` | 增加内部接口成功、参数错误、设备不支持和 SDK 错误测试 |
| `vdm-server/cmd/vdm/main.go` | 注入同一份已初始化的海康 Driver/Manager，不重复初始化 SDK |
| `config/config.go` | 增加 VDM 内部地址和超时配置，例如 `VDM_BASE_URL=http://127.0.0.1:16662`；不写死 Ubuntu 地址 |
| `internal/auxiliary/vdm_client.go`（新增） | Gin 到 VDM 的受限内部客户端，传递设备信息但不记录密码 |
| `internal/auxiliary/logic.go` | 按设备厂家和能力选择 ONVIF 或海康 VDM 适配器；`dh/zn/other` 没有证据时仍明确返回不支持 |
| `internal/auxiliary/handler.go` | 保持 `/webMims/auxiliary` 和成功 `{}` 不变；把 unsupported 与普通 502 分开记录，前端文案是否变化需单独确认 |
| `cmd/server/main.go` | 组装 ONVIF + VDM 的组合 Commander |

部署侧预计还需要更新 VDM/Gin 的环境配置和 systemd 启动依赖，但不需要修改 `live-server1`、ZLM、VMS 或两份媒体 Nginx 配置。

## 7. 必须先验证的硬件边界

实现前应先完成以下只读/低风险确认：

1. 读取 173-2 的 ONVIF PTZ Node `AuxiliaryCommands`，确认是否存在 PTZ 标准路径；
2. 确认 173-2 的实际型号确实带雨刷和/或可控补光灯；没有物理部件时接口应返回“不支持”，不能返回成功；
3. 使用海康 SDK 端口 8000 做登录验证；
4. 在现场允许的前提下，先单独测试 `off/stop`，再测试 `on/start`，每次都检查真实硬件动作和 SDK 错误码；
5. 确认灯光语义：现有前端的 `IRLamper` 是否对应红外补光灯，而不是白光灯/激光灯/交通补光灯；不能仅按名字猜测映射。

## 8. 不建议的改法

- 不修改 Vue 请求字段或成功响应；
- 不把辅助控制塞进 ZLMediaKit、`live-server1` 或 VMS；
- 不在 Gin 内复制一套 HCNetSDK 动态库和 CGO 生命周期；
- 不把数据库 ONVIF 端口 80 当成海康 SDK 端口；
- 不捕获错误后直接返回 200；
- 不对所有海康型号无条件调用同一条命令，必须先验证能力和真实硬件。

## 9. 审核确认项

请确认是否按以下边界实施：

1. 前端完全不改，`POST /webMims/auxiliary` 的 `{uuid,cmd}` 和成功 `{}` 完全不变；
2. 先增加 ONVIF PTZ Auxiliary 只读能力发现；
3. 173-2 不支持标准路径时，复用 VDM 已有 HCNetSDK，而不是在 Gin 重复引入 SDK；
4. 海康 SDK 只放行雨刷和灯光四种现有语义；
5. 不支持、SDK 登录失败、网络失败都不伪造 200；
6. `live-server1`、ZLM、VMS、视频接口及媒体 Nginx 本次全部不修改；
7. 真机动作测试前单独记录型号、能力、命令映射和现场授权。

