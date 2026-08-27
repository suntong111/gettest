# API 29：`/vdm/playvoice` 本地联调问题与待确认方案

诊断日期：2026-08-26（Asia/Shanghai）

## 1. 本轮范围

本轮只进行浏览器、接口、网络、数据库返回数据和服务日志诊断：

- 未修改前端源码；
- 未修改 Gin 原有功能；
- 未修改 VDM 代码和配置；
- 未操作摄像机扬声器，只尝试启动 SDK 登录；
- 本文件是本轮唯一新增内容，后续开发由用户确认方案后再执行。

测试页面：`http://localhost:8081/#/twoScreen`。页面登录状态正常，可以展开“堆煤检测”并看到 `haikang` 设备。

## 2. 实测结果

### 2.1 Gin 视频接口正常

使用后台 `admin` 登录后，按前端真实格式请求：

```text
POST http://localhost:8081/webMims/video
uuid=93c2b7fa-55d2-4ae7-a614-543f1d9e1983
subType=sub
pushModel=lan
```

实测 HTTP 200，返回 `rtmp/httpFlv`。这条链路是：

```text
Vue 8081
  -> /webMims 代理到 Windows Gin 127.0.0.1:8092
  -> 独立 VMS
  -> Windows 可直接访问摄像机
```

因此视频正常不能证明 VDM 代理或 Ubuntu HCNetSDK 网络正常。

### 2.2 页面 `/vdm/playvoice` 超时

真实设备请求发送到：

```text
POST http://localhost:8081/vdm/playvoice
```

12 秒内无响应并超时。检查现有 `vue.config.js`，开发代理仍固定为：

```text
/vdm -> https://192.168.1.186:28087
```

Windows 实测以下端口全部不可达：

```text
192.168.1.186:28087  false
192.168.1.186:81     false
192.168.1.186:28088  false
```

语音 WebSocket 的开发地址也固定为：

```text
ws://192.168.1.186:81/ws
```

结论：浏览器请求没有到达本次部署在 Ubuntu/WSL 的新 VDM。当前 8081 超时发生在第一跳代理，不是 HCNetSDK Controller 返回的错误。

### 2.3 新 VDM 的实际访问地址

新 VDM 在 WSL 中监听：

```text
172.28.161.22:16662  HTTP/WebSocket
172.28.161.22:16663  HTTP-FLV
```

实测：

```text
Windows -> 127.0.0.1:16662       connection refused
Windows -> 172.28.161.22:16662   HTTP 200
Windows -> 172.28.161.22:16663   HTTP 200
```

说明当前 WSL 的 localhost 转发没有生效，但 Windows 可以使用 WSL 虚拟 IP 访问服务。WSL 重启后该虚拟 IP 可能变化，不能直接写成长期生产地址。

### 2.4 WSL 无法访问摄像机网段

Windows 主机网卡：

```text
以太网 192.168.100.112/24
摄像机 192.168.100.120
```

Windows 实测摄像机端口：

```text
80    open
8000  open
554   open
```

WSL 当前是 NAT 模式，地址为 `172.28.161.22`，到摄像机的路由经过 `172.28.160.1`。WSL 实测：

```text
192.168.100.120:80    unreachable
192.168.100.120:8000  unreachable
192.168.100.120:554   unreachable
```

直接在 WSL 调用新 VDM 后，HCNetSDK 返回：

```json
{
  "code": "svrErrorArgs",
  "msg": "can't post play voice, device 192.168.100.120:8000: login failed, code=7"
}
```

海康错误码 7 对应连接设备失败。这里不是账号密码错误证据；在 TCP 8000 都不可达时，SDK 尚未完成设备登录。

### 2.5 设备端口字段不能直接作为 HCNetSDK 端口

Gin 的设备列表中，同一个 IP 存在两条记录：

| 设备名 | UUID | IP | `port` | `channelNum` | 厂家 |
| --- | --- | --- | ---: | ---: | --- |
| `haikang` | `93c2b7fa-55d2-4ae7-a614-543f1d9e1983` | `192.168.100.120` | 554 | 1 | hk |
| `173-2` | `3809b4ca-6660-42e6-baeb-8a64220` | `192.168.100.120` | 80 | 0 | hk |

页面树中的 `haikang` 会向 `/vdm/playvoice` 发送 `port=554`。当前 VDM 仅在请求端口为 80/443 时改成配置的 8000；收到 554 时会把 554 直接传给 `NET_DVR_Login_V40`。

实测错误也能区分：

```text
请求 port=80  -> VDM 实际登录 8000 -> code=7
请求 port=554 -> VDM 实际登录 554  -> code=7
```

第二种调用本身就是错误协议端口。`port` 在现有设备记录中混用了 RTSP/HTTP 端口，不能作为海康私有 SDK 端口。

## 3. 问题清单

| 编号 | 层级 | 问题 | 当前影响 |
| --- | --- | --- | --- |
| P1 | Vue 开发代理/部署 | `/vdm` 固定指向不可达的 `.186:28087` | POST 永远到不了新 VDM |
| P2 | Vue 开发 WebSocket/部署 | `/ws` 固定指向不可达的 `.186:81` | 即使 POST 成功，也无法发送或接收 PCM |
| P3 | Windows/WSL 网络 | WSL NAT 无法访问直连的 `192.168.100.0/24` | HCNetSDK 登录真实相机返回 code=7 |
| P4 | Windows/WSL 入口 | Windows localhost 没有转发到 WSL 16662 | 本地 Windows 代理不能使用 `127.0.0.1:16662` |
| P5 | VDM 端口语义 | `port=554` 被当成海康 SDK 端口 | 即使网络恢复也会登录错误端口 |
| P6 | 设备数据 | 同一 IP 有 554/80 两条记录且 channel 不同 | 页面选择不同记录会得到不同请求参数 |
| P7 | 尚未验证 | 设备实际音频格式未知 | 网络修复后仍需确认是否为 8kHz G711U/G711A |

## 4. 建议方案（等待用户选择）

### 方案 A：恢复原 `.186` 兼容网关

适合必须继续使用当前 webpack 开发服务器、且绝对不修改前端源码的情况。

1. 在真正拥有 `192.168.1.186` 的主机部署或代理新 VDM；
2. `https://192.168.1.186:28087/vdm/*` 转发到 VDM 16662；
3. `ws://192.168.1.186:81/ws` 转发到 VDM 16662 `/ws`；
4. VDM 所在主机必须可以直接访问 `192.168.100.120:8000`。

优点：当前 8081 开发前端完全不变。缺点：需要 `.186` 主机权限；当前该主机三个相关端口均不可达。

### 方案 B：本地同源部署（推荐用于本机联调）

不改前端源码，但不再由 webpack dev-server 直接占用 8081：

1. 对现有前端做 production build，不修改任何 Vue/TS/JS；
2. 使用 Nginx 在 `localhost:8081` 提供现有静态文件；
3. `/webMims` 代理到 Windows Gin 8092；
4. `/vdm` 代理到新 VDM；
5. `/voice/ws` 以 WebSocket 方式代理到新 VDM `/ws`。

production 构建中的前端 WebSocket 本来就使用同源 `/voice/ws`，因此无需修改源码。该方案仍必须先解决 WSL 到摄像机网段的问题。

### WSL 到摄像机网络

推荐在确认允许重启 WSL 后，将 WSL2 改为 mirrored networking，再执行 `wsl --shutdown` 并重新启动服务。目标验收是：

```text
WSL -> 192.168.100.120:8000 open
Windows -> localhost:16662 HTTP 200（或由反向代理使用稳定入口）
```

这是系统网络配置，会中断当前 WSL 中原版 VDM、新 VDM、VMS 等服务，必须单独确认后执行。若不能调整本机 WSL，则应把新 VDM 部署到一台本身能访问摄像机网段的 Ubuntu 主机。

## 5. VDM 代码建议（等待用户确认）

只修改独立 `vdm-server/internal/device/driver.go`，不修改 Gin 和前端：

1. 对 `manufactor=hk` 始终使用 `hardware.hikvisionSdkPort`（默认 8000）；
2. 不再根据请求中的 80/443/554 猜测 SDK 端口；
3. 请求的 `port` 只作为原设备信息记录，不传给 `NET_DVR_Login_V40`；
4. 当前 `haikang` 的 `chn=1` 可以继续用于对讲；
5. 后续 NVR 下挂 IPC 需要单独的语音通道映射，不能直接复用录像通道号。

建议增加测试：

```text
hk + request port 80   -> SDK port 8000
hk + request port 443  -> SDK port 8000
hk + request port 554  -> SDK port 8000
hk + request port 8000 -> SDK port 8000
```

## 6. 用户确认后联调顺序

1. 先解决 P1/P2，让 8081 的 HTTP 和 WebSocket 真正到达新 VDM；
2. 解决 P3，让 VDM 主机能访问摄像机 TCP 8000；
3. 完成 P5 的 VDM SDK 端口修正；
4. POST `talk` 应返回 200 和 `format=g711u/g711a`；
5. 建立 WebSocket，只发送 1～2 秒静音 PCM 后关闭，验证发送和句柄释放；
6. 再经现场允许发送低音量测试音；
7. 从摄像机端讲话，验证设备回调 PCM 能在浏览器播放；
8. 最后验证多设备 broadcast、filecast 和有录像时间段的 playback/FLV。

在第 4 步之前，点击页面“开始对讲”只会得到超时或 SDK code=7，重复点击不会绕过网络问题。
