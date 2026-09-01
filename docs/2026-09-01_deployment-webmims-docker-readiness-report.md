# WebMims Docker 部署前提与 Compose 架构审计

> 审计日期：2026-09-01  
> 审计范围：根 Gin、`webconfigurationproject-main`、`live-server1`、`vdm-server`、`vms-server`、`nmm-server`；旧 `live-server` 已确认停用，不进入镜像、Compose 或运行链路；仅分析本地仓库，不实施 Docker 改造。  
> 报告类型：通用技术架构审计，`flavor = null`。  
> 重要限制：本报告没有启动 Docker、没有修改业务代码、没有连接或导出生产数据库，也没有验证真实摄像机、海康 SDK 或实时媒体流。

## 执行摘要

结论不是“只写一个 `docker-compose.yml` 就能直接跑起来”。正确方向是：每个可独立构建的服务有自己的 `Dockerfile`，仓库根目录用一份 Compose 负责网络、依赖、持久化、健康检查和统一入口；但 `live-server1` 实际包含 ZLMediaKit 媒体内核与 Go 兼容控制层，应拆成两个容器，而不是强行塞入一个容器。

当前仓库尚不满足“在一台新机器上执行 `docker compose up -d` 即完整可用”的条件。主要阻断项是：VDM 缺少可再分发的海康 Linux SDK 动态库；仓库没有完整数据库建库与初始化脚本；VMS 的文档端口与实际配置不一致；NMM 与 VDM 公开相同的 `/vdm/*` 路径，统一入口无法同时无歧义转发；媒体服务还需要大量 TCP/UDP 端口和可路由的对外地址。

因此建议分两阶段：第一阶段使用外部现有 MySQL、真实 SDK 挂载目录和明确的宿主机 IP，完成单机 Linux Compose；第二阶段补齐数据库迁移、密钥管理、镜像发布和硬件联调后，才定义为“可复制的一键部署”。

## 审核结论

### 可以确认的事实

| 项目 | 已核实事实 | 部署含义 |
| --- | --- | --- |
| 根 Gin | 默认监听 `:8092`，启动时必须成功连接 MySQL；组态文件和抓图写入相对目录 `data/` | 需要 MySQL 连通性及持久化卷；不能只启动一个无数据库容器 |
| Vue 前端 | 生产 API 基于当前页面同源地址；开发代理把 `/webMims` 指向 Gin、`/vdm` 指向 VDM | 生产环境应由统一 Nginx 提供静态文件并按路径反向代理 |
| `live-server1` | 是 ZLMediaKit 方案，含 ZLM 原生服务和 Go 兼容控制层；锁定 ZLM 提交 `9f90548a67df0a9f1425a1c884186bf48eb7be21` | 推荐两个容器；构建必须固定提交，不能使用浮动 `master` |
| VMS | 当前代码只允许 `zlmediakit` 后端，并调用 `live-server1` 控制面 | VMS 必须依赖 ZLM 和兼容控制层就绪，不能独立工作 |
| VDM | 无 `hikvision` 构建标签时会使用桩实现；真实海康能力要求 Linux、CGO、完整 HCNetSDK 动态库和 FFmpeg | 普通 Go 镜像只能“启动 API”，不能等价于真实硬件可用 |
| NMM | 默认监听 `16666`；监控默认关闭；开启后会 ping 主备 IP 并更新 MySQL | 若启用监控，容器需要 ICMP 能力、数据库权限和明确的写数据授权 |
| NMM/VDM | 两者都注册 `/vdm/voicefile`、`/vdm/playvoice`、`/vdm/playback` 等路径 | 同一个域名的 `/vdm/*` 只能选择一个上游，不能靠 Compose 自动解决冲突 |
| Docker 环境 | Docker CLI `29.2.1` 和 Compose `5.1.0` 已安装，但审计时 Docker Engine 未运行 | 当前机器尚不能执行镜像构建或 Compose 运行验证 |

### 需要纠正的前提

1. **“每个目录对应一个容器”不完全成立。** `live-server1` 是两个运行进程：ZLMediaKit 和 Go 控制层。一个容器运行多个长期进程会引入进程监管、日志和健康检查问题，拆成两个服务更合理。
2. **“Compose 能解决所有部署问题”不成立。** Compose 只负责编排，不能补出缺失的专有 SDK、数据库结构、真实设备路由、证书和生产密钥。
3. **“VDM 镜像能从当前仓库独立构建出完整硬件版”不成立。** 仓库当前只看到 HCNetSDK 头文件，没有真实构建所需的完整 Linux 动态库集合。
4. **“NMM 和 VDM 都放进 Compose 后即可共用 `/vdm`”不成立。** 两个服务接口重名且语义不同，必须选择公网入口归属；另一个服务只能使用独立域名、独立端口或仅作为内部监控进程。
5. **“现有数据库可由 Compose 自动创建”没有证据。** `deploy/sql` 只有局部硬件扩展 SQL，没有完整 `webmimsdb` schema、基础数据、版本迁移和回滚链。
6. **“服务端口已经统一”不成立。** `vms-server/config/server.json` 当前是 `6633`，README 和启动脚本使用 `16634`；同时 `ai-server` 默认也使用 `16634`。即使本次不部署 AI，也必须先确定 VMS 的正式端口并同步数据库中的 VMS 地址。

## 推荐的部署结构

推荐使用一份根 Compose 作为单机部署入口，同时保留每个项目自己的镜像构建定义。Compose 不是 Dockerfile 的替代品，两者职责不同：

- `Dockerfile`：如何构建一个服务镜像；
- `compose.yaml`：这些镜像如何连接、挂载、启动和暴露；
- `deploy/nginx/*.conf`：浏览器入口如何按路径路由；
- `.env` 或 Docker secrets：不同环境的地址、密码、令牌和对外主机名。

旧 `live-server` 不参与任何步骤，也不作为回退容器保留。实时媒体链固定为 `vms-server -> live-server1 controller -> ZLMediaKit`。

建议服务拓扑：

```mermaid
flowchart LR
    Browser[浏览器] --> Gateway[web-gateway<br/>Vue + Nginx]
    Gateway -->|/webMims 与 /ws| Gin[webmims-api<br/>Gin]
    Gateway -->|/vdm 与对讲 WS| VDM[vdm-server]
    Gateway -->|/live 媒体播放| MediaGateway[media gateway]
    Gin --> MySQL[(外部或受管 MySQL)]
    Gin -->|数据库设备的 VMS URL| VMS[vms-server]
    VMS --> Controller[live-server1-controller]
    Controller --> ZLM[ZLMediaKit]
    ZLM --> Cameras[摄像机 / AI 媒体链路]
    VDM --> Cameras
    NMM[nmm-server<br/>默认仅内部] --> MySQL
    MediaGateway --> Controller
    MediaGateway --> ZLM
```

### 建议的服务清单

| Compose 服务 | 构建来源 | 是否对宿主机公开 | 持久化/外部依赖 |
| --- | --- | --- | --- |
| `web-gateway` | Vue 多阶段构建 + Nginx | 是，建议统一 `8080` 或正式 80/443 | TLS 证书；无业务数据 |
| `webmims-api` | 根目录 `cmd/server` | 原则上否，仅网关访问；调试可开 `8092` | MySQL、`data/screen-config`、`data/photos` |
| `zlm` | 锁定提交的 ZLMediaKit | RTSP/RTMP/RTP 与媒体 HTTP 端口按需公开 | 配置、证书、HLS/Web 数据、UDP 端口范围 |
| `live-controller` | `live-server1/cmd/live-main` | 通常只让 VMS 和媒体网关访问 | ZLM API secret、媒体存储共享或 ZLM API |
| `vms` | `vms-server/cmd/vms` | 通常只让 Gin/AI 访问 | `config/devices.json` 或改为只读配置卷；依赖 live-controller |
| `vdm` | `vdm-server/cmd/vdm`，真实版需 CGO + SDK | API 经网关；硬件媒体端口按需公开 | HCNetSDK 只读挂载、FFmpeg、语音数据卷、摄像机网络 |
| `nmm` | `nmm-server/cmd/nmm` | 默认不公开，或独立管理端口 | 数据卷；启用监控时需要 MySQL 与 ICMP |

本次用户指定范围不含 `ai-server`，所以它不应被默认塞进第一版 Compose。但仓库事实表明它与 VMS、MySQL 有依赖，而且默认端口与 VMS 计划端口冲突；未来启用时应作为可选 Compose profile，并分配独立端口。

### 推荐的文件布局

```text
gin/
├── compose.yaml
├── .env.example
├── deploy/
│   ├── nginx/
│   │   ├── webmims.conf
│   │   └── media.conf
│   └── docker/
│       └── README.md
├── Dockerfile
├── webconfigurationproject-main/
│   ├── Dockerfile
│   └── .dockerignore
├── live-server1/
│   ├── Dockerfile.controller
│   ├── Dockerfile.zlm
│   └── .dockerignore
├── vms-server/
│   ├── Dockerfile
│   └── .dockerignore
├── vdm-server/
│   ├── Dockerfile
│   └── .dockerignore
└── nmm-server/
    ├── Dockerfile
    └── .dockerignore
```

这里的 `compose.yaml` 应放在根目录，因为跨服务关系属于整个系统；每个子项目的 Dockerfile 留在自身目录，便于单独构建和版本化。第一版不建议为每个项目再维护一份相互独立的 Compose，否则端口、网络名、密钥和依赖关系会重复且容易漂移。只有在确实需要独立交付某个服务时，再增加该服务的示例 Compose。

## 具体实施办法（待审核）

下面是建议实施的实际办法，不是已经完成的配置。目标平台按 **原生 Linux x86_64 Docker Engine** 设计；Windows Docker Desktop 只用于开发构建，不作为摄像机、SDK、RTSP/RTP 的正式运行环境。

### 容器划分

第一版 Compose 固定七个容器，不包含旧 `live-server`，也暂不包含 `ai-server` 和 MySQL：

| 顺序 | 容器 | 运行内容 | 网络模式建议 |
| --- | --- | --- | --- |
| 1 | `zlm` | 锁定提交的 ZLMediaKit `MediaServer` | 生产硬件环境使用 `host` |
| 2 | `live-controller` | `live-server1/cmd/live-main` | 生产硬件环境使用 `host` |
| 3 | `vms` | `vms-server/cmd/vms` | 生产硬件环境使用 `host` |
| 4 | `vdm` | `vdm-server/cmd/vdm` 硬件构建 | 生产硬件环境使用 `host` |
| 5 | `nmm` | `nmm-server/cmd/nmm` | `bridge`；需要 ICMP 时增加最小能力 |
| 6 | `webmims-api` | 根 `cmd/server` | `bridge` |
| 7 | `web-gateway` | Vue 静态文件 + Nginx | `bridge`，唯一常规 Web 入口 |

媒体和硬件服务使用 host 网络，是因为 ZLM、VDM 和 VMS 涉及摄像机局域网、RTSP/RTMP、海康 SDK 和大范围 RTP/UDP 端口。它能避免映射 `32000-32999/udp`、摄像机回连地址和 NAT 后媒体地址错误。代价是这些端口直接占用宿主机，因此必须用防火墙限制管理端口。

如果目标环境确认没有 GB28181、没有设备回连且只使用普通 RTSP，可以在第二版评估全 bridge；第一版不建议用未验证的 NAT 方案承担媒体链路。

### 镜像构建办法

| Dockerfile | 构建方式 | 运行镜像 | 特殊要求 |
| --- | --- | --- | --- |
| 根 `Dockerfile` | `golang:1.25` 多阶段构建 `./cmd/server` | distroless 或精简 Debian | 工作目录固定 `/app`；挂载 `/app/data` |
| `webconfigurationproject-main/Dockerfile` | Node 多阶段执行 `npm ci` 和 Vue build | Nginx | 不把 `node_modules` 带入镜像 |
| `live-server1/Dockerfile.zlm` | 拉取并 checkout `VERSION` 固定提交，关闭 FFmpeg 后编译 | 精简 Debian/Ubuntu | 在线构建需访问源码仓库；离线部署改用内部预构建镜像 |
| `live-server1/Dockerfile.controller` | 构建 `./cmd/live-main` | distroless 或精简 Debian | 只读挂载 ZLM API secret 和配置 |
| `vms-server/Dockerfile` | 构建 `./cmd/vms` | distroless 或精简 Debian | 配置路径、媒体控制地址由环境变量覆盖 |
| `vdm-server/Dockerfile` | Linux + CGO + `-tags hikvision` 构建 | 与 HCNetSDK ABI 兼容的 Debian/Ubuntu | 需要私有 SDK 构建来源、完整运行库和 FFmpeg |
| `nmm-server/Dockerfile` | `CGO_ENABLED=0` 构建 `./cmd/nmm` | distroless/static | 默认关闭监控；ping 只增加 `NET_RAW`，不用 privileged |

每个构建目录都要有 `.dockerignore`。根上下文至少排除 `.git`、`work`、`backups`、日志、Windows 可执行文件、缓存、前端 `node_modules/dist` 和旧 `live-server`，防止审计归档、真实数据或无关二进制进入 Docker 构建上下文。

VDM 不能只靠运行时挂载 SDK 完成构建，因为 CGO 链接阶段已经需要动态库。可选做法按优先级是：

1. 在私有仓库维护经许可证批准的 `hikvision-sdk-builder:<sdk-version>`；
2. 使用 BuildKit named build context，从部署机受控目录提供 SDK，目录不进入 Git；
3. 在可信 CI 外部构建 VDM 二进制，Dockerfile 只制作运行镜像，运行时再只读挂载 SDK 动态库。

不建议把 SDK 复制到公共仓库或公开镜像。

### Compose 的职责

根 `compose.yaml` 只负责：

- 构建或引用七个镜像；
- 注入配置文件和 secret；
- 声明持久化卷；
- 声明 host/bridge 网络；
- 配置 healthcheck 和依赖条件；
- 暴露网关及必要媒体端口；
- 不执行临时 SQL，不在容器启动命令中修改业务表。

第一版不把 MySQL 放入 Compose。Gin、NMM 连接目标环境已有 MySQL：

```text
MYSQL_HOST=<mysql-dns-or-ip>
MYSQL_PORT=3306
MYSQL_USER=<runtime-secret-user>
MYSQL_PASSWORD=<docker-secret-or-protected-env>
MYSQL_DATABASE=webmimsdb
```

当前没有完整 schema 和可审计迁移链，强行加入空 MySQL 容器只会得到“容器正常、业务失败”的假一键部署。

### 统一端口和地址

建议正式统一如下：

| 服务 | 监听端口 | 是否公开 | 用途 |
| --- | --- | --- | --- |
| Web Gateway | `80/443`，测试可映射 `8080` | 是 | 页面、API、WebSocket、FLV/HLS |
| Gin | `8092` | 否 | `/webMims/*`、业务 `/ws` |
| VDM | `16662`、媒体 `16663` | 经网关 | `/vdm/*`、对讲 `/ws`、历史 FLV |
| VMS | **`6633`** | 否 | `/vms/*` 控制 API |
| live-controller | `16671`、`19001-19003` | 仅网关/VMS访问 | 管理、FLV、HLS、控制 |
| ZLM | `8554`、`18080`、`11935`、`12000`、`32000-32999/udp` | 按设备/AI需要 | RTSP、API、RTMP、RTP |
| NMM | `16666` | 默认否 | 内部 API 与主备 IP 监控 |

建议 VMS 使用 `6633`，因为它与当前实际 `config/server.json` 一致，也避免未来 `ai-server:16634` 冲突。代价是必须把数据库 `s_mims_vms_node.vmsUrl` 和设备记录的 `vmsUrl` 迁移为宿主机可达地址，例如 `<server-lan-ip>:6633`。VMS 使用 host 网络时，Gin bridge 容器应访问宿主机 LAN IP 或 `host-gateway`，不能用 Compose 服务名。

ZLM 返回给摄像机、浏览器或 AI 的地址必须使用真实服务器 LAN IP/域名，不能返回 `127.0.0.1`、Compose 服务名或容器 IP。建议部署变量明确区分公开地址：

```text
PUBLIC_HOST=<server-lan-ip-or-dns>
PUBLIC_SCHEME=https
VMS_PORT=6633
ZLM_RTSP_PORT=8554
ZLM_RTMP_PORT=11935
```

### Nginx 统一入口

生产 Vue 已使用同源 HTTP 和 WebSocket，不需要为 Docker 修改前端 URL。网关按以下规则转发：

| 公共路径 | 上游 | 说明 |
| --- | --- | --- |
| `/` | Vue 静态文件 | SPA 回退到 `index.html` |
| `/webMims/*` | Gin `:8092` | 登录、业务接口、图片 |
| `/ws` | Gin `:8092/ws` | 告警与设备状态 WebSocket |
| `/vdm/*` | VDM `:16662` | VDM 是唯一公开 `/vdm` 实现 |
| `/voice/ws` | VDM `:16662/ws` | 对讲 WebSocket，Nginx 重写路径并转发 Upgrade 头 |
| `/live/*.flv` | live-controller `:19001` | HTTP-FLV |
| `/live/*.m3u8` 和 HLS 分片 | live-controller `:19002` | HLS |
| 历史回放媒体路径 | VDM `:16663` | 按 VDM 实际返回路径配置 |

NMM 不挂到 `/vdm/*`。如果必须访问 NMM 的复现 API，只开放独立运维端口或独立域名，不用路径猜测两个服务的语义。

根 Gin 本身也注册了部分 `/vdm/voicefile` 路由，但统一网关会把整个 `/vdm/*` 交给独立 VDM。这是有意的单一归属，实施时需要验证系统设置页与独立 VDM 返回格式完全兼容。

### 配置、卷和密钥

| 容器 | 只读配置/secret | 可写卷 |
| --- | --- | --- |
| `webmims-api` | JWT secret、MySQL 凭据 | `webmims_data:/app/data` |
| `zlm` | `config.ini`、TLS 文件、API secret | `zlm_www`、`zlm_logs` |
| `live-controller` | `server.conf`、同一份 ZLM API secret | 日志卷（如保留文件日志） |
| `vms` | `server.json`、`devices.json` | `vms_logs` |
| `vdm` | `server.json`、SDK 动态库目录 | `vdm_voice`、`vdm_logs` |
| `nmm` | `server.json`、MySQL secret | `nmm_data`、`nmm_logs` |

host 网络内的 ZLM、controller、VMS、VDM 可以通过宿主回环互访；bridge 网络中的 Gin/NMM 访问宿主服务必须使用宿主 LAN IP 或 `host-gateway`，不能使用容器自己的 `127.0.0.1`。

数据库密码、JWT 签名、ZLM API secret 和 SDK 材料不写进 Dockerfile、镜像层或 `.env.example`。示例文件只列变量名，真实值由部署机权限控制。

### 健康检查和启动门禁

建议门禁如下：

1. `zlm`：调用带 secret 的 `getServerConfig`；
2. `live-controller`：调用 `/stat/livestat`；
3. `vms`：暂用 `/vms/debug/test`，后续补独立 `/health`；
4. `webmims-api`：调用 `/health`，主进程启动时还会验证 MySQL；
5. `nmm`：调用 `/health`；
6. `vdm`：当前没有 `/health`，实施时补只读探针，检查 HTTP、语音存储目录和 SDK 初始化状态；
7. `web-gateway`：请求 `/` 和代理后的 Gin 健康接口。

`depends_on.condition: service_healthy` 只能依赖真实探针，不能用固定 `sleep` 或“容器进程存在”代替服务可用。

### 分层启动和验收

实施后按层验证，任何一层失败就不进入下一层：

```bash
# 只构建
docker compose build

# 媒体控制链
docker compose up -d zlm live-controller vms

# API 与网页
docker compose up -d webmims-api web-gateway

# 硬件 VDM
docker compose up -d vdm

# 默认关闭监控的 NMM
docker compose up -d nmm

# 检查健康和日志
docker compose ps
docker compose logs --no-color --tail=200
```

验收至少包括：登录和组态读取、Gin 到 VMS、VMS 到 ZLM、一条真实摄像机 RTSP、浏览器 FLV/HLS、VDM 真实对讲与历史回放、容器重建后组态和语音文件仍存在、NMM 关闭监控时不写数据库。全部通过后，最终入口才简化为 `docker compose up -d`。

## 上线前必须解决的问题

### 阻断级问题

| 编号 | 问题 | 为什么阻断“一键部署” | 建议决策 |
| --- | --- | --- | --- |
| B-01 | 缺少完整数据库 schema/迁移 | 新环境无法创建可运行的 `webmimsdb` | 第一阶段明确使用现有外部 MySQL；另行生成脱敏 schema 与迁移链 |
| B-02 | VDM 专有 SDK 动态库不在仓库 | 镜像无法构建真实海康驱动 | 确认许可证是否允许打入私有镜像；否则部署时只读挂载宿主机 SDK |
| B-03 | VMS 正式端口不一致 | Gin 数据库中的 `vmsUrl` 可能指向错误端口 | 选定一个正式内部端口，并迁移 `s_mims_vms_node` 与设备表中的 VMS 地址 |
| B-04 | NMM 与 VDM 路由冲突 | 网关无法把同一路径同时转发给两个服务 | `/vdm/*` 归 VDM；NMM 默认仅运行监控或使用独立域名/端口 |
| B-05 | 两类 WebSocket 需要不同的同源代理路径 | 生产代码分别使用 `/ws` 和 `/voice/ws`，若 Nginx 都转给 Gin 或都转给 VDM，其中一类会失败 | `/ws` 转 Gin；`/voice/ws` 重写并转到 VDM `/ws` |
| B-06 | ZLM 需要可路由的公网/局域网地址及 UDP 范围 | 容器返回 `127.0.0.1` 或容器 IP 时，摄像机、AI、浏览器无法访问 | 部署时显式配置宿主机可路由 IP；评估 Linux `host` 网络或明确端口映射 |

### 高风险但可分阶段处理的问题

- 根 Gin 的 JWT 默认签名值写在代码默认配置中；生产必须通过密钥注入覆盖。
- NMM 配置文件中存在数据库凭据，不应进入镜像层或提交到可分发产物；需移出配置并轮换已暴露凭据。
- `live-server1` 的 ZLM API secret 必须作为运行时 secret 共享给控制层，不能在镜像构建阶段写死。
- 当前媒体 Nginx 示例包含本地证书；是否可用于正式域名没有证据，应由正式证书替换。
- 根 Gin、VDM、NMM、ZLM 都写本地文件或日志；未挂卷时容器重建会丢失数据。
- Gin 和 VDM 需要访问真实摄像机局域网。Docker bridge 是否能路由到摄像机网段必须在目标 Linux 主机上验证，不能根据 Windows/WSL 结果推断。
- NMM 开启监控后会修改业务库的主备 IP 活跃状态；不能仅因容器启动就默认开启。
- VMS README 声称存在 `/vms/health`，但当前路由代码未注册该路径。Compose 健康检查不能照抄 README，应新增真实探针或使用已存在且语义合适的接口。

## Compose 设计约束

### 网络

至少区分两个逻辑网络：

- `app-net`：网关、Gin、VMS、VDM、NMM、live-controller 之间的 HTTP 控制流量；
- `media-net`：ZLM、live-controller、VMS 之间的媒体控制与媒体数据。

摄像机侧网络是特殊条件。对 RTSP、海康 SDK、GB28181/RTP 和大范围 UDP 端口，Linux `network_mode: host` 可能比 bridge 映射更可靠，但它会降低端口隔离能力，而且不能与普通 `ports` 语义混用。应在目标服务器网络条件明确后选择，不能在未测试时武断决定。

### 服务发现

容器内部不能继续用 `127.0.0.1` 表示另一个服务，应使用 Compose 服务名，例如：

```text
http://live-controller:19003
mysql:3306
http://vms:16634
```

对浏览器、摄像机和外部 AI 返回的媒体 URL 则不能使用 Compose 服务名，必须使用客户端能路由到的宿主机域名或 IP。这是“内部地址”和“公开地址”两套配置，不能混为一个变量。

### 启动顺序与健康检查

`depends_on` 只能表达启动依赖，不能自动证明服务真正可用。建议依赖顺序是：

1. MySQL 可连接且 schema 已存在；
2. ZLM API 可用；
3. live-controller 能读取 secret 并访问 ZLM；
4. VMS 能访问 live-controller；
5. Gin、VDM、NMM 启动；
6. 网关对外提供页面。

每个依赖都应配置真实 healthcheck。没有健康接口的服务应先补一个只检查自身关键依赖的只读探针，不能用“进程存在”代替“服务可用”。

### 数据与密钥

建议卷至少覆盖：

```text
webmims-api: /app/data/screen-config, /app/data/photos
vdm:         /app/data/voice, /app/logs
nmm:         /app/data, /app/logs
vms:         /app/logs, /app/config/devices.json（只读或受控写入）
zlm:         /var/lib/webmims/live-server1/www, /app/log
```

数据库密码、JWT 签名密钥、AI/媒体 API secret 和 SDK 授权材料不得写入 Dockerfile、Compose 明文默认值或镜像层。`.env.example` 只列变量名和说明，不放真实值。

## 建议的实施顺序

在你审核并确认架构后，建议按以下顺序实施，而不是一次性写完所有文件再排错：

1. 确认正式目标平台为 Linux Docker Engine，并确定宿主机局域网 IP、摄像机网段和是否允许 `host` 网络。
2. 确认数据库策略：第一版连接现有 MySQL，还是提供完整、脱敏、可重建的数据库初始化包。
3. 确认 `/vdm/*` 的唯一入口归属；本报告建议归 VDM，NMM 仅内部运行监控。
4. 确认 VMS 正式端口，并同步数据库 VMS 节点/设备地址的迁移方案。
5. 先构建和验证 `zlm + live-controller + vms`，使用真实空媒体状态和一条真实摄像机流做验收。
6. 构建 Gin 与 Vue 网关，配置同源 HTTP/WebSocket 路由，验证登录、组态文件和 VMS 调用。
7. 在许可证和动态库完整性确认后构建 VDM 硬件镜像，验证真实对讲与历史回放。
8. 最后加入 NMM；监控先保持关闭，获得数据库写入授权后再单独启用。
9. 补充镜像版本、备份恢复、升级回滚和离线安装文档后，才宣布“一键部署”完成。

## 需要审核人明确的决策

实施前需要你明确以下事实性选择：

1. 目标服务器是原生 Linux，还是 Windows Docker Desktop/WSL。媒体和硬件场景推荐原生 Linux。
2. MySQL 是沿用现有外部实例，还是必须纳入 Compose。当前证据只支持先使用外部实例。
3. `/vdm/*` 是否确认全部归 `vdm-server`；`nmm-server` 是否仅保留主备 IP 监控。
4. 正式 VMS 内部端口采用 `16634` 还是 `6633`，以及数据库中现有 `vmsUrl` 的实际值。
5. 海康 Linux SDK 的完整目录在哪里，许可证是否允许进入私有镜像；若不允许，是否接受宿主机只读挂载。
6. 浏览器与摄像机访问媒体服务时应使用哪个真实域名/IP，以及是否已有正式 TLS 证书。
7. 是否把当前未列入范围的 `ai-server` 作为可选 profile；若加入，必须避开 VMS 端口并提供独立令牌。

## Evidence → Finding → Path

### Evidence

| ID | 不可变观察 | 来源 |
| --- | --- | --- |
| E-001 | 根 Gin 默认 `:8092`，启动前主动 ping MySQL，失败即退出 | `config/config.go`、`internal/database/mysql.go`、`cmd/server/main.go` |
| E-002 | 根 Gin 把组态、截图写入 `data/` 相对路径 | `cmd/server/main.go`、`internal/screenconfig/storage.go` |
| E-003 | Vue 开发代理分别指向 Gin `8092` 与 VDM `16662`，生产 API 使用同源地址 | `webconfigurationproject-main/vue.config.js`、`src/api/request/config.ts` |
| E-004 | 生产普通 WebSocket 使用同源 `/ws`，生产对讲 WebSocket 使用同源 `/voice/ws`；固定 `8092` 和 `127.0.0.1:16662` 仅用于开发构建 | `webconfigurationproject-main/src/utils/socket.ts`、`socket-intercom.ts` |
| E-005 | `live-server1` 要求 ZLM 与 Go 控制层两个 systemd 服务，并锁定 ZLM 提交 | `live-server1/deploy/*.service`、`live-server1/VERSION` |
| E-006 | VMS 配置只接受 `zlmediakit`，控制地址默认指向 `127.0.0.1:19003` | `vms-server/internal/config/config.go`、`vms-server/config/server.json` |
| E-007 | VMS 配置文件端口为 `6633`，README/启动脚本以 `16634` 启动 | `vms-server/config/server.json`、`vms-server/README.md`、`deploy/start-with-zlmediakit.ps1` |
| E-008 | VDM 真实驱动仅在 `linux && cgo && hikvision` 构建；仓库中未发现 SDK 动态库 | `vdm-server/internal/device/hikvision_linux.go`、`third_party/hikvision/` 文件清单 |
| E-009 | NMM 与 VDM 注册重叠的 `/vdm/*` 路由 | `nmm-server/internal/server/server.go`、`vdm-server/internal/server/server.go` |
| E-010 | NMM 监控默认关闭，开启后使用 MySQL 并执行 ping | `nmm-server/config/server.json`、`internal/config/config.go`、README |
| E-011 | 仓库未发现完整数据库初始化脚本，只有局部扩展 SQL | `deploy/sql/` 文件清单 |
| E-012 | Docker CLI/Compose 存在，但审计时 Docker Engine 未运行 | 本地 `docker version`、`docker compose version` 输出 |

### Findings

| ID | 结论 | 状态 | 证据 | 置信度 |
| --- | --- | --- | --- | --- |
| F-001 | 应使用“各服务 Dockerfile + 根 Compose”，而不是只有 Compose 或多个互相独立 Compose | validated | E-001、E-003、E-005、E-006 | high |
| F-002 | `live-server1` 应拆成 ZLM 与控制层两个容器 | validated | E-005、E-006 | high |
| F-003 | 当前仓库不能独立构建出具备真实海康能力的 VDM 镜像 | validated | E-008 | high |
| F-004 | 当前无法承诺新机器上一条命令完成全系统部署 | validated | E-007、E-008、E-009、E-011 | high |
| F-005 | NMM 与 VDM 必须在公网路由层选择唯一 `/vdm/*` 归属 | validated | E-009 | high |
| F-006 | 生产前端无需修改 WebSocket URL，但网关必须分别代理 `/ws` 与 `/voice/ws` | validated | E-003、E-004 | high |
| F-007 | 媒体链路必须区分容器内部地址与外部可路由地址 | validated | E-005、E-006 | high |

### Path

#### P-001：从当前仓库到可审核的单机 Compose

- path_type: callflow
- start: 当前多目录源码和 systemd/Windows 并行启动脚本
- goal: 可在目标 Linux 主机重复部署、可健康检查、可回滚的 Compose
- steps:
  1. 确认目标网络、数据库、SDK 和路由归属 — evidence: E-008、E-009、E-011 — finding: F-003、F-005
  2. 分别定义 Gin、Vue 网关、VMS、VDM、NMM 镜像 — evidence: E-001、E-003、E-008、E-010 — finding: F-001
  3. 将 ZLM 与 live-controller 拆分并固定 ZLM 提交 — evidence: E-005、E-006 — finding: F-002
  4. 用根 Compose 连接内部服务名、卷、密钥和健康检查 — evidence: E-001、E-002、E-006 — finding: F-001、F-007
  5. 配置两条同源 WebSocket 代理与 `/vdm/*` 唯一路由 — evidence: E-003、E-004、E-009 — finding: F-005、F-006
  6. 在真实 MySQL、摄像机、SDK 和媒体流上分层验收 — evidence: E-008、E-011 — finding: F-003、F-004
- residual_risks: 海康 SDK 许可证、摄像机网络可达性、GB28181/UDP 映射、正式 TLS 和数据库迁移均需在目标环境验证。

## 文档自检

- [x] 已区分已核实事实、推断、建议和未验证项。
- [x] 已指出错误前提与逻辑跳跃，没有承诺当前仓库可直接一键部署。
- [x] 已包含 Evidence → Finding → Path 对应关系。
- [x] 未写入真实密码、令牌、证书私钥或专有 SDK。
- [x] 本轮未创建 Dockerfile、Compose 或运行时配置，等待审核后再实施。
