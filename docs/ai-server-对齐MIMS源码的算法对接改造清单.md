# ai-server 对齐 MIMS(zip) 源码的算法对接改造清单

> 目标：让 `ai-server` 具备 zip(MIMS 源码) 里 `WebMims ↔ 算法/VMS` 的完整对接能力。
> 依据：`mims(1).zip` → `mims/src/` 真实源码，逐行核对。
> 涉及仓库：`D:\Go\workspace\gin\ai-server`（主要改造对象）+ 主服务少量联动。
> 状态：本文件为改造方案，**尚未改动任何业务代码**。

---

## 0. 结论摘要

| 项目 | 结论 |
|---|---|
| 现有 ai-server 与 zip 的能力重叠度 | **约 15%**（只重叠"媒体地址生成"这一块） |
| 核心问题 | **契约方向反了**：zip 里 MIMS 是**发起方**（主动告诉算法去分析），现有 ai-server 是**被动接收方**（等 WebMims 喂现成 RTSP） |
| 改造性质 | 不是补丁，是**角色翻转 + 补齐 5 个缺失包** |
| 新增代码量 | 约 **1200~1500 行 Go**（不含测试） |
| 修改现有文件 | 6 个（config / model / repository / service / handler / main） |
| 新增文件 | 9 个（algorithm / provider / wsclient / judge / store 各 1~2 个） |
| 好消息 | **前端 WS 广播不用做** —— 主服务 `internal/realtime` 已在 1 秒轮询 `s_mims_task_data` 并广播，ai-server 只需落库 |

---

## 1. 先看清一件事：角色必须翻转

| 维度 | 现有 ai-server | zip 的 MIMS | 改造后 ai-server |
|---|---|---|---|
| 谁调谁 | WebMims → ai-server | MIMS → VMS/算法 | **ai-server → 算法部门** |
| 触发源 | 等 HTTP 请求 | 行为任务建好 + 6s 定时扫描 | **行为任务 + 定时扫描** |
| 传什么给算法 | 无（只拿 boardRtspUrl 去注册媒体） | `analysis` + `wsPort` + 相机 ONVIF 参数 | **analysis + wsPort + 取流地址** |
| 结果从哪回 | 无 | `ws://{host}:{82+N}/ws{82+N}` 主动推 | **WS 客户端长连接接收** |
| 结果怎么用 | 无 | 九道闸二次判定 → 落库 → 广播 | **同左** |
| 落库 | 无 | 写 `s_mims_task_data` | **同左** |

**一句话**：ai-server 要从「媒体注册器」变成「算法编排器 + 判定引擎 + 落库器」。

---

## 2. 能力差距矩阵

| # | 能力 | zip 位置 | ai-server 现状 | 优先级 |
|---|---|---|---|---|
| 1 | 算法名中文→英文映射 | `behavior_model.go:282 CaclImsJobType` | ❌ 无 | **P0** |
| 2 | 下发分析指令 `POST /vms/video` | `clients/vms_client.go:20` | ❌ 无（只调 live-server1） | **P0** |
| 3 | `analysis` 字段下发 | `video_model.go:56` | ❌ StartRequest 无此字段 | **P0** |
| 4 | `wsPort` 字段下发 | `video_model.go:47` | ❌ 无 | **P0** |
| 5 | WS 客户端（收算法结果） | `ws_model.go` + `device_model.go:150` | ❌ 全仓无 websocket | **P0** |
| 6 | WS 断线重连扫描 | `ws_model.go:59 startWsClientConnTimer` 6s | ❌ 无 | **P0** |
| 7 | 九道闸判定引擎 | `behavior_model.go:737 commonJobRealTimeCheck` | ❌ 无 | **P0** |
| 8 | 时间窗 / 星期 / 时段 | `behavior_model.go:652 checkJobBehaviorActive` | ❌ 字段查了没用 | **P0** |
| 9 | 多边形区域判定 | `behavior_model.go:696 cn_PnPoly` | ❌ 无 | **P0** |
| 10 | 报警落库 `s_mims_task_data` | `tasks_model.go:112 addTaskData` | ❌ 无 | **P0** |
| 11 | 停止分析 `DELETE /vms/video` | `clients/vms_client.go:69` | ⚠️ 只关媒体流，没通知算法 | **P0** |
| 12 | 抓图存盘 | `behavior_model.go:1142` base64 解码写 `../photos/` | ❌ 无 | **P1** |
| 13 | 图片分析模式（ONVIF 抓图 POST /ims/test） | `behavior_pic_model.go` | ❌ 无 | **P2** |
| 14 | 相机账密下发（含 NVR 分支） | `video_model.go:36-45` | ⚠️ 查了没用 | **P1** |
| 15 | 前端 WS 广播 | `behavior_model.go:1286 WsServer` 81 端口 | ✅ 主服务 realtime 已做 | — 不用做 |

---

## 3. 改造清单总览（文件级）

| # | 文件 | 动作 | 说明 | 优先级 | 预估 |
|---|---|---|---|---|---|
| 1 | `internal/config/config.go` | **改** | 新增 `Algorithm` 配置段 | P0 | +40 行 |
| 2 | `config/server.json` | **改** | 新增算法地址、WS 方案、算法名映射表 | P0 | +15 行 |
| 3 | `internal/task/model.go` | **改** | 新增 6 个协议结构体；`StartRequest` 加字段 | P0 | +90 行 |
| 4 | `internal/algorithm/mapping.go` | **新增** | 中文算法名 → 英文 ims 名 + targetClass 表 | P0 | 90 行 |
| 5 | `internal/provider/vms_provider.go` | **新增** | `POST` / `DELETE /vms/video` HTTP 客户端 | P0 | 150 行 |
| 6 | `internal/wsclient/client.go` | **新增** | WS 客户端 + 读循环 + 断线重连 | P0 | 200 行 |
| 7 | `internal/judge/engine.go` | **新增** | 九道闸判定引擎 + 多边形判定 | P0 | 220 行 |
| 8 | `internal/store/alarm_writer.go` | **新增** | 写 `s_mims_task_data` + 抓图落盘 | P0 | 120 行 |
| 9 | `internal/task/repository.go` | **改** | SQL 补 `nvrIp/nvrPassword/protocolType/channelNum/deviceName` | P0 | +10 行 |
| 10 | `internal/task/service.go` | **重写** | 编排：建任务→下发分析→起 WS→判定→落库 | P0 | 重写 ~260 行 |
| 11 | `internal/task/handler.go` | **改** | Start 逻辑调整，错误码新增 | P1 | +30 行 |
| 12 | `internal/server/router.go` | **改** | 新增 `GET /internal/ai/tasks` 列表、`/health` 加就绪探针 | P2 | +15 行 |
| 13 | `cmd/ai/main.go` | **改** | 装配新依赖，启动 WS 扫描协程，优雅退出 | P0 | +40 行 |
| 14 | `compose.yaml` | **改** | 新增 ai-server 服务（当前**完全没有**） | P0 | +20 行 |
| 15 | `internal/realtime/logic.go`（主服务） | **改** | `wst` 硬编码 `"border"` → 按 jobType 映射 | P1 | +15 行 |

---

## 4. 逐项改造详解

### 4.1 `internal/config/config.go` — 新增算法段

zip 的对应配置在 `conf/server.conf:18-22`：

```json
"paas": {
  "algorithm":"区域入侵-border,安全帽检测-safehat,大块煤检测-block,堆煤检测-heapblock,护帮检测-sprag,护帮分级-sprag_fold,皮带站人-belt,异物石块-impurity,刮板机检测-chain",
  "videoVms":"127.0.0.1:6633",
  "photoIms":"127.0.0.1:6622"
}
```

新增结构体：

```go
// AlgorithmConfig 保存ai-server调用算法部门所需的全部外部契约。
type AlgorithmConfig struct {
    // BaseURL 算法服务HTTP基址，如 http://192.168.1.200:6633
    BaseURL string `json:"baseUrl"`
    // PaasID 追加在 /vms/video?paasId= 上的租户标识，可为空
    PaasID string `json:"paasId"`
    // Timeout HTTP调用超时
    Timeout string `json:"timeout"`
    // WSMode 取流地址来源：camera=下发相机ONVIF参数（对齐zip）；zlm=下发ZLM代理地址（推荐）
    WSMode string `json:"wsMode"`
    // WSBasePort WS端口基数，zip为82，最终端口=82+channelNum
    WSBasePort int `json:"wsBasePort"`
    // WSScheme 端口方案：port=N+端口（zip）；path=单端口+路径（推荐，多通道不爆端口）
    WSScheme string `json:"wsScheme"`
    // Mapping 中文算法名→英文ims名，如 {"区域入侵":"border"}
    Mapping map[string]string `json:"mapping"`
    // PhotoDir 报警抓图落盘目录
    PhotoDir string `json:"photoDir"`
    // AuthToken 反向调用算法时的令牌，可为空
    AuthToken string `json:"authToken"`
}
```

`Config` 中增加 `Algorithm AlgorithmConfig` 字段，`Validate()` 增加：

```go
if strings.TrimSpace(c.Algorithm.BaseURL) == "" {
    return fmt.Errorf("必须通过algorithm.baseUrl配置算法服务地址")
}
if len(c.Algorithm.Mapping) == 0 {
    return fmt.Errorf("必须配置algorithm.mapping算法名映射")
}
if c.Algorithm.WSBasePort == 0 {
    c.Algorithm.WSBasePort = 82
}
if c.Algorithm.WSScheme == "" {
    c.Algorithm.WSScheme = "port"
}
```

`config/server.json` 新增：

```json
"algorithm": {
  "baseUrl": "http://192.168.1.200:6633",
  "paasId": "",
  "timeout": "10s",
  "wsMode": "zlm",
  "wsBasePort": 82,
  "wsScheme": "path",
  "photoDir": "./photos",
  "authToken": "",
  "mapping": {
    "区域入侵": "border",
    "安全帽检测": "safehat",
    "大块煤检测": "block",
    "堆煤检测": "heapblock",
    "护帮检测": "sprag",
    "护帮分级": "sprag_fold",
    "皮带站人": "belt",
    "异物石块": "impurity",
    "刮板机检测": "chain"
  }
}
```

> ⚠️ `wsMode` 建议用 `"zlm"`：让 AI 部门拉 ZLM 的流，而不是把相机明文账密给它。理由见 §9。

---

### 4.2 `internal/task/model.go` — 协议结构体

**新增**（直接对齐 zip `protos/video_protocol.go` 与 `protos/ws_protocol.go`，保持 JSON 字段名一致）：

```go
// ---------- 下行：ai-server → 算法 ----------

// AnalysisStartReq 对齐 zip protos.PostOnvifVideoReq。
type AnalysisStartReq struct {
    UUID         string `json:"uuid"`
    IP           string `json:"ip"`
    Port         int    `json:"port"`
    Username     string `json:"username"`
    Password     string `json:"password"`
    Manufacturer string `json:"manufacturer"`
    SubType      string `json:"subType"`   // main:主码流 sub:辅码流
    ChannelID    int    `json:"channelId"`
    PushModel    string `json:"pushModel"` // lan:本地 wan:外网
    Analysis     string `json:"analysis"`  // 英文算法名，""=不分析
    DeviceType   string `json:"deviceType"`
    WSPort       int    `json:"wsPort"`    // 算法侧WS监听端口
    // 以下为 wsMode=zlm 时附加，zip 无此字段
    StreamURL string `json:"streamUrl,omitempty"` // ZLM 的 RTSP/FLV 拉流地址
}

// AnalysisStartRes 对齐 zip protos.PostOnvifVideoRes。
type AnalysisStartRes struct {
    URL      string `json:"url"`
    Hls      string `json:"hls"`
    HTTPFlv  string `json:"httpFlv"`
}

// AnalysisStopReq 对齐 zip protos.DeleteOnvifVideoReq（注意：zip全走query参数）。
type AnalysisStopReq struct {
    UUID      string
    SubType   string
    ChannelID int
    PushModel string
    Analysis  string
}

// ---------- 上行：算法 → ai-server ----------

// DetectionBox 对齐 zip protos.DetectionBox，坐标为归一化0~1。
type DetectionBox struct {
    X     float32 `json:"x"`
    Y     float32 `json:"y"`
    W     float32 `json:"w"`
    H     float32 `json:"h"`
    Score float32 `json:"score"`
    Class int     `json:"class"`
}

// DetectionResult 对齐 zip protos.DetectionResult，注意内层数组字段名为小写 data。
type DetectionResult struct {
    Image string         `json:"image"`
    Total int            `json:"total"`
    DetBox []DetectionBox `json:"data"`
}

// WSMsg 算法推送的消息外层，zip 为 {"wst":..., "data":{...}}。
type WSMsg struct {
    WST  string          `json:"wst"`
    Data DetectionResult `json:"data"`
}

// ---------- 区域配置 ----------

type RegionPoint struct {
    X float64 `json:"x"`
    Y float64 `json:"y"`
}

type RegionInfo struct {
    Enable int           `json:"enable"`
    Point  []RegionPoint `json:"point"`
}

// RegionCfg 对齐 zip protos.RegionCfg，来自 s_mims_behavior_job.areaCoordinate。
type RegionCfg struct {
    Region []RegionInfo `json:"region"`
}
```

**修改 `StartRequest`**：

```go
type StartRequest struct {
    JobID      string `json:"jobId" binding:"required"`
    DeviceUUID string `json:"deviceUuid" binding:"required"`
    // Mode 不再由调用方传，改为服务端按 device.analysisType 判定（对齐 zip）
    Mode         ExecutionMode `json:"mode,omitempty"`
    BoardRTSPURL string        `json:"boardRtspUrl,omitempty"`
    // 新增：可选的流覆盖，wsMode=zlm 时使用
    StreamURL string `json:"streamUrl,omitempty"`
}
```

> **关键删除**：`ExecutionMode` 这个枚举是错位的。zip 里对应的是 `device.analysisType`（1/2/3），是**设备属性**，不该由调用方传。`service.go` 应从数据库读 `AnalysisType` 自己决定行为。

**`Detail` 补字段**（配合 §4.8）：

```go
type Device struct {
    UUID, DeviceID, IP, UserName, Password, Manufacturer, DeviceType, VMSURL string
    Port, ChannelID int
    // 新增
    ChannelNum   int    // zip 用 82+channelNum 算 WS 端口
    NVRIP        string
    NVRPassword  string
    NVRChannel   int
    ProtocolType string
    DeviceName   string
}
```

---

### 4.3 `internal/algorithm/mapping.go`（新增）— 算法名映射

zip 实现（`behavior_model.go:282`）：

```go
func CaclImsJobType(jobType string) string {
    algorithmStr := Configer.GetString("paas", "algorithm")
    for _, alg := range strings.Split(algorithmStr, ",") {
        algSplit := strings.Split(alg, "-")
        if algSplit[0] == jobType {
            if len(algSplit) < 2 { return algSplit[0] }
            return algSplit[1]
        }
    }
    return ""
}
```

改造版（配置驱动 + targetClass 表）：

```go
package algorithm

// Spec 描述一种算法的判定参数。
type Spec struct {
    IMS         string // 英文算法名，下发给算法部门、也用于匹配 wsInfo.wst
    TargetClass []int  // 关心的检测类别
    BigCompare  bool   // true=区域内数量大于阈值算违规；false=小于阈值算违规
    Prefix      string // 报警文案前缀
    FixedMsg    string // 固定报警文案（非空则覆盖 Prefix+数量）
}

// Registry 中文算法名 → 算法规格。
type Registry struct{ specs map[string]Spec }

func NewRegistry(mapping map[string]string) *Registry {
    r := &Registry{specs: make(map[string]Spec)}
    for cn, ims := range mapping {
        if spec, ok := known[ims]; ok {
            r.specs[cn] = spec
            continue
        }
        r.specs[cn] = Spec{IMS: ims, TargetClass: []int{0}, BigCompare: true, Prefix: "检出："}
    }
    return r
}

// IMS 中文名转英文算法名，未配置返回空串。
func (r *Registry) IMS(jobTypeCN string) string { return r.specs[jobTypeCN].IMS }

// Spec 按英文算法名取判定规格。
func (r *Registry) SpecByIMS(ims string) (Spec, bool) {
    for _, s := range r.specs {
        if s.IMS == ims { return s, true }
    }
    return Spec{}, false
}

// known 对齐 zip behavior_model.go:1090-1140 的 switch 分支。
var known = map[string]Spec{
    "invade":     {IMS: "invade", TargetClass: []int{0}, BigCompare: true, Prefix: "警戒区内人数：", FixedMsg: "警戒区内有人闯入！"},
    "border":     {IMS: "border", TargetClass: []int{0, 1, 2, 3, 4}, BigCompare: true, Prefix: "警戒区内人数：", FixedMsg: "警戒区内有人闯入！"},
    // 0未戴安全帽 1戴安全帽 2未穿工服 3穿工服；zip 当前只判 0
    "safehat":    {IMS: "safehat", TargetClass: []int{0}, BigCompare: true, Prefix: "未戴安全帽：", FixedMsg: "安全帽工服异常！"},
    "block":      {IMS: "block", TargetClass: []int{0}, BigCompare: true, Prefix: "大块煤数量："},
    "heapblock":  {IMS: "heapblock", TargetClass: []int{0}, BigCompare: true, Prefix: "堆煤数量："},
    "sprag":      {IMS: "sprag", TargetClass: []int{0}, BigCompare: true, Prefix: "护帮数量："},
    // 0全收起 1三级收起 2三级半展开 3全展开 —— zip 走专用函数 spragFoldJobRealTimeCheck
    "sprag_fold": {IMS: "sprag_fold", TargetClass: []int{0, 1, 2, 3}, BigCompare: true, Prefix: "护帮数量："},
    "belt":       {IMS: "belt", TargetClass: []int{0}, BigCompare: true, Prefix: "皮带站人：", FixedMsg: "有人闯入，请马上停止皮带！"},
    "impurity":   {IMS: "impurity", TargetClass: []int{0}, BigCompare: true, Prefix: "异物石块：", FixedMsg: "有异物石块！"},
    "chain":      {IMS: "chain", TargetClass: []int{0}, BigCompare: true, Prefix: " ", FixedMsg: "刮板机拉斜，请停机！"},
}
```

> ⚠️ `heapblock` 在 zip 里 switch 分支**被注释掉了**（`behavior_model.go:1112`），属于未启用算法，配置里保留但接进来前要跟算法部门确认是否真的支持。

---

### 4.4 `internal/provider/vms_provider.go`（新增）— 下发分析指令

zip 实现（`clients/vms_client.go:20` / `:69`）：

```go
// 启动：POST http://{vms}/vms/video?paasId=xxx  body=PostOnvifVideoReq(json)
// 停止：DELETE http://{vms}/vms/video?channelId=&uuid=&subtype=&pushModel=&analysis=
```

改造版要点：

1. **`DELETE` 必须全走 query 参数**（zip 如此），且参数名是小写 `subtype`——不能想当然拼成 `subType`，否则算法侧收不到。
2. zip 只判断 `resp.StatusCode == 200`，非 200 一律 `errors.New("response error")`，**不解析错误体** → 排查困难。改造版应把响应体带进 error。

```go
package provider

type Client struct {
    http    *http.Client
    baseURL string
    paasID  string
    token   string
}

// Start 下发"开始分析"指令，返回算法侧生成的播放地址。
func (c *Client) Start(ctx context.Context, req task.AnalysisStartReq) (task.AnalysisStartRes, error) {
    body, err := json.Marshal(req)
    if err != nil { return task.AnalysisStartRes{}, err }
    dest := strings.TrimRight(c.baseURL, "/") + "/vms/video"
    httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, dest, bytes.NewReader(body))
    if err != nil { return task.AnalysisStartRes{}, err }
    httpReq.Header.Set("Content-Type", "application/json")
    if c.paasID != "" {
        q := httpReq.URL.Query()
        q.Add("paasId", c.paasID)
        httpReq.URL.RawQuery = q.Encode()
    }
    if c.token != "" { httpReq.Header.Set("X-AI-Token", c.token) }

    resp, err := c.http.Do(httpReq)
    if err != nil { return task.AnalysisStartRes{}, fmt.Errorf("%w: 调用算法服务失败: %v", task.ErrAlgorithmUnavailable, err) }
    defer resp.Body.Close()
    raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
    if resp.StatusCode != http.StatusOK {
        return task.AnalysisStartRes{}, fmt.Errorf("%w: 算法服务返回%d: %s", task.ErrAlgorithmUnavailable, resp.StatusCode, strings.TrimSpace(string(raw)))
    }
    var out task.AnalysisStartRes
    if json.Unmarshal(raw, &out) != nil {
        return task.AnalysisStartRes{}, fmt.Errorf("%w: 算法服务响应不是合法JSON: %s", task.ErrAlgorithmUnavailable, strings.TrimSpace(string(raw)))
    }
    return out, nil
}

// Stop 下发"停止分析"指令，zip 用 DELETE + 全 query 参数，参数名 subtype 为小写。
func (c *Client) Stop(ctx context.Context, req task.AnalysisStopReq) error {
    dest := strings.TrimRight(c.baseURL, "/") + "/vms/video"
    httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, dest, nil)
    if err != nil { return err }
    q := httpReq.URL.Query()
    q.Add("channelId", strconv.Itoa(req.ChannelID))
    q.Add("uuid", req.UUID)
    q.Add("subtype", req.SubType)     // 注意：zip 是小写 subtype
    q.Add("pushModel", req.PushModel)
    q.Add("analysis", req.Analysis)
    httpReq.URL.RawQuery = q.Encode()
    if c.token != "" { httpReq.Header.Set("X-AI-Token", c.token) }

    resp, err := c.http.Do(httpReq)
    if err != nil { return fmt.Errorf("%w: 调用算法服务失败: %v", task.ErrAlgorithmUnavailable, err) }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
        return fmt.Errorf("%w: 算法服务返回%d: %s", task.ErrAlgorithmUnavailable, resp.StatusCode, strings.TrimSpace(string(raw)))
    }
    return nil
}
```

**`Start` 请求组装逻辑**（对齐 `video_model.go:26-60`）：

```go
func buildStartReq(d task.Detail, ims string, wsPort int, mode string, streamURL string) task.AnalysisStartReq {
    req := task.AnalysisStartReq{
        UUID: d.DeviceUUID, Port: d.Device.Port, Username: d.Device.UserName,
        Manufacturer: d.Device.Manufacturer, DeviceType: d.Device.DeviceType,
        SubType: "sub", PushModel: "lan",   // zip 硬编码：辅码流 + 本地
        Analysis: ims, WSPort: wsPort,
    }
    if d.Device.NVRIP == "" {
        req.IP = d.Device.IP
        req.Password = d.Device.Password
        req.ChannelID = 0
        if d.Device.Manufacturer == "dh" { req.ChannelID = 1 } // 大华通道号 +1
    } else {
        req.IP = d.Device.NVRIP
        req.Password = d.Device.NVRPassword
        req.ChannelID = d.Device.NVRChannel
    }
    if mode == "zlm" {
        req.StreamURL = streamURL
        req.IP, req.Password = "", ""      // 不把相机账密交给算法部门
    }
    return req
}
```

> ⚠️ **zip 的顺序陷阱**：`analysis` 只有在 `isRealtimePlayVideo(uuid) && AnalysisType==2` 时才赋值。**analysis 为空时，算法多半不会起 WS 监听**，后续 `websocket.Dial` 必然失败，而日志只报"ws连接失败"，看不出根因。改造版必须在 `Start()` 里做前置断言：
>
> ```go
> if ims == "" { return Result{}, fmt.Errorf("算法名为空，无法下发分析指令：jobType=%s 未在 algorithm.mapping 中配置", d.JobType) }
> ```

---

### 4.5 `internal/wsclient/client.go`（新增）— 收算法结果

zip 实现要点：

- 拨号（`device_model.go:150 wsClientOpen`）：
  - `analysisType==1` → `ws://{相机IP}:82/ws`
  - `analysisType==2` → `ws://{vmsHost}:{82+channelNum}/ws{82+channelNum}`
  - `origin` 硬编码 `"http://ai.com"`
- 读循环（`ws_model.go:42 WsClientReadThread`）：死循环 `websocket.Message.Receive`，出错即关闭连接
- 重连（`ws_model.go:49 wsClientConnHandler`）：**6 秒定时扫全表**，`online && conn==nil && jobWsEnable` → 重连

改造版：

```go
package wsclient

// Manager 管理所有设备的算法结果WebSocket连接。
type Manager struct {
    mu      sync.RWMutex
    conns   map[string]*Conn   // deviceUUID → 连接
    handler func(deviceUUID string, msg *task.WSMsg)
    log     *zap.Logger
}

type Conn struct {
    ws   *websocket.Conn
    done chan struct{}
}

// Ensure 幂等建立连接；已连接则直接返回。
func (m *Manager) Ensure(deviceUUID, url string) {
    m.mu.RLock(); _, ok := m.conns[deviceUUID]; m.mu.RUnlock()
    if ok { return }
    ws, err := websocket.Dial(url, "", "http://ai.com")
    if err != nil {
        m.log.Warn("连接算法WebSocket失败", zap.String("uuid", deviceUUID), zap.String("url", url), zap.Error(err))
        return
    }
    c := &Conn{ws: ws, done: make(chan struct{})}
    m.mu.Lock(); m.conns[deviceUUID] = c; m.mu.Unlock()
    go m.readLoop(deviceUUID, c)
    m.log.Info("连接算法WebSocket成功", zap.String("url", url))
}

func (m *Manager) readLoop(deviceUUID string, c *Conn) {
    defer func() {
        m.mu.Lock(); delete(m.conns, deviceUUID); m.mu.Unlock()
        c.ws.Close()
    }()
    for {
        var reply string
        if err := websocket.Message.Receive(c.ws, &reply); err != nil {
            m.log.Warn("算法WebSocket读取失败", zap.String("uuid", deviceUUID), zap.Error(err))
            return   // 退出由定时扫描负责重连
        }
        var msg task.WSMsg
        if json.Unmarshal([]byte(reply), &msg) != nil {
            m.log.Warn("算法消息不是合法JSON", zap.String("uuid", deviceUUID))
            continue
        }
        m.handler(deviceUUID, &msg)
    }
}

// Close 主动断开（停止任务时调用）。
func (m *Manager) Close(deviceUUID string) { ... }

// CloseAll 优雅退出时调用。
func (m *Manager) CloseAll() { ... }
```

依赖：`golang.org/x/net/websocket`（zip 用的就是这个，最省事）；若需自动重连/心跳，换 `github.com/gorilla/websocket` 更好。

**WS 地址构造**（两种方案，配置 `wsScheme` 切换）：

```go
// BuildURL 按配置生成算法结果WebSocket地址。
func BuildURL(cfg config.AlgorithmConfig, host string, channelNum int) string {
    if cfg.WSScheme == "path" {
        // 推荐：单端口多路复用，多通道不爆端口
        return fmt.Sprintf("ws://%s/ws?channel=%d", hostOf(cfg.BaseURL), channelNum)
    }
    port := cfg.WSBasePort + channelNum   // zip 方案
    return fmt.Sprintf("ws://%s:%d/ws%d", host, port, port)
}
```

---

### 4.6 `internal/judge/engine.go`（新增）— 九道闸判定引擎

这是 zip 最核心的业务逻辑，位于 `behavior_model.go:737 commonJobRealTimeCheck`。

**九道闸顺序**（照抄，顺序不能变）：

| 闸 | 判据 | zip 位置 | 失败动作 |
|---|---|---|---|
| 1 | 设备存在 | `behavior_model.go:1050` | return |
| 2 | `JobWsEnable == true` | `:1054` | return |
| 3 | 行为任务存在 | `:1058` | return |
| 4 | 时间窗 active（enable + 星期 + 时段） | `:1063 checkJobBehaviorActive` | return |
| 5 | `wsInfo.WST == job.JobTypeIms` | `:1068` | return |
| 6 | 重复报警间隔 `(now-lastAlarm) >= (repeatTime-illegalConfirm)*1000` | `:1074-1084` | return |
| 7 | 类别匹配 `box.Class ∈ targetClass` | `:749` | 跳过该框 |
| 8 | 置信度 `box.Score > (10-sensitivity)/10` 且钳位在 `[0.1,0.9]` | `:751-760` | 跳过该框 |
| 9 | 区域：框中心点在多边形内 | `:761-767 cn_PnPoly` | 跳过该框 |
| 10 | 数量阈值 + 持续确认时间 | `:775-806` | 见下 |

> 严格说第 10 闸是两道（数量比较 + 持续时间确认），合称九道闸是沿用之前的说法。

**核心实现**：

```go
package judge

// State 每个行为任务的判定运行时状态，对应 zip 的 JobBehavior 动态字段。
type State struct {
    LastIllegalTimeMs int64 // 上次违规时间戳（毫秒）
    LastAlarmTimeMs   int64 // 上次报警时间戳（毫秒）
}

// Engine 执行一次WS消息的二次判定。
type Engine struct {
    registry *algorithm.Registry
    mu       sync.Mutex
    states   map[string]*State // jobUUID → 状态
}

// Result 判定结果。
type Result struct {
    NeedAlarm  bool
    Boxes      []task.DetectionBox // 落入区域的违规框
    Content    string              // 报警文案
    IsIllegal  string              // "normal" / "illegal"
}

// Handle 完整复刻 zip WsMessageHandle + commonJobRealTimeCheck。
func (e *Engine) Handle(job *task.Detail, ims string, msg *task.WSMsg, now time.Time) Result {
    // 闸4：时间窗
    if !active(job, now) { return Result{IsIllegal: "normal"} }
    // 闸5：算法名匹配
    if msg.WST != ims { return Result{IsIllegal: "normal"} }

    st := e.state(job.JobID)
    nowMs := now.UnixNano() / 1e6

    // 闸6：重复报警间隔
    if st.LastAlarmTimeMs > 0 {
        need := int64(0)
        if job.RepeatTime > job.IllegalConfirm {
            need = int64(job.RepeatTime-job.IllegalConfirm) * 1000
        }
        if nowMs-st.LastAlarmTimeMs < need { return Result{IsIllegal: "normal"} }
    }

    spec, ok := e.registry.SpecByIMS(ims)
    if !ok { return Result{IsIllegal: "normal"} }

    // 闸7~9：类别 + 置信度 + 区域
    region := parseRegion(job.AreaCoordinate)
    countIn := 0
    boxes := make([]task.DetectionBox, 0)
    for _, box := range msg.Data.DetBox {
        if !inClass(box.Class, spec.TargetClass) { continue }
        if box.Score <= threshold(job.Sensitivity) { continue }
        cx, cy := box.X+0.5*box.W, box.Y+0.5*box.H
        if pointInPolygon(cx, cy, region) == 1 {
            countIn++
            boxes = append(boxes, box)
        }
    }

    // 闸10：数量阈值比较
    illegal := countIn > job.IllegalThreshold
    if !spec.BigCompare { illegal = countIn < job.IllegalThreshold }
    if !illegal {
        st.LastIllegalTimeMs = 0
        return Result{IsIllegal: "normal"}
    }
    if st.LastIllegalTimeMs == 0 { st.LastIllegalTimeMs = nowMs } // 只在首次违规记录

    // 闸11：持续确认时间
    if nowMs-st.LastIllegalTimeMs < int64(job.IllegalConfirm)*1000 {
        return Result{IsIllegal: "normal"}
    }
    st.LastAlarmTimeMs = nowMs
    st.LastIllegalTimeMs = 0

    content := fmt.Sprintf("%s%d", spec.Prefix, countIn)
    if spec.FixedMsg != "" { content = spec.FixedMsg }
    return Result{NeedAlarm: true, Boxes: boxes, Content: content, IsIllegal: "illegal"}
}

// threshold 灵敏度1~10 → 置信度阈值，钳位[0.1,0.9]。
func threshold(sensitivity int) float32 {
    t := float32(10-sensitivity) / 10
    if t < 0.1 { return 0.1 }
    if t > 0.9 { return 0.9 }
    return t
}
```

**多边形判定**（对齐 `behavior_model.go:696 cn_PnPoly`，射线法）：

```go
// pointInPolygon 射线法判断点是否在任一启用区域内，返回1在内0在外。
// 特殊规则（zip 原样保留）：若没有任何 enable==1 的区域，视为全图有效，返回1。
func pointInPolygon(px, py float32, region *task.RegionCfg) int {
    enableNum := 0
    for _, r := range region.Region {
        if r.Enable != 1 || len(r.Point) == 0 { continue }
        enableNum++
        v := append(append([]task.RegionPoint{}, r.Point...), r.Point[0])
        cn := 0
        for i := 0; i < len(v)-1; i++ {
            if (v[i].Y <= float64(py) && v[i+1].Y > float64(py)) ||
               (v[i].Y > float64(py) && v[i+1].Y <= float64(py)) {
                vt := (float64(py) - v[i].Y) / (v[i+1].Y - v[i].Y)
                if float64(px) < v[i].X+vt*(v[i+1].X-v[i].X) { cn++ }
            }
        }
        if cn&1 == 1 { return 1 }
    }
    if enableNum == 0 { return 1 }
    return 0
}
```

**时间窗判定**（对齐 `behavior_model.go:652`）：

```go
var weekDayMap = map[string]string{"Monday":"2","Tuesday":"3","Wednesday":"4","Thursday":"5","Friday":"6","Saturday":"7","Sunday":"1"}

func active(job *task.Detail, now time.Time) bool {
    if job.Enable == 0 { return false }
    nowStr := now.Format("15:04:05")
    weekNow := weekDayMap[now.Weekday().String()]
    for _, w := range strings.Split(job.ExecWeek, ",") {
        if w != weekNow { continue }
        for _, seg := range job.ExecTime {
            parts := strings.Split(seg, "~")
            if len(parts) != 2 { continue }
            if nowStr > parts[0] && nowStr < parts[1] { return true }
        }
    }
    return false
}
```

> ⚠️ zip 用**字符串比较**（`"08:00:00" > "07:30:00"`）判断时段，跨零点时段（如 `22:00:00~06:00:00`）会失效。这是原版 bug，改造时建议用 `time` 类型比较并支持跨零点。

> ⚠️ `job.ExecTime` 是 `[]string` 而数据库里存的是逗号分隔字符串（`execTimeStr`）。`repository` 取出来后要自己 `strings.Split` —— 现有 `Detail.ExecTime` 是 `string`，改造时保留字符串，`active()` 内部 split 即可。

---

### 4.7 `internal/store/alarm_writer.go`（新增）— 落库 + 抓图

**落库字段必须和主服务读的字段严格对齐**，否则前端收不到报警。

主服务 `internal/realtime/repository.go:32` 读的是：

```sql
SELECT t.uuid, t.createTime, j.deviceUuid, t.deviceIp,
       t.deviceName, j.jobName, t.jobType, t.content,
       j.areaCoordinate, t.boxes, t.md5
FROM s_mims_task_data t LEFT JOIN s_mims_behavior_job j ON j.uuid=t.jobId
WHERE (t.createTime>? OR (t.createTime=? AND t.uuid>?))
ORDER BY t.createTime, t.uuid LIMIT ?
```

对应写库：

```go
const insertAlarm = `INSERT INTO s_mims_task_data
(uuid,jobId,jobType,createTime,status,deviceIp,deviceName,boxes,content,md5,alarmLevel,placeId)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`

// Write 写入一条算法报警，字段与主服务 realtime 轮询严格对齐。
func (w *Writer) Write(ctx context.Context, a Alarm) error {
    boxesJSON, err := json.Marshal(a.Boxes)   // 必须用小写 x/y/w/h/score/class
    if err != nil { return err }
    _, err = w.db.ExecContext(ctx, insertAlarm,
        a.UUID, a.JobID, a.JobType, a.CreateTime, a.Status,
        a.DeviceIP, a.DeviceName, string(boxesJSON), a.Content, a.MD5,
        a.AlarmLevel, a.PlaceID)
    return err
}
```

字段说明：

| 字段 | 来源 | 必填 | 说明 |
|---|---|---|---|
| `uuid` | `uuid.NewString()` | ✅ | 主键，realtime 用它做游标去重 |
| `jobId` | 行为任务 uuid | ✅ | **必须准确**，realtime 靠它 JOIN 拿 deviceUuid/jobName/areaCoordinate |
| `jobType` | 中文算法名（如"区域入侵"） | ✅ | 前端展示用 |
| `createTime` | `time.Now()` | ✅ | **排序游标**，必须单调递增 |
| `status` | `"illegal"` / `"normal"` | ✅ | zip 用 `jobBehavior.IsIllegal` |
| `deviceIp` | `device.ip` | ✅ | |
| `deviceName` | `device.deviceName` | ✅ | |
| `boxes` | `[]DetectionBox` 的 JSON 字符串 | ✅ | **小写字段名**，realtime 会 `json.Unmarshal` |
| `content` | 判定引擎产出的报警文案 | ✅ | |
| `md5` | 抓图文件名 | ✅ | 如 `2026-09-01_15:04:05.999_{jobUuid}.jpg` |
| `alarmLevel` | `device.alarmLevel` | ⬜ | 可空 |
| `placeId` | `device.placeId` | ⬜ | 可空 |
| `confirm` | 不写 | ⬜ | 留给前端确认流程 |

**抓图落盘**（对齐 `behavior_model.go:1142`）：

```go
// SavePhoto 解码算法回传的base64图片并落盘，返回文件名。
func (w *Writer) SavePhoto(jobUUID, imageB64 string, now time.Time) (string, error) {
    if imageB64 == "" { return "", nil }
    raw, err := base64.StdEncoding.DecodeString(imageB64)
    if err != nil { return "", fmt.Errorf("解码算法回传图片失败: %w", err) }
    name := now.Format("2006-01-02_15:04:05.999") + "_" + jobUUID + ".jpg"
    if err := os.WriteFile(filepath.Join(w.dir, name), raw, 0o644); err != nil {
        return "", fmt.Errorf("写入报警图片失败: %w", err)
    }
    return name, nil
}
```

> ⚠️ **zip 的性能坑**：`WsMessageHandle` 是**先存图后判定**——不管最终报不报警，每条 WS 消息都 base64 解码写盘。带宽 + 磁盘双重压力，清理只靠 `clearTaskDataByDays()` 定期删。
> **改造建议**：改成只在 `NeedAlarm==true` 时才存图（如上面代码的位置），或让算法只在报警帧带 `image` 字段。

---

### 4.8 `internal/task/repository.go` — SQL 补字段

现有 `Find()` 已查 13 个字段但只用了 3 个。改造后这些字段**全部要用**，另需补 5 个：

```go
err := r.db.QueryRowContext(ctx, `SELECT j.uuid,j.deviceUuid,COALESCE(j.jobType,''),COALESCE(d.analysisType,0),COALESCE(j.enable,0),
COALESCE(j.jobName,''),COALESCE(j.areaCoordinate,''),COALESCE(j.execWeek,''),COALESCE(j.execTime,''),
COALESCE(j.illegalThreshold,0),COALESCE(j.illegalConfirm,0),COALESCE(j.repeatTime,0),COALESCE(j.sensitivity,0),
d.uuid,COALESCE(d.deviceId,''),COALESCE(d.ip,''),COALESCE(d.port,0),COALESCE(d.userName,''),COALESCE(d.password,''),
COALESCE(d.manufacturer,''),COALESCE(d.deviceType,''),COALESCE(d.vmsUrl,''),COALESCE(d.nvrChannel,0),
COALESCE(d.nvrIp,''),COALESCE(d.nvrPassword,''),COALESCE(d.protocolType,''),COALESCE(d.channelNum,0),
COALESCE(d.deviceName,''),COALESCE(d.alarmLevel,0),COALESCE(d.placeId,'')
FROM s_mims_behavior_job j JOIN s_mims_device d ON d.uuid=j.deviceUuid WHERE j.uuid=?`, jobID).Scan(...)
```

新增的 5 个字段：`d.nvrIp`、`d.nvrPassword`、`d.protocolType`、`d.channelNum`、`d.deviceName`、`d.alarmLevel`、`d.placeId`（实为 7 个）。

`Detail` 结构体同步补 `Device.ChannelNum / NVRIP / NVRPassword / ProtocolType / DeviceName / AlarmLevel / PlaceID`。

> 现有 SQL 已经查了 `d.nvrChannel`，但没查 `nvrIp` / `nvrPassword`，导致 NVR 分支（相机接在硬盘录像机后面）无法工作。

---

### 4.9 `internal/task/service.go` — 编排重写（改动最大）

**删除这两个自相矛盾的分支**：

```go
// 现有代码 service.go:73 要求 AnalysisType==2
if item.AnalysisType != 2 { return Result{}, ErrUnsupportedAnalysis }
// 现有代码 service.go:76 又说 Mode==server 直接返回 501
if input.Mode == ModeServer { return Result{}, ErrProviderPending }
```

`analysisType==2` 就是"后端视频分析"= server 模式。**等于只放行一个注定失败的分支。** 重写后按 zip 的三分支处理：

```go
// Start 对齐 zip AddJobRuntime + StartVmsAnalysisVideo 的组合语义。
func (s *Service) Start(ctx context.Context, input StartRequest) (Result, error) {
    // 1. 参数与幂等（沿用现有逻辑）
    // 2. 读库
    item, err := s.repo.Find(ctx, input.JobID)
    if err != nil { return Result{}, err }
    if item.DeviceUUID != input.DeviceUUID { return Result{}, ErrBindingMismatch }
    if item.Enable != 1 { return Result{}, ErrTaskDisabled }

    switch item.AnalysisType {
    case 1: // 前端分析：相机自带算法，ai-server 只连 WS，不下发取流指令
        return s.startFrontend(ctx, item)
    case 2: // 后端视频分析：下发分析指令 + 连 WS
        return s.startBackendVideo(ctx, item, input.StreamURL)
    case 3: // 后端图片分析：ONVIF 定时抓图 + POST /ims/test
        return Result{}, ErrNotImplemented  // P2，见 §11
    default:
        return Result{}, ErrUnsupportedAnalysis
    }
}

func (s *Service) startBackendVideo(ctx context.Context, item Detail, streamURL string) (Result, error) {
    // 1) 中文算法名 → 英文 ims 名（zip: CaclImsJobType）
    ims := s.algorithm.IMS(item.JobType)
    if ims == "" {
        return Result{}, fmt.Errorf("%w: jobType=%s 未配置算法名映射", ErrUnsupportedAnalysis, item.JobType)
    }
    // 2) 保障取流：wsMode=zlm 时先在 live-server1 建代理
    if s.mode == "zlm" {
        name := BuildResultStreamName(item.JobID)
        media, err := s.media.OpenCamera(ctx, name, item.Device)  // 需新增，见下
        if err != nil { return Result{}, err }
        streamURL = media.RTSP
    }
    // 3) 下发分析指令（zip: POST /vms/video）
    wsPort := s.wsPort(item.Device.ChannelNum)
    req := buildStartReq(item, ims, wsPort, s.mode, streamURL)
    res, err := s.provider.Start(ctx, req)
    if err != nil { return Result{}, err }
    // 4) 连 WS（不在 Start 里同步拨号，交给后台扫描，避免阻塞）
    s.markPending(item.DeviceUUID, wsPort)
    // 5) 返回播放地址（zip: response.Rtmp = sendRes.Url）
    return Result{JobID: item.JobID, DeviceUUID: item.DeviceUUID, Status: "running",
        IMS: ims, WSPort: wsPort, RTMP: res.URL, HTTPFLV: res.HTTPFlv, HLS: res.Hls}, nil
}
```

**新增后台扫描协程**（对齐 `ws_model.go:59`，6 秒一轮）：

```go
// RunWSGuard 后台保障WebSocket连接，对齐 zip startWsClientConnTimer。
func (s *Service) RunWSGuard(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()
    for {
        select {
        case <-ctx.Done(): return
        case <-ticker.C:
            for _, run := range s.snapshot() {
                if run.WSPort <= 0 { continue }
                s.ws.Ensure(run.DeviceUUID, s.wsURL(run))
            }
        }
    }
}
```

**WS 消息回调**（对齐 `behavior_model.go:1048 WsMessageHandle`）：

```go
func (s *Service) onWSMessage(deviceUUID string, msg *task.WSMsg) {
    job := s.jobByDevice(deviceUUID)
    if job == nil { return }
    ims := s.algorithm.IMS(job.JobType)
    result := s.judge.Handle(job, ims, msg, time.Now())
    if !result.NeedAlarm { return }
    md5, _ := s.store.SavePhoto(job.JobID, msg.Data.Image, time.Now())
    if err := s.store.Write(context.Background(), store.Alarm{
        UUID: uuid.NewString(), JobID: job.JobID, JobType: job.JobType,
        CreateTime: time.Now(), Status: result.IsIllegal,
        DeviceIP: job.Device.IP, DeviceName: job.Device.DeviceName,
        Boxes: result.Boxes, Content: result.Content, MD5: md5,
        AlarmLevel: job.Device.AlarmLevel, PlaceID: job.Device.PlaceID,
    }); err != nil {
        s.log.Error("写入算法报警失败", zap.Error(err))
    }
    // 前端广播不需要做：主服务 internal/realtime 轮询 s_mims_task_data 后广播
}
```

**`Stop` 补一步**（对齐 `StopVmsAnalysisVideo`）：

现有 `Stop` 只调 `s.media.CloseBoard()` 关媒体流，**没通知算法停分析**。必须补：

```go
// 先通知算法停止分析并关闭WS监听，再关媒体流
if err := s.provider.Stop(ctx, task.AnalysisStopReq{
    UUID: result.DeviceUUID, SubType: "sub", PushModel: "lan",
    ChannelID: channelIDOf(result.Device), Analysis: result.IMS,
}); err != nil {
    s.log.Warn("通知算法停止分析失败", zap.Error(err)) // 不阻断，继续关流
}
s.ws.Close(result.DeviceUUID)
```

**删除 `validRTSP()` 的硬校验**（`service.go:135`）：

```go
// 现有：只认 rtsp://，AI 给 RTMP/GB28181/SDK 就 400
func validRTSP(raw string) bool {
    parsed, err := url.Parse(raw)
    return err == nil && parsed.Scheme == "rtsp" && parsed.Host != ""
}
```

改为接受 `rtsp / rtmp / http / https` 四种种 scheme。

---

### 4.10 `internal/task/handler.go` + `server/router.go`

| 接口 | 现状 | 改造 |
|---|---|---|
| `POST /internal/ai/tasks` | 需要 `mode` 必填 | **`mode` 改为可选**（服务端按 analysisType 自决），返回体加 `ims` / `wsPort` |
| `GET /internal/ai/tasks/:jobId` | 只读内存 map | **改为读内存 + 回源 DB**（修僵尸流 bug：重启后返回 404 但 ZLM 里的流还在跑） |
| `DELETE /internal/ai/tasks/:jobId` | DELETE + body | **保留**，但内部补"通知算法停止" |
| `GET /internal/ai/tasks` | 无 | **新增**：列出本进程在跑的任务，便于排查 |
| `GET /health` | 只返回 ok | **新增就绪探针**：DB 连通 + 算法服务连通 + WS 连接数 |

新增错误码：

```go
ErrAlgorithmUnavailable = errors.New("AI算法服务不可用")   // 502
ErrAlgorithmNameMissing = errors.New("算法名未配置映射")    // 422
ErrNotImplemented       = errors.New("该分析模式尚未实现")  // 501   // 替换现有 ErrProviderPending
```

---

### 4.11 `cmd/ai/main.go` — 装配

```go
registry := algorithm.NewRegistry(cfg.Algorithm.Mapping)
provider := provider.NewClient(cfg.Algorithm)
store    := store.NewWriter(db, cfg.Algorithm.PhotoDir)
judge    := judge.NewEngine(registry)
ws       := wsclient.NewManager(log)

service := task.NewService(repo, media, provider, store, judge, ws, registry, cfg.Algorithm, log)
service.SetWSHandler(service.OnWSMessage)   // 注入回调，避免循环依赖

ctx, cancel := context.WithCancel(context.Background())
defer cancel()
go service.RunWSGuard(ctx, 6*time.Second)   // 对齐 zip 的 6 秒扫描

// 优雅退出：先 CloseAll WS，再关 HTTP
```

---

### 4.12 `compose.yaml` — 接线

**当前 `compose.yaml` 里根本没有 ai-server 这个服务**（8 个服务里没有它），全仓 grep 也没有任何调用方。必须补：

```yaml
  ai-server:
    build:
      context: .
      dockerfile: ai-server/Dockerfile
    environment:
      AI_SERVER_CONFIG: /app/config/server.json
      AI_SERVER_IP: 0.0.0.0
      AI_SERVER_PORT: "16634"
      AI_INTEGRATION_TOKEN: ${AI_INTEGRATION_TOKEN}
      MYSQL_HOST: mysql
      AI_MEDIA_MANAGE_BASE: http://live-server1:19003
      AI_MEDIA_HTTP_FLV_BASE: http://live-server1:19004
      AI_MEDIA_HLS_BASE: http://live-server1:19005
      AI_ALGORITHM_BASE_URL: http://192.168.1.200:6633
    depends_on: [mysql, live-server1]
```

> ⚠️ 现有 `config/server.json` 里 `http://127.0.0.1:19003` 在容器内指向 ai-server 自己，必须用环境变量覆盖成 `http://live-server1:19003`。

---

## 5. 完整时序（改造后）

```
[建任务] WebMims 保存行为任务 → s_mims_behavior_job
   ↓
[触发]  ai-server POST /internal/ai/tasks  或  后台扫描发现新任务
   ↓
[映射]  jobType(中文) --algorithm.mapping--> ims(英文)
   ↓  ims 为空 → 直接报错，不再往下走（避免 zip 的静默失败坑）
   ↓
[取流]  wsMode=zlm  → live-server1 /control/pull 拉相机 → 得到 ZLM 的 RTSP
        wsMode=camera → 直接准备相机 ONVIF 参数（含 NVR 分支、大华 +1）
   ↓
[下发]  POST {alg}/vms/video?paasId=
        body: {uuid, ip, port, username, password, manufacturer,
               subType:"sub", channelId, pushModel:"lan",
               analysis:"border", wsPort:82+N, streamUrl?}
   ↓
[响应]  {url, hls, httpFlv}  → 返回给前端播放
   ↓
[监听]  算法在 wsPort 起 WS 监听，开始推检测结果
   ↓
[连接]  ai-server 后台 6s 扫描 → websocket.Dial(ws://host:port/ws...)
   ↓
[接收]  {"wst":"border","data":{"image":"base64","total":2,"data":[{x,y,w,h,score,class}]}}
   ↓
[判定]  九道闸：时间窗 → wst匹配 → 重复间隔 → 类别 → 灵敏度 → 区域多边形 → 数量 → 持续
   ↓  未报警 → 丢弃
[报警]  存图 ../photos/{时间}_{jobUuid}.jpg
   ↓
[落库]  INSERT s_mims_task_data (uuid, jobId, jobType, createTime, status,
                                 deviceIp, deviceName, boxes, content, md5, ...)
   ↓
[广播]  主服务 internal/realtime 1s 轮询该表 → WS 推给前端  ✅ 已存在，不用做
```

---

## 6. 接口规格（Swagger 风格）

### 6.1 ai-server → 算法：`POST {baseUrl}/vms/video`

| 字段 | 类型 | 必填 | 说明 | zip 来源 |
|---|---|---|---|---|
| `uuid` | string | ✅ | 设备 UUID | `video_model.go:31` |
| `ip` | string | ✅ | 相机或 NVR 的 IP | `:36/:42` |
| `port` | int | ✅ | ONVIF 端口 | `:32` |
| `username` | string | ✅ | 相机用户名 | `:33` |
| `password` | string | ✅ | 相机密码（明文） | `:37/:43` |
| `manufacturer` | string | ✅ | 厂商标识，供算法拼 RTSP 路径，`dh`=大华 | `:34` |
| `subType` | string | ✅ | `main`主码流 / `sub`辅码流；zip 硬编码 `sub` | `:35` |
| `channelId` | int | ✅ | 通道号；无 NVR 时大华 +1，其余 0 | `:38-44` |
| `pushModel` | string | ✅ | `lan`本地 / `wan`外网；zip 硬编码 `lan` | `:46` |
| `analysis` | string | ✅ | 英文算法名，**为空则不分析** | `:56` |
| `deviceType` | string | ✅ | 设备类型 | `:48` |
| `wsPort` | int | ✅ | 算法侧 WS 监听端口，zip 为 `82+channelNum` | `:47` |
| `streamUrl` | string | ⬜ | **新增**（非 zip 字段）：ZLM 代理地址，`wsMode=zlm` 时使用 | — |

Query：`?paasId={租户ID}`（可为空）

响应 `200`：

```json
{ "url": "rtmp://xxx/live/xxx", "hls": "http://xxx/live/xxx.m3u8", "httpFlv": "http://xxx/live/xxx.flv" }
```

### 6.2 ai-server → 算法：`DELETE {baseUrl}/vms/video`

**全部走 query 参数，无 body**：

| 参数 | 必填 | 说明 |
|---|---|---|
| `uuid` | ✅ | 设备 UUID |
| `subtype` | ✅ | ⚠️ **小写**，zip 原样，不能写成 `subType` |
| `channelId` | ✅ | 通道号 |
| `pushModel` | ✅ | `lan` / `wan` |
| `analysis` | ✅ | 英文算法名 |

### 6.3 算法 → ai-server：WebSocket 消息

```json
{
  "wst": "border",
  "data": {
    "image": "base64(JPEG)",
    "total": 2,
    "data": [
      { "x": 0.12, "y": 0.34, "w": 0.08, "h": 0.21, "score": 0.93, "class": 0 }
    ]
  }
}
```

- `wst` 必须等于该任务的英文算法名，否则丢弃
- 坐标**归一化 0~1**，判定取框中心 `x+0.5w, y+0.5h`
- 注意嵌套两层 `data`，内层数组的字段名也是 `data`

**class 含义表**（按算法类型不同）：

| 算法 | class 值 |
|---|---|
| `invade` / `border` | 0=人；1=白色安全帽；2=蓝色安全帽；3=红色安全帽；4=黄色安全帽 |
| `safehat` | 0=未戴安全帽；1=戴安全帽；2=未穿工服；3=穿工服 |
| `block` | 0=大块煤 |
| `sprag` | 0=护帮 |
| `sprag_fold` | 0=全收起；1=三级收起；2=三级半展开；3=全展开 |
| `belt` | 0=皮带站人 |
| `impurity` | 0=异物石块 |
| `chain` | 0=倾斜；1=水平 |

### 6.4 WebMims → ai-server：`POST /internal/ai/tasks`（改造后）

请求：

```json
{
  "jobId": "b3f1...",
  "deviceUuid": "d9a2...",
  "streamUrl": "rtsp://zlm/live/ai-xxx"   // 可选，覆盖自动取流
}
```

`mode` 字段**废弃**（服务端按 `device.analysisType` 自决）。

响应：

```json
{
  "jobId": "b3f1...", "deviceUuid": "d9a2...",
  "status": "running", "ims": "border", "wsPort": 83,
  "rtmp": "...", "httpFlv": "...", "hls": "..."
}
```

---

## 7. 前端广播：不用做，但要改一处

主服务 `internal/realtime` **已经完整实现**了「轮询 `s_mims_task_data` → WS 推前端」，ai-server **不需要**再实现 zip 的 81 端口 `WsServer`。

但 `internal/realtime/logic.go:137` 有个硬编码问题：

```go
l.publish(ctx, Event{WST: "border", Data: item.Event})   // ⚠️ 所有报警都被标成 border
item.Event.Total = 1     // ⚠️ 硬编码 1
item.Event.Image = ""    // ⚠️ 图片永远为空
```

**如果只做一种算法（区域入侵）可以不动。** 若要支持多种算法并按类型区分前端行为，需改：

```go
wst := algorithm.IMS(item.Event.JobType)   // 复用同一份映射表
if wst == "" { wst = "border" }
item.Event.Total = len(item.Event.Data)    // 用真实框数量
l.publish(ctx, Event{WST: wst, Data: item.Event})
```

`Image` 若要带，需要把 base64 或图片 URL 一起查出来（当前 SQL 没查图片字段，只有 `md5`），前端可用 `md5` 拼 URL。

---

## 8. 必须跟 AI 部门定死的 5 个契约

| # | 契约 | zip 现状 | 建议 | 阻塞级别 |
|---|---|---|---|---|
| 1 | **算法名** | 英文 ims 名：`border/safehat/block/heapblock/sprag/sprag_fold/belt/impurity/chain` | 沿用，映射表放 `config/server.json` 由我们维护 | 🔴 阻塞 |
| 2 | **WS 地址方案** | `ws://{host}:{82+channelNum}/ws{82+channelNum}` | **改为单端口 + query 区分**：`ws://{host}/ws?channel=N`。82+N 在多通道时端口会爆 | 🔴 阻塞 |
| 3 | **JSON 字段大小写** | 视频模式小写 `data/x/y/w/h`；图片模式**大写** `Total/DetBox/X/Y` | 统一小写；坐标确认归一化 0~1 | 🔴 阻塞 |
| 4 | **谁拉流** | 类型2 算法自己拉相机；类型3 我们推图 | **改为我们推 ZLM 地址**（账密不外泄、算法不用适配厂商、一路相机只拉一次） | 🔴 阻塞 |
| 5 | **image 何时带** | 每条 WS 消息都带 base64 | **只在报警帧带**，或回传图片 ID 按需取 | 🟡 影响带宽 |

**补充确认**：反向调用算法时是否需要 `X-AI-Token`（zip **完全没有鉴权**，`auth_controller.go:29` 直接 `return nil`；现有 ai-server 有 `X-AI-Token`，比原版严）。

---

## 9. 关于 `wsMode`：建议别照抄 zip

zip 让算法自己按相机 ONVIF 参数去拉流，是因为 VMS 是他们自家闭源媒体服务。**你这边媒体层已经在 ZLM 里了**，更优解是：

```
相机 --(live-server1 addStreamProxy，账密只在你们手里)--> ZLM --RTSP/FLV--> 算法拉取
                                                          └--flv/hls-->  前端播放
```

| 对比项 | `camera`（照抄 zip） | `zlm`（推荐） |
|---|---|---|
| 相机账密 | **明文塞 JSON body 给算法部门** | 不外泄 |
| 算法适配厂商 | 需要（manufacturer、大华 +1） | **不需要**，你们已做完 |
| 相机连接数 | 播放 1 路 + 分析 1 路 = 2 路 | **共 1 路** |
| 与 zip 一致性 | 100% | 请求体多一个 `streamUrl` 字段 |

配置 `algorithm.wsMode` 做成开关，两种都实现，联调时先跑通 `camera` 对齐 zip，稳定后切 `zlm`。

---

## 10. 落地顺序

| 步骤 | 内容 | 依赖 | 验收 |
|---|---|---|---|
| **0** | 跟 AI 部门敲定 §8 的 5 个契约 | 无 | 拿到书面接口文档 |
| **1** | config + mapping（§4.1、§4.3） | 0 | 9 个中文名全部能映射出英文 |
| **2** | model 协议结构体（§4.2） | 1 | 编译通过 |
| **3** | provider（§4.4） | 0、2 | 用 mock 服务器验证 POST/DELETE 参数全对（含小写 `subtype`） |
| **4** | repository SQL 补字段（§4.8） | 无 | 单条 SQL 能查全 20 个字段 |
| **5** | judge 引擎（§4.6） | 2 | **单元测试**：造 9 类算法的 WS 消息，逐条验证九道闸 |
| **6** | store 落库（§4.7） | 4 | 手动插一条，主服务 realtime 能推给前端 |
| **7** | wsclient（§4.5） | 2、5 | 连上算法，收到消息能进判定 |
| **8** | service 重写（§4.9） | 3、5、6、7 | 端到端跑通 |
| **9** | handler/router/main（§4.10、§4.11） | 8 | 服务能启动、能优雅退出 |
| **10** | compose 接线（§4.12） | 9 | 容器内能调到 live-server1 和算法 |
| **11** | realtime 的 `wst` 修正（§7） | 6 | 多算法报警前端能分类 |

**建议**：第 5 步（判定引擎）先写单元测试，因为它不依赖算法部门，可以独立验证；第 0 步的契约没定死之前，第 3、7 步写了也可能返工。

---

## 11. 明确不做 / 延后

| 项 | 原因 |
|---|---|
| 前端 WS 广播（81 端口 `WsServer`） | 主服务 `internal/realtime` 已实现，重复造轮子 |
| 后端图片分析模式（`analysisType==3`，ONVIF 10s 抓图 POST `/ims/test`） | P2，视频模式跑通后再做；zip 里这块是独立分支 |
| `sprag_fold` 专用判定函数（`spragFoldJobRealTimeCheck`） | 先用通用引擎 + `targetClass=[0,1,2,3]` 覆盖，需要时再拆 |
| `heapblock` 算法 | zip 里 switch 分支被注释掉（`:1112`），属未启用，接前需与算法部门确认 |
| `SaveLastAlarmVideo`（报警录像） | zip 有，属大屏功能，当前不在 AI 对接范围 |
| 多算法负载均衡（`videoVms` 多地址） | zip 配了但代码里硬编码 `127.0.0.1:6633`，未真正实现 |

---

## 12. 你比 zip 强的地方，改造时别丢

| 项 | 说明 | 位置 |
|---|---|---|
| `X-AI-Token` 鉴权 | zip **完全裸奔**（`auth_controller.go:29` 直接 `return nil`） | `handler.go:70` |
| `ValidateBinding` 跨设备校验 | zip 没有，可防 AI 用错 deviceUuid 回报 | `repository.go:36` |
| 结构化错误码 | zip 只有 `errors.New("response error")` | `handler.go:81` |
| 配置校验 `Config.Validate()` | zip 无 | `config.go:82` |
| 优雅退出 | zip 无（直接 panic） | `main.go:48` |

---

## 附：改造后 ai-server 目录结构

```
ai-server/
├── cmd/ai/main.go                      [改] 装配 + 后台协程 + 优雅退出
├── config/server.json                  [改] +algorithm 段
├── internal/
│   ├── algorithm/mapping.go            [新] 算法名映射 + targetClass 规格
│   ├── provider/vms_provider.go        [新] POST/DELETE /vms/video
│   ├── wsclient/client.go              [新] WS 客户端 + 6s 重连
│   ├── judge/engine.go                 [新] 九道闸 + 多边形 + 时间窗
│   ├── store/alarm_writer.go           [新] 落库 + 抓图
│   ├── config/config.go                [改] +AlgorithmConfig
│   ├── server/router.go                [改] +列表/就绪探针
│   └── task/
│       ├── model.go                    [改] +6个协议结构体，StartRequest 调整
│       ├── repository.go               [改] SQL 补 7 个字段
│       ├── service.go                  [重写] 三分支编排
│       ├── handler.go                  [改] 错误码 + 逻辑调整
│       └── media_client.go             [改] +OpenCamera（拉相机到ZLM）
└── compose.yaml（仓库根）               [改] +ai-server 服务
```

---

*文档基于 `mims(1).zip` 源码逐行核对生成。所有 zip 引用均标注文件与行号，可回溯验证。*
