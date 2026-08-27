# VMS Server 独立复现项目

## 1. 项目定位

本项目根据 `vms_server_Upgrade.tar.gz` 中的配置、Swagger、Shell、Linux二进制符号和运行日志，在缺失原源码的情况下复现VMS控制服务。它是独立Go模块，默认监听 `6633`，没有写入现有 `webmims-api` Gin模块，也没有修改Vue。

```text
webMims Gin :8092
  -> HTTP + X-Subject-Saas
VMS Server :6633（本项目）
  -> /vms/video设备直连参数（/vms/live保留兼容）
  -> 外部codec进程
  -> RTMP :10000
  -> HTTP-FLV/HLS :28088
```

原 `codec` 是依赖Darknet、x264、CUDA和cuDNN的C/C++二进制，没有源码，不能用Go凭空还原其神经网络实现。本项目复现其安全进程调度、参数、状态和停止机制，并保留可替换 `Launcher` 接口。普通点播只有在原 `live_server /stat/livestat` 出现对应且 `clients>0` 的 publisher 后才返回200，不提供“只拼地址”的假成功模式。

## 2. 已恢复的原包证据

### 2.1 配置

原 `conf/server.conf`：

- `appName=vms`；
- HTTP端口 `6633`；
- `paas.push/pushLan` 指向RTMP `10000`；
- `paas.pull/pullLan` 指向媒体服务 `28088`；
- GB28181 RTP端口范围 `20000～30000`；
- 轮转日志路径、大小和备份数。

### 2.2 公开HTTP协议

原Swagger公开的是已经过时的：

- `POST /vms/live`：打开一路视频；
- `DELETE /vms/live`：停止一路视频；
- Header apiKey：`X-Subject-Saas`；
- 请求字段：`deviceId/channelId/subtype`。

2026-08-25对运行二进制联调确认，当前真实主协议是 `POST/DELETE /vms/video`，请求直接携带 `uuid/ip/port/userName/password/manufacturer/deviceType/channelId/subType/pushModel`，响应为 `url/httpFlv/hls`。`/vms/live`只作为旧Swagger兼容入口，并继续兼容：

- 字符串或数字 `deviceId`；
- 新式 `subType=main|sub`；
- 旧式 `subtype=0|1`；
- `pushModel=lan|wan`；
- 可选UUID，用于保持 `sub-lan--UUID` 流名称。

### 2.3 codec和分析

原二进制包含：

- `controllers.AnalysisHandler`；
- `models.PostAnalysis`；
- `PostAnalysisReq/PostAnalysisRes`；
- `os/exec.Command`；
- `./codec -i ... -aimodel %s -uuid %s`；
- 普通点播 `-vcodec copy`；
- AAC、FLV及RTMP输出参数。

因此项目提供 `/vms/analysis` 兼容扩展。但该接口没有出现在原Swagger中，字段只恢复到 `analysis` 模型名称，不能宣称已经取得原厂完整私有协议。

## 3. 已实现功能

| 功能 | 状态 | 说明 |
| --- | --- | --- |
| 独立6633 HTTP服务 | 已实现 | 可用环境变量换测试端口 |
| `GET /vms/debug/test` | 已实现 | 与原运行服务一致返回空200 |
| `POST /vms/live` | 已实现 | 校验、解析源、启动codec、返回三种播放地址 |
| `DELETE /vms/live` | 已实现 | 停止并回收对应codec |
| `POST /vms/video` | 已实现并实机通过 | 海康/大华RTSP直连、codec转封装、等待真实publisher |
| `DELETE /vms/video` | 已实现并实机通过 | 按同一请求体停止任务并回收codec |
| `POST/DELETE /vms/analysis` | 已实现兼容层 | 使用受控模型名映射并传入`-aimodel/-uuid` |
| `GET /vms/status` | 新增运维接口 | 只返回安全会话摘要 |
| `X-Subject-Saas` | 已实现 | 可配置是否强制，默认强制 |
| 多次打开同一任务 | 已实现 | 幂等复用，不重复启动进程 |
| 进程及publisher检测 | 已实现 | codec缺库、立即退出、RTSP失败或publisher超时均不返回假200 |
| 服务退出清理 | 已实现 | SIGINT/SIGTERM停止全部codec |
| zap日志与轮转 | 已实现 | 使用原logPath/logSize/logBackup语义 |
| 设备源映射 | 已实现配置Resolver | 不猜测现场deviceId规则 |
| 模型白名单 | 已实现 | API不能提交任意本地模型路径 |
| RTSP/codec凭据日志保护 | 已实现 | 日志不记录sourceUrl和执行参数 |

## 4. 目录结构

```text
vms-server/
  cmd/vms/main.go                 进程入口和优雅退出
  config/server.json              兼容原server.conf的运行配置
  config/devices.json             现场设备源和模型白名单
  internal/config/config.go       配置加载、环境覆盖和校验
  internal/live/model.go          请求、响应和错误模型
  internal/live/resolver.go       deviceId及模型名称解析
  internal/live/runner.go         codec安全启动、检测和停止
  internal/live/service.go        会话和播放地址业务层
  internal/live/handler.go        Live/Analysis HTTP Controller
  internal/logger/logger.go       zap控制台和文件轮转
  internal/server/router.go       路由、apiKey和访问日志
```

## 5. 配置设备源和模型

`config/devices.json` 初始为空，表示没有取得现场映射，接口会返回404而不是伪造流。部署时填写真实配置：

```json
{
  "devices": {
    "真实deviceId": {
      "main": "rtsp://用户:密码@设备地址:554/主码流路径",
      "sub": "rtsp://用户:密码@设备地址:554/辅码流路径"
    }
  },
  "models": {
    "helmet": "/opt/webmims/models/helmet.cfg"
  }
}
```

源地址支持 `{channel}` 占位符。该文件包含摄像机凭据时，在Linux上应设置为仅服务账号可读，例如权限 `0600`，不得提交到版本库；可以用 `VMS_DEVICE_FILE` 指向现场文件。

## 6. 运行

### 6.1 Windows接口开发测试

原6633当前由Ubuntu原二进制占用，复现版本可先用16633：

```powershell
$env:VMS_SERVER_PORT = "16633"
go run ./cmd/vms
```

### 6.2 Ubuntu正式运行

```bash
cd /path/to/vms-server
go build -o bin/vms_main ./cmd/vms
VMS_CONFIG=config/server.json ./bin/vms_main
```

要运行原codec，需要将其放到配置的 `codec.binary` 路径，并安装它实际链接的动态库。当前附件codec检查结果：

```text
libx264.so.161       已提供
libdarknet.so        已提供
libcuda.so.1         WSL提供
libcudart.so.10.0    缺失
libcublas.so.10.0    缺失
libcurand.so.10.0    缺失
libcudnn.so.7        缺失
```

所以当前可以验证VMS HTTP控制层，但不能把codec AI推理标记为成功。

## 7. API

### 7.1 健康检查

```http
GET /vms/debug/test
```

成功为空响应HTTP 200，与原服务实测一致。

### 7.2 打开视频（当前真实协议）

```http
POST /vms/video
Content-Type: application/json
X-Subject-Saas: webMims

{
  "uuid": "设备UUID",
  "ip": "192.168.100.120",
  "port": 554,
  "userName": "设备账号",
  "password": "设备密码",
  "manufacturer": "hk",
  "deviceType": "ipc",
  "channelId": 1,
  "subType": "sub",
  "pushModel": "lan"
}
```

只有codec启动且live_server确认publisher在线后才返回。VMS层使用 `url` 表示RTMP：

```json
{
  "url": "rtmp://127.0.0.1:10000/live/sub-lan--设备UUID",
  "httpFlv": "https://127.0.0.1:28088/live/sub-lan--设备UUID.flv",
  "hls": "https://127.0.0.1:28088/live/sub-lan--设备UUID.m3u8"
}
```

旧 `/vms/live` 和旧Swagger请求仍作为兼容入口支持：

```json
{"deviceId":60,"channelId":1,"subtype":1}
```

### 7.3 停止视频

```http
DELETE /vms/video
Content-Type: application/json
X-Subject-Saas: webMims

请求体与POST完全相同。
```

### 7.4 打开AI分析

```http
POST /vms/analysis
Content-Type: application/json
X-Subject-Saas: webMims

{
  "deviceId": "真实deviceId",
  "uuid": "设备UUID",
  "channelId": 1,
  "subType": "sub",
  "pushModel": "lan",
  "analysis": "helmet"
}
```

`analysis`必须是`devices.json.models`中的名称，实际本地路径不会由HTTP直接传入。

## 8. 错误边界

| 场景 | HTTP | code |
| --- | --- | --- |
| 缺少`X-Subject-Saas` | 401 | `vmsUnauthorized` |
| 请求字段不合法 | 400 | `vmsErrorArgs` |
| deviceId没有源映射 | 404 | `vmsSourceNotFound` |
| 分析模型未登记 | 404 | `vmsAnalysisNotFound` |
| 停止不存在的任务 | 404 | `vmsSessionNotFound` |
| codec文件不存在 | 503 | `vmsCodecUnavailable` |
| codec缺库或启动即退出 | 502 | `vmsCodecStartFailed` |
| live_server未出现有效publisher | 502 | `vmsPublisherTimeout` |

原包没有公开错误JSON Schema，因此这里使用稳定错误码，同时在本文明确标记为复现项目格式。

## 9. 验证记录（2026-08-24）

- `go test ./...`通过；
- `go vet ./...`通过；
- 普通点播打开、幂等复用、停止测试通过；
- 分析模型到codec参数测试通过；
- 字符串deviceId和旧数字deviceId兼容测试通过；
- `subType`和旧`subtype`兼容测试通过；
- `X-Subject-Saas`、400和成功响应HTTP测试通过；
- 独立测试实例已在Windows `16633`启动；
- `/vms/debug/test`真实返回200；
- 未带Header访问`/vms/status`真实返回401；
- 带Header访问状态真实返回`{"total":0,"list":[]}`；
- 未配置设备源调用`POST /vms/live`真实返回404，没有伪造播放成功。

### 9.1 2026-08-25海康实机联调

- 实际在线地址是 `192.168.100.120`；用户提到的 `192.168.100.112` 的80/554/8000均不可达；
- ffprobe读取海康101主码流成功：H.264、1920×1080；
- ffprobe读取海康102辅码流成功：H.264、704×576；
- 独立VMS运行在Windows `16634`，FFmpeg推向Ubuntu原`live_main 172.28.161.22:10000`；
- `POST /vms/video`返回200前，`/stat/livestat`已出现`live/sub-lan--camera-192-168-100-120-run2`且`clients=1`；
- `DELETE /vms/video`返回200，会话变成0，最终`publishers=null/players=null`；
- 28088 HTTPS反向代理仍未安装，所以返回的浏览器FLV/HLS地址协议正确但当前不可访问；本次成功证据是RTSP、RTMP publisher与停止清理，不包含28088浏览器播放。

## 10. 尚缺的现场证据和功能

以下内容不能冒充已完成：

1. `X-Subject-Saas`真实租户值及原服务对值的校验规则；
2. webMims设备`deviceId`到VMS输入流的原现场映射来源；
3. 原 `/vms/live` 成功响应样本；当前三字段响应依据webMims正式返回和VMS二进制字段恢复；
4. `28088/stat/livestat`的完整成功响应Schema和发布者/播放器回收规则；
5. GB28181设备注册、SDP生成和RTP端口分配源码；
6. 原`AnalysisHandler`完整私有请求Schema；
7. Darknet cfg/weights及算法名称到模型文件的现场映射；
8. CUDA 10、cuDNN 7环境及海康/大华真实视频源联调。

因此当前完成的是“可编译、可运行、可测试、不会假成功的VMS控制服务复现”，不是Darknet算法源码重写。下一步应先取得一台设备的真实source映射和可运行codec环境，再进行 `/vms/live` 成功联调，之后才能让现有Gin `/webMims/video`切换到本服务。
