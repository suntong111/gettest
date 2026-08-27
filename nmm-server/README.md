# NMM Server 独立复现项目

本项目根据 `nmm_server_Upgrade.tar.gz` 的安装包、剥离符号后的 Go 二进制、运行日志以及原服务 HTTP 实测行为复现。它独立位于 `nmm-server`，不会修改本地 Vue 前端、根 Gin 后端、原 `vdm-server`、`vms-server` 或 `live-server`。

## 重要结论

附件虽命名为 NMM，但它公开的是 `/vdm/*`，没有 `/nmm/*`。原程序的 `/vdm/playvoice` 不对接海康或大华 SDK，无论请求方法和设备内容是什么都返回 `{"format":""}`；它不是现有 `vdm-server` 的硬件语音替代品。

NMM 独有的核心逻辑是周期读取 MySQL `s_mims_standby_ip`，ping 主备 IP，并更新 `active=1/2/0`。复现版已实现该逻辑，但默认关闭，防止部署验证时修改现有业务数据；确认后可设置：

```bash
NMM_MONITOR_ENABLED=true
NMM_MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/webmimsdb?charset=utf8mb4&parseTime=true'
```

## 接口

- `GET/POST/DELETE /vdm/voicefile`
- `POST /vdm/playvoice`
- `POST /vdm/playback`
- `POST /vdm/extraction`
- `GET /vdm/sample`
- `POST /vdm/match`
- `POST /vdm/matches`
- `/vdm/debug/*`
- `GET /health`（复现版部署探针）

## 构建与测试

```bash
cd /mnt/d/Go/workspace/gin/nmm-server
GOTOOLCHAIN=local go test ./...
GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/nmm-server-linux-amd64 ./cmd/nmm
sudo bash deploy/install-parallel.sh
```

默认监听 `16666`，原版继续监听 `6666`。

详细证据、数据缺口、安装及联调记录见 [docs/reproduction-and-integration.md](docs/reproduction-and-integration.md)。
