# API 25：Gin `POST /webMims/video` 对接独立VMS

## 1. 本次范围和结论

本次按原运行程序已经联调确认的链路修改主Gin：

```text
Vue POST /webMims/video
  -> Gin按uuid查询s_mims_device
  -> Gin POST 独立VMS /vms/video
  -> VMS从海康RTSP取流并推送live_main:10000
  -> VMS确认/stat/livestat存在publisher
  -> Gin把VMS的url转换为前端rtmp
  -> Vue使用28088 HTTPS HTTP-FLV播放
```

本次没有修改Vue，没有修改数据库结构或字段，没有把播放地址写入数据库。原Gin中的ZLMediaKit`getMediaList/addStreamProxy`兼容实现已经移除，避免同一路视频同时走两套媒体后端。

## 2. 前端真实请求和返回格式

前端文件`webconfigurationproject-main/src/api/video/video.ts`当前固定发送：

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "设备UUID"
}
```

前端播放器从响应中直接解构`httpFlv`，所以Gin返回格式保持：

```json
{
  "rtmp": "rtmp://媒体入口/live/sub-lan--设备UUID",
  "httpFlv": "https://127.0.0.1:28088/live/sub-lan--设备UUID.flv",
  "hls": "https://127.0.0.1:28088/live/sub-lan--设备UUID.m3u8"
}
```

独立VMS返回的RTMP字段名是`url`。该字段只在Gin Logic中转换为`rtmp`，没有要求前端适配VMS私有格式。

## 3. 数据库查询和字段映射

Repository使用参数化查询：

```sql
SELECT uuid, COALESCE(ip,''), COALESCE(port,0), COALESCE(userName,''),
       COALESCE(password,''), COALESCE(deviceType,''), COALESCE(manufacturer,''),
       COALESCE(vmsUrl,''), COALESCE(channelNum,0), COALESCE(nvrIp,''),
       COALESCE(nvrPassword,''), COALESCE(nvrChannel,0)
FROM s_mims_device
WHERE uuid = ?
```

Gin交给VMS的字段映射：

| VMS字段 | 数据来源 | 规则 |
| --- | --- | --- |
| `uuid` | `s_mims_device.uuid` | 原样 |
| `ip` | `ip`或`nvrIp` | 有NVR时使用NVR地址 |
| `port` | `port` | 当前原协议直接传设备端口 |
| `userName` | `userName` | 不写日志 |
| `password` | `password`或`nvrPassword` | 有NVR密码时覆盖，不写日志 |
| `manufacturer` | `manufacturer` | `hk/hik/hikvision→hk`，`dh/dahua→dh` |
| `deviceType` | `deviceType` | 有NVR时强制`nvr`，否则只接受`ipc/nvr` |
| `channelId` | 原IPC规则或`nvrChannel` | IPC为0；NVR使用大于0的`nvrChannel` |
| `subType` | Vue请求 | 只接受`main/sub` |
| `pushModel` | Vue请求 | 只接受`lan/wan` |

当前海康同时真实支持`002`和`102`辅码流路径，所以按原webMims传IPC`channelId=0`能够实际取流，不是写死的假成功。

## 4. 当前真实设备

本次从现有设备接口只读确认：

| 字段 | 当前值 |
| --- | --- |
| UUID | `93c2b7fa-55d2-4ae7-a614-543f1d9e1983` |
| 设备名 | `haikang` |
| IP | `192.168.100.120` |
| 端口 | `554` |
| 厂家 | `hk` |
| 类型 | `ipc` |
| `channelNum` | `1` |
| `vmsUrl` | `127.0.0.1:6633` |

用户名存在数据库，密码也存在数据库，但本文、代码和zap日志均不记录真实密码。用户曾提到的`.112`在本机80/554/8000均不可达；数据库当前已经是可用的`.120`，本次没有更新设备记录。

## 5. VMS节点数据库来源

用户后续确认不使用节点环境覆盖。当前已新增`s_mims_vms_node`并插入`127.0.0.1:16634`，设备管理下拉框通过`GET /webMims/vms`查询该表。

点播始终使用设备自身保存的`s_mims_device.vmsUrl`，`VIDEO_VMS_ENDPOINT_OVERRIDE`和`VIDEO_VMS_URLS`读取逻辑已经删除。当前摄像头仍保存`127.0.0.1:6633`，本次没有替用户修改；用户可在设备管理页面选择16634并保存。

VMS请求超时和受控Header仍可配置：

```powershell
$env:VIDEO_VMS_REQUEST_TIMEOUT = "15s"
$env:VIDEO_VMS_SUBJECT_SAAS = "webMims"
```

## 6. MVC和代码文件

视频点播生产模块控制为5个Go文件：

| 文件 | 分层职责 |
| --- | --- |
| `internal/video/model.go` | 前端、数据库、VMS模型和业务错误 |
| `internal/video/repository.go` | 参数化查询真实设备连接字段 |
| `internal/video/logic.go` | 参数校验、IPC/NVR映射、VMS编排和响应转换 |
| `internal/video/vms_client.go` | `POST /vms/video` HTTP客户端、Header、超时和响应校验 |
| `internal/video/handler.go` | Gin Controller、中文Swagger注释、zap和错误响应 |

此外修改：

- `config/config.go`：增加独立VMS配置；
- `cmd/server/main.go`：注入VMS Client；
- `internal/router/router.go`：沿用已有视频RBAC路由，本次无需改动；
- 删除旧ZLMediaKit模型拆分、`media_client.go`和独立`handler_play.go`。

## 7. RBAC和错误响应

路由继续使用`RequireAnyRight(200,800,810)`：

| 情况 | HTTP | JSON |
| --- | --- | --- |
| 无Token | 418 | 现有鉴权格式 |
| 无200/800/810权限 | 403 | 现有RBAC格式 |
| 请求缺字段 | 400 | `code=40002` |
| 不支持的命令/码流/网络 | 400 | `code=40003` |
| UUID不存在 | 404 | `code=40401` |
| 设备连接字段不完整 | 422 | `code=42201` |
| VMS节点未配置 | 503 | `code=50301` |
| VMS拒绝、超时或响应不完整 | 502 | `code=50201` |
| 数据库等内部错误 | 500 | `code=50002` |

Gin不会把VMS内网错误体、SQL、设备密码或RTSP地址返回给前端。

## 8. zap日志

每次接口调用都有通用访问日志和视频业务日志。成功日志记录：

- 操作者；
- 设备UUID；
- 流名称；
- 厂家和设备类型；
- 只包含协议、主机、端口的VMS节点。

失败日志记录业务错误分类。禁止记录设备密码、NVR密码、完整请求体、完整RTSP和带查询参数的下游地址。

## 9. Ubuntu 28088 HTTPS代理

Ubuntu原`live_main`真实监听：

- 10001：HTTP-FLV；
- 10002：HLS；
- 10003：状态接口。

本次安装Ubuntu Nginx `1.24.0`并新增独立站点：

```text
https://127.0.0.1:28088/live/*.flv  -> http://127.0.0.1:10001
https://127.0.0.1:28088/live/*.m3u8 -> http://127.0.0.1:10002
https://127.0.0.1:28088/live/*.ts   -> http://127.0.0.1:10002
https://127.0.0.1:28088/stat/livestat -> http://127.0.0.1:10003
```

部署源文件：

- `deploy/nginx/webmims-media.conf`；
- `deploy/nginx/webmims-media-openssl.cnf`；
- `deploy/nginx/webmims-media.crt`。

Ubuntu安装位置：

- `/etc/nginx/sites-available/webmims-media.conf`；
- `/etc/nginx/sites-enabled/webmims-media.conf`；
- `/etc/nginx/ssl/webmims-media.crt`；
- `/etc/nginx/ssl/webmims-media.key`。

本地证书已导入Windows当前用户受信任根，指纹为`95590B0FEA17270B8293E1EE8E7F71916AB65248`。这是本地联调证书，不是生产证书；生产必须替换为正式域名证书并同步修改VMS pull地址。

## 10. 真实联调结果

2026-08-25使用数据库现有海康设备完成：

| 验证 | 结果 |
| --- | --- |
| 主Gin健康检查 | `127.0.0.1:8092` HTTP 200 |
| 无Token点播 | HTTP 418 |
| admin点播 | HTTP 200 |
| VMS响应等待 | 约2.16秒后成功 |
| publisher | 目标key存在、`clients=1`、videoBytes增长 |
| HTTPS状态代理 | HTTP 200，CORS `*` |
| HTTP-FLV | HTTP 200；3秒读取266,746字节 |
| HLS | HTTP 200；返回m3u8和真实`.ts`分片 |
| VMS DELETE清理 | HTTP 200 |
| 清理后VMS会话 | `total=0` |
| 延迟清理后媒体状态 | `publishers=null`、`players=null` |
| `go test ./...` | 通过 |
| `go vet ./...` | 通过 |

FLV是持续响应，测试中的curl退出码28是达到主动设置的3/5秒测试上限；在退出前已取得HTTP 200和数十万真实媒体字节，不是接口超时失败。

## 11. 数据缺失、默认值和是否伪造

### 没有伪造

- 设备UUID、IP、端口、厂家、类型、账号和密码来自现有数据库；
- 播放地址来自VMS真实响应，不由Gin自行拼接；
- VMS只在live_server出现publisher后返回成功；
- FLV/HLS都读取了真实媒体内容；
- 没有把播放地址写入不匹配的数据库字段。

### 受控默认或迁移配置

- `X-Subject-Saas`默认`webMims`；
- VMS超时默认15秒；
- IPC `channelId=0`来自原程序实测规则，当前海康002路径真实可用；
- 视频VMS下拉节点`127.0.0.1:16634`来自数据库`s_mims_vms_node`；
- 设备在页面保存前仍使用自身原`vmsUrl=127.0.0.1:6633`；
- TLS证书为本地联调证书。

### 尚缺

- 正式域名和生产TLS证书；
- 独立VMS正式迁回/部署到6633；
- 大华和NVR实机端到端验证；
- NVR独立用户名字段，当前数据库只有通用`userName`和`nvrPassword`；
- 前端没有实际调用`cmd=stop`，因此本次没有猜测Gin停止协议；
- 数据库没有流会话表，本次也没有新增字段或写入动态地址。

## 12. 当前运行状态和下一项

- 主Gin：`127.0.0.1:8092`，PID `27168`；
- 独立VMS：`127.0.0.1:16634`；
- Ubuntu Nginx：28088 HTTPS已启动；
- Ubuntu live_main：10000～10003继续使用原进程。

本接口等待用户审核。审核通过后，下一项建议先核对并实现`cmd=stop`到`DELETE /vms/video`的停止链路；当前Vue源码没有实际发送stop，所以需要先确认原webMims请求和前端触发时机，不能直接猜测。
## 13. 2026-08-25 海康ONVIF/RTSP端口分离修复

### 13.1 修改原因

真实接口按数据库设备原值调用时返回502。设备记录`port=80`可用于Gin的ONVIF PTZ、预置位，但独立VMS此前又把同一字段直接用于RTSP，实际生成了错误的`:80/Streaming/Channels/102`地址。对照请求只把RTSP端口临时换成554后，VMS、live_server、28088 FLV/HLS全部成功。

### 13.2 代码修改

只修改独立VMS，没有修改Gin、Vue或数据库：

- `vms-server/internal/live/resolver.go`：新增海康默认RTSP端口常量554；`manufacturer=hk`构造RTSP地址时使用554，不再使用请求中的ONVIF端口；
- `vms-server/internal/live/service_test.go`：测试输入改为真实冲突场景`port=80`，仍断言生成`:554/Streaming/Channels/102`。

大华逻辑未改，Gin请求与响应字段未改，数据库字段和值未改。

### 13.3 部署和回滚

- 正式Windows构建：`vms-server/vms-reproduced-next.exe`；
- 修改前备份：`vms-server/vms-reproduced-next.pre-hikvision-rtsp-fix.exe`；
- 当前16634运行新构建；
- 运行配置仍是FFmpeg推送到Ubuntu旧live_server 10000，状态10003，浏览器出口28088。

### 13.4 正式入口实测

完全按数据库`port=80`调用：

```text
POST http://127.0.0.1:8081/webMims/video
```

结果：

- HTTP 200；
- 返回`rtmp/httpFlv/hls`三个真实字段；
- publisher key为`live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220`；
- publisher `clients>0`；
- HLS 200，真实m3u8；
- HTTP-FLV 200，3秒读取236471字节；
- `DELETE /vms/video`返回200；
- VMS会话回收为0。

`go test ./...`和`go vet ./...`均通过。测试期间正在运行的Vue页面又发起了重复POST，因此删除后页面会重新启流；这是调用端仍处于打开状态，不是本次RTSP端口修复失败。并发POST在同一会话首次启动过程中可能启动两个codec的竞争现象已记录，未在本次未经确认扩大修改。
