# WebMims Docker 部署

本目录的 Docker 配置用于在一台原生 Linux x86_64 服务器上部署 WebMims。旧 `live-server` 不参与部署；实时媒体链固定使用 `live-server1` 的 ZLMediaKit 和兼容控制层。

## 当前能力边界

以下内容已经配置：

- 根 Gin API；
- Vue 静态站点和统一 Nginx 入口；
- ZLMediaKit；
- `live-server1` Go 控制层；
- VMS；
- VDM 基础 API；
- NMM，监控默认关闭；
- 持久化卷、健康检查和分层依赖。

以下内容不是当前仓库可以自动补齐的：

- 完整 `webmimsdb` schema 和业务数据；
- 海康 Linux HCNetSDK 动态库及许可证；
- 正式 TLS 证书；
- 摄像机网段路由和目标服务器防火墙；
- 数据库中旧 VMS 地址到新服务器地址的迁移。

默认 `vdm` 镜像使用项目现有的非硬件桩构建，可以验证 HTTP、文件和 WebSocket 服务，但不能声称真实海康对讲、广播和历史回放可用。真实硬件镜像必须按 `vdm-server/scripts/build-hikvision.sh` 的依赖要求接入私有 SDK 构建源。

生产海康镜像使用单独的覆盖文件，避免默认构建误带专有 SDK：

```bash
docker compose -f compose.yaml -f compose.hikvision.yaml build vdm
docker compose -f compose.yaml -f compose.hikvision.yaml up -d vdm
```

使用前必须把 `.env` 中的 `HIKVISION_SDK_SOURCE` 指向完整 Linux HCNetSDK 目录。该构建会把动态库复制进私有镜像；只有许可证允许且镜像仓库访问受控时才能使用。

## 准备服务器

服务器需要：

- 原生 Linux x86_64；
- Docker Engine 和 Docker Compose v2 或更新版本；
- 可访问的现有 MySQL；
- 能路由到摄像机网段；
- 未被占用的 `6633`、`8554`、`11935`、`12000`、`16662-16663`、`16671`、`18080`、`19001-19003` 和 `32000-32999/udp`。

媒体相关容器使用 host 网络。不要在一台端口已被旧 systemd 服务占用的主机上直接启动；应先确认冲突，但不要未经授权停止旧服务。

## 配置环境

在仓库根目录执行：

```bash
cp .env.example .env
chmod 600 .env
```

至少修改：

```text
PUBLIC_HOST=<服务器可路由的局域网IP或域名>
PUBLIC_BASE_URL=http://<服务器地址>:8080
MYSQL_HOST=<MySQL地址>
MYSQL_USER=<业务账号>
MYSQL_PASSWORD=<真实密码>
AUTH_SIGNING_KEY=<长随机字符串>
```

生产部署不要保留 `127.0.0.1`、`change-this-*` 示例值。

第一版连接已有 MySQL，不创建 MySQL 容器。数据库必须已经包含 WebMims 使用的表和数据。

## 校验配置

不启动容器的静态校验：

```bash
docker compose config --quiet
```

检查构建定义：

```bash
docker compose build webmims-api web-gateway live-controller vms vdm nmm
docker compose build zlm
```

ZLM 构建会访问其官方源码仓库并 checkout `live-server1/VERSION` 中锁定的提交。离线服务器应提前在 CI 构建镜像并导入，不要改用浮动分支。

## 分层启动

先启动媒体控制链：

```bash
docker compose up -d zlm live-controller vms
docker compose ps
```

再启动主 API 和页面：

```bash
docker compose up -d webmims-api web-gateway
```

然后启动 VDM 和默认不写数据库的 NMM：

```bash
docker compose up -d vdm nmm
```

全部验证通过后，日常启动可以使用：

```bash
docker compose up -d
```

## 检查状态

```bash
docker compose ps
docker compose logs --no-color --tail=200
```

统一页面入口默认为：

```text
http://<服务器地址>:8080/
```

主要代理关系：

| 公共路径 | 目标 |
| --- | --- |
| `/webMims/*` | Gin `8092` |
| `/ws` | Gin WebSocket |
| `/vdm/*` | VDM `16662` |
| `/voice/ws` | VDM `/ws` |
| `/vdm-media/*` | VDM 历史回放 `16663` |
| `/live/*.flv` | live-controller `19001` |
| HLS | live-controller `19002` |

NMM 不公开复用 `/vdm/*`，避免与独立 VDM 路由冲突。

## 配置 VMS 数据地址

Compose 将 VMS 固定为宿主机端口 `6633`。Gin 实际从数据库设备记录读取 `vmsUrl`，因此数据库中的 VMS 节点和设备地址必须指向新服务器，例如：

```text
<服务器局域网IP>:6633
```

修改前先查询和备份实际值，不要在容器 entrypoint 中自动执行数据迁移。

## 启用 NMM 监控

默认配置：

```text
NMM_MONITOR_ENABLED=false
```

只有确认允许 NMM ping 设备并更新业务数据库后，才在受保护的 `.env` 中设置：

```text
NMM_MONITOR_ENABLED=true
NMM_MYSQL_DSN=<受限数据库账号DSN>
```

NMM 只获得 `NET_RAW`，不使用 `privileged`。

## 数据备份

业务文件保存在 Docker named volumes：

```text
webmims_data
vdm_data
vdm_logs
vms_logs
nmm_data
nmm_logs
zlm_config
zlm_www
zlm_logs
```

执行 `docker compose down` 不会删除这些卷。不要使用 `docker compose down -v`，除非明确要删除全部容器持久化数据并已经完成备份。

MySQL 不在 Compose 内，数据库备份继续由现有数据库运维流程负责。

## 单独升级服务

例如只升级 VMS：

```bash
docker compose build vms
docker compose up -d --no-deps vms
docker compose logs --no-color --tail=100 vms
```

升级 ZLM 或 live-controller 时应一起验证媒体链：

```bash
docker compose build zlm live-controller
docker compose up -d zlm live-controller vms
```

容器显示 `Up` 只表示进程存在。正式验收仍必须包含真实摄像机 RTSP、浏览器 FLV/HLS、海康对讲和历史回放。
