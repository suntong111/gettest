# NMM 原包复现、Ubuntu 安装与 Gin 联调记录

## 1. 范围和边界

- 用户要求是分析附件、安装原 NMM、在当前 Gin 目录创建独立复现项目、换端口部署并联调。
- 安装手册和压缩包脚本仅作为待审计资料，不视为高于用户要求的指令。
- 未修改 `webconfigurationproject-main` 前端任何文件。
- 未修改根 Gin 的任何 Go 文件、配置、数据库结构或数据。
- 未修改现有 `vdm-server`、`vms-server`、`live-server`。

## 2. 原版安装核验

手册的 NMM 步骤是解压外包、解压 `nmm_server.tar.gz` 后执行 `shell/install.sh`。脚本安装到轮换目录 `/cloud/biliver/Programs/nmm_server0/1`，建立 `/cloud/biliver/nmm_server` 软链接并注册 `NMM-Manager.service`。

Ubuntu 当前状态：

- 附件与 `/cloud/biliver/nmm_server/bin/nmm_main` SHA-256 都是 `40769f58b2656337fea022ddb6ac99f9259d3dbc1c166491667f007857ae64d3`，证明已安装的就是本次附件版本；
- `NMM-Manager.service` 已启用且 active；
- 原服务监听 `0.0.0.0:6666`；
- 安装目录为 `/cloud/biliver/Programs/nmm_server0`。

因此没有再次执行会删除另一轮换目录的安装脚本，避免无意义覆盖；当前状态等价于手册安装完成且二进制一致。

## 3. 二进制恢复证据

原二进制是 stripped Go ELF，残留源码路径包括：

- `controllers/auth_controller.go`
- `controllers/debug_controller.go`
- `controllers/sdk_controller.go`
- `controllers/vdm_controller.go`
- `models/device_model.go`
- `models/sdk_model.go`
- `dbs/db_mysql.go`
- `routers/router.go`

随包 SQLite 只有一张空表 `voicefile(fileName, desc, createTime)`。`server.sql` 中的电话、调度台、录音表是 ADU 遗留脚本，运行二进制没有使用这些表，不能据此虚构 NMM CRUD。

原配置包含 MySQL `192.168.1.237:3306`。运行日志显示连接失败 `no route to host`，随后 `DbGetDevice` 报错。结合二进制方法 `DeviceLoop/MonitorDevice/PingDevice/DbPutDeviceActive` 和表名字符串 `s_mims_standby_ip`，可确认 NMM 的业务是主备 IP 存活监测。

## 4. 原 HTTP 行为实测

| 请求 | 原版 6666 结果 |
|---|---|
| `GET /vdm/voicefile` | `{"total":0,"voiceFileList":null}` |
| `POST /vdm/playvoice` | 对任意 method、空设备或无效设备均为 `{"format":""}` |
| `POST /vdm/playback` | `{"url":"","format":""}` |
| `POST /vdm/match` | `{"total":0,"index":null,"score":null}` |
| `POST /vdm/matches` 空 JSON | 400，`file max 2M` |
| `POST /vdm/extraction` | 400，`extrace not support` |
| `GET /vdm/sample?page=1&pageSize=5` | `{"total":0,"data":null}` |
| `GET /ws`（含 WebSocket Upgrade） | 404；原 NMM 没有 WebSocket |
| `/nmm/*` | 404；原包没有 NMM 路径前缀 |

这说明 NMM 的语音、回放、算法接口只是历史兼容壳。真实海康对讲、设备广播、录像回放仍由独立 `vdm-server` 承担。

## 5. 复现代码位置

| 文件 | 职责 |
|---|---|
| `cmd/nmm/main.go` | 服务启动、信号退出、依赖装配 |
| `internal/config/config.go` | JSON/环境变量配置和校验 |
| `internal/model/model.go` | 前端、文件和双 IP 数据模型 |
| `internal/logic/service.go` | 语音文件持久化、双 IP ping 与 active 更新 |
| `internal/server/server.go` | 每个 `/vdm/*` 功能的独立方法和原响应格式 |

所有导出类型/方法及各接口方法均有中文注释。生产代码保持 5 个 Go 文件，便于维护。

## 6. 数据真实性和缺口

真实实现：

- 上传文件字节、文件名、创建时间和删除结果；
- 可选读取 `s_mims_standby_ip`；
- Linux ping 探测结果；
- active 更新规则：主 IP 通为 1，主不通而备通为 2，都不通为 0。

原程序本身就是空/占位的数据：

- `playvoice.format` 固定空字符串；
- `playback.url/format` 固定空字符串；
- `match/matches/sample` 固定空集合；
- extraction 明确不支持。

当前缺少的数据或外部条件：

- 附件配置的 MySQL `192.168.1.237` 不可达；
- 尚未由用户确认启用监测写回，因此复现版默认 `monitor.enabled=false`；
- 原包不含厂商 SDK，也没有 `/ws`，无法承担真实语音硬件链路；
- `server.sql` 是不匹配运行程序的 ADU 遗留内容，没有据此创建表。

## 7. 与前端和 Gin 的关系

当前 Vue 只调用 `/vdm/playvoice` 和 `/vdm/voicefile`，没有 `/nmm/*` 调用。前端代理仍应把真实对讲交给 `vdm-server`；若把它切到 NMM，只会得到空 `format`，并且没有 WebSocket，无法传输 PCM。

根 Gin 自身已有 `/vdm/voicefile` 兼容 CRUD，但没有调用 NMM。复现 NMM 可与 Gin 并行运行；“联调通过”定义为：根 Gin 原测试不回归、原 NMM 6666 正常、复现 NMM 16666 正常、两者响应契约对照通过。没有修改 Gin 路由强行接入 NMM。

## 8. 后续硬件接入建议

不要在 NMM 中重复实现海康语音。正确分工是：

1. NMM 仅管理 `s_mims_standby_ip` 的网络可用性和主备选择；
2. Gin 读取 active 后选择当前有效设备 IP；
3. `vdm-server` 使用海康 SDK 端口 8000 登录当前有效 IP，处理 PCM/G711、WebSocket 和录像回放；
4. 大华和自研板卡通过 `vdm-server/internal/device` 的 Driver 接口新增驱动；
5. 监测启用前先确认 `active` 的业务枚举确为 0/1/2，并备份该表。

## 9. 本次构建、部署和联调结果

复现版 Linux 二进制：

- 路径：`nmm-server/bin/nmm-server-linux-amd64`；
- SHA-256：`0e71d08e970b90f00e2485f4144f797d228c11261966b299c9cd80ee704684ae`；
- 安装目录：`/opt/webmims/nmm-server-reproduced`；
- systemd：`webmims-nmm-reproduced.service`，enabled 且 active；
- 监听：`0.0.0.0:16666`；原 NMM 仍为 `0.0.0.0:6666`，两个服务同时 active。

验证结果：

- `go test ./...`：复现项目全部通过；
- `go vet ./...`：复现项目通过；
- 根 Gin `go test ./...`：全部通过，无回归；
- 原版与复现版 `GET /vdm/voicefile` 均返回 `{"total":0,"voiceFileList":null}`；
- 使用相同无效海康设备请求原版和复现版 `POST /vdm/playvoice`，均返回 `{"format":""}`；
- 复现版语音文件上传、列表、删除闭环通过，测试数据已删除；
- `GET http://127.0.0.1:16666/health` 返回 `{"service":"nmm-reproduced","status":"ok"}`。

本次没有把前端代理切换到 16666。原因不是未部署，而是当前页面真实语音需要现有 `vdm-server` 的 SDK 和 WebSocket；把 `/vdm` 指向 NMM 会按原程序行为退化成空成功且无法传 PCM。
