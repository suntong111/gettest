# API 16：设备管理、PTZ 与视频链路的打包程序逆向分析

## 1. 本次范围与结论

本次只对已有前端、升级包、ELF 二进制、配置文件和 Swagger 做静态只读分析，**没有修改前端、Gin 后端、数据库或升级包**。

结论如下：

1. `POST /webMims/ptz` 不是调用 `libdarknet.so`、`libx264.so.161` 或常见厂商 PTZ SDK。原 `webMims_main` 内置 Go ONVIF 客户端，直接通过摄像机 IP、端口、用户名和密码发送 ONVIF SOAP 指令。
2. `POST /webMims/video` 不只是拼接三个播放地址。原链路由 `webMims_main` 调用设备对应的 VMS 服务，VMS 再以 ONVIF/RTSP/GB28181 方式向硬件取流，并把流推到 `live_main`。
3. `live_main` 是升级包自带的 Go 流媒体服务，提供 RTMP、HTTP-FLV、HLS。根据二进制包名和配置证据，它不是 ZLMediaKit。
4. `vms_server/bin/codec` 同时依赖 `libdarknet.so` 和 `libx264.so.161`。这两个动态库属于 VMS 的视频处理/分析链路，不属于 PTZ 控制链路。
5. 当前 Gin 的 `/webMims/video` 使用“RTSP + ZLMediaKit 兼容 API”实现。这个方案可以作为另一种独立实现，但与本次找到的原打包系统链路不一致。若目标是复现原系统，后续需要改成 VMS 适配器；本次按要求未改。

## 2. 分析文件

| 文件 | 静态分析结果 | 与本功能的关系 |
| --- | --- | --- |
| `webMims_server_Upgrade.tar.gz` | 含 `webMims_main`、配置和 SQL | 页面业务入口，包含设备、PTZ、预置位、辅助控制和视频接口 |
| `vms_server_Upgrade.tar.gz` | 含 `vms_main`、`codec`、配置和 Swagger | 从摄像机/NVR 取流并向流媒体服务推流 |
| `live_server_Upgrade.tar.gz` | 含 `live_main` 和流媒体端口配置 | 接收 RTMP 推流并输出 HTTP-FLV/HLS |
| `nmm_server_Upgrade.tar.gz` | 含语音文件目录及 NMM 服务 | 更偏向语音/对讲管理，不是 PTZ 或视频点播主链路 |
| `libdarknet.so` | Darknet/CUDA/cuDNN 依赖 | AI 推理库，由 `codec` 依赖 |
| `libx264.so.161` | H.264 编码库 | 编码/转码库，由 `codec` 依赖 |

说明：升级包中的程序是 Linux ELF 二进制，源代码已被编译，无法百分之百恢复原源码。但函数名、Go 包路径、字符串、配置和 Swagger 能确认主要调用边界。文档将“已确认”和“仍需联调确认”的内容分开记录。

## 3. 原系统服务关系

```text
Vue 页面
  |
  | HTTP :8092
  v
webMims_main
  |                         |
  | ONVIF SOAP              | HTTP 调 VMS
  | PTZ/预置位/雨刷/灯光     | 设备 vmsUrl，例如 127.0.0.1:6633
  v                         v
摄像机 ONVIF 服务        vms_main
                            |
                            | ONVIF / RTSP / GB28181 拉硬件视频
                            | codec 处理，向 :10000 推 RTMP
                            v
                         live_main
                            |
                            +-- RTMP      :10000
                            +-- HTTP-FLV  :10001
                            +-- HLS       :10002
                            |
                            v
                    浏览器使用 HTTP-FLV/HLS 播放
```

正式环境示例中的 `https://...:28088/live/...flv` 不等于 `live_main` 直接监听 28088。升级包配置显示 `live_main` 的 HTTP-FLV/HLS 端口分别为 10001/10002，因此 28088 很可能是 Nginx、网关或统一 HTTPS 反向代理端口；相关反向代理配置不在本次附件中。

## 4. PTZ 是怎么使用设备 IP 的

### 4.1 前端真实请求

前端文件：`webconfigurationproject-main/src/views/two-screen/cpns/ptz.vue`。

按下方向或变焦按钮：

```json
{
  "uuid": "设备UUID",
  "cmd": "up|down|left|right|zoomIn|zoomOut",
  "step": false,
  "speed": 4,
  "stop": false
}
```

松开按钮时仍请求同一接口，但 `stop` 为 `true`。接口是：

```text
POST /webMims/ptz
```

预置位和辅助控制分别为：

```text
GET  /webMims/preset?id={设备UUID}&channel=1
POST /webMims/preset
POST /webMims/auxiliary
```

辅助命令当前前端使用：

```text
tt:Wiper|on / tt:Wiper|off
tt:IRLamper|on / tt:IRLamper|off
```

### 4.2 后台实际调用方式

在 `webMims_main` 中已确认以下依赖和调用：

- `github.com/yakovlevdmv/goonvif`
- `PTZ.ContinuousMove`
- `PTZ.Stop`
- `PTZ.GetPresets`
- `PTZ.GotoPreset`
- `PTZ.SetPreset`
- `PTZ.RemovePreset`
- `Device.SendAuxiliaryCommand`
- `Media.GetSnapshotUri`

同时能看到原工程函数名 `DevicePtzHandler`、`PtzOnvifControl`、`PtzOnvifPresetGet`、`PtzOnvifPresetSet` 和 `PostAuxiliaryCommandSet`。

因此原调用步骤应为：

1. 前端只传设备 UUID 和控制动作，不直接传 IP 或密码；
2. 后台按 UUID 查询/取得设备信息；
3. 使用设备表中的 `ip`、`port`、`userName`、`password` 建立 ONVIF 客户端；
4. 获取 Media Profile/Video Source Token；
5. 将 `speed` 转为 ONVIF PanTilt/Zoom 速度；
6. 按下时发送 `ContinuousMove`，松开时发送 `Stop`；
7. 预置位和辅助控制使用相同的 ONVIF 设备连接。

这里的 `port` 应为摄像机 ONVIF/HTTP 服务端口，而不是 RTSP 端口。不同厂家可能使用 80、8000 或自定义端口，最终必须用真实摄像机联调确认。

### 4.3 是否调用厂商 SDK

目前证据不支持“PTZ 调海康/大华 native SDK”这一判断：

- `webMims_main` 没有依赖 `libdarknet.so` 或 `libx264.so.161`；
- 未发现 `NET_DVR_*`、HCNetSDK、PlayM4 等常见海康 SDK 符号；
- 反而完整包含 ONVIF Go 包及 PTZ SOAP 类型。

所以准确说法是：**PTZ 使用 Go ONVIF 库直接调用硬件的标准 ONVIF 接口，而不是调用附件中的 `.so` 作为 PTZ SDK。** 若某台设备不支持标准 ONVIF PTZ，才需要另加厂家 SDK 适配层。

## 5. 视频 IP 和点播链路

### 5.1 页面调用

前端 `webconfigurationproject-main/src/api/video/video.ts` 请求：

```http
POST /webMims/video
Content-Type: application/json
```

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "设备UUID"
}
```

设备 IP 仍不由页面直接传入。后台使用 UUID 找到设备的 IP、凭据、厂商、协议、通道数和 `vmsUrl`。

### 5.2 webMims 到 VMS

`webMims_main` 中已确认：

- 原源码路径包含 `clients/vms_client.go` 和 `clients/onvif_client.go`；
- 存在 `PostOnvifVmsVideo`、`DeleteOnvifVmsVideo`、`PostVideo`、`vmsVideoControl`；
- 配置 `videoVms` 包含多个 `:6633` VMS 节点；
- 数据库设备字段有 `vmsUrl`，现有数据示例为 `127.0.0.1:6633`。

因此 `vmsUrl` 是 **VMS 服务地址**，不是摄像机 RTSP 地址，也不应该被当成 RTSP URL 拼接。

VMS 自带 Swagger 确认以下接口：

```text
POST   /vms/live    打开视频
DELETE /vms/live    停止视频
```

Swagger 中 `POST /vms/live` 的请求结构为：

```json
{
  "deviceId": 60,
  "channelId": 1,
  "subtype": 0
}
```

其中 `subtype` 标注为 `0=主码流、1=辅码流`。Swagger 的 `required` 写成了不存在的 `id`，属于打包文档缺陷，不能照抄为校验规则；实际字段和响应必须通过运行 VMS 联调确认。

### 5.3 VMS 到摄像机和 live_server

VMS 二进制已确认包含：

- RTSP 模板：`rtsp://用户名:密码@IP:端口/...`；
- 海康通道模板：`Streaming/Channels/%d%s?transportmode=unicast`；
- ONVIF 视频请求/响应模型；
- GB28181 控制器和 RTP 端口配置；
- RTMP 推流模板：`rtmp://%s/live/%s`。

VMS 配置中：

```text
push / pushLan -> 127.0.0.1:10000
pull / pullLan -> https://媒体出口:28088
```

因此 `pushModel=lan` 用来选择内网推流/播放出口；`subType=sub` 用来选择辅码流。类似：

```text
sub-lan--{设备UUID}
```

的流名称由业务/VMS 生成，然后对应：

```text
rtmp://...:10000/live/{流名}
https://...:28088/live/{流名}.flv
https://...:28088/live/{流名}.m3u8
```

播放地址是媒体链路的动态结果，不是设备表里的静态字段。

## 6. 两个 `.so` 到底做什么

对 ELF 中依赖名的检查结果：

| 程序 | `libdarknet.so` | `libx264.so.161` |
| --- | --- | --- |
| `webMims_main` | 不依赖 | 不依赖 |
| `vms_main` | 不直接依赖 | 不直接依赖 |
| `vms_server/bin/codec` | **依赖** | **依赖** |
| `live_main` | 不依赖 | 不依赖 |

`libdarknet.so` 还依赖 CUDA 10、cuDNN 7、cuBLAS、cuRAND，说明它是 GPU AI 推理库。`libx264.so.161` 是 H.264 软件编码库。二者都由 VMS 的原生 `codec` 进程使用，合理职责是解码/分析/重新编码，而不是控制摄像机云台。

这也说明完整部署 VMS/codec 时不能只复制这两个 `.so`：目标 Linux 还需要匹配的 CUDA、cuDNN 和系统运行库，并需要设置动态库搜索路径。现有附件中未发现对应 CUDA/cuDNN 安装包。

## 7. live_server 是否是 ZLMediaKit

从本次附件看，不是。依据：

- 包内服务名为 `live_main`；
- 二进制包含自有 Go RTMP、HTTP-FLV、HLS 包和处理逻辑；
- 配置直接定义 `rtmpAddr`、`httpFlvAddr`、`hlsAddr`；
- 升级包未出现 ZLMediaKit 可执行文件或典型 `config.ini`；
- 原视频调用边界是 `/vms/live`，不是 ZLMediaKit 的 `/index/api/addStreamProxy`。

这不代表新系统不能选择 ZLMediaKit，只代表“复现原打包系统”时不应把 ZLMediaKit 当作已经确认的原组件。

## 8. 当前 Gin 是否需要改

### 8.1 若目标是完整复现原系统：需要改

当前 Gin 文件 `internal/video/media_client.go` 调用 ZLMediaKit 兼容的 `getMediaList/addStreamProxy`，`internal/video/logic.go` 自己拼海康/大华 RTSP。与本次确认的原架构存在以下差异：

1. 把 `vmsUrl=127.0.0.1:6633` 当旧端点处理，没有真正调用 `/vms/live`；
2. 缺少 VMS 的启动/停止视频协议适配；
3. 缺少 `/webMims/ptz`、`/webMims/preset`、`/webMims/auxiliary` 的完整 ONVIF 实现；
4. 仅生成播放地址不能保证硬件流已经被拉起和推到媒体服务；
5. 当前文档中把媒体服务写成 ZLMediaKit，需要根据新的二进制证据修订。

### 8.2 若目标是重新设计而不是复刻：可以暂不改架构

“Gin 直接拼 RTSP，再交给 ZLMediaKit”本身是可行的新方案，但需要用户明确接受它替代原 VMS/live_server，并完成 ZLMediaKit、摄像机和网络的真实联调。它不能再被描述成原后台的实际实现。

## 9. 建议的后续复现顺序（本次未执行）

建议仍按“一次一个接口、审核后继续”的方式：

1. **先实现并审核 `POST /webMims/ptz`**：单独建立 `internal/ptz` 的 model/repository/logic/handler，使用 ONVIF，所有方法加中文注释和 zap 日志，日志严禁记录密码；
2. 实现 `GET/POST /webMims/preset`；
3. 实现 `POST /webMims/auxiliary`；
4. 建立 `internal/vms` 客户端，先用真实 VMS 联调确认 `/vms/live` 的成功响应、鉴权、超时和停止语义；
5. 将 `/webMims/video` 切换到 VMS 适配器，保留 ZLMediaKit 实现只能作为可配置的另一种媒体后端；
6. 最后才部署/联调 `codec + libdarknet + libx264 + CUDA/cuDNN`，因为这属于视频分析/转码，不是 PTZ 接口的前置条件。

推荐配置抽象：

```text
VIDEO_BACKEND=vms|zlm
VMS_TIMEOUT=...
ONVIF_TIMEOUT=...
```

不能把摄像机密码、VMS 密钥或完整带凭据的 RTSP URL写入 zap 日志和普通接口响应。

## 10. 仍然缺失、不能伪造的数据

以下内容无法仅凭打包二进制可靠确定，后续必须由现场环境或协议抓包确认：

- 摄像机实际 ONVIF 端口、Profile Token 和各厂商辅助命令兼容性；
- `/vms/live` 的真实成功响应 JSON、HTTP 状态码和鉴权头；
- `webMims_main` 把 `uuid/subType/pushModel` 转成 VMS `deviceId/channelId/subtype` 的全部细节；
- 停止点播时是否使用 `DELETE /vms/live`，以及引用计数策略；
- 28088 的反向代理配置、证书和外网/内网地址选择规则；
- `codec` 的启动参数、进程间协议和 AI 模型文件；
- CUDA/cuDNN 的准确补丁版本及显卡驱动要求；
- 设备离线、VMS 离线、RTSP 鉴权失败时原系统的完整错误格式。

本文件没有将这些缺失项写死为假数据。实施前应在 Linux 测试机启动原 VMS，通过受控摄像机和抓包/日志确认协议后再编码。

## 11. 安全与部署提示

升级包配置文件中存在明文数据库凭据。本文没有记录其值；正式使用前应立即轮换，并迁移到环境变量或密钥管理服务。设备表本身也保存摄像机密码，接口返回和日志必须脱敏。附件二进制版本较旧，部署到生产前还应进行漏洞扫描、依赖核验和隔离测试。

