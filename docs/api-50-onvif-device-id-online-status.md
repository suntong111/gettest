# API 50：ONVIF 设备编号与在线状态

> 完成日期：2026-08-31  
> 结论：已按摄像机 ONVIF `GetDeviceInformation` 的真实响应更新 `deviceId` 和 `status`。前端、接口字段、VMS、ZLM、Nginx 和 Ubuntu 媒体服务均未修改。

## 1. 本次实现的行为

设备状态检测只采用一条规则：

1. Gin 从 `s_mims_device` 读取 `protocolType=onvif` 设备的 IP、端口、用户名和密码；
2. 直接调用该设备的 ONVIF `GetDeviceInformation`；
3. 调用成功：把响应中的 `SerialNumber` 写入 `s_mims_device.deviceId`，并把 `status` 写为 `online`；
4. 调用失败：只把 `status` 写为 `offline`，不清空以前已经取得的 `deviceId`；
5. Gin 启动时立即检测一次，此后每 30 秒检测一次。

没有增加 Ping、RTSP、ZLM 或厂家私有协议判断，也没有新增前端接口。

## 2. 修改记录

| 文件 | 修改内容 | 影响范围 |
| --- | --- | --- |
| `internal/device/model.go` | 新增仅供后台检测使用的 `ProbeDevice`，包含 UUID、IP、端口和 ONVIF 登录信息 | Go 后端内部，不改变 JSON 返回字段 |
| `internal/device/repository.go` | 新增 `ListProbeDevices` 读取 ONVIF 设备；新增 `UpdateProbeResult` 写入 `deviceId/status` | 只更新 `s_mims_device` 已有字段，不改表结构 |
| `internal/device/online.go` | 新增定时检测；直接发送 `GetDeviceInformation` 并解析 `SerialNumber` | 设备在线状态和编号刷新 |
| `cmd/server/main.go` | 在 Gin 运行上下文中启动 `RunOnlineCheck`，服务退出时检测任务同步结束 | 只影响 Gin 后台任务生命周期 |

明确未修改：

- `webconfigurationproject-main` 前端代码；
- `/webMims/device` 路由、请求参数和响应字段；
- `/webMims/video` 及其他视频接口；
- `vms-server`、`live-server1`、ZLMediaKit；
- Nginx 和 Ubuntu 服务；
- 数据库表结构。

## 3. 前端为什么能直接显示

设备管理页面原来就调用：

```http
GET /webMims/device?page=1&pageSize=100
```

原接口本来就返回 `deviceId` 和 `status`。本次只是让后台持续更新数据库里的两个已有字段，所以页面刷新后继续按原字段展示，不需要修改前端。

173-2 的本次真实结果：

```json
{
  "uuid": "3809b4ca-6660-42e6-baeb-8a64220",
  "deviceId": "DS-2DC2D40IW-D3/W20210403CCCHF78197609W",
  "deviceName": "173-2",
  "ip": "192.168.100.120",
  "port": 80,
  "status": "online",
  "protocolType": "onvif"
}
```

## 4. 编译、重启和测试结果

### 4.1 编译测试

执行：

```powershell
$env:GOCACHE='D:\Go\workspace\gin\.gocache'
$env:GOPATH='D:\Go\workspace\gin\.gopath'
& 'D:\App\bin\go.exe' test ./internal/device ./internal/ptz ./internal/auxiliary
& 'D:\App\bin\go.exe' build -trimpath -buildvcs=false -o .cache\webmims-server-api50.exe ./cmd/server
```

结果：

```text
?    webmims-api/internal/device       [no test files]
ok   webmims-api/internal/ptz
ok   webmims-api/internal/auxiliary
```

### 4.2 服务重启

- 已核对并停止旧进程：`.cache/webmims-server-api45-final.exe`；
- 已启动新进程：`.cache/webmims-server-api50.exe`；
- 新进程 PID：`31772`；
- `GET http://127.0.0.1:8092/health`：HTTP 200，返回 `{"status":"ok"}`。

### 4.3 接口与前端代理测试

使用 admin 登录后分别测试：

- Gin 直连：`http://127.0.0.1:8092/webMims/device`；
- 前端代理：`http://localhost:8080/webMims/device`。

两条链路均返回 173-2 的真实 `deviceId` 和 `status=online`。当前 12 台记录的检测结果是 2 台在线、10 台离线；离线表示本轮 `GetDeviceInformation` 没有成功，不是写死状态。

## 5. Evidence → Finding → Path

| Evidence | Finding | Path |
| --- | --- | --- |
| E-01：`GetDeviceInformation` 真实响应得到序列号 `DS-2DC2D40IW-D3/W20210403CCCHF78197609W` | F-01：173-2 的 ONVIF 服务和账号当前可用 | 摄像机 ONVIF → Gin 检测任务 → MySQL |
| E-02：8092 和 8080 两条设备列表请求均返回同一 `deviceId`、`status=online` | F-02：数据库更新已经通过原接口到达现有前端链路 | MySQL → `/webMims/device` → Vue 8080 代理 |
| E-03：相关 Go 测试通过且 `/health` 返回 200 | F-03：新进程已加载，PTZ/辅助控制包未因本次改动编译失败 | 新二进制 → Gin 8092 |

## 6. 使用限制

- `deviceId` 取的是 ONVIF 标准响应中的 `SerialNumber`，不是 Gin 自己生成的 UUID；
- 设备断网、ONVIF 端口不可达或用户名密码错误都会显示 `offline`；
- 状态最多约 30 秒刷新一次，页面需要重新查询/刷新才能看到新值；
- 单台设备检测失败不会重启 Gin、ZLM，也不会影响其他摄像机的视频流。
