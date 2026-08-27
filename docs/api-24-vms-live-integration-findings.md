# API 24：独立 VMS 点播协议联调问题记录

## 1. 本次范围

本次只进行证据核对和联调，没有修改以下任何代码或配置：

- 现有 Gin `webmims-api`；
- 独立 `vms-server`；
- Vue 前端；
- MySQL 数据库及字段；
- Ubuntu 中的原 `vms_main`、`live_main` 和配置文件。

联调目标原计划为 `POST /vms/live`，但运行二进制证明该 Swagger 路径已经过时。真正用于 ONVIF/RTSP 点播的接口是：

```text
POST /vms/video
DELETE /vms/video
```

因此本次最重要的结论是：**不能继续按旧 Swagger 的 `/vms/live + deviceId/channelId/subtype` 直接修改 Gin。**

## 2. 联调环境

| 对象 | 地址/进程 | 状态 |
| --- | --- | --- |
| 原 `webMims_main` | Ubuntu `:8092` | 正在运行 |
| 原 `vms_main` | Ubuntu `:6633` | 正在运行 |
| 原 `live_main` | Ubuntu `:6670`、`:10000～10003` | 正在运行 |
| 独立复现 `vms-server` | Windows `:16633` | 已启动用于对照 |
| Windows Gin | Windows `:8092` | 本次未修改 |

原 VMS 构建信息由真实 `/vms/debug/test?level=version` 返回：

```text
BuildTime: 2026-04-10 10:50:37 CST
StartTime: 2026-08-25 08:09:59 CST
```

## 3. 原 Swagger 与运行二进制的差异

升级包 `conf/server.json` 的 Swagger 声明：

```text
POST /vms/live
DELETE /vms/live
X-Subject-Saas
deviceId: integer
channelId: integer
subtype: integer（0主码流、1辅码流）
```

对当前原二进制的真实请求结果：

| 请求 | 真实结果 |
| --- | --- |
| `POST /vms/live` | 404，未进入参数校验 |
| `POST /vms/live/` | 404 |
| `POST /live` | 404 |
| `POST /vms/video` | 进入真实点播 Controller |
| `DELETE /vms/video` | 进入真实停止 Controller |

二进制字符串和源文件路径同时证明真实实现为：

```text
/vms/video
controllers/live_controller.go
models/live_model.go
protos.PostVideoReq
protos.PostVideoRes
```

结论：包内 Swagger 与 2026 年运行二进制不是同一版协议。

## 4. 原 VMS 真实请求模型

通过原 `webMims_main -> vms_main` 的实际点播，以及使用不可路由标记值逐字段验证，确认 `/vms/video` 至少读取：

```json
{
  "uuid": "设备UUID",
  "ip": "摄像机或NVR地址",
  "port": 80,
  "userName": "设备账号",
  "password": "设备密码",
  "manufacturer": "hk",
  "subType": "main或sub",
  "channelId": 7,
  "pushModel": "lan或wan",
  "deviceType": "ipc或nvr"
}
```

账号密码只存在于原数据库、进程请求和原 VMS debug 日志，本 MD 不记录真实值。

### 4.1 `deviceId`

真实链路没有依赖 Swagger 的整数 `deviceId`：

- 原 `webMims_main` 发给 VMS 的实际请求包含 UUID 和设备连接参数；
- 标记请求中的 `deviceId` 没有进入 `PostVideoReq` 日志，也不影响 RTSP 拼接；
- 当前新摄像机记录的 `deviceId` 为空，因此也不能用 `deviceId` 作为当前联调的唯一 Resolver Key；
- 数据库中部分旧设备的 `deviceId` 是海康序列号字符串，并不是 Swagger 示例中的整数。

结论：当前独立复现服务以 `deviceId -> devices.json -> sourceUrl` 为主链路，与原运行程序不一致。

### 4.2 `channelId`

`channelId` 是整数，并直接参与厂商 RTSP 通道路径生成。标记请求验证：

```text
manufacturer=hk, channelId=7, subType=main
  -> /Streaming/Channels/701?transportmode=unicast

manufacturer=hk, channelId=7, subType=sub
  -> /Streaming/Channels/702?transportmode=unicast
```

没有提交 `channelId` 时原服务使用零值，仍拼出 `/Streaming/Channels/002` 并返回 HTTP 200。原服务没有对缺少通道进行有效校验。

需要特别注意：数据库的 `channelNum`、`nvrChannel` 与 VMS `channelId` 不能在没有设备类型规则时直接互换。真实原 webMims 请求对 IPC 使用了 `channelId=0`，所以后续修复前仍需明确：

- IPC 是否固定从 0 开始；
- NVR 是否使用 `nvrChannel`；
- 大华通道是否采用另一套编号规则。

### 4.3 `subType` 与旧 `subtype`

真实 VMS 只接受区分大小写的 JSON 字段 `subType`，值是字符串：

```text
main
sub
```

旧 Swagger 请求：

```json
{"deviceId":60,"channelId":1,"subtype":1}
```

发给真实 `/vms/video` 后返回：

```http
HTTP 400
```

```json
{
  "code": "svrErrorArgs",
  "msg": "can't parse body, json: cannot unmarshal number into Go struct field PostVideoReq.subType of type string"
}
```

结论：当前独立复现服务兼容数字 `subtype=0|1` 是基于旧 Swagger 的扩展，不是当前运行二进制的真实行为。

## 5. 鉴权真实结果

Swagger 声明 `X-Subject-Saas` apiKey，但真实 `/vms/video` 测试结果为：

| Header | 结果 |
| --- | --- |
| 不带 `X-Subject-Saas` | 请求正常进入 Controller |
| `X-Subject-Saas: random-value` | 请求正常进入 Controller |
| `X-Subject-Saas: webMims` | 请求正常进入 Controller |

`auth_controller.go` 会记录方法和 URI，但没有拒绝空值或随机值。因此当前原 VMS 实际没有执行有效的 apiKey 校验。

当前独立复现服务默认要求 Header：

```text
不带 Header -> 401 vmsUnauthorized
任意非空 Header -> 继续处理
```

这是安全加强，但不是原二进制的真实行为。修改时建议继续保留“可配置强制鉴权”，由 Gin 固定发送受控 Header；不建议为了逐字复制原缺陷而永久关闭鉴权。

## 6. 原 VMS 真实响应

直接请求真实 `POST /vms/video` 返回：

```json
{
  "url": "rtmp://127.0.0.1:10000/live/sub-lan--设备UUID",
  "hls": "https://192.168.1.234:28088/live/sub-lan--设备UUID.m3u8",
  "httpFlv": "https://192.168.1.234:28088/live/sub-lan--设备UUID.flv"
}
```

注意 VMS 使用字段 `url` 表示 RTMP，不是 `rtmp`。原 `webMims_main` 会把它转换成 Vue 需要的：

```json
{
  "rtmp": "rtmp://127.0.0.1:10000/live/sub-lan--设备UUID",
  "httpFlv": "https://192.168.1.234:28088/live/sub-lan--设备UUID.flv",
  "hls": "https://192.168.1.234:28088/live/sub-lan--设备UUID.m3u8"
}
```

当前独立复现 VMS 直接返回 `rtmp/httpFlv/hls`，与原 VMS 层的响应不一致。

## 7. “HTTP 200”不等于真实启流成功

本次对原 webMims 的真实请求：

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "d7db200d-1281-4f60-be1c-3925fdf"
}
```

原 webMims 返回 HTTP 200 和三种播放地址，但 VMS 日志紧接着显示：

```text
codec_client.go: Read content failed EOF
```

系统中没有存活的 codec 子进程，也没有对应媒体流。因此该 200 只是“地址已经拼出来”，不是视频已经推送成功。

更严重的真实行为是，向 `/vms/video` 提交空 JSON 也会返回：

```json
{
  "url": "rtmp://127.0.0.1:10000/live/---",
  "hls": "https://192.168.1.234:28088/live/---.m3u8",
  "httpFlv": "https://192.168.1.234:28088/live/---.flv"
}
```

同时它尝试启动无效的：

```text
rtsp://:@:0/
```

这属于原程序参数校验和成功判定缺陷。用户明确要求不伪造数据，所以当前独立复现服务“codec 启动失败不返回 200”的设计必须保留，不能照搬该 bug。

## 8. live_server 与 28088

原 `live_main` 的真实监听配置：

| 端口 | 作用 | 当前状态 |
| --- | --- | --- |
| 6670 | live 服务控制入口 | 正在监听 |
| 10000 | RTMP 推流入口 | 正在监听 |
| 10001 | HTTP-FLV | 正在监听 |
| 10002 | HLS | 正在监听 |
| 10003 | HTTP 运维/`stat/livestat` | 正在监听 |
| 28088 | 配置中的对外 HTTPS 入口 | 本机没有监听 |

真实 `http://127.0.0.1:10003/stat/livestat` 返回：

```json
{"publishers":null,"players":null}
```

但原 VMS 配置轮询的是：

```text
https://192.168.1.234:28088/stat/livestat
```

该地址当前不可达，VMS 日志约每 10 秒记录一次超时。由此确认：

- 28088 不是 `live_main` 自己监听的端口；
- 28088 应由现场反向代理或端口转发提供；
- 本地复现环境缺少该反向代理；
- VMS 当前无法通过配置地址确认发布者/播放器状态。

## 9. 真实硬件启流阻塞

本次没有取得可播放视频，原因均已真实验证：

1. Ubuntu/WSL 到 `192.168.100.120` 和数据库当前记录的 `192.168.100.112` 的 80、554 端口均不可达；
2. 原 codec 的动态库仍缺少：

```text
libcudart.so.10.0
libcublas.so.10.0
libcurand.so.10.0
libcudnn.so.7
```

3. 本机没有 28088 反向代理；
4. 原 VMS 的媒体状态轮询地址指向不可达的 `192.168.1.234:28088`；
5. 原数据库中的旧设备全部处于离线状态，新摄像机没有进入 Ubuntu 原 webMims 数据库；
6. 新摄像机记录的 `deviceId` 为空，不过真实 `/vms/video` 本身并不需要该字段。

因此本次取得的是**真实协议响应和真实失败原因**，不是“视频播放成功”。

## 10. 当前独立 `vms-server` 对照结果

当前代码没有修改，真实测试结果：

| 用例 | 当前独立服务结果 |
| --- | --- |
| `POST /vms/live` 不带 Header | 401 |
| 随机非空 Header + 空请求 | 400 |
| 旧 Swagger 数字请求 | 404，未配置源 |
| 旧设备序列号 `deviceId` | 404，未配置源 |
| 原真实路由 `POST /vms/video` | 404 |
| `config/devices.json` | 空，不会伪造源 |
| `go test ./...` | 通过 |
| 本次 `go vet ./...` | 长时间无输出后手动终止，本次不标记通过 |

## 11. 待审核的问题与建议修改

以下仅是修改建议，本次没有执行：

### P0：协议主链路不一致

1. 增加原真实路由 `POST/DELETE /vms/video`；
2. `/vms/live` 是否保留为兼容别名由用户确认，不能继续把它写成唯一原接口；
3. 新增真实 `PostVideoReq` 字段：UUID、设备 IP、端口、用户名、密码、厂家、设备类型、字符串 `subType`、`channelId`、`pushModel`；
4. 原 VMS 层响应改为 `url/httpFlv/hls`，由 Gin `/webMims/video` 转成 `rtmp/httpFlv/hls`；
5. 不再把 `deviceId` 和 `devices.json` Resolver 当作原主链路，可保留为不含凭据的可选安全部署模式。

### P0：成功判定不能复制原 bug

1. 请求字段必须严格校验，空 UUID/IP/端口/账号、非法通道和码流不得启动 codec；
2. codec 立即退出、RTSP 无法连接或动态库缺失时不得返回播放成功；
3. 建议等待 `10003/stat/livestat` 出现对应 publisher 后再返回 200；
4. 超时应返回 502/503，不返回格式正确但无法播放的地址。

### P1：媒体出口

1. 本地联调优先把状态检测指向 `127.0.0.1:10003`；
2. 安装或恢复 28088 HTTPS 反向代理后，再使用浏览器正式播放地址；
3. 明确 28088 到 10001/10002/10003 的代理规则；
4. 不能把“10000 端口监听”当作某一路视频已经存在。

### P1：硬件与 codec 环境

1. 先解决 WSL 到摄像机 80/554 的路由；
2. 安装与原 codec ABI 匹配的 CUDA 10/cuDNN 7，或者提供不依赖 Darknet 的普通转封装进程；
3. 使用真实摄像机完成 main/sub、打开/停止、重复打开和播放器断开测试；
4. 分别确认 IPC、NVR、海康和大华的 `channelId` 规则。

### P1：鉴权和敏感日志

1. 原服务未有效校验 Header，但复现版本建议继续支持可配置强制鉴权；
2. Gin 调用时固定发送受控 Header；
3. 当前原 VMS debug 日志会打印完整 RTSP 和设备密码，复现版本必须继续禁止记录 `sourceUrl`、密码和完整命令行。

## 12. 下一步

请先审核以上真实差异。审核确认后，下一步应先修改独立 `vms-server` 的协议层和普通点播 Launcher，再进行真实硬件启流；在独立 VMS 能确认 publisher 之前，不应修改 Gin `POST /webMims/video` 切换到它。

## 13. 审核确认后的实施结果（2026-08-25）

用户确认后，本次只修改独立 `vms-server` 和文档，没有修改Vue、现有Gin接口或数据库字段。

### 13.1 已修改

1. 新增当前真实路由 `POST/DELETE /vms/video`，旧 `/vms/live` 保留为兼容入口；
2. `/vms/video`严格接收`uuid/ip/port/userName/password/manufacturer/deviceType/channelId/subType/pushModel`；
3. 当前支持已有证据的海康`/Streaming/Channels/{channel}01|02`和大华`/cam/realmonitor`规则；
4. VMS响应改成真实层级的`url/httpFlv/hls`；
5. FFmpeg/codec使用RTSP TCP输入，不通过Shell拼接命令；
6. 新增`paas.stat`和`codec.publishTimeout`，只有状态接口出现目标publisher且`clients>0`才返回200；
7. publisher超时返回HTTP 502、`vmsPublisherTimeout`，并停止codec；
8. 修复Windows不支持`os.Interrupt`时的FFmpeg停止逻辑；
9. zap日志增加UUID、厂家、设备类型、通道、码流和结果，但不写用户名、密码、源URL或完整命令；
10. 增加`VMS_PAAS_PUSH/VMS_PAAS_PUSH_LAN/VMS_PAAS_PULL/VMS_PAAS_PULL_LAN/VMS_PAAS_STAT`部署覆盖项。

### 13.2 实机结果

| 检查 | 结果 |
| --- | --- |
| `192.168.100.112:80/554/8000` | 均不可达，不能作为本次视频目标 |
| `192.168.100.120:80/554/8000` | 均可达 |
| 海康101主码流 | ffprobe成功，H.264，1920×1080 |
| 海康102辅码流 | ffprobe成功，H.264，704×576 |
| Ubuntu原live_main | `172.28.161.22:10000～10003`可达 |
| `POST /vms/video` | HTTP 200，返回`url/httpFlv/hls` |
| POST成功判定 | 对应publisher存在且`clients=1`、videoBytes增长 |
| `DELETE /vms/video` | HTTP 200 |
| 停止后VMS状态 | `total=0` |
| 停止后媒体状态 | `publishers=null`、`players=null` |
| `go test ./...` | 通过 |
| `go vet ./...` | 通过 |

实机使用的用户名和密码没有写入本文、代码、配置或zap日志。

### 13.3 仍未完成和不应误报的部分

1. 用户描述的“网页地址`.120`、设备IP`.112`”与网络实测矛盾；本次证明确实可取流的是`.120`，数据库若仍保存`.112`，后续Gin调用前必须由用户确认是否修正设备记录；
2. 28088 HTTPS反向代理仍缺失，当前不能宣称返回的HTTP-FLV/HLS浏览器地址可播放；
3. 当前Windows联调使用FFmpeg完成普通H.264转封装，不代表缺CUDA10/cuDNN7的原AI codec已经恢复；
4. 大华规则已有代码和单元验证依据，但本次没有大华实机；
5. Gin `POST /webMims/video`尚未切换到独立VMS，符合“先审核一个，再进行下一个”的要求。

## 14. 下一步（等待用户审核）

本接口审核通过后，下一项应先确认数据库设备连接IP究竟保存`.120`还是`.112`，再修改Gin `POST /webMims/video`：查询真实设备字段，调用独立`POST /vms/video`，把VMS的`url`转换为前端要求的`rtmp`，并透传`httpFlv/hls`。在28088代理完成前，文档必须继续标注浏览器播放出口缺失。
