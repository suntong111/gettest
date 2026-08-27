# 海康摄像机 192.168.100.120 真实接口测试报告

## 1. 测试说明

测试时间：2026-08-25。

本次使用已经写入本地数据库的海康 ONVIF 摄像机，验证当前 Gin 中所有已实现且直接使用摄像机的接口：

```text
GET  /webMims/device
POST /webMims/ptz
GET  /webMims/preset
POST /webMims/preset
POST /webMims/video
```

同时使用只读网络、ONVIF和ffprobe检查摄像机实际能力。测试没有修改前端、后端代码、数据库字段或摄像机配置；文档不记录摄像机密码和JWT。

## 2. 数据库映射

设备列表中只有一条记录匹配 `192.168.100.120`：

| 项目 | 实际结果 |
| --- | --- |
| UUID | `93c2b7fa-55d2-4ae7-a614-543f1d9e1983` |
| 协议 | `onvif` |
| 厂家 | `hk` |
| ONVIF端口 | `80` |
| 通道数 | `1` |
| 用户名/密码 | 与本次提供的凭据匹配，本文不记录明文 |
| 数据库状态 | `offline` |
| `deviceId` | 空字符串 |

数据库状态为 `offline`，但全部 ONVIF 控制均成功，证明该字段目前是滞后的持久化状态，不能用于判断实时在线情况。

`deviceId`为空不影响 Gin 直连 ONVIF，但会影响以后按原VMS协议调用 `/vms/live` 的设备映射。

## 3. 网络、时间和视频源

| 检查 | 结果 |
| --- | --- |
| TCP 80 | 成功 |
| TCP 554 | 成功 |
| ONVIF Device Service | HTTP 200 |
| RTSP camera1主码流 | H.264，1920×1080 |
| RTSP camera1子码流 | H.264，704×576 |
| 摄像机与电脑UTC时间差 | 摄像机快约6390秒 |
| 使用电脑当前时间做WS-UsernameToken认证 | HTTP 200 |

尽管时间偏差约1小时46分钟，摄像机仍接受接入端当前时间，说明该设备当前很可能关闭了时间验证。当前联调不受影响，但生产环境存在重放风险，仍建议完成NTP校时并开启时间验证。

## 4. ONVIF Profile和PTZ能力

直接调用 ONVIF `GetProfiles` 成功：

| ProfileToken | 名称 | PTZ配置 |
| --- | --- | --- |
| `Profile_1` | `mainStream` | `PTZToken` |
| `Profile_2` | `subStream` | `PTZToken` |

主、子Profile均绑定PTZ配置，摄像机具备真实云台能力，不是固定摄像机或模拟响应。

## 5. POST /webMims/ptz

使用以下安全参数测试六种动作：

```json
{
  "uuid": "93c2b7fa-55d2-4ae7-a614-543f1d9e1983",
  "cmd": "动作",
  "step": true,
  "speed": 2,
  "stop": false
}
```

`step=true`只移动约100毫秒，然后由后端自动发送Stop。

| 动作 | HTTP | 响应 | 结果 |
| --- | --- | --- | --- |
| `up` | 200 | `{}` | 成功 |
| `down` | 200 | `{}` | 成功 |
| `left` | 200 | `{}` | 成功 |
| `right` | 200 | `{}` | 成功 |
| `zoomIn` | 200 | `{}` | 成功 |
| `zoomOut` | 200 | `{}` | 成功 |

另用 `step=false、stop=true、cmd=right` 单独验证前端松开停止分支，HTTP 200、响应 `{}`。

zap对每个动作都记录 `ptz control succeeded`，包含操作者、UUID、命令、速度、厂家和耗时，没有记录摄像机密码。

## 6. GET /webMims/preset

正式 Gin 请求：

```http
GET /webMims/preset?id=93c2b7fa-55d2-4ae7-a614-543f1d9e1983&channel=1
```

结果：

```text
HTTP 200
total = 300
```

前12条返回真实坐标，例如：

```json
{
  "index": 1,
  "name": "预置点 1",
  "posX": -0.892444,
  "posY": 1,
  "zoom": 1
}
```

zap记录 `preset list succeeded`、`preset_count=300`，证明请求经过数据库、ONVIF认证、GetProfiles、GetPresets和响应映射全过程。

### 6.1 发现的海康特殊预置位风险

摄像机把普通预置位、默认占位项和厂商功能位一起作为300个Preset返回，其中已确认包括：

| Token | 名称 | 风险 |
| --- | --- | --- |
| 34 | 回到零点 | 会改变云台位置 |
| 39 | 白天模式 | 会修改日夜模式 |
| 40 | 黑夜模式 | 会修改日夜模式 |
| 46 | 日夜自动模式 | 会修改日夜模式 |
| 92 | 设置手动限位 | 会修改云台限制 |
| 93 | 确认手动限位 | 会修改云台限制 |
| 94 | 远程重启 | 可能重启摄像机 |

当前 Gin 没有过滤这些海康保留项，因此前端会看到全部300条。测试过程中没有调用任何特殊Token。

通过海康ISAPI读取“已启用预置位”时，该ONVIF账户返回HTTP 401，无法用ISAPI补充启用标志。这不是ONVIF/PTZ失败；该账户的ONVIF、RTSP权限均正常，但不是海康Web/ISAPI管理账户。

## 7. POST /webMims/preset

只选择普通且具有真实坐标的预置位1：

```json
{
  "channel": 1,
  "uuid": "93c2b7fa-55d2-4ae7-a614-543f1d9e1983",
  "cmd": "move",
  "index": 1,
  "name": "预置点 1"
}
```

结果：

```text
HTTP 200
{}
```

zap记录 `preset move succeeded`。这证明 Gin 已实时执行 GetPresets、把前端 `index=1` 映射为真实 `PresetToken=1`，并成功执行 ONVIF GotoPreset。日志未记录真实PresetToken和摄像机密码。

## 8. POST /webMims/video

主、子码流请求均返回 HTTP 200：

```json
{
  "cmd": "play",
  "subType": "main或sub",
  "pushModel": "lan",
  "uuid": "93c2b7fa-55d2-4ae7-a614-543f1d9e1983"
}
```

返回格式正确，分别生成 `main-lan--UUID` 和 `sub-lan--UUID` 的RTMP、HTTP-FLV和HLS地址。

但是本次不能判定点播成功，原因是：

- zap明确记录 `media_registered=false`；
- 当前 `MEDIA_CONTROL_API`未启用，Gin没有把摄像机RTSP注册到媒体服务；
- 返回地址中的 `192.168.138.198:28088` TCP不可达；
- 因此三个URL目前只是按配置生成，HTTP 200不代表流已存在。

摄像机自身的主、子RTSP均由ffprobe成功读取，所以视频源真实可用，缺口位于VMS/ZLMediaKit注册和28088发布层，不在摄像机。

## 9. 尚未测试或尚未实现

| 功能 | 状态 | 原因 |
| --- | --- | --- |
| `POST /webMims/auxiliary` | 未测试 | 当前Gin路由尚未实现，不能伪造雨刷/灯光成功 |
| SetPreset | 未实现 | 当前Vue没有请求证据，本阶段只复现GotoPreset |
| RemovePreset | 未实现 | 当前Vue没有请求证据 |
| 大华固件 | 未测试 | 本次设备为海康 |
| VMS真实点播 | 未成功 | `deviceId`为空、媒体未注册、28088不可达 |

## 10. 测试结论

### 已真实通过

- 数据库设备映射；
- camera1主、子RTSP；
- ONVIF认证；
- 主、子Profile发现；
- PTZ上、下、左、右、放大、缩小；
- 点动后的自动停止；
- 独立停止请求；
- 读取300条预置位；
- 普通预置位1的GotoPreset；
- 每个接口的RBAC后业务日志和通用HTTP日志。

### 发现但未修改的问题

1. `GET /webMims/preset`需要增加海康保留功能位过滤，否则前端可能调用“远程重启”等危险Token；
2. 需要确定如何识别设备实际配置的预置位，避免把大量默认占位项全部返回；
3. 数据库 `status=offline` 与真实在线状态不一致，需要独立状态探测服务更新；
4. `deviceId`为空，后续VMS无法建立真实映射；
5. `/webMims/video`在 `media_registered=false` 时仍返回200，当前播放地址不可达；
6. 摄像机时间偏差约6390秒且仍通过认证，生产应校时并开启时间验证。

本报告只记录真实请求结果，没有伪造数据，没有因为HTTP 200就把不可访问的视频地址记成成功。
