# WebMims独立AI对接服务

该服务与`vms-server`、`vdm-server`同级部署，负责把WebMims现有设备/行为规则转换为外部AI使用的RTSP任务，并接收AI状态和告警。

## 启动

```powershell
$env:AI_INTEGRATION_TOKEN='请配置随机服务令牌'
go run ./cmd/ai
```

默认监听`16634`。完整接口见[`docs/swagger.yaml`](./docs/swagger.yaml)，实施边界见根项目[`docs/api-51-ai-algorithm-gin-integration.md`](../docs/api-51-ai-algorithm-gin-integration.md)。
