# API 31：行为规则 CRUD、设备规则查询与摄像机抓图

完成日期：2026-08-27（Asia/Shanghai）

## 1. 本次完成范围

本批次新增以下接口：

| 方法 | 路径 | 用途 | RBAC |
| --- | --- | --- | --- |
| GET | `/webMims/behaviorJob` | 按 `id` 查询规则，未传时返回全部规则 | 设备管理 300 |
| POST | `/webMims/behaviorJob` | 新增一台设备的行为规则 | 设备管理 300 |
| PUT | `/webMims/behaviorJob` | 修改指定 `uuid` 的完整规则 | 设备管理 300 |
| DELETE | `/webMims/behaviorJob?id=...` | 删除规则 | 设备管理 300 |
| GET | `/webMims/behaviorJobDevice?id=...` | 按设备 UUID 查询播放器规则框 | 300/800/810 任一 |
| POST | `/webMims/photo` | 实时获取设备抓拍图 | 设备管理 300 |
| GET | `/webMims/photos/cap/:name` | 供前端 `<img>` 读取本次抓图 | 随机文件名静态读取 |

没有修改前端。已有 Gin 模块的业务代码没有修改；只在 `router.go` 和 `main.go` 增量注册新模块。

## 2. 前端契约

当前 Vue 代码要求规则查询返回：

> 注意：下面这段 JSON 只是说明前端字段格式的示例数据，不是数据库中的真实任务，也不是接口当前实际返回值。其中“区域入侵规则”、时间、阈值等均为文档演示值。

```json
{
  "total": 1,
  "jobInfoList": [
    {
      "uuid": "...",
      "deviceUuid": "...",
      "jobName": "区域入侵规则",
      "jobType": "区域入侵",
      "areaCoordinate": "{\"region\":[]}",
      "execWeek": "1,2,3,4,5,6,7",
      "execTime": ["00:00:00~23:59:59"],
      "illegalThreshold": 1,
      "illegalConfirm": 2,
      "repeatTime": 3,
      "sensitivity": 5,
      "enable": 1
    }
  ]
}
```

`POST /webMims/photo` 返回：

> 注意：下面的“随机文件名.jpg”只是响应格式示例。现场相机抓图尚未成功，因此本次没有取得真实图片 URL。

```json
{"url":"/webMims/photos/cap/随机文件名.jpg"}
```

前端现有代码继续使用 `BASE_URL + url`，不需要修改。

## 3. 数据库和真实性

没有新增表、字段或索引。CRUD 使用现有 `s_mims_behavior_job` 的 12 个字段：

```text
uuid, deviceUuid, jobName, jobType, areaCoordinate, execWeek, execTime,
illegalThreshold, illegalConfirm, repeatTime, sensitivity, enable
```

写入约束：

- `deviceUuid` 必须存在于 `s_mims_device`；
- 一台设备只允许一条规则，与当前设备页面和播放器只读取第一条的行为一致；
- `areaCoordinate` 必须是包含 `region` 数组的 JSON；
- `execWeek` 只允许 1～7，去重后排序；
- `execTime` 只允许 `HH:mm:ss~HH:mm:ss` 数组；
- 阈值、确认时间和重复间隔不能为负数；
- sensitivity 为 1～10，enable 只能为 0 或 1；
- 新增和修改在数据库事务中同时校验设备和重复规则。

当前真实数据仍是原来的 3 条旧规则。它们只有 `uuid/deviceUuid`，其他字段为 NULL。本次没有补造任务数据；读取时仅把 NULL 转成前端安全空值：

- `areaCoordinate` → `{"region":[]}`，避免 `JSON.parse` 失败；
- `execTime` → `[]`；
- 字符串 → `""`，数值 → `0`。

### 3.1 接口数据真假清单

| 接口 | 当前数据来源 | 是否是假数据 | 说明 |
| --- | --- | --- | --- |
| `GET /webMims/behaviorJob` | 真实表 `s_mims_behavior_job` | 否 | 返回数据库真实记录；旧记录的 NULL 会在响应阶段转换为空字符串、0、空数组或 `{"region":[]}`，这些是兼容默认值，不代表数据库中真实配置了这些值 |
| `POST /webMims/behaviorJob` | 前端提交后真实写入 `s_mims_behavior_job` | 否 | 没有写死成功响应；设备不存在、字段不合法或重复配置都会返回错误 |
| `PUT /webMims/behaviorJob` | 前端提交后真实更新数据库 | 否 | 更新真实记录，不会自动生成业务字段 |
| `DELETE /webMims/behaviorJob` | 真实删除数据库记录 | 否 | 不存在的 UUID 返回 404，不模拟删除成功 |
| `GET /webMims/behaviorJobDevice` | 按设备 UUID 查询真实规则表 | 否 | 没有规则时返回真实空列表，不伪造检测区域 |
| `POST /webMims/photo` | 真实设备表连接参数和实时 ONVIF 请求 | 没有模拟图片，但现场成功尚未验证 | 当前相机网络连接失败时返回 502；不会返回占位图、历史图片或假 URL。本次没有取得真实抓图成功数据 |
| `GET /webMims/photos/cap/:name` | 读取 `POST /photo` 成功后落盘的真实图片文件 | 否，但当前没有现场真实文件 | 只有真实抓图成功并生成随机文件名后才能读取；不存在时返回 404 |

本批接口代码中没有写死设备、规则、统计数字、图片 URL 或“模拟成功”响应。需要特别区分以下三类非现场业务数据：

1. 第 2 节 JSON 中的任务名称、时间、阈值和图片文件名全部是**文档格式示例**；
2. 单元测试中的 Repository、Capturer、Storage 和图片字节是**测试模拟对象/测试数据**，只在 `go test` 进程中使用，不会进入运行中的接口或数据库；
3. 临时端口 `18092` 联调时新增过一条**人为构造的 CRUD 测试规则**，只用于验证新增、查询、修改、删除链路，联调结束后已删除，不属于现场业务数据。

当前可以确认的现场真实数据只有：数据库原有 3 条旧规则及它们关联的真实设备 UUID。由于这 3 条记录除 `uuid/deviceUuid` 外的大部分字段为 NULL，所以当前没有真实任务名称、算法类型、检测区域、执行时间、阈值、灵敏度和启用状态可以展示。算法字典中的 9 条名称没有被复制或伪造成行为任务。

## 4. 抓图实现

抓图链路是：

```text
POST /webMims/photo {uuid}
  -> s_mims_device 读取 ONVIF IP/端口/账号
  -> ONVIF GetProfiles
  -> ONVIF GetSnapshotUri
  -> Basic 或 Digest 下载真实图片
  -> 限制 Snapshot URI 必须仍指向设备 IP
  -> 限制最大 10 MiB，只接受 JPEG/PNG 文件头
  -> 随机 128-bit 文件名保存到 data/photos/cap
  -> 返回 /webMims/photos/cap/{name}
```

兼容历史数据：设备表 `.120` 把通用端口保存成 RTSP 554，因此抓图先按保存端口尝试，554 失败后仅对同一设备回退标准 ONVIF 80；没有写死某台相机 IP，也没有修改设备表端口。

安全限制：

- 不信任摄像机返回的任意外部 URL，目标主机必须等于设备 IP；
- 日志不记录密码或 Snapshot URI 鉴权信息；
- 图片名不可预测且严格校验，拒绝目录穿越；
- 抓图失败返回 502 `{"msg":"摄像机抓图失败"}`，不返回演示图片或假 URL。

## 5. 新增和修改的代码

### 新增模块

| 文件 | 内容 |
| --- | --- |
| `internal/behaviorjob/model.go` | Job、查询条件、设备连接和错误模型 |
| `internal/behaviorjob/repository.go` | behavior_job 事务 CRUD、设备查询 |
| `internal/behaviorjob/logic.go` | 参数校验、一设备一规则、抓图编排 |
| `internal/behaviorjob/photo.go` | ONVIF、Basic/Digest、图片校验和文件存储 |
| `internal/behaviorjob/handler.go` | 7 个独立 Gin 方法和 Swagger 中文注释 |
| `internal/behaviorjob/logic_test.go` | 规则校验、旧 NULL、抓图 URL 单元测试 |
| `internal/behaviorjob/photo_test.go` | Digest 和安全文件存储测试 |

### 必要增量修改

| 文件 | 修改 |
| --- | --- |
| `internal/router/router.go` | 注册 7 条新路由并复用现有 300/800/810 RBAC |
| `cmd/server/main.go` | 初始化 Repository、Logic、ONVIF Capturer 和 Photo Storage |
| `docs/api-30-webmims-frontend-gap-audit.md` | 将本批接口标为完成，重算剩余接口和下一批顺序 |

## 6. 测试和联调

自动测试：

- `go test ./...` 全部通过；
- `go vet ./...` 全部通过；
- 覆盖有效新增、非法区域、执行时间序列化、旧 NULL 兼容、抓图 URL、Digest 和目录穿越。

这里的自动测试使用内存中的模拟 Repository、模拟抓图器、模拟存储和临时目录；它只能证明业务分支、响应格式和安全校验正确，不能证明现场摄像机已经成功抓图。

真实数据库联调使用临时端口 `18092`，没有替换当前 8092 进程：

1. 登录 admin 成功；
2. `GET /webMims/behaviorJob` 返回真实 3 条旧规则；
3. `GET /webMims/behaviorJobDevice?id=73cc...` 返回对应 1 条规则；
4. 在 `.120` 设备上临时 POST 新增一条人为构造的测试规则成功；
5. PUT 修改任务名称成功；
6. GET 按 UUID 查询到修改结果；
7. DELETE 成功；
8. 再查 `.120` 设备规则总数为 0，该条人为构造的测试数据已清除。

抓图真实联调结果：

- 请求设备：`192.168.100.120`；
- Windows 临时 Gin 进程对设备保存端口 554 和回退 ONVIF 80 均无法建立 ONVIF 会话；
- 接口在 15 秒边界返回 HTTP 502 和稳定错误 JSON；
- 没有生成图片文件，没有写假数据。

因此代码、数据库和响应契约已完成，现场图片成功仍差一项外部条件：让实际运行 Gin 的主机能够访问 `.120:80`，并确认摄像机已启用 ONVIF。现有 WSL 的相机静态路由只服务 WSL 内进程，Windows 临时进程不会自动复用该路由。

## 7. 当前 8092 重启结果与 Ubuntu 重启方法

### 7.1 本机实际重启结果

2026-08-27 已确认前端 `localhost:8080` 的 `/webMims` 代理目标是 Windows `127.0.0.1:8092`，不是 Ubuntu 中的旧 `WEBMIMS-Manager.service`。此前 API 31 只在临时 18092 验证，8092 仍运行旧构建，所以 `behaviorJobDevice` 返回 404。

本次已执行：

1. 构建包含 API 31 的新 Gin；
2. 停止旧 8092 PID 27168；
3. 启动 API 31 后直连和 8080 代理均由404变为带 RBAC 的接口响应；
4. 完成 API 32 后再次升级8092，当前 PID 为26836，程序为 `.cache/webmims-server-api32.exe`；
5. admin Token 经 `http://localhost:8080/webMims/behaviorJobDevice?id=...` 实测 HTTP 200；该设备当前没有规则，真实响应为 `{"total":0,"jobInfoList":[]}`。

### 7.2 Ubuntu 部署后的标准重启方式

当前 WSL/Ubuntu 中尚未安装本 Gin 对应的 `webmims-gin-reproduced.service`；现有 `WEBMIMS-Manager.service` 是旧升级包服务，不能用它冒充新 Gin。新 Gin 后续按独立服务部署后，建议服务名固定为：

```text
webmims-gin-reproduced.service
```

重启命令：

```bash
sudo systemctl restart webmims-gin-reproduced.service
sudo systemctl status webmims-gin-reproduced.service --no-pager
sudo journalctl -u webmims-gin-reproduced.service -n 100 --no-pager
curl -i http://127.0.0.1:8092/health
```

更新二进制时必须先在项目目录构建 Linux amd64 文件，再替换 `/opt/webmims/gin-server-reproduced/bin/webmims-api`。数据库密码、JWT 签名密钥等应放在权限为600的独立 EnvironmentFile 中，不写入 Markdown 或 systemd unit。推荐流程：

```bash
cd /mnt/d/Go/workspace/gin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/webmims-api ./cmd/server
sudo install -m 0755 /tmp/webmims-api /opt/webmims/gin-server-reproduced/bin/webmims-api
sudo systemctl restart webmims-gin-reproduced.service
curl -fsS http://127.0.0.1:8092/health
```

如果8092被Windows Gin占用，Ubuntu服务不能同时监听同一个镜像网络端口。部署前必须先决定由Windows还是Ubuntu提供8092，不能同时启动两个版本。

## 8. 下一批建议（已于 API 32 完成）

以下首页可见数据已在 `docs/api-32-homepage-visible-data.md` 中完成：

1. `GET /webMims/taskData/todayDataByJobType`；
2. `GET /webMims/taskData/last7DaysCount`；
3. `GET /webMims/device/count`；
4. `GET /webMims/deviceClass`，已确认来源为真实 `s_mims_device.deviceType`；
5. `GET /webMims/device/placeDevCount`，已确认重点区域字段为 `bss_place.keyPlace`；
6. `lastAlarmVideo` 和 `machineStatusRecord`。
