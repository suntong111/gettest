# live-server

这是依据 `live_server_Upgrade.tar.gz` 中的 Linux 二进制、`server.conf`、启动脚本和真实运行响应复现的独立媒体服务，不属于主 Gin，也不属于 `vms-server`。

## 端口

- `10000`：RTMP 推流/播放；
- `10001`：HTTP-FLV；
- `10002`：HLS；
- `10003`：`/stat/livestat`、`/control/push`、`/control/pull`；
- `6670`：原包调试管理接口。

## 启动

```bash
go build -o live-server ./cmd/live-server
./live-server
```

默认读取 `config/server.conf`。测试其他配置时使用 `LIVE_SERVER_CONFIG`，这样不会与底层兼容协议栈保留的历史命令行参数发生冲突。

`livego.yaml` 只关闭原程序不存在的频道Key校验并设置协议读写超时；所有监听端口仍只读取 `config/server.conf`。

VMS 应向 `rtmp://本机:10000/live/{streamName}` 推流，并通过 `http://本机:10003/stat/livestat` 确认 publisher。浏览器侧仍由现有 Nginx `28088` 代理 `10001/10002`。

当前实现使用与原二进制源码路径和函数符号相符的旧版 LiveGo 协议栈，不使用 ZLMediaKit。
