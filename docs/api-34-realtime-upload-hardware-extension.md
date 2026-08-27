# API 34：普通 WebSocket、组态图片、传感器与电池扩展

开发与联调日期：2026-08-27（Asia/Shanghai）

## 1. 本批结论

本批没有修改 `webconfigurationproject-main` 前端，也没有改动既有业务模块的实现。新增了三个独立后端模块，并只在 `cmd/server/main.go` 和 `internal/router/router.go` 完成依赖装配与路由注册。

已完成并可用：

1. `GET /ws`：普通 JSON WebSocket，消息是文本 JSON，不是 VDM PCM 二进制流；
2. `POST /webMims/upload`；
3. `GET /webMims/photos/screen/:name`；
4. `GET /webMims/detectorList`；
5. `GET /webMims/detector`；
6. `GET /webMims/battery`；
7. `POST /webMims/battery`；
8. `DELETE /webMims/battery`。

已经注册但因缺少硬件协议而明确返回 HTTP 501，不能算硬件功能完成：

1. `GET /webMims/battery/status`；
2. `POST /webMims/battery/fangDian`。

这两条没有返回固定状态、随机电量或“操作成功”，避免把未执行的硬件动作伪装成成功。

## 2. 旧包、前端与数据库对照

### 2.1 旧 WebMims 能确认的内容

旧包 `webMims_server_Upgrade.tar.gz` 中的 stripped Go 二进制确认存在：

```text
/ws
/webMims/upload
../photos/screen/
models/ws_model.go
```

旧二进制不包含 `detectorList/detector` 和五条 `battery` 路径，因此不能声称传感器和电池实现是从该旧服务源码完整还原。

### 2.2 当前前端硬契约

- `src/utils/socket.ts` 对每一帧执行 `JSON.parse(e.data)`，所以 `/ws` 只能发送文本 JSON；
- 报警消息外层是 `{"wst":"border","data":...}`；
- 定位消息外层是 `{"wst":"machinePosition","data":...}`；
- 图片上传字段名是 `uploadfile`，额外提交 `filename`；
- Element Upload 成功回调读取 `res.data`，所以后端响应必须是 `{"data":"/webMims/photos/screen/..."}`；
- 传感器列表读取 `list[].uuid/name`，详情读取 `uuid/name/status/value`；
- 电池配置按 `deviceIp` 查询，表单字段是 `batteryIp/batteryPort/batteryId/batteryType/batteryBps/dischargeCycle`。

返回图片 URL 保留 `/webMims` 前缀是必要的：本地 Vue 只代理 `/webMims` 和 `/vdm`。若返回 `/photos/screen/...`，8080 会把请求留在前端开发服务器，无法到达 8092 Gin。

### 2.3 数据库再次核验后的纠正

API30 先前记录“没有传感器和电池表”不准确。2026-08-27 直接查询 `information_schema` 后确认：

- `s_mims_detector` 存在，当前 3 行；
- `s_mims_battery` 存在，当前 0 行；
- 两张表创建时间为 2026-08-21 14:04:25；
- 旧升级包 `conf/server.sql` 没有创建这两张表，它们来自本地环境的其他初始化过程。

## 3. 普通 JSON WebSocket

代码位置：

- `internal/realtime/model.go`：`Event`、`AlarmEvent` 和报警框字段；
- `internal/realtime/repository.go`：只读 `s_mims_task_data`，并关联 `s_mims_behavior_job`；
- `internal/realtime/logic.go`：连接中心、报警游标、定位状态变化检测和广播；
- `internal/realtime/handler.go`：Gin WebSocket Upgrade、文本 JSON 写入、来源检查；
- `cmd/server/main.go`：启动和停止后台轮询；
- `internal/router/router.go`：注册 `GET /ws`。

### 3.1 两类真实事件来源

| `wst` | 来源 | 触发条件 | 是否模拟 |
| --- | --- | --- | --- |
| `border` | `s_mims_task_data` 新增记录，关联 `s_mims_behavior_job` | 服务启动游标之后出现新报警 | 否 |
| `machinePosition` | 复用 `internal/machineposition.Logic.Get` | REST 同源状态 JSON 相对上次轮询发生变化 | 否 |

服务启动时先把最新报警设为游标，不重放全部历史报警；定位启动值只作为基线，不把后端重启伪装成硬件移动。

报警目标框来自 `boxes` JSON，报警内容来自 `content`，图片标识来自 `md5`。当前没有确认旧 `image` 字段所需的报警图片 Base64 生产链，因此 `image` 明确返回空字符串，同时保留真实 `md5`；没有用固定 Base64 图片填充。

规则缺失时 `areaCoordinate` 返回结构性空值 `{"region":[]}`，表示该报警没有可关联规则，不代表伪造了检测区域。

### 3.2 连接安全边界

旧前端原生 `new WebSocket(url)` 不携带 `token` 请求头。为了不修改前端，本批没有强行增加前端无法满足的 Header 鉴权，而是只接受：

- 同源 Origin；
- `localhost`；
- 回环地址；
- 私网 IP Origin。

`/ws` 是只读推送，不接收控制命令。正式跨公网部署前，仍应在 Nginx/网关层增加登录会话校验或一次性 WS ticket。

### 3.3 当前基础设施缺口

开发模式前端仍写死连接 `ws://192.168.1.186:81/ws`，而新 Gin 监听 8092。2026-08-27 使用 5 秒超时实际连接该 81 地址，结果为连接超时；因此代码完成不等于前端已经自动连到新 Gin。必须把 `192.168.1.186:81` 的 Nginx/端口转发 `/ws` 指向 `127.0.0.1:8092/ws`。该问题应只改部署代理，不能改前端业务代码。

## 4. 组态图片上传与访问

代码位置：

- `internal/screenasset/model.go`：错误和前端响应 Model；
- `internal/screenasset/logic.go`：文件头校验、随机命名、原子保存和安全解析；
- `internal/screenasset/handler.go`：上传与静态读取；
- `internal/screenasset/handler_test.go`：上传、读取、随机名和 SVG 拒绝测试。

安全规则：

- 最大 10 MiB，与前端实际代码判断一致；
- 只接受文件头确认为 JPEG、PNG、GIF 的内容；
- 不信任 `filename`、扩展名或客户端 MIME；
- 生成 128 位随机文件名，原文件名不会进入路径；
- 临时文件写完后再原子重命名；
- 静态读取只接受 `32位小写十六进制名 + 白名单扩展名`；
- 响应增加 `X-Content-Type-Options: nosniff`；
- SVG 虽被前端选择器允许，但因脚本/XSS 风险由后端返回 415。若业务必须支持 SVG，应先确定可信 SVG 清洗方案。

默认目录：

```text
D:/Go/workspace/gin/data/photos/screen
```

运行联调上传了一张现有 PNG，POST 返回随机 `/webMims/photos/screen/*.png`，随后 GET 返回 200；联调文件已从目录删除，没有留下测试图片。

## 5. 传感器接口和数据真假

代码集中在 `internal/hardwareextension` 的 `model.go/repository.go/logic.go/handler.go`。

两个接口只读取 `s_mims_detector`，不会生成随机数：

- `GET /webMims/detectorList` 返回 `{list:[{uuid,name}]}`；
- `GET /webMims/detector?uuid=111` 返回 `{uuid,name,status,value}`。

### 5.1 当前 3 条记录是模拟/未验证数据

当前库内容：

| uuid | name 原始值 | status | value | 判定 |
| --- | --- | --- | ---: | --- |
| `111` | `u6e29u5ea61` | `online` | 15.20 | 模拟/未验证 |
| `112` | `u6e7fu5ea61` | `online` | 56.30 | 模拟/未验证 |
| `113` | `u6c34u6d781` | `offline` | 0.00 | 模拟/未验证 |

判定依据：UUID 是连续演示编号，名称是被错误保存的 Unicode 转义片段，表中没有协议地址、单位、采集时间或质量码，也没有找到向该表持续写值的采集进程。接口会原样返回数据库值，但这些值不能作为现场真实传感器验收数据。

后续对接必须取得协议，并明确设备地址、单位、更新时间、断线状态和异常值规则；建议补 `updatedAt/unit/quality` 字段或单独采集表，再由采集器更新 `status/value`。

## 6. 电池接口和安全边界

`s_mims_battery` 当前为空，因此没有真实配置，也没有模拟配置。

已完成的配置接口只操作数据库：

- `GET /webMims/battery?deviceIp=...`：无配置返回 `{}`；
- `POST /webMims/battery`：按 `deviceIp` 新增或更新，校验两个 IP、端口、速率和维护周期；
- `DELETE /webMims/battery?id=...`：只删除配置，不发硬件命令。

尚未具备真实功能的接口：

| 接口 | 当前行为 | 原因 | 是否伪造成功 |
| --- | --- | --- | --- |
| `GET /webMims/battery/status` | HTTP 501，`电池控制器协议尚未接入` | 表中没有电量、电压、电流、输出电压、在线状态字段，也没有采集器 | 否 |
| `POST /webMims/battery/fangDian` | HTTP 501 并记录拒绝日志 | 没有命令帧、确认帧、互斥、超时、审计审批和现场授权规则 | 否 |

维护放电具有物理影响。在协议和授权条件确认前，不允许仅为了消除 404 返回 200。

## 7. RBAC

| 接口 | 权限 |
| --- | --- |
| `/webMims/upload` | 组态编辑权限 `200` |
| `/webMims/photos/screen/:name` | 随机 URL 公开读取，供 `<img>` 标签使用 |
| `detectorList/detector` | `200/800/810` 任一 |
| 电池配置 GET/POST/DELETE | 设备管理权限 `300` |
| 电池状态 GET | `300/800/810` 任一 |
| 维护放电 POST | 设备管理权限 `300`，当前仍安全拒绝 |

## 8. 测试与运行结果

全量测试：

```text
go test ./... 通过
```

运行程序：

```text
D:/Go/workspace/gin/.cache/webmims-server-api34-final.exe
PID 18592
监听 8092
GET /health -> 200
```

本机 API 联调：

- `detectorList` -> 200，3 条；
- `detector?uuid=111` -> 200，value 15.2；
- 空电池配置查询 -> 200，`{}`；
- 电池实时状态 -> 501，未伪造数据；
- 经 `localhost:8080` 前端代理图片上传 -> 200，返回 `/webMims/photos/screen/*.png`；
- 经 `localhost:8080` 前端代理图片读取 -> 200；
- `ws://127.0.0.1:8092/ws` -> WebSocket `Open`。
- `ws://192.168.1.186:81/ws` -> 5 秒连接超时，部署转发尚未打通。

## 9. 本批没有改什么

- 没有修改任何前端文件；
- 没有修改 VDM、VMS、Live、NMM 代码；
- 没有修改已有业务 Handler/Logic/Repository 的处理规则；
- 没有插入、更新或删除传感器、电池业务记录；
- 没有向任何电池控制器发送命令；
- 没有把前端 `socket.ts` 注释里的模拟报警和模拟定位消息搬到后端。

## 10. 下一批建议

1. 先把 `192.168.1.186:81/ws` 的反向代理指向新 Gin 8092，并做浏览器实际报警/定位推送联调；
2. 取得传感器协议和现场设备清单，开发真实采集器并清理/替换当前 3 条模拟记录；
3. 取得电池控制器读状态协议，补实时采集与 `battery/status`；
4. 明确放电命令、设备确认、并发互斥、超时恢复、审计审批和现场授权后，再实现 `fangDian`；
5. 决定 SVG 是继续禁止，还是引入经过验证的清洗流程。
