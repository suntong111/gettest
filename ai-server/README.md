# WebMims独立AI编排服务

该服务与`vms-server`、`vdm-server`同级部署，只负责AI任务编排和媒体地址管理，不运行算法，也不转发视频字节。

当前完成情况：

- 外接AI开发板：已实现把开发板结果RTSP注册到`live-server1/ZLM`，并返回RTMP、HTTP-FLV和HLS地址。
- 服务器AI：接口入口和模式校验已经保留；AI部门HTTP合同尚未提供，因此明确返回`501 AI_PROVIDER_CONTRACT_PENDING`，不会伪造调用。
- WebMims、VMS和前端尚未接入本服务。
- AI报警和状态回调协议尚未确认，本版本没有公开猜测性的回调接口。

## 启动

```powershell
$env:AI_INTEGRATION_TOKEN='请配置服务间令牌'
go run ./cmd/ai
```

默认监听`16634`。配置见[`config/server.json`](./config/server.json)，接口见[`docs/swagger.yaml`](./docs/swagger.yaml)，完整修改边界见根项目[`docs/api-53-ai-server-only-implementation-log.md`](../docs/api-53-ai-server-only-implementation-log.md)。

## 已实现接口

```text
GET    /health
POST   /internal/ai/tasks
GET    /internal/ai/tasks/{jobId}
DELETE /internal/ai/tasks/{jobId}
```

除健康检查外，请求需要：

```http
X-AI-Token: <AI_INTEGRATION_TOKEN>
```
