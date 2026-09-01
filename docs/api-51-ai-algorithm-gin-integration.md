# API 51：独立AI/算法对接服务实施记录

> 完成日期：2026-09-01  
> 服务目录：`ai-server/`，与`vms-server/`、`vdm-server/`同级  
> Swagger：[`../ai-server/docs/swagger.yaml`](../ai-server/docs/swagger.yaml)

## 1. 结论和边界

AI接口已经改为默认监听`16634`的独立Gin服务。没有写入根WebMims的`internal`目录，也没有修改Vue前端、Nginx、ZLM、VMS、VDM和NMM。

原升级包能证明WebMims存在`videoVms/photoIms`、本机算法启停和WebSocket告警链路，但不能证明存在外部AI HTTP协议。因此设备、行为规则和报警字段复用原版字段；RTSP输入输出和HTTP回调明确属于ZLM迁移适配协议，不冒充原版接口。

## 2. 独立服务目录

```text
ai-server/
├── cmd/ai/main.go
├── config/server.json
├── deploy/ai-server.service
├── docs/swagger.yaml
├── internal/config/config.go
├── internal/database/mysql.go
├── internal/server/router.go
├── internal/task/{handler,model,repository,service,stream,vms_client}.go
├── go.mod
└── README.md
```

所有对外方法、路由注册和主要内部方法均有中文注释；Handler同时包含中文Swagger注释。

## 3. 提供给AI部门的接口

| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/ai/tasks` | AI启动、重连或对账时查询全部启用任务 |
| GET | `/ai/tasks/{jobId}` | 获取视频算法参数、输入RTSP和输出RTSP |
| POST | `/ai/task/status` | 上报输入拉流、推理和输出推流状态 |
| POST | `/ai/alarm` | 上报告警并写入现有`s_mims_task_data` |
| GET | `/health` | 服务存活检查 |

除`/health`外统一要求：

```http
X-AI-Token: <AI_INTEGRATION_TOKEN>
```

未配置令牌时进程拒绝启动，错误令牌返回401。

## 4. 设备管理怎样决定AI任务

| analysisType | 含义 | 独立服务行为 |
|---:|---|---|
| 0 | 不分析 | 不返回任务 |
| 1 | 前端分析 | 不返回任务 |
| 2 | 后端视频分析 | 规则启用时返回RTSP任务 |
| 3 | 后端图片分析 | 列表可见，详情明确返回422 |

任务筛选条件：

```sql
d.analysisType IN (2,3) AND j.enable=1
```

`analysisType=2`只决定后端视频分析，算法、区域和阈值来自`s_mims_behavior_job`。

## 5. 与现有接口的连接位置

| 现有WebMims接口 | 对AI任务的作用 |
|---|---|
| `POST/PUT /webMims/device` | 保存或切换`analysisType` |
| `POST/PUT/DELETE /webMims/behaviorJob` | 保存、启停或删除算法规则 |
| `GET /webMims/behaviorJobDevice` | 前端读取规则，不直接调用AI |
| `POST /webMims/video` | 后续查询AI输出是否可播放并选择普通流或AI流 |
| `GET /webMims/taskData`、`/ws` | 展示AI写入的告警 |

第一版由AI调用`GET /ai/tasks`主动同步。AI部门尚未提供服务地址和创建/停止任务接口，所以没有在设备/行为规则接口中编造反向调用。

视频任务详情调用链：

```text
GET /ai/tasks/{jobId}
→ ai-server查询规则和设备
→ 确认analysisType=2且enable=1
→ 内部POST /vms/analysis
→ VMS让ZLM拉摄像机RTSP
→ ai-server返回inputRtspUrl
→ ai-server生成rtsp://ZLM/live/ai-{jobId}
→ AI拉输入RTSP并向输出RTSP推流
```

摄像机账号密码只在`ai-server → vms-server`内部传递，不返回AI。

告警调用链：

```text
POST /ai/alarm
→ 校验jobId与deviceUuid
→ eventId作为报警uuid执行INSERT IGNORE
→ s_mims_task_data
→ 根Gin internal/realtime轮询
→ /ws推送前端
```

当前`POST /webMims/video`仍返回普通流，本次没有修改前端或主Gin，也没有宣称AI视频已经自动展示。

## 6. 稳定绑定规则

```text
jobId = s_mims_behavior_job.uuid
deviceUuid = s_mims_behavior_job.deviceUuid = s_mims_device.uuid
outputStreamName = ai-{jobId}
```

Go通过数据库关系和唯一流名判断对应设备，不通过视频内容识别。

## 7. 原版能力对照

| 原版证据 | 本次处理 |
|---|---|
| `StartVmsAnalysisVideo/StopVmsAnalysisVideo` | 独立服务通过VMS准备视频输入流 |
| `videoVms` | 使用设备表中的`vmsUrl` |
| `photoIms` | 确认图片分析方向，但协议不足，暂不伪造 |
| `WsClientRead/WsMessageHandle` | 使用外部AI HTTP状态/告警回调适配 |
| `addTaskData` | 告警写入现有`s_mims_task_data` |
| `behavior_job.uuid → task_data.jobId` | 继续作为任务和告警关联 |

GB28181、NMM双IP、VDM录像、ONVIF在线检测和告警查询不是AI部门接口，没有放入本服务。

## 8. 修改记录

新增：`ai-server/`完整独立模块、4个AI接口、健康检查、配置、MySQL连接、VMS客户端、systemd unit、Swagger和测试。

撤销上一版错误位置：删除根项目`internal/aiintegration/`，撤销根Gin的AI装配和AI配置，Swagger移动到`ai-server/docs/`。API 50等原有工作区改动没有回退。

## 9. 配置

```powershell
$env:AI_INTEGRATION_TOKEN='双方安全分发的随机令牌'
$env:MYSQL_PASSWORD='数据库密码'
$env:AI_CALLBACK_BASE='http://AI硬件可访问的服务器地址:16634'
```

```bash
curl -H 'X-AI-Token: <token>' http://<ai-server>:16634/ai/tasks
curl -H 'X-AI-Token: <token>' http://<ai-server>:16634/ai/tasks/<jobId>
```

## 10. 已知限制

1. VMS模型白名单必须包含规则`jobType`，否则详情返回502；
2. 类型3图片IMS协议未确认，当前详情返回422；
3. AI状态暂存在独立服务内存，重启后需重新查询任务；
4. `/webMims/video`尚未选择AI输出流；
5. ZLM尚未形成`on_publish`推流鉴权闭环；
6. 图片协议未确认，`imageBase64`非空会被拒绝；
7. 当前规则仓库仍限制一台设备只有一条规则。

## 11. Evidence → Finding → Path

| Evidence | Finding |
|---|---|
| E-01：原WebMims配置和二进制函数 | 原版有视频/图片分析及报警接收能力，无外部AI HTTP契约 |
| E-02：当前设备、规则、报警表和VMS代码 | 能复用真实字段及ZLM输入流 |
| E-03：`ai-server`源码、Swagger和测试 | AI接口已成为可独立部署的Gin服务 |

```text
设备analysisType + 行为规则enable
→ ai-server任务接口
→ vms-server准备ZLM输入RTSP
→ AI拉输入并推ai-{jobId}
→ AI回调状态/告警
→ 报警表和WebSocket到前端
```
