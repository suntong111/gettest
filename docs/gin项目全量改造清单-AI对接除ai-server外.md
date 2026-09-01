# gin 项目全量改造清单 —— 对齐 MIMS 源码的 AI 对接（ai-server 之外）

> 本文只覆盖 **ai-server 以外** 的代码。ai-server 自身的改造见：
> `docs/ai-server-对齐MIMS源码的算法对接改造清单.md`
>
> 证据来源：MIMS 真实源码（微信 `mims(1).zip`），路径记为 `zip:`。
> 行号对应的文件均为本次会话读取时的快照。

---

## 0. 一句话结论

**ai-server 改造只占整件事的 40%。** 真正把链路跑通，还要改
**主服务 7 个包 + vms-server 2 处 + compose 1 处 + 数据库 2 张表**。

最关键的断点不在 ai-server 里，而在这里：

> **`internal/behaviorjob/logic.go:63-96`** —— 规则新增/修改/删除之后，
> **完全没有通知任何 AI 组件**。数据库写完了就结束了，没有任何"去分析这路视频"的动作。

zip 里对应位置是 `behavior_model.go:363 / 424 / 460` 的 `device.JobWsEnable = true/false`，
后面跟着 6 秒定时扫描自动建 WS。**这一步缺失，整条报警回路就是死的**。

---

## 1. 总览：改哪里、改什么、多大工作量

| # | 模块 | 现状 | 必须改什么 | 优先级 | 行数 |
|---|---|---|---|---|---|
| 1 | `internal/behaviorjob/` | 规则 CRUD 完整，**改完不通知 AI** | 加通知钩子 + 补字段 + 放宽一设备一规则 | **P0** | ~180 |
| 2 | `internal/aiintegration/` | **空目录** | 实现 ai-server 客户端 | **P0** | ~150 |
| 3 | `config/config.go` | 无 AI 段 | 加 `AIServer` 配置块 | **P0** | ~25 |
| 4 | `cmd/server/main.go` | 无 AI 装配 | 注入客户端 + 启动 goroutine | **P0** | ~30 |
| 5 | `internal/video/` | 请求体**缺 `analysis` / `wsPort`** | 补两个字段 + 走 `/vms/analysis` | **P0** | ~60 |
| 6 | `vms-server` | 有 `/vms/analysis` **但缺 `wsPort`** | 加字段 + 填 `devices.json.models` | **P0** | ~50 |
| 7 | `internal/realtime/` | WS 广播完整，但**3 处硬编码** | 按 jobType 动态，回填 Total/Image | **P1** | ~40 |
| 8 | `internal/alarmquery/` | 算法字典**只有中文名** | 加英文 ims 名映射列 | **P1** | ~30 |
| 9 | `internal/device/` | 已有 `analysisType` / `channelNum` ✅ | 仅需变更联动 | P2 | ~20 |
| 10 | `compose.yaml` | 8 个服务，**无 ai-server** | 加服务 + 环境变量 | **P0** | ~30 |
| 11 | 数据库 | `s_mims_behavior_job` 缺字段 | ALTER 加列 | **P1** | DDL |
| 12 | `live-server1` | 媒体层已通 | **不用改**（理由见 §6） | — | 0 |

合计约 **615 行新增/修改**（不含 ai-server 的 1200~1500 行）。

---

## 2. 目标架构（改造后）

```
                        ┌──────────────── 主服务 webmims-api :8092 ────────────────┐
前端 Vue ──/behaviorJob──▶ behaviorjob.Logic                                       │
   ▲                        │ Create/Update/Delete                                 │
   │                        ▼ (★断点：现在没有这一步)                              │
   │                   aiintegration.Client ──HTTP──▶ ai-server :16634            │
   │                        │                            │                        │
   │                        │                            ├─▶ POST /vms/analysis   │
   │                        │                            │   (vms-server :6633)   │
   │                        │                            │      │                 │
   │                        │                            │      ▼                 │
   │                        │                            │  live-server1 :19003   │
   │                        │                            │      └─▶ ZLM 拉流转封装 │
   │                        │                            │                        │
   │                        │                            ├─◀ WS 算法结果 :82+N    │
   │                        │                            ├─  九道闸判定            │
   │                        │                            └─▶ INSERT s_mims_task_data
   │                        │                                                     │
   └──────/ws ◀── realtime.Logic（1s 轮询 task_data）◀────────────────────────────┘
```

**关键：媒体流和报警流是两条独立回路。**
媒体流（下行走 ZLM）已经通了；报警流（上行走 WS）**全线未接通**。

---

## 3. 主服务 webmims-api 逐项改造

### 3.1 `internal/aiintegration/` —— 空目录，要新建客户端 【P0】

现状：`ls internal/aiintegration/` 为空。全仓 grep 除 ai-server 自身外**零引用**。

要新建的文件：

| 文件 | 内容 |
|---|---|
| `internal/aiintegration/client.go` | HTTP 客户端，调 ai-server 的 start/stop |
| `internal/aiintegration/model.go` | 请求/响应结构体 |
| `internal/aiintegration/client_test.go` | 用 httptest 打桩，不依赖真实 ai-server |

客户端只需 3 个方法：

```go
// StartAnalysis 通知 ai-server 对某设备启动算法分析。
// 对应 zip: behavior_model.go:363 device.JobWsEnable = true
StartAnalysis(ctx context.Context, req AnalysisRequest) error

// StopAnalysis 停止分析并关闭算法侧 WS。
// 对应 zip: behavior_model.go:460 device.JobWsEnable = false
StopAnalysis(ctx context.Context, deviceUUID string) error

// Status 查询运行中的分析任务，供运维页面排查。
Status(ctx context.Context) ([]AnalysisStatus, error)
```

`AnalysisRequest` 至少要带这些（缺一不可，理由见 §3.4）：

```go
type AnalysisRequest struct {
    JobUUID      string `json:"jobUuid"`      // realtime 靠它 JOIN 拿 jobName/areaCoordinate
    DeviceUUID   string `json:"deviceUuid"`
    JobType      string `json:"jobType"`      // 中文算法名，如 "区域入侵"
    AnalysisType int    `json:"analysisType"` // 1前端 2后端视频 3后端图片
    ChannelNum   int    `json:"channelNum"`   // 算 wsPort = 82 + channelNum
    DeviceIP     string `json:"deviceIp"`
    SubType      string `json:"subType"`
}
```

**错误处理要点**：ai-server 挂了不能让规则保存失败。
建议 `StartAnalysis` 失败时**只记日志 + 返回降级结果**，规则本身照常入库
（zip 里 VMS 不可用时 MIMS 也照样建任务）。但要留一条明确的 ERROR 日志，
否则会出现"规则建了、永远没报警、日志里啥也看不出"的情况。

---

### 3.2 `config/config.go` —— 加 AI 配置段 【P0】

现状（`config/config.go:11-19`）：

```go
type Config struct {
    Server       ServerConfig
    MySQL        MySQLConfig
    VideoVMS     VideoVMSConfig   // ← 只有 SubjectSaaS + RequestTimeout
    VMSNodes     VMSNodeConfig
    ONVIF        ONVIFConfig
    Auth         AuthConfig
    ScreenConfig ScreenConfig
}
```

要改成（新增高亮行）：

```go
type Config struct {
    Server       ServerConfig
    MySQL        MySQLConfig
    VideoVMS     VideoVMSConfig
    VMSNodes     VMSNodeConfig
    ONVIF        ONVIFConfig
    Auth         AuthConfig
    ScreenConfig ScreenConfig
    AIServer     AIServerConfig   // ★ 新增
}

// AIServerConfig 保存主服务回调 ai-server 的部署参数。
type AIServerConfig struct {
    BaseURL     string        // env: AI_SERVER_URL，如 http://127.0.0.1:16634
    Token       string        // env: AI_SERVER_TOKEN，对应 ai-server 的 X-AI-Token
    Timeout     time.Duration // env: AI_SERVER_TIMEOUT，默认 10s
    WSPortBase  int           // env: AI_WS_PORT_BASE，默认 82（zip 方案 82+channelNum）
    Enabled     bool          // env: AI_ENABLED，默认 false，未接通时不影响现有功能
}
```

`Load()` 里（`config/config.go:84`）补一段读取。**`Enabled` 默认 false 很重要** ——
这样 AI 部分没调通时，现有功能完全不受影响，可以分批上线。

---

### 3.3 `internal/behaviorjob/` —— 最关键的断点 【P0】

#### 3.3.1 补字段：`model.go:15-28`

现状 `Job` 结构体 12 个字段。zip 的 `JobBehavior`（`zip:models/behavior_model.go:36-66`）
有这些 gin 侧没有的：

| zip 字段 | gin 现状 | 用途 | 处理 |
|---|---|---|---|
| `AnalysisType` | ❌ 无 | 决定走哪条分析链路 | **入库**，加列 |
| `DeviceName` | ❌ 无 | 报警消息里的设备名 | 可从 device 表 JOIN |
| `DeviceIp` | ❌ 无 | 报警消息里的 IP | 可从 device 表 JOIN |
| `VmsUrl` | ❌ 无 | 找哪个 VMS | 可从 device 表 JOIN |
| `JobTypeIms` | ❌ 无 | 英文算法名 | **内存字段**，由映射表算出 |
| `JobWsEnable` | ❌ 无 | 是否建 WS | **内存字段**，ai-server 维护 |
| `LastIllegalTimeMs` | ❌ 无 | 持续判定 | **内存字段**，ai-server 维护 |
| `LastAlarmTimeMs` | ❌ 无 | 重复间隔判定 | **内存字段**，ai-server 维护 |
| `PollTimer` | ❌ 无 | 图片模式抓图开关 | **内存字段**，ai-server 维护 |

**注意区分**：`AnalysisType` 要入库（它是设备/任务的持久属性）；
`JobWsEnable`、`LastIllegalTimeMs`、`LastAlarmTimeMs`、`PollTimer` 在 zip 里
是 `JobBehaviorMgr.Job map[string]*JobBehavior` 的**进程内存字段**，
重启即丢失。**ai-server 里要么也放内存（重启后自愈即可），要么落 Redis**，
不要往 `s_mims_behavior_job` 表里加这些列。

#### 3.3.2 加通知钩子：`logic.go:63-96` ★核心

现状：

```go
func (l *Logic) Create(ctx context.Context, input Job) (string, error) {
    input = normalizeJob(input)
    execTime, err := validateJob(input, false)
    ...
    if err := l.repo.Create(ctx, input, execTime); err != nil {  // ← 写完就结束
        return "", err
    }
    return input.UUID, nil                                        // ← 没有通知 AI
}
```

改造后（伪代码，保持可测试性）：

```go
type Logic struct {
    repo      jobRepository
    capturer  PhotoCapturer
    storage   PhotoStorage
    analyzer  Analyzer        // ★ 新增接口，nil 表示不启用 AI
}

// Analyzer 抽象"通知 AI 侧开始/停止分析"，便于测试且不引入外部依赖。
type Analyzer interface {
    StartAnalysis(context.Context, AnalysisRequest) error
    StopAnalysis(context.Context, string) error
}
```

三个位置要改：

| 方法 | 行号 | 动作 | 对应 zip |
|---|---|---|---|
| `Create` | `logic.go:73` 之后 | `enable==1` 且 `analysisType==2` → Start | `behavior_model.go:363` |
| `Update` | `logic.go:86` 之后 | 先 Stop 再按新配置 Start（算法可能变了） | `behavior_model.go:424` |
| `Delete` | `logic.go:95` 之前 | Stop | `behavior_model.go:460` |

⚠️ **`Update` 有个容易漏的坑**：zip 里改规则时是先停后起。
如果用户把算法从"区域入侵"改成"安全帽检测"，
只发 Start 会导致算法侧残留旧的分析任务，两个算法的报警混在一起。
**必须 Stop-then-Start，且 Stop 失败也要继续 Start**（记录告警即可）。

⚠️ **第二个坑**：`Update` 时如果 `enable` 从 1 改成 0，应该只 Stop 不 Start。
现在的 `Delete` 和 `Update` 都拿不到旧值，需要在 repository 里先查一次。

#### 3.3.3 放宽"一设备一规则"：`repository.go:143-164`

现状 `ensureDeviceAndUniqueJob` 强制一个设备只能有一条规则：

```go
query := `SELECT COUNT(*) FROM s_mims_behavior_job WHERE deviceUuid=?`
if count > 0 {
    return ErrDeviceHasJob     // ← 硬约束
}
```

但 zip 的 `getJobTypeImsByDeviceUuid`（`zip:models/behavior_model.go:282+`）
是**按设备反查全部算法名并拼接**的 —— 说明 zip 支持一设备多算法。

同时 `internal/device/repository.go:34` 已经在用
`SELECT deviceUuid, MIN(uuid) FROM s_mims_behavior_job GROUP BY deviceUuid`
来 JOIN，说明**设备层已经预期可能有多条规则**，只是保存时被卡住了。

这是个**架构决策**，二选一：

| 方案 | 做法 | 代价 |
|---|---|---|
| A（推荐先做） | 保持一设备一规则，算法名用单个 | 改动最小，但一台相机只能跑一种算法 |
| B（对齐 zip） | 允许一设备多规则，`analysis` 传逗号拼接的算法名 | 需要 ai-server 支持多算法 + 一设备多 WS |

**建议先做 A，把链路跑通，再评估 B。** 但要意识到 A 是功能阉割。

#### 3.3.4 `FindDevice` 补字段：`repository.go:128-140`

现状只查 6 个字段：

```go
SELECT uuid,COALESCE(protocolType,''),COALESCE(ip,''),
COALESCE(port,0),COALESCE(userName,''),COALESCE(password,'')
FROM s_mims_device WHERE uuid=?
```

要补（供 AnalysisRequest 使用）：`channelNum`、`vmsUrl`、`analysisType`、
`deviceName`、`manufacturer`、`deviceType`、`nvrIp`、`nvrPassword`、`nvrChannel`。

---

### 3.4 `internal/video/` —— 请求体缺两个命门字段 【P0】

#### 现状（`model.go:47-58`）

```go
type VMSVideoRequest struct {
    UUID, IP, Port, UserName, Password string/int
    Manufacturer, SubType, ChannelID, PushModel, DeviceType
}
// ❌ 没有 Analysis
// ❌ 没有 WsPort
```

#### zip 的真实请求体（`zip:protos/video_protocol.go:3-16`）

```go
type PostOnvifVideoReq struct {
    Uuid         string `json:"uuid"`
    Ip           string `json:"ip"`
    Port         int    `json:"port"`
    Username     string `json:"username"`      // ← 注意：小写 n
    Password     string `json:"password"`
    Manufacturer string `json:"manufacturer"`
    SubType      string `json:"subType"`
    ChannelId    int    `json:"channelId"`
    PushModel    string `json:"pushModel"`
    Analysis     string `json:"analysis"`      // ★ gin 缺
    DeviceType   string `json:"deviceType"`
    WsPort       int    `json:"wsPort"`        // ★ gin 缺，注释：vms对后端分析视频的ws监听端口
}
```

#### 要改的地方

**① `model.go`：加两个字段**

```go
type VMSVideoRequest struct {
    // ... 现有 10 个字段 ...
    Analysis string `json:"analysis,omitempty"` // 英文算法名，空=不分析
    WsPort   int    `json:"wsPort,omitempty"`   // 算法侧 WS 监听端口
}
```

**② `logic.go:57-77`：`buildVMSRequest` 计算 wsPort**

```go
// wsPort 按 zip 规则计算：82 + 通道号。
// zip: device_model.go 中 websocket.Dial 用 ws://{host}:{82+channelNum}/ws{82+channelNum}
func calcWSPort(channelNum, base int) int {
    if channelNum < 0 { channelNum = 0 }
    return base + channelNum
}
```

⚠️ **端口冲突风险**：`82 + channelNum`，通道号 1 → 83，通道号 10 → 92，
通道号 100 → 182。如果通道号不连续或很大，端口可能撞上系统服务。
**这是 zip 方案的设计缺陷，建议在第 0 步跟 AI 部门改掉**（见 §8）。

**③ `logic.go:42-53`：`analysisType==2` 时改走 `/vms/analysis`**

现状 `Play` 无条件调 `l.vms.Open(ctx, device.VMSURL, vmsRequest)`，
vms-server 侧 `OpenVideo` 走的是 `LiveRequest`（**没有 analysis 字段**），
所以就算 gin 这里补了 analysis，到 vms-server 也会被丢掉。

需要：当 `device.AnalysisType == 2` 时，调 `/vms/analysis` 而不是 `/vms/video`。

**④ 注意字段大小写不一致**

| 字段 | zip | gin 现状 |
|---|---|---|
| 用户名 | `username`（全小写） | `userName`（驼峰） |
| 通道 | `channelId` | `channelId` ✅ |

虽然 vms-server 侧的 `LiveRequest` 用的是 `userName`，但如果你要**直连 zip 的 VMS**
或让 AI 部门复用 zip 的协议，必须发 `username`。**联调时先问清对方要哪种。**

---

### 3.5 `internal/realtime/` —— 广播已通，但有 3 处硬编码 【P1】

好消息：**这一层基本不用重写。** zip 里 81 端口的 `WsServer` 不需要复刻，
因为 `internal/realtime` 的 1 秒轮询已经能把 `s_mims_task_data` 推给前端。

#### 问题 1：`logic.go:137` WST 写死 `"border"`

```go
l.publish(ctx, Event{WST: "border", Data: item.Event})
```

所有算法的报警都被标成 `border`（区域入侵）。前端如果按 wst 分发，
安全帽报警会被当成区域入侵处理。

改法：

```go
// wstOf 把中文算法名映射为前端约定的 wst。
func wstOf(jobType string) string {
    if v, ok := algorithm.WSTMapping[jobType]; ok {   // 见 §3.6 映射表
        return v
    }
    return "border"   // 兜底，保持现有行为
}
```

#### 问题 2：`logic.go:126-128` Total / Image 被清空

```go
item.Event.Total = 1
item.Event.Image = ""
item.Event.Data = make([]DetectionBox, 0)
```

- `Total = 1` 永远是 1，即使一帧检测到 5 个目标
- `Image = ""` 前端拿不到抓拍图

改法：`Total` 改为 `len(item.Event.Data)`（在 Data 解析之后）；
`Image` 从 ai-server 落库的图片路径回填。

⚠️ **顺序 bug**：现在 Total 和 Image 在 Data 解析**之前**赋值，
即使要修也要注意把 Total 挪到解析之后。

#### 问题 3：1 秒轮询的延迟

zip 是 WS 直推，延迟毫秒级；这里是轮询，最坏 1 秒延迟。
对于安全预警场景可接受，**不建议为此重构**。但如果 AI 部门要求亚秒级，
需要 ai-server 主动回调主服务的一个内部 HTTP 端点，绕过轮询。

#### 落库字段契约（ai-server 必须遵守）

`realtime/repository.go:32-37` 读的是：

```sql
SELECT t.uuid, t.createTime, j.deviceUuid, t.deviceIp, t.deviceName,
       j.jobName, t.jobType, t.content, j.areaCoordinate, t.boxes, t.md5
FROM s_mims_task_data t LEFT JOIN s_mims_behavior_job j ON j.uuid = t.jobId
```

| 字段 | 要求 |
|---|---|
| `jobId` | **必须准确**。JOIN 失败 → deviceUuid / jobName / areaCoordinate 全空，报警残缺 |
| `boxes` | **必须小写 JSON** `[{x,y,w,h,score,class}]`。大写会导致 `json.Unmarshal` 失败，按空框推送 |
| `deviceIp` / `deviceName` | 直接读 task_data 表，ai-server 落库时要一并写入 |

---

### 3.6 `internal/alarmquery/` —— 算法字典缺英文映射 【P1】

#### 现状

`repository.go:51-66`：

```sql
SELECT name FROM s_mims_algorithm_type ORDER BY sortOrder,uuid
```

返回纯中文名。`cmd/import-algorithm-types/main.go:41` 写入 9 条：

```go
names := []string{"区域入侵", "安全帽检测", "大块煤检测", "堆煤检测",
                  "护帮检测", "护帮分级", "皮带站人", "异物石块", "刮板机检测"}
```

**没有英文 ims 名**。而 zip 发给算法的是英文：
`border / safehat / block / heapblock / sprag / sprag_fold / belt / impurity / chain`。

#### 改法

**① 加列**（`cmd/import-algorithm-types/main.go:31-37` 的 CREATE TABLE）：

```sql
ALTER TABLE s_mims_algorithm_type
  ADD COLUMN imsName varchar(64) DEFAULT NULL COMMENT '英文算法名，发给AI部门',
  ADD COLUMN targetClass varchar(64) DEFAULT NULL COMMENT '该算法关注的检测类别ID，逗号分隔';
```

**② 建映射表**（建议放 `internal/algorithm/mapping.go`，主服务和 ai-server 共用）：

| 中文名 | 英文 ims 名 | wst（推前端） |
|---|---|---|
| 区域入侵 | `border` | `border` |
| 安全帽检测 | `safehat` | `safehat` |
| 大块煤检测 | `block` | `block` |
| 堆煤检测 | `heapblock` | `heapblock` |
| 护帮检测 | `sprag` | `sprag` |
| 护帮分级 | `sprag_fold` | `sprag_fold` |
| 皮带站人 | `belt` | `belt` |
| 异物石块 | `impurity` | `impurity` |
| 刮板机检测 | `chain` | `chain` |

⚠️ 这份映射是我从 zip 源码 `CaclImsJobType`
（`zip:models/behavior_model.go:282+`）读出来的，**但顺序和对应关系需要你跟 AI 部门逐条确认**。
特别是"大块煤检测 vs 堆煤检测"对应的 `block`/`heapblock`，从代码看容易搞反。

**③ 中文→英文的调用点**：ai-server 发 `analysis` 前必须做一次转换。
**前端给的是中文，算法要的是英文，中间必须有一层转换。** 这层现在完全不存在。

---

### 3.7 `internal/device/` —— 已具备，仅需联动 【P2】

好消息（`device/model.go:16, 6`）：

```go
ChannelNum   *int    `json:"channelNum"`    // ✅ 算 wsPort 要用
AnalysisType *int    `json:"analysisType"`  // ✅ 1/2/3 已有
```

`repository.go:145,164` 的 INSERT/UPDATE 也都在写 `analysisType`，
`repository.go:203-205` 支持按 analysisType 过滤。**这一层基本齐全。**

唯一要补：`Update` 设备后，如果该设备有启用中的行为规则，
且 `analysisType` 变了（比如 1→2），要通知 ai-server 重建任务。
这是个小改动，P2 即可。

---

### 3.8 `internal/router/router.go` —— 建议加运维路由 【P2】

现状（`router.go:38`）：

```go
r.GET("/ws", realtimeHandler.Connect)   // ← 已有，前端订阅报警
```

建议新增（供排查问题，不必需但强烈推荐）：

```go
// GET /webMims/ai/status 返回运行中分析任务，排查"规则建了但不报警"最快入口
aiAdmin.GET("/ai/status", aiHandler.Status)
// POST /webMims/ai/restart 强制重启某设备的分析任务
aiAdmin.POST("/ai/restart", aiHandler.Restart)
```

理由：报警不出来的原因有十几种（算法名错、wsPort 不匹配、analysis 未下发、
WS 连不上、区域判定过滤、时间窗不符……），
**没有状态查询接口，只能翻日志，联调会非常痛苦。**

---

### 3.9 `cmd/server/main.go` —— 装配 【P0】

现状（`main.go:93-103`）：

```go
behaviorJobRepo := behaviorjob.NewRepository(db)
behaviorJobLogic := behaviorjob.NewLogic(
    behaviorJobRepo,
    behaviorjob.NewONVIFCapturer(cfg.ONVIF.RequestTimeout*3),
    behaviorjob.NewFilePhotoStorage("data/photos/cap"),
)
```

`NewLogic` 只有 3 个参数，**没有 analyzer**。

改造后：

```go
// ★ 新增：AI 网关客户端，未启用时传 nil
var analyzer behaviorjob.Analyzer
if cfg.AIServer.Enabled {
    analyzer = aiintegration.NewClient(cfg.AIServer)
    log.Info("ai integration enabled", zap.String("base_url", cfg.AIServer.BaseURL))
} else {
    log.Warn("ai integration disabled, behavior jobs will not trigger analysis")
}

behaviorJobLogic := behaviorjob.NewLogic(
    behaviorJobRepo,
    behaviorjob.NewONVIFCapturer(cfg.ONVIF.RequestTimeout*3),
    behaviorjob.NewFilePhotoStorage("data/photos/cap"),
    analyzer,                                    // ★ 第 4 个参数
)
```

同时（`main.go:162-163`）现有两个 goroutine：

```go
go realtimeLogic.Run(runtimeContext)
go device.RunOnlineCheck(runtimeContext, deviceRepo, cfg.ONVIF.RequestTimeout, log)
```

**建议加一个**：ai-server 健康检查（可选，P2）：

```go
if cfg.AIServer.Enabled {
    go aiintegration.HealthCheck(runtimeContext, cfg.AIServer, log)
}
```

---

## 4. `vms-server` 改造 【P0】

### 4.1 缺 `wsPort` 字段

现状（`vms-server/internal/live/model.go:50-64`）：

```go
type LiveRequest struct {
    DeviceID, UUID, IP, Port, UserName, Password,
    Manufacturer, DeviceType, ChannelID, SubType,
    LegacySubType, PushModel, SourceURL
    // ❌ 没有 WsPort
}
```

`AnalysisRequest`（`model.go:156-159`）：

```go
type AnalysisRequest struct {
    LiveRequest
    Analysis string `json:"analysis"`   // ✅ 有
    // ❌ 没有 WsPort
}
```

**要补 `WsPort int \`json:"wsPort"\`` 到 `LiveRequest`**，
并同步更新 `AnalysisRequest.UnmarshalJSON`（`model.go:162-186`）
里的 `rawAnalysisRequest` 结构体 —— **这个结构体是手写的副本，
加字段时极易忘记同步，会导致字段静默丢失。**

### 4.2 `devices.json` 是空的 → 分析必然失败

现状（`vms-server/config/devices.json`）：

```json
{
  "devices": {},
  "models": {}
}
```

而 `ResolveAnalysis`（`vms-server/internal/live/resolver.go:78-87`）：

```go
model, ok := r.models[strings.TrimSpace(name)]
if !ok || model == "" {
    return "", ErrAnalysisNotFound     // ← models 为空 → 必然走这里
}
```

**`models` 不填，任何 `/vms/analysis` 请求都返回 404 `vmsAnalysisNotFound`。**
这是最容易卡住联调的地方，且报错信息看不出是配置没填。

要填成（key 为英文算法名，value 为模型配置/路径）：

```json
{
  "devices": {},
  "models": {
    "border":     "border",
    "safehat":    "safehat",
    "block":      "block",
    "heapblock":  "heapblock",
    "sprag":      "sprag",
    "sprag_fold": "sprag_fold",
    "belt":       "belt",
    "impurity":   "impurity",
    "chain":      "chain"
  }
}
```

实际 value 是什么（模型文件路径？HTTP 地址？）**要跟 AI 部门确认**。

### 4.3 好消息：vms-server 已经支持"AI 拉流"模式

`service.go:128-130`：

```go
if provider, ok := process.(MediaURLProvider); ok && aiModel != "" {
    response.InputRTSPURL, response.OutputRTSPURL = provider.MediaURLs()
}
```

`/vms/analysis` 会返回 `inputRtspUrl` / `outputRtspUrl`，
**这正是上一轮建议的 ZLM 方案**（算法从 ZLM 拉流，相机账密不外泄）。
这条路已经铺好了，只差 `wsPort` 和 `models` 配置。

---

## 5. 数据库改造 【P1】

### 5.1 `s_mims_behavior_job` 加列

```sql
ALTER TABLE s_mims_behavior_job
  ADD COLUMN analysisType int DEFAULT 2 COMMENT '1前端分析 2后端视频分析 3后端图片分析';
```

⚠️ **默认值要给 2**（后端视频分析），否则存量规则全是 0，一个都不会启动分析。

### 5.2 `s_mims_algorithm_type` 加列

```sql
ALTER TABLE s_mims_algorithm_type
  ADD COLUMN imsName varchar(64) DEFAULT NULL COMMENT '英文算法名，发给AI部门',
  ADD COLUMN targetClass varchar(64) DEFAULT NULL COMMENT '关注的检测类别ID，逗号分隔';
```

### 5.3 不要加的列

**别把 `jobWsEnable` / `lastAlarmTimeMs` / `pollTimer` 加进表。**
zip 里这些是进程内存字段（重启丢失），写成列会让人误以为有持久语义。
放 ai-server 内存，或用 Redis。

### 5.4 现状说明

`find . -name "*.sql"` 在项目里**找不到业务建表语句** ——
表是沿用现有数据库，schema 变更走 DBA 手工执行。所以上面两个 ALTER
**要单独提给运维，不能指望代码里自动迁移**。

---

## 6. `live-server1` —— 不用改（但要理解它的位置）

现状路由（`live-server1/internal/compat/manage.go:18-20`、`admin.go:10-23`）：

```
POST /control/pull      启动拉流代理
POST /control/push      启动推流
GET  /stat/livestat     流状态列表
GET  /zms/debug/*       运维
+ FLV/HLS 反向代理      (cmd/live-main/main.go:42-43)
```

**结论：媒体层职责单一且完整，不需要为 AI 对接改任何代码。**

理由：
1. 它只负责"把相机 RTSP 拉进 ZLM 并转封装出 flv/hls"
2. 算法侧需要的是 RTSP/FLV 地址，由 vms-server 的 `/vms/analysis` 返回
3. **WS 是算法侧监听、ai-server 去连的**，跟 live-server1 无关

唯一可能的改动：如果 AI 部门要求**回传带检测框的视频流**（而不只是 JSON 框坐标），
才需要在这一层加 OSD 叠加。那是另一个需求，先不做。

---

## 7. `compose.yaml` 改造 【P0】

### 现状：8 个服务，没有 ai-server

```
zlm  /  live-controller  /  vms  /  vdm  /  nmm  /  webmims-api  /  web-gateway  /  app-net
```

### 要加的服务

```yaml
  ai:
    build:
      context: ./ai-server
      dockerfile: Dockerfile
    image: webmims/ai:${IMAGE_TAG:-local}
    network_mode: host
    environment:
      TZ: ${TZ:-Asia/Shanghai}
      AI_SERVER_PORT: ${AI_SERVER_PORT:-16634}
      AI_TOKEN: ${AI_TOKEN:?set AI_TOKEN}
      AI_VMS_BASE: http://127.0.0.1:${VMS_PORT:-6633}
      AI_WS_PORT_BASE: ${AI_WS_PORT_BASE:-82}
      # MySQL 与 webmims-api 同库
      MYSQL_HOST: ${MYSQL_HOST:-127.0.0.1}
      MYSQL_PORT: ${MYSQL_PORT:-3306}
      MYSQL_USER: ${MYSQL_USER:-root}
      MYSQL_PASSWORD: ${MYSQL_PASSWORD}
      MYSQL_DATABASE: ${MYSQL_DATABASE:-webmimsdb}
    depends_on:
      vms:
        condition: service_healthy
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "--noproxy", "*", "-fsS", "http://127.0.0.1:${AI_SERVER_PORT:-16634}/health"]
      interval: 10s
      timeout: 3s
      retries: 12
      start_period: 15s
    security_opt:
      - no-new-privileges:true
```

同时 `webmims-api` 服务（`compose.yaml:164`）要加：

```yaml
      AI_ENABLED: ${AI_ENABLED:-false}
      AI_SERVER_URL: http://127.0.0.1:${AI_SERVER_PORT:-16634}
      AI_SERVER_TOKEN: ${AI_TOKEN:?set AI_TOKEN}
      AI_WS_PORT_BASE: ${AI_WS_PORT_BASE:-82}
```

⚠️ **`network_mode: host` 下 `127.0.0.1` 是宿主机，不是容器自己** ——
现有服务就是这么配的（vms 用 `http://127.0.0.1:19003` 连 live-controller），
所以 ai-server 也照这个写法没问题。但 ai-server 的
`config/server.json` 里如果写了 `http://127.0.0.1:19003` 会指向自己，
**要改掉**（详见上一份 ai-server 文档的 Bug 清单）。

---

## 8. 落地顺序（依赖驱动）

| 步 | 内容 | 依赖 | 可独立验证 |
|---|---|---|---|
| **0** | 跟 AI 部门敲定 5 个契约（见下） | — | — |
| 1 | `s_mims_algorithm_type` 加 imsName 列 + 填映射 | 0 | ✅ SQL 可查 |
| 2 | `s_mims_behavior_job` 加 analysisType 列 | — | ✅ SQL 可查 |
| 3 | `config/config.go` 加 AIServer 段 | — | ✅ 启动日志 |
| 4 | `vms-server` 加 wsPort + 填 models | 0 | ✅ curl `/vms/analysis` |
| 5 | `internal/algorithm/mapping.go` 映射表 + 单测 | 0 | ✅ 单测 |
| 6 | `internal/aiintegration/` 客户端 + httptest | 5 | ✅ 单测 |
| 7 | `behaviorjob` 加通知钩子 | 6 | ⚠️ 需 ai-server |
| 8 | `cmd/server/main.go` 装配 | 3,7 | ✅ 启动日志 |
| 9 | `compose.yaml` 加 ai 服务 | 8 | ✅ 容器起来 |
| 10 | `realtime` 修 3 处硬编码 | — | ✅ 前端看效果 |
| 11 | `video` 补 analysis/wsPort | 0,4 | ⚠️ 需联调 |

**第 0 步不做完，第 4、5、6、11 步都可能返工。**

### 第 0 步：5 个必敲定的契约

| # | 契约 | zip 现状 | 建议 |
|---|---|---|---|
| 1 | 算法名 | 英文 `border/safehat/block/heapblock/sprag/sprag_fold/belt/impurity/chain` | 沿用英文，中文映射表我们维护 |
| 2 | WS 地址 | `ws://{host}:{82+channelNum}/ws{82+channelNum}` | **建议改单端口多路复用**，82+N 通道多了端口爆炸 |
| 3 | JSON 大小写 | 视频小写 `data`/`x`/`y`，图片大写 `Total`/`DetBox` | **统一小写**，跟 realtime 的 `DetectionBox` 一致 |
| 4 | 谁拉流 | 类型2=AI 自己拉相机，类型3=我们推图 | **改走 ZLM**（vms-server 已支持，账密不外泄） |
| 5 | image 何时带 | 每条 WS 消息都带 base64 | **只在报警帧带**，或回传图片 ID |

---

## 9. 自检清单（改完后逐条打勾）

**配置层**
- [ ] `config/config.go` 有 `AIServer` 段，`Enabled` 默认 false
- [ ] `.env.example` 补了 `AI_ENABLED` / `AI_SERVER_URL` / `AI_SERVER_TOKEN` / `AI_WS_PORT_BASE`

**行为规则层**
- [ ] 新增规则后 ai-server 收到 start 请求（看日志，不是看数据库）
- [ ] 删除规则后 ai-server 收到 stop 请求
- [ ] 修改规则的算法后，ai-server 先 stop 旧的后 start 新的
- [ ] `enable=0` 的规则不会触发 start

**取流层**
- [ ] `VMSVideoRequest` 有 `analysis` 和 `wsPort`
- [ ] `analysisType==2` 时走 `/vms/analysis` 而非 `/vms/video`
- [ ] `vms-server/config/devices.json` 的 `models` 非空
- [ ] 手工 `curl POST /vms/analysis` 能拿到 `inputRtspUrl`

**判定与落库层**
- [ ] 中→英算法名转换生效（日志里 `analysis` 是英文不是中文）
- [ ] 落库 `jobId` 与 `s_mims_behavior_job.uuid` 对得上
- [ ] 落库 `boxes` 是小写 JSON，能被 `json.Unmarshal` 成 `[]DetectionBox`
- [ ] 落库 `deviceIp` / `deviceName` 非空

**广播层**
- [ ] 前端收到的 `wst` 不再是千篇一律的 `border`
- [ ] `total` 等于实际检测框数量
- [ ] `image` 有值（或明确决定不带）

**部署层**
- [ ] `compose.yaml` 有 `ai` 服务且能 healthcheck 通过
- [ ] `webmims-api` 环境变量注入了 AI 配置
- [ ] ai-server 的 `config/server.json` 里没有指向自己的 `127.0.0.1`

---

## 10. 三个最容易踩的坑（按发生概率排序）

### 坑 1：`models` 没填 → 404 且看不出原因

`/vms/analysis` 返回 `{"code":"vmsAnalysisNotFound","msg":"未配置分析模型"}`。
日志里只说"未配置分析模型"，不会告诉你"该填 devices.json 的 models 字段"。
**联调第一天大概率卡在这。**

### 坑 2：`AnalysisRequest.UnmarshalJSON` 忘同步新字段

`vms-server/internal/live/model.go:162-186` 手写了一份
`rawAnalysisRequest` 结构体副本。**给 `LiveRequest` 加字段时如果不同步这里，
字段会被静默丢弃，不报错、不告警。** 加完 `wsPort` 一定要回头改这段。

### 坑 3：`analysis` 为空 → WS 永远连不上，但报错是"连接失败"

这是 zip 源码里最隐蔽的坑（`zip:models/behavior_model.go:360` 建任务时的
`StartVmsAnalysisVideo` 被注释掉了）。

链条是：
```
analysis 为空 → 算法不知道跑什么模型 → 不在 82+N 端口起 WS 监听
             → ai-server 的 Dial 失败 → 日志只报"ws连接失败"
             → 你会去查网络/防火墙，而根因是 analysis 没下发
```

**防御措施**：ai-server 在 start 请求里 `analysis == ""` 时直接返回明确错误，
不要往下走。主服务侧 `Analyzer.StartAnalysis` 也要校验一次。

---

## 11. 你比 zip 强的地方（改造时别丢）

| 能力 | zip | gin 现状 | 建议 |
|---|---|---|---|
| 接口鉴权 | ❌ 裸奔（`auth_controller.go:29` 直接 `return nil`） | ✅ JWT + RBAC | 保持 |
| 跨设备校验 | ❌ 无 | ✅ `ValidateBinding` | 保持 |
| 相机账密保护 | ❌ 明文塞 JSON body | ✅ 走 ZLM，不外泄 | 保持 |
| WS 来源校验 | ❌ 硬编码 `Origin: http://ai.com` | ✅ `validateOrigin` 白名单 | 保持 |
| 参数校验 | 弱 | ✅ binding tag + 正则 | 保持 |

**改造的目标是补上 AI 对接能力，不是把 zip 的安全缺陷一起抄过来。**
