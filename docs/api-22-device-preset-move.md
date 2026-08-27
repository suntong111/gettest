# API 22：转到设备预置位（POST /webMims/preset）

## 1. 本次结论

本次只复现现有 Vue 已经调用的预置位转到动作：

```http
POST /webMims/preset
```

请求示例：

```json
{
  "channel": 1,
  "uuid": "86afd7a1-419d-492b-a80c-0b30c8d",
  "cmd": "move",
  "index": 1,
  "name": "预置位1"
}
```

成功响应完全配合现有前端：

```json
{}
```

前端只根据 HTTP 200 显示“操作成功”，不读取响应字段。本次未修改任何 Vue、TypeScript 或前端配置，未增加数据库字段、数据表或预置位记录，也未实现前端没有调用证据的 SetPreset 和 RemovePreset。

## 2. 原程序证据与复现边界

### 2.1 原包中已经证实的行为

重新解开原始 `webMims_server_Upgrade.tar.gz` 的两层归档并检查 `webMims_server/bin/webMims_main`，二进制中存在：

- `controllers.DevicePtzHandler`；
- `models.PtzOnvifPresetGet`、`models.PtzOnvifPresetSet`；
- `PTZ.GetPresets`、`PTZ.GotoPreset`、`PTZ.SetPreset`、`PTZ.RemovePreset`；
- `xml:"tptz:GotoPreset"`、`xml:"tptz:ProfileToken"`、`xml:"tptz:PresetToken"`；
- 日志字符串 `PtzOnvifPresetGoto deviceIp %s, index %d` 和 `PtzOnvifPresetGoto fail`。

这证明原 webMims 由进程内 Go ONVIF Client 直连摄像机执行 GotoPreset。该动作不经过 VMS、ZLMediaKit、RTSP 拉流、`libdarknet.so`、`libx264.so.161` 或海康 HCNetSDK。

### 2.2 不能伪称已经还原的内容

原升级包只有已编译二进制，没有 Go 源码，因此无法逐行复制原 Controller 和错误响应。原二进制可见其依赖符号来自 `github.com/yakovlevdmv/goonvif`，当前项目按此前已确认方案复用现有 `github.com/use-go/onvif` 客户端。两者执行相同 ONVIF 标准动作，但不是同一个依赖包，本文不把它描述为源码级或字节级还原。

原二进制日志只证明其接收数字 `index` 并调用 GotoPreset，无法从二进制证明它如何处理海康、大华可能返回的字符串 PresetToken。当前实现使用 GET 列表已经审核的同一编号规则，先实时 GetPresets，再把前端数字 index 反向映射为真实 PresetToken；这是有明确兼容目的的实现，不是假数据，但不是能够从缺失源码中证明的原始算法。

## 3. 实际调用链路

```text
Vue goPresetRequest
  -> POST /webMims/preset
  -> JWT + RBAC（200、800、810任一权限）
  -> preset.Handler.Move
  -> preset.Logic.MoveToPreset
  -> preset.Repository.FindConnection
  -> s_mims_device读取ONVIF连接字段
  -> 共享ptz.ONVIFClient会话
  -> GetCapabilities / GetProfiles
  -> GetPresets
  -> 前端index反向映射真实PresetToken
  -> ONVIF GotoPreset(ProfileToken, PresetToken)
  -> HTTP 200 + {}
```

动作前重新 GetPresets 而不是直接把 index 当 Token，保证 GET 列表与 POST 动作成对一致；当设备修改 IP、端口、用户名或密码后，共享会话签名变化会自动重建。ONVIF 失败时清除旧会话并重新发现一次服务端点。

## 4. MVC 与代码位置

生产 preset 模块仍严格保持 5 个文件，没有为一个动作继续拆散目录：

| 文件 | 本次职责 |
| --- | --- |
| `internal/preset/model.go` | 新增 MoveRequest、数字/数字字符串兼容的 PresetIndex、MoveResult 和动作错误 |
| `internal/preset/repository.go` | 复用既有只读设备连接查询，本次无修改、无数据库写入 |
| `internal/preset/onvif_client.go` | 新增 GotoPreset 适配方法，隔离 preset 和 ptz 模型 |
| `internal/preset/logic.go` | 新增独立 MoveToPreset 方法及 index 到 Token 反向映射 |
| `internal/preset/handler.go` | 新增独立 Gin Move 方法、接口注释、超时、响应和 zap 日志 |

公共装配修改：

| 文件 | 修改 |
| --- | --- |
| `internal/ptz/onvif_client.go` | 在既有共享 Client 增加 GotoPreset；SOAP 只发送 ProfileToken 和 PresetToken，不发送容易被旧固件拒绝的空 Speed 节点 |
| `internal/router/router.go` | 注册 `POST /webMims/preset` 并复用 preset RBAC |
| `internal/preset/preset_test.go` | 测试数字/字符串 index 和 Token 反向映射 |
| `internal/ptz/ptz_test.go` | 用本地 SOAP 服务器验证完整 GotoPreset 报文和 Token |
| `cmd/server/main.go` | 无需修改；GET 和 POST 共用已经注入的 preset Handler 及同一个 ONVIF Client |

本次新增的每个方法都写了中文注释；Handler 同时写有 Gin/Swagger 风格接口注释。每个功能为独立方法：查询使用 `List`，转到使用 `Move/MoveToPreset/GotoPreset`，没有把不同动作塞进一个大方法。

## 5. 字段来源与真实性

| 字段/内部值 | 来源 | 是否写死或伪造 | 实际用途 |
| --- | --- | --- | --- |
| `channel` | Vue 请求，当前三个组件固定传 1 | 不是后端写死；前端当前固定值 | 校验并保持 GET/POST 编号上下文 |
| `uuid` | Vue 当前视频设备 | 否 | 查询 `s_mims_device` |
| `cmd` | Vue 固定发送 `move` | 协议枚举值，不是假数据 | 只允许进入 GotoPreset 功能 |
| `index` | 用户从 GET 预置位列表选择 | 否 | 反向查找真实 PresetToken |
| `name` | Vue 从已选列表项带回 | 否，但后端不信任也不用于硬件寻址 | 仅为前端兼容保留 |
| `protocolType/manufacturer/ip/port/userName/password` | `s_mims_device` 真实字段 | 否 | ONVIF 连接、认证和厂家日志分类 |
| `ProfileToken` | 摄像机 GetProfiles 实时响应 | 否 | GotoPreset 目标 Profile |
| `PresetToken` | 摄像机 GetPresets 实时响应 | 否 | GotoPreset 真实预置位标识 |
| `{}` | 成功响应协议 | 固定响应结构 | 现有 Vue 不消费业务字段 |
| 权限 `200/800/810` | 三个实际使用 PTZ 组件所在页面权限 | 固定 RBAC 规则 | 任一权限可执行 |

数据库没有预置位表。预置位名称、位置和 Token 由摄像机固件保存，本接口不应把动作结果插入数据库。

## 6. 当前缺失数据和限制

以下内容目前确实缺少，没有伪造：

1. 海康真实固件已经完成 GetPresets 和 GotoPreset HTTP 200 联调，但仍缺少大华真实固件证据；
2. 该海康设备返回300条预置位并混入“远程重启”等厂家功能位，当前尚未增加过滤规则；
3. 前端固定 `channel=1`，现有共享 Client 选择首个绑定 PTZConfiguration 的 Media Profile；多传感器/多通道设备尚缺少“channel 到 ProfileToken”的真实映射证据；
4. 原二进制没有源码，因此字符串 PresetToken 的原始映射规则未知；当前规则以 GET/POST 一致性保证可操作；
5. `name` 没有用于校验 Token，因为摄像机允许重名，真实寻址字段只能是 PresetToken；
6. 未完成 SetPreset 和 RemovePreset，因为当前 Vue 没有调用入口和请求协议证据。

本地 SOAP 模拟器仅用于验证生成的请求报文，绝不作为真实摄像机数据或硬件联调成功记录。

## 7. RBAC 和 zap 日志

接口复用 GET 预置位的权限中间件，用户拥有 `200`、`800`、`810` 任意一个权限即可调用：

- 无 token 或 token 失效：HTTP 418；
- 已登录但无上述权限：HTTP 403；
- 权限通过后才查询设备和访问摄像机。

业务日志事件：

- `preset move validation failed`：JSON 绑定失败；
- `preset move failed`：参数、设备、协议、预置位或 ONVIF 调用失败；
- `preset move succeeded`：摄像机真实成功响应；
- 通用请求日志继续记录方法、路径、状态和耗时。

日志字段包含操作者、设备 UUID、channel、cmd、前端 index、厂家和耗时。日志不记录设备密码、用户名、摄像机 SOAP 正文、JWT、真实 PresetToken 或完整请求体。

## 8. 响应约定

| HTTP | 场景 | 响应 msg |
| --- | --- | --- |
| 200 | 摄像机真实完成 GotoPreset | `{}` |
| 400 | JSON错误、缺字段、channel/index 非法、cmd 不是 move | 参数错误说明 |
| 404 | 设备不存在或 index 不在实时预置位列表 | `设备不存在`或`预置位不存在` |
| 409 | 设备不是 ONVIF 协议 | `该设备未配置ONVIF协议` |
| 418 | 登录失效 | 沿用现有登录提示 |
| 422 | ONVIF 连接信息不完整 | `设备ONVIF连接信息不完整` |
| 502 | Profile 不可用、读取预置位失败或 GotoPreset 失败 | 对应 ONVIF 错误说明 |
| 504 | ONVIF 请求超过接口超时 | `设备ONVIF请求超时` |

请求中的 `index` 同时接受 JSON 数字 `1` 和历史格式数字字符串 `"1"`，返回格式不受影响。

## 9. 验证记录（2026-08-25）

- `gofmt` 完成；
- `go test ./...` 全部通过；
- 数字 Token、字符串 Token、重复 Token 映射测试通过；
- JSON 数字和数字字符串绑定测试通过；
- 本地 SOAP 服务器验证请求包含 GetCapabilities、GetProfiles、GotoPreset、真实 ProfileToken 和 PresetToken；
- 验证 GotoPreset 没有发送空 Speed 节点；
- 新版服务已加载到 Windows `:8092`；
- 未带 token 调用 POST preset 返回 418，证明路由和认证已生效；
- admin token 加不存在设备返回 404；
- admin token 加 `cmd=set` 返回 400，证明没有越界实现 SetPreset；
- admin token 调用数据库现有海康 ONVIF 设备返回 502，证明请求进入真实硬件边界但设备没有成功响应；
- zap 业务日志和通用 HTTP 日志均产生，且未出现设备密码。

同日更换为数据库中的另一台海康设备后补充完成真实硬件成功验证：

- `GET /webMims/preset` 返回 HTTP 200 和300条摄像机真实响应；
- `POST /webMims/preset` 使用普通预置位1返回 HTTP 200 `{}`；
- zap记录 `preset move succeeded`；
- 同一设备的上、下、左、右、放大、缩小和独立Stop均通过；
- 发现返回列表包含海康特殊功能位，尚待用户确认过滤方案；
- 详细结果见 `onvif-camera-192.168.100.120-test-report.md`。

## 10. 后期硬件联调步骤

1. 在设备管理页面确认 `protocolType=onvif`；
2. 填写摄像机真实管理 IP、ONVIF 端口、用户名和密码；
3. 在摄像机管理页面启用 ONVIF，必要时单独创建 ONVIF 用户；
4. 确保 Gin 主机能访问摄像机 ONVIF 端口，且摄像机时间与主机时间同步；
5. 先调用 `GET /webMims/preset?id={uuid}&channel=1` 确认返回真实列表；
6. 从该响应选择 index，再原样调用本接口，禁止手工猜测 Token；
7. 观察摄像机是否转动，并核对 zap 日志最终是 `succeeded`；
8. 海康、大华分别完成主码流/子码流 Profile 及字符串 Token 测试后，再决定是否增加厂家适配器；
9. 如果设备确有多个 PTZ 通道，必须先取得 channel 和 ProfileToken 的厂家响应样本，再增加映射，不能写死。

## 11. 下一接口

本接口待用户审核。审核通过后，API 17 中的下一项是：

```http
POST /webMims/auxiliary
```

该接口复现现有 Vue 的雨刷 `tt:Wiper|on/off` 和灯光 `tt:IRLamper|on/off`。实施前仍需核对原二进制的 AuxiliaryCommand 实现及海康、大华固件兼容方式，不能先写死成功响应。
