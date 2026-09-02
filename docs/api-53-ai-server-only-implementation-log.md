# 独立ai-server双模式编排改造记录

> 实施日期：2026-09-01  
> 实施范围：只修改`ai-server/`并新增本文档  
> 未修改范围：根WebMims、前端、`vms-server`、`live-server1`、ZLM、Nginx、数据库和系统服务
>
> <span style="color:#d32f2f"><strong>2026-09-02纠正：ai-server已删除X-AI-Token；服务器模式已按旧WebMims证据生成包含设备/NVR取流参数的12字段请求。真实AI URL、方法、鉴权和响应仍待确认，因此尚不发送HTTP。后续状态以《按MIMS语义复用AI/算法链路的完整改造方案》第23.5节为准。</strong></span>

## 1. 本次完成结果

本次把独立`ai-server`从“AI主动调用`GET /ai/tasks`拉任务”的旧假设，改为“WebMims以后主动调用ai-server进行任务编排”。

当前实现状态：

| 模式 | 状态 | 行为 |
|---|---|---|
| 外接AI开发板 | 已实现并通过自动化测试 | 接收开发板结果RTSP，调用现有`live-server1 /control/pull`建立单流ZLM代理，返回`rtmp/httpFlv/hls` |
| 服务器AI程序 | 12字段准备已完成，发送待协议 | 数据库规则校验后按旧MIMS生成设备/NVR取流请求，再返回`501 AI_PROVIDER_CONTRACT_PENDING` |
| AI报警/状态回调 | 本次未实现 | AI部门未提供真实协议，旧猜测路由已从Gin路由中移除 |

本次没有宣称前端已经能播放AI结果。根WebMims尚未调用新接口，`/webMims/video`也尚未选择AI流。

## 2. 新的调用方向

```text
未来WebMims
  → POST /internal/ai/tasks
  → ai-server校验现有行为规则和设备绑定
  ├─ mode=board：调用live-server1拉取开发板RTSP
  └─ mode=server：等待AI部门HTTP合同，当前返回501
```

已删除的错误调用方向：

```text
AI硬件 → GET /ai/tasks → AI主动拉取任务
```

AI部门最新说明是Go主动把地址和配置发送给其服务器程序，因此旧方向不能继续作为正式接口。

## 3. 已实现接口

当前内部任务接口不要求`X-AI-Token`。因此服务必须只监听或暴露在受限网络；未来AI出站接口是否需要鉴权，严格等待AI部门合同。

### 3.1 启动开发板结果流

```http
POST /internal/ai/tasks
Content-Type: application/json
```

```json
{
  "jobId": "s_mims_behavior_job.uuid",
  "deviceUuid": "s_mims_device.uuid",
  "mode": "board",
  "boardRtspUrl": "rtsp://开发板地址/分析结果路径"
}
```

字段来源：

| 字段 | 类型 | 来源/语义 |
|---|---|---|
| `jobId` | string | 直接使用现有`s_mims_behavior_job.uuid` |
| `deviceUuid` | string | 直接使用现有`s_mims_device.uuid` |
| `mode` | string | ai-server内部编排模式，当前为`board`或`server`；它不写入也不替代`analysisType` |
| `boardRtspUrl` | string | AI开发板提供的分析结果RTSP，仅`board`必填 |

成功响应：

```json
{
  "jobId": "规则uuid",
  "deviceUuid": "设备uuid",
  "mode": "board",
  "status": "started",
  "streamName": "ai-规则uuid",
  "rtmp": "rtmp://媒体服务器/live/ai-规则uuid",
  "httpFlv": "https://媒体入口/live/ai-规则uuid.flv",
  "hls": "https://媒体入口/live/ai-规则uuid.m3u8"
}
```

准确绑定规则是：

```text
设备uuid
→ 行为规则uuid
→ streamName = ai-{行为规则uuid}
→ 同一streamName的HTTP-FLV
```

### 3.2 服务器分析当前行为

请求：

```json
{
  "jobId": "规则uuid",
  "deviceUuid": "设备uuid",
  "mode": "server"
}
```

当前响应：

```json
{
  "code": "AI_PROVIDER_CONTRACT_PENDING",
  "msg": "AI部门服务器HTTP协议尚未配置"
}
```

HTTP状态为`501`。这是有意的安全边界：AI部门尚未给出服务地址、方法、字段、鉴权和响应，代码不会把旧文档草案当成真实协议发送。

### 3.3 查询任务

```http
GET /internal/ai/tasks/{jobId}
```

只返回本次进程运行期间已成功建立的任务。数据库中`enable=1`不等于媒体已经建立，所以不会把规则启用状态冒充成运行状态。

### 3.4 停止单个任务

```http
DELETE /internal/ai/tasks/{jobId}
Content-Type: application/json
```

```json
{
  "deviceUuid": "设备uuid"
}
```

ai-server先校验`jobId → deviceUuid`数据库关系，再调用：

```http
DELETE /control/pull
```

只删除`ai-{jobId}`这一条代理，不重启ZLM，不影响其他199路。

## 4. 修改的代码

| 文件 | 修改内容 |
|---|---|
| `ai-server/internal/task/model.go` | 删除旧AI拉任务/猜测回调模型；新增服务器/开发板模式、内部启动停止请求和播放结果 |
| `ai-server/internal/task/service.go` | 新增规则与设备绑定校验、开发板启动/停止、单流运行状态；服务器模式明确等待协议 |
| `ai-server/internal/task/media_client.go` | 新增`live-server1 /control/pull`客户端，生成RTMP、HTTP-FLV、HLS结果 |
| `ai-server/internal/task/handler.go` | 路由处理改为WebMims调用的启动、查询、停止接口；全部保留中文注释 |
| `ai-server/internal/task/repository.go` | 保留真实行为规则查询与绑定校验；删除旧任务列表及猜测报警写入 |
| `ai-server/internal/server/router.go` | 移除`/ai/tasks`、`/ai/task/status`、`/ai/alarm`；注册`/internal/ai/tasks` |
| `ai-server/internal/config/config.go` | 新增live-server1管理地址和HTTP-FLV/HLS公开地址配置 |
| `ai-server/config/server.json` | 默认管理口使用当前并行部署`19003`，媒体入口保持`39088` |
| `ai-server/cmd/ai/main.go` | 注入新的媒体客户端和编排服务 |
| `ai-server/docs/swagger.yaml` | 重写为当前真实路由；明确服务器模式501和字段来源 |
| `ai-server/README.md` | 重写启动方法、能力边界和未完成项 |
| `ai-server/internal/task/service_test.go` | 新增开发板任务生命周期、服务器协议待定、错误绑定测试 |
| `ai-server/internal/task/media_client_test.go` | 使用模拟HTTP服务验证`POST/DELETE /control/pull`请求和播放地址 |
| `ai-server/internal/server/router_test.go` | 更新认证测试到新路由 |

已删除：

| 文件 | 原因 |
|---|---|
| `ai-server/internal/task/vms_client.go` | 旧代码把`/vms/analysis`当成已经接通的AI任务入口，与最新确认不符 |
| `ai-server/internal/task/stream.go`及旧测试 | 输出流名逻辑已合并进真实编排服务，避免保留两套实现 |

## 5. 本次没有修改的内容

| 模块 | 未修改内容 | 当前影响 |
|---|---|---|
| 根WebMims | 没有增加ai-server客户端 | 保存行为规则后不会自动调用新接口 |
| 根`internal/video` | 没有修改`/webMims/video` | 前端仍然获得普通视频，不会自动选择AI结果 |
| Vue前端 | 没有修改任何页面和字段 | 保持现状 |
| `vms-server` | 没有修改`/vms/video`或`/vms/analysis` | 服务器AI输入流尚未由新ai-server准备 |
| `live-server1` | 没有修改代码或配置 | ai-server只调用其现有管理接口 |
| ZLM | 没有修改或重启 | 本次没有连接真实开发板RTSP |
| Nginx | 没有修改 | 继续假定39088代理可访问ZLM媒体 |
| 数据库 | 没有建表、改字段或写数据 | `mode`和开发板RTSP目前没有持久化 |
| 系统服务 | 没有启动或重启 | 本次只做代码级测试 |

## 6. 仍未完成的内容

以下内容必须在后续任务完成，不能因本次`ai-server`测试通过而视为整站AI已经完成：

1. AI部门服务器程序正式HTTP接口尚未提供，服务器分析不能真实启动。
2. AI部门报警、图片和状态回调协议尚未提供。
3. 外接开发板真实RTSP地址、鉴权方式和一板多路规则尚未提供。
4. 当前`live-server1`会校验RTSP源；真实开发板若不带账号密码，需要联调确认其地址是否被现有控制层接受，本轮按范围未修改`live-server1`。
5. 根WebMims尚未在规则增删改时调用ai-server。
6. `/webMims/video`尚未选择ai-server返回的AI结果流。
7. 任务状态目前保存在ai-server内存，进程重启后需要WebMims重新下发；数据库运行表本轮没有新增。由于`live-server1`已有会话使用引用计数，重启后的完整对账和孤儿代理清理仍需后续设计，不能仅靠内存状态解决。
8. 没有真实AI开发板，不能进行实际RTSP拉流和前端播放验收。
9. 没有进行200路容量测试、断线恢复测试或Ubuntu服务重启测试。

## 7. 测试记录

测试命令：

```powershell
$env:GOCACHE='D:\Go\workspace\gin\ai-server\.gocache'
go test ./...
```

测试结果：

```text
webmims-ai-server/internal/server  ok
webmims-ai-server/internal/task    ok
```

覆盖内容：

- 新路由必须提供服务令牌；
- `jobId`与`deviceUuid`不一致时拒绝启动；
- 开发板结果流固定使用`ai-{jobId}`；
- 同一任务在同一ai-server进程内重复启动不会再次增加媒体引用；
- HTTP-FLV地址与同一结果流名一致；
- 停止任务只调用对应单流的`DELETE /control/pull`；
- 服务器模式在协议未确认时返回明确错误。

这属于自动化代码测试，不等于真实AI开发板、ZLM或前端联调通过。

## 8. Evidence → Finding → Path

### Evidence

| ID | 观察 | 来源 |
|---|---|---|
| E-001 | AI部门确认服务器模式由Go调用其程序，开发板模式提供分析RTSP | 用户转述的AI部门回复，2026-09-01 |
| E-002 | `live-server1`已实现`POST/DELETE /control/pull` | `live-server1/internal/compat/manage.go` |
| E-003 | 当前数据库能校验行为规则UUID与设备UUID关系 | `ai-server/internal/task/repository.go` |
| E-004 | 新ai-server自动化测试全部通过 | 本文第7节测试命令和输出 |

### Findings

| ID | 结论 | Evidence | 状态 |
|---|---|---|---|
| F-001 | 开发板RTSP可以在不修改其他模块的情况下接入现有媒体控制接口 | E-001、E-002、E-004 | 已验证代码路径，未实机验证 |
| F-002 | 服务器AI协议不足，不能实现真实HTTP调用 | E-001 | 待AI部门提供合同 |
| F-003 | 使用规则UUID构造流名可避免不同规则共用同一路径 | E-003、E-004 | 自动化测试通过 |

### Path

```text
P-001 当前已实现的开发板路径
POST /internal/ai/tasks
→ 校验behavior_job.uuid与deviceUuid
→ streamName=ai-{jobId}
→ POST live-server1/control/pull
→ 返回同一流名的rtmp/httpFlv/hls

P-002 当前被明确阻止的服务器路径
POST /internal/ai/tasks(mode=server)
→ 校验现有任务
→ AI部门HTTP合同不存在
→ 返回501，不发送猜测请求
```
