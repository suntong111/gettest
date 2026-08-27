# API 35：浏览器实时推送与硬件采集改造前确认单

检查日期：2026-08-27（Asia/Shanghai）

## 1. 本轮执行边界

用户要求先联调、把问题和数据库缺口写入 Markdown，并在确认后再修改代码。

因此本轮只完成：

- 前端 Socket 地址、Windows/WSL 监听和 Nginx 配置检查；
- 浏览器页面登录前状态检查；
- 传感器、电池配置、报警和定位表只读检查；
- 现场目标地址 TCP 可达性检查；
- 拟修改代码、拟补字段、拟写入10条模拟数据和回滚方案设计。

本轮没有：

- 修改前端、Gin 或 Nginx；
- 修改数据库表结构；
- 插入、更新或删除任何业务数据；
- 发送传感器查询帧、电池状态命令或维护放电命令；
- 用模拟消息冒充浏览器真实联调成功。

## 2. WebSocket 地址现状

### 2.1 前端已经改为直连8092

当前文件：

```text
D:/Go/workspace/gin/webconfigurationproject-main/src/utils/socket.ts
```

当前开发分支代码已经是：

```ts
? protocol + '//' + window.location.hostname + ':8092/ws'
```

原 `192.168.1.186:81/ws` 只保留为注释。用 `http://localhost:8080` 打开时，实际目标应为：

```text
ws://localhost:8092/ws
```

### 2.2 当前没有81端口代理

Windows 实际监听：

| 端口 | 进程 | 状态 |
| ---: | --- | --- |
| 8080 | Vue 开发服务 | LISTENING |
| 8092 | `webmims-server-api34-final.exe` | LISTENING |
| 81 | 无 | 未监听 |

Ubuntu-24.04：

- `nginx.service` 正在运行；
- Nginx 只监听 29088；
- 没有 `listen 81`；
- 没有 `/ws -> 8092` 配置。

结论：既然前端已经直连8092，再增加81反向代理是重复链路，并会让文档和实际前端不一致。本批建议不配置81代理。

## 3. 浏览器联调现状和待执行步骤

浏览器访问：

```text
http://localhost:8080/#/twoScreen
```

当前跳转到 `#/login`，页面显示用户名、密码和登录按钮，控制台尚无 Socket 日志。实际报警/定位联调尚不能宣布成功，原因有两个：

1. 浏览器会话尚未登录，`twoScreen` 组件没有挂载，因此没有创建业务 WebSocket；
2. `s_mims_task_data` 当前0条，`s_mims_position_machine` 只有一条2025-09-12的过期状态，没有新的真实事件可触发推送。

用户确认后拟执行：

1. 登录本地页面并确认 Network 中连接为 `ws://localhost:8092/ws`；
2. 新增一条明确标记为 `integration-test` 的临时报警记录；
3. 浏览器确认收到文本 JSON `wst=border`，报警组件刷新/声音逻辑触发；
4. 临时更新一条定位记录，确认收到 `wst=machinePosition`；
5. 恢复原定位记录并删除临时报警；
6. 记录消息、浏览器表现、后端日志和回滚结果。

临时测试记录不计入下面长期保留的10条模拟数据。

## 4. 当前传感器数据和协议结论

### 4.1 当前表

`s_mims_detector` 只有：

```text
uuid, name, status, value
```

当前3条：

| uuid | 名称 | 状态 | 值 | 判定 |
| --- | --- | --- | ---: | --- |
| 111 | 温度1（客户端显示存在编码异常） | online | 15.20 | 模拟/未验证 |
| 112 | 温度2（客户端显示存在编码异常） | online | 56.30 | 模拟/未验证 |
| 113 | 水浸（客户端显示存在编码异常） | offline | 0.00 | 模拟/未验证 |

### 4.2 缺少的协议资料

附件目录、旧 WebMims、复现 NMM 和当前 Gin 中都没有找到可证明现场传感器协议的资料。海康 SDK 头文件虽然包含通用模拟量、RS485、温湿度探测器结构，但不能据此认定现场传感器就是海康报警主机，也不能推断寄存器或通道号。

仍需用户/厂商提供：

- 厂商、型号和设备清单；
- 是 Modbus TCP、Modbus RTU over TCP、海康 SDK、HTTP/MQTT 还是私有协议；
- IP/串口服务器、端口、从站地址；
- 功能码、寄存器地址、数据类型、字节序；
- 比例、偏移、单位、量程和异常码；
- 轮询周期、超时、重试和断线判断。

### 4.3 拟补字段

建议扩展 `s_mims_detector`：

```text
manufacturer, model, protocol, host, port, slaveId,
registerType, registerAddress, functionCode, dataType, byteOrder,
scaleValue, offsetValue, unit, pollIntervalMs, timeoutMs,
quality, updatedAt, lastError, enabled, dataSource
```

其中 `dataSource` 只允许：

```text
real / mock / unknown
```

前端仍读取原 `uuid/name/status/value`，新增字段不要求修改前端。

## 5. 当前电池数据和协议结论

### 5.1 当前配置

`s_mims_battery` 当前不再是空表，有1条配置：

```text
uuid=cd0ea458-77f2-4645-8d0f-5778e04d8b53
deviceIp=192.168.1.119
batteryId=2503001
batteryIp=192.168.1.7
batteryPort=8234
batteryType=未知/编码异常
batteryBps=20
dischargeCycle=30
dischargeTime=NULL
```

该 `deviceIp` 在 `s_mims_device` 中没有对应设备。`192.168.1.7:8234` 本轮2秒 TCP 连接失败，因此不能证明它是在线现场电池控制器。这条记录应先标记 `unknown`，不能直接改成真实或删除。

### 5.2 状态字段全部缺失

前端 `battery/status` 要求：

```text
batteryIp, status, batteryPort, deviceName, batteryId,
dianLiang, batteryType, dianYa, batteryBps, dianLiu,
outV1, outV2, dischargeTime
```

当前配置表没有：

```text
status, deviceName, dianLiang, dianYa, dianLiu, outV1, outV2,
采集时间, 质量码, 错误信息
```

建议新增独立 `s_mims_battery_status`，不要把高频实时状态写回配置表：

```text
uuid, batteryUuid, status, dianLiang, dianYa, dianLiu,
outV1, outV2, collectedAt, quality, lastError, dataSource
```

### 5.3 读状态协议仍缺失

仅凭端口8234和 `batteryBps=20` 不能推断命令。至少需要：

- 厂商、型号、协议文档；
- 建链方式和设备ID编码；
- 状态查询帧、响应帧、CRC/校验方式；
- 电量/电压/电流/输出电压字节偏移和倍率；
- 心跳、超时、重连、异常码和最大并发数。

## 6. 维护放电安全设计

`fangDian` 不能在无协议和无授权规则时改成200。建议新增专用审计表 `s_mims_battery_command`：

```text
requestId, batteryUuid, commandType, state,
requestedBy, approvedBy, approvalNo,
requestedAt, sentAt, ackedAt, finishedAt,
timeoutAt, resultCode, resultMessage, payloadHash
```

拟实现规则：

1. 每个 `batteryUuid` 只有一个 active 命令；
2. 请求需要设备管理权限300；
3. 还需独立现场审批号和审批人，不能只依赖登录；
4. 命令发送前再次读状态并检查电量、温度、在线和维护窗口；
5. 使用请求ID保证幂等；
6. 明确发送超时、设备确认超时和恢复查询；
7. 只在控制器确认帧成功后返回成功；
8. 所有状态迁移写专用审计表，同时写 `sys_log` 摘要；
9. 进程重启后从数据库恢复未完成命令，不能只用进程内互斥锁。

需要用户确认：审批人来源、审批号规则、允许时间、最低电量、最长放电时间、急停/取消命令和现场失败处置。

## 7. 拟补10条模拟数据

为避免模拟值混入现场真实设备，建议使用保留测试网段 `192.0.2.0/24`，并在每条数据写 `dataSource=mock`。

拟长期保留共10条：

### 7.1 `s_mims_detector`：6条

- 保留 UUID 111/112/113，修正可读名称并明确 `dataSource=mock`；
- 新增 `mock-detector-004`：甲烷；
- 新增 `mock-detector-005`：一氧化碳；
- 新增 `mock-detector-006`：粉尘；
- 值采用固定、可识别的测试值，不使用随机数；
- `host` 使用 `192.0.2.x`，不会误连现场设备。

### 7.2 `s_mims_battery`：2条

- 新增 `mock-battery-001`；
- 新增 `mock-battery-002`；
- `deviceIp/batteryIp` 使用 `192.0.2.x`；
- 不修改当前 `cd0ea458-...` 未确认记录。

### 7.3 新表 `s_mims_battery_status`：2条

- 为两条 mock 电池各新增一条状态；
- 明确 `dataSource=mock`；
- 仅用于接口和前端字段展示，不启动采集器，不允许放电。

合计：6 + 2 + 2 = 10条。

### 7.4 不建议写入的表

- 不向 `s_mims_device` 添加假摄像机；
- 不向 `s_mims_task_data` 长期保留假报警；
- 不向 `s_mims_position_machine` 长期保留假定位；
- 不向 `sys_log` 伪造用户操作日志；
- 不创建模拟成功的放电命令。

## 8. SVG 决策

建议继续禁止 SVG，保持 HTTP 415。

原因：SVG 可包含脚本、事件属性、外部资源、`foreignObject`、链接和复杂解析差异。当前没有经过验证的服务端清洗器和安全策略。仅检查扩展名、MIME 或删除 `<script>` 都不够。

以后若业务必须支持，需同时满足：

- 使用成熟 SVG sanitizer；
- 删除脚本、事件属性、外部URL、`foreignObject` 和危险 data URI；
- 静态响应增加严格 CSP；
- 对清洗结果重新解析验证；
- 增加攻击样本测试后再开放。

## 9. 确认后拟修改的代码

1. `internal/hardwareextension/model.go`：增加协议配置、质量、采集时间和状态 Model；
2. `internal/hardwareextension/repository.go`：读写新增字段、状态表和命令审计表；
3. `internal/hardwareextension/logic.go`：采集状态、超时判断、命令状态机和安全校验；
4. 新增一个独立采集器文件，实现可取消轮询和每设备互斥；
5. `cmd/server/main.go`：启动、关闭采集器；
6. 保持前端不改，保持现有接口路径和响应字段；
7. `battery/status` 只有在真实协议实现后才由501改为200；
8. `fangDian` 只有在命令与授权规则确认后才由501改为真实执行。

## 10. 当前需要用户确认/补充

请确认以下内容后再改代码和数据库：

1. 不配置81反向代理，继续使用前端现有 `hostname:8092/ws`；
2. 是否同意按第7节对3张表补10条明确标识的模拟数据；
3. 是否同意给 `s_mims_detector` 增加第4.3节字段；
4. 是否同意新增 `s_mims_battery_status` 和 `s_mims_battery_command`；
5. 提供传感器和电池厂商、型号、协议文件及真实设备清单；
6. 提供维护放电审批、阈值、维护窗口、取消/急停规则；
7. SVG 是否确认继续禁止；
8. 是否允许使用本地账号登录浏览器，并用可回滚的临时报警/定位记录完成真实 WebSocket 页面联调。
