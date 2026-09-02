# WebMims独立AI编排服务

该服务与`vms-server`、`vdm-server`同级部署，只负责AI任务编排和媒体地址管理，不运行算法，也不转发视频字节。

当前完成情况：

- 外接AI开发板：已实现把开发板结果RTSP注册到`live-server1/ZLM`，并返回RTMP、HTTP-FLV和HLS地址。
- 服务器AI参数准备：已按旧WebMims `POST /vms/video`证据完成12字段请求，包含摄像机取流参数；NVR存在时把NVR地址、密码、通道覆盖到统一的`ip/password/channelId`字段。
- 服务器AI：正式URL、HTTP方法、鉴权及启动响应尚未由AI部门确认，因此字段准备完成后返回`501 AI_PROVIDER_CONTRACT_PENDING`，不会伪造真实调用。
- WebMims、VMS和前端尚未接入本服务。
- AI报警和状态回调协议尚未确认，本版本没有公开猜测性的回调接口。

## 启动

```powershell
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

任务接口不再要求`X-AI-Token`。因此`16634`只能监听在受限主机或容器网络中，不应直接映射到公网。

服务器模式内部当前生成的字段严格为：`uuid`、`ip`、`port`、`username`、`password`、`manufacturer`、`subType`、`channelId`、`pushModel`、`analysis`、`deviceType`、`wsPort`。这只是已验证的请求载荷；AI部门最终是否沿用`/vms/video`路径和旧响应字段，仍需联调确认。

接口分层、完整请求示例、字段来源、旧响应和停止Query见根项目[审核文档](../docs/2026-09-02_plan-mims-ai-zlm-equivalence-report.md#当前两个接口必须分开看)。
