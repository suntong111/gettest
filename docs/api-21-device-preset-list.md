# API 21：设备预置位列表（GET /webMims/preset）

## 1. 本次完成范围

本次只复现前端已经实际调用的预置位查询接口：

```http
GET /webMims/preset?id={设备UUID}&channel=1
```

未修改任何 Vue 文件，未修改数据库字段或表结构，也未提前实现 `POST /webMims/preset`。转到、设置、删除预置位应分别审核，不能混入本次查询接口。

## 2. 原程序与硬件调用结论

原 `webMims_main` 二进制包含 `models.PtzOnvifPresetGet`、`PTZ.GetPresets`、`PTZ.GotoPreset`、`PTZ.SetPreset` 和 `PTZ.RemovePreset`。预置位由 webMims 进程中的 ONVIF Client 直接访问摄像机，不经过 VMS、ZLMediaKit、RTSP拉流接口或海康 HCNetSDK。

当前复现调用链：

```text
Vue presetListRequest
  -> GET /webMims/preset
  -> RBAC（200、800、810任一权限）
  -> preset Handler
  -> preset Logic
  -> preset Repository查询设备连接信息
  -> 复用PTZ ONVIF Client认证会话和ProfileToken
  -> 摄像机GetPresets
  -> 多Preset XML解析
  -> total + presetsList
```

## 3. 请求和响应

### 3.1 请求参数

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | string | 是 | `s_mims_device.uuid`，保持前端原参数名，不能改成uuid |
| `channel` | int | 是 | 前端当前固定传1，必须大于0 |

### 3.2 成功响应

```json
{
  "total": 2,
  "presetsList": [
    {
      "index": 1,
      "name": "入口",
      "posX": 0.25,
      "posY": -0.5,
      "zoom": 1
    }
  ]
}
```

即使摄像机没有预置位，也固定返回数组而不是null：

```json
{"total":0,"presetsList":[]}
```

### 3.3 字段映射

| 响应字段 | 来源 | 是否原始硬件字段 |
| --- | --- | --- |
| `index` | 数字型ONVIF `PresetToken`；非数字Token按本次GetPresets稳定顺序生成唯一数字编号 | 数字Token为真实值；非数字时为前端兼容映射 |
| `name` | ONVIF `Preset.Name` | 是 |
| `posX` | ONVIF `PTZPosition.PanTilt.X` | 是 |
| `posY` | ONVIF `PTZPosition.PanTilt.Y` | 是 |
| `zoom` | 请求参数 `channel` | 否，是原Vue兼容字段 |
| `total` | 最终列表长度 | 否，是实时计算值 |

Vue三个PTZ组件都执行 `presetsList.filter(i => i.zoom === 1)`，且请求固定 `channel=1`。因此不能把摄像机真实变倍坐标直接放到 `zoom`，否则前端会错误丢弃绝大多数预置位。本实现按已确认方案返回请求通道值，不是写死常量。

## 4. 数据库使用情况

Repository只执行查询：

```sql
SELECT uuid, protocolType, manufacturer, ip, port, userName, password
FROM s_mims_device
WHERE uuid = ?;
```

各字段用途：

| 字段 | 用途 |
| --- | --- |
| `protocolType` | 必须为onvif |
| `manufacturer` | 归一化为hk/dh/zn/rtsp/other，沿用PTZ兼容策略 |
| `ip/port` | 摄像机ONVIF Device Service地址 |
| `userName/password` | ONVIF WS-Security认证，只用于内存调用，不写日志 |

数据库SQL中的 `freePreset`、`leftTrace1Preset` 等字段只是其他业务配置引用的预置位编号，不是摄像机预置位列表。本接口不读写这些字段。

没有新增：

- 预置位表；
- 厂家兼容表；
- 设备字段；
- 伪造预置位数据。

## 5. MVC代码位置

生产模块严格控制为5个Go文件：

| 文件 | 职责 |
| --- | --- |
| `internal/preset/model.go` | 请求、响应、设备连接、原始预置位和错误模型 |
| `internal/preset/repository.go` | 按UUID只读查询设备连接信息 |
| `internal/preset/onvif_client.go` | 将preset模型适配到共享PTZ ONVIF Client |
| `internal/preset/logic.go` | 参数/协议/连接校验及字段映射 |
| `internal/preset/handler.go` | Gin参数绑定、超时、zap日志和HTTP错误响应 |

装配修改：

| 文件 | 修改 |
| --- | --- |
| `cmd/server/main.go` | PTZ与preset共用同一个ONVIFClient；装配preset MVC和RBAC |
| `internal/router/router.go` | 注册 `GET /webMims/preset`，中文说明实时硬件查询 |
| `internal/ptz/model.go` | 增加不含凭据的共享原始Preset模型 |
| `internal/ptz/onvif_client.go` | 增加GetPresets、多节点解析和失效会话重发现 |

每个新增方法都有中文注释，Handler具有完整Gin/Swagger注释。

## 6. 海康、大华和固件兼容

1. 复用API 20已完成的WS-Security认证会话、GetProfiles和ProfileToken选择；
2. 优先使用带PTZConfiguration的Profile，旧固件缺失该字段时回退首个有效Profile；
3. SOAP/会话失效后删除缓存，重新发现服务并重试一次；
4. `use-go/onvif v0.0.9` 的 `GetPresetsResponse.Preset` 是单对象，无法承载摄像机返回的多个Preset，本接口增加专用切片XML解析器；
5. 支持数字Token以及海康/大华可能返回的字符串Token；
6. 不依赖HCNetSDK，也没有增加其他服务端口。

后期只有遇到不支持标准ONVIF GetPresets的特殊固件，才需要在现有 `Reader` 接口后增加海康ISAPI、HCNetSDK或大华私有适配器，Handler和Logic不需要重写。

## 7. RBAC与zap日志

与PTZ和视频点播一致，用户必须拥有 `200`（区域编辑）、`800`（主页）或 `810`（监控大屏）中任意权限。未登录/无权限由现有中间件拒绝。

每次接口调用记录：

- 操作者user_id；
- 设备UUID；
- channel；
- 归一化厂家；
- 返回预置位数量；
- 耗时；
- 成功或错误类型。

日志不记录设备IP、设备用户名、设备密码、JWT及SOAP原文。

## 8. 错误响应

| 场景 | HTTP状态 |
| --- | --- |
| 缺少id/channel或channel小于1 | 400 |
| JWT/RBAC失败 | 418/403（沿用现有中间件） |
| 设备UUID不存在 | 404 |
| 设备不是ONVIF | 409 |
| 设备连接字段不完整 | 422 |
| Profile不可用、SOAP失败 | 502 |
| ONVIF请求超时 | 504 |

## 9. 真实数据、兼容数据和缺失证据

### 9.1 真实数据

- 设备连接字段：当前MySQL；
- `name/posX/posY`及PresetToken：摄像机实时GetPresets；
- `total`：实际解析列表长度。

### 9.2 非硬件原始字段，但不是伪造数据

- `zoom`：由请求channel派生，用于保持Vue现有 `zoom === 1` 过滤语义；
- 非数字Token对应的index：由同一次响应顺序稳定生成，后续POST必须重新读取并按同一规则还原Token。

### 9.3 当前仍缺少

- 至少一台本机可访问且账号有效的海康ONVIF摄像机；
- 至少一台本机可访问且账号有效的大华ONVIF摄像机；
- 两种厂家真实多Preset响应样本；
- 非数字Token设备上的GET与后续GotoPreset成对联调。

这些缺失项已如实记录，不能把SOAP模拟测试冒充实机认证。

## 10. 验证记录（2026-08-24）

- `gofmt`完成；
- `go test ./...`全部通过；
- 多Preset SOAP样本解析测试通过，确认不是只返回第一条；
- 数字Token、字符串Token、重复Token唯一index测试通过；
- 海康/大华厂家归一化测试通过；
- 新版服务已启动在 `:8092`，`GET /health`返回200；
- 未带token访问preset返回418，证明RBAC已生效；
- 带admin token、设备不存在返回404；
- channel为0或缺失返回400；
- 使用数据库中现有ONVIF设备真实请求，约10秒后返回502，证明请求已进入摄像机调用边界；该设备当前不可成功联调，因此没有伪造200响应。

## 11. 下一接口

本接口审核通过后，按API 17顺序实现：

```http
POST /webMims/preset
```

第一阶段只复现前端已经使用的 `cmd=move`（GotoPreset）。SetPreset和RemovePreset虽存在于原二进制，但当前Vue没有调用证据，应继续逐项确认。
