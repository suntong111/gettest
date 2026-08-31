# 新 Ubuntu 服务器上线、打包与配置手册

> 适用对象：第一次把本项目部署到一台**全新的 Ubuntu 24.04 x86_64 服务器**的人员。本文以当前本地项目为准：媒体服务使用 `live-server1`（ZLMediaKit），不是旧的 `live-server`。
>
> **先看结论：不要直接在新服务器运行附件中的旧 `install.sh`。** 附件会安装旧二进制到 `/cloud/biliver`，并使用旧端口；当前项目已替换为新的独立服务和 `live-server1`。本手册使用 `/opt/webmims`、`/etc/webmims`、`/var/lib/webmims`，不会覆盖旧目录。
>
> 上线前必须准备：服务器公网/LAN IP（下文称 `SERVER_IP`）、域名（如有，下文称 `SERVER_DOMAIN`）、旧服务器 MySQL 备份、摄像机可达网络、完整的海康 Linux SDK（若要使用 VDM 的海康对讲/回放）。密码、JWT 密钥、ZLMediaKit secret 不要写进聊天记录、Git 或本文档。

## 1. 这次到底部署哪些东西

一台新服务器上部署六类组件：

```mermaid
flowchart LR
    Browser[浏览器] --> Nginx[Nginx :80 或 :443]
    Nginx --> Frontend[Vue 前端文件]
    Nginx --> WebMims[WebMims API :8092]
    Nginx --> VDM[VDM :16662]
    Nginx --> LiveCompat[live-server1 兼容层 :19001-19003]
    WebMims --> VMS[VMS :6633]
    VMS --> LiveCompat
    LiveCompat --> ZLM[ZLMediaKit]
    ZLM <-->|RTSP| Camera[摄像机 / AI]
    WebMims --> MySQL[(MySQL)]
    NMM[NMM :16666，仅内网管理] --> MySQL
```

### 原版附件与本地项目的对比

| 服务 | 原始升级包配置 | 当前本地项目 | 新服务器采用的方案 |
| --- | --- | --- | --- |
| WebMims 主后端 | `8092`，包内二进制 | 根目录 Gin 项目，默认 `8092` | 使用本地源码编译出的 Linux 二进制，监听 `127.0.0.1:8092` |
| NMM | `6666` | `nmm-server`，默认 `16666` | 使用复现版 `16666`，只允许本机访问 |
| VDM | HTTP `6662`、HTTP-FLV `6663` | `vdm-server`，默认 `16662`、`16663` | 使用复现版；Nginx 仅代理 `16662` 和语音 WebSocket |
| VMS | `6633` | `vms-server/config/server.json` 为 `6633`；Windows 并行脚本会临时改为 `16634` | 空白新服务器固定使用 `6633`，仅本机访问 |
| 旧 LiveGo | API `6670`，RTMP `10000`，FLV `10001`，HLS `10002`，状态 `10003` | 已由 `live-server1` 替代 | 不部署旧 LiveGo |
| `live-server1` | 原包中不存在 | RTSP `8554`、ZLM HTTP `18080`、RTMP `11935`、兼容层 `19001-19003` | 使用当前 `live-server1` 安装脚本部署 |
| 前端 | 原包把已编译网页放在服务包的 `conf/view` | `webconfigurationproject-main` Vue 工程 | 编译 `dist`，放到 `/var/www/webmims`，由 Nginx 提供 |

原版升级包的 `shell/install.sh` 会轮换写入 `/cloud/biliver/Programs/*0/1`，再建立 `/cloud/biliver/<service>` 软链接；这与本手册的目录是两套体系，不能混搭。

## 2. 端口清单：开哪些、不要开哪些

先确定一个原则：**能让 Nginx 代转的端口不要暴露到互联网。** 云厂商安全组、防火墙和 Ubuntu 的 UFW 三处都要遵守同一张表。

| 端口/协议 | 服务 | 是否对外开放 | 允许来源 | 用途 |
| --- | --- | --- | --- |
| `22/TCP` | SSH | 是 | 仅管理员固定 IP | 远程登录服务器 |
| `80/TCP` | Nginx | 是 | 用户网络 | 首次 HTTP 验证或跳转 HTTPS |
| `443/TCP` | Nginx | 是（有域名证书时） | 用户网络 | 前端、`/webMims/`、`/vdm/`、`/voice/ws`、媒体播放 |
| `8554/TCP`、`8554/UDP` | ZLMediaKit RTSP | 视需要 | 仅摄像机、AI 服务器 IP | AI/摄像机 RTSP 拉流或推流 |
| `11935/TCP` | ZLMediaKit RTMP | 视需要 | 仅确实需要 RTMP 的设备 IP | 兼容 RTMP 输出；无需求可不开放 |
| `12000/UDP` | ZLMediaKit RTP proxy | 仅 GB28181 时 | 仅 SIP/GB28181 平台 IP | GB28181 固定 RTP 代理端口 |
| `32000-32999/UDP` | ZLMediaKit RTSP/RTP | 视 RTSP UDP 需要 | 仅摄像机、AI IP | 媒体 UDP 传输；若全部改为 TCP，可先不开放后按日志处理 |
| `8092/TCP` | WebMims API | 否 | `127.0.0.1` | Nginx 上游 |
| `16662/TCP` | VDM HTTP/WS | 否 | `127.0.0.1` | Nginx 上游 |
| `16663/TCP` | VDM HTTP-FLV | 否（本版未由前端直接使用） | `127.0.0.1` | VDM 内部播放输出 |
| `6633/TCP` | VMS | 否 | `127.0.0.1` | 主后端调用视频控制服务 |
| `16666/TCP` | NMM | 否 | `127.0.0.1` | 主备 IP 检测；其 `/vdm/*` 路径会与 VDM 冲突 |
| `16671/TCP` | live-server1 管理 | 否 | `127.0.0.1` | 兼容管理接口 |
| `18080/TCP` | ZLMediaKit HTTP/API | 否 | `127.0.0.1` | ZLM 控制 API 与内部媒体 HTTP |
| `19001/TCP` | live-server1 兼容 FLV | 否 | `127.0.0.1` | Nginx 的 `/live/*.flv` 上游 |
| `19002/TCP` | live-server1 兼容 HLS | 否 | `127.0.0.1` | Nginx 的 `/live/` 上游 |
| `19003/TCP` | live-server1 控制/状态 | 否 | `127.0.0.1` | VMS 控制上游、状态检查 |
| `3306/TCP` | MySQL | 否（同机部署） | `127.0.0.1` | 数据库；若使用独立数据库，只对白名单服务器放行 |

### 需要在云安全组和 UFW 开放的最小端口

若只有网页访问、没有 AI/摄像机跨服务器 RTSP，先开 `22`、`80`、`443` 即可。安装完后在 Ubuntu 终端执行（将 `ADMIN_IP` 换成你的办公网络固定公网 IP；没有固定 IP 时先不要启用 UFW，以免把自己锁在门外）：

```bash
sudo ufw allow from ADMIN_IP to any port 22 proto tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# 只有 AI 或摄像机需要访问 ZLM 时才添加；CAMERA_OR_AI_IP 改为实际 IP。
sudo ufw allow from CAMERA_OR_AI_IP to any port 8554 proto tcp
sudo ufw allow from CAMERA_OR_AI_IP to any port 8554 proto udp
sudo ufw allow from CAMERA_OR_AI_IP to any port 11935 proto tcp
sudo ufw allow from CAMERA_OR_AI_IP to any port 12000 proto udp
sudo ufw allow from CAMERA_OR_AI_IP to any port 32000:32999 proto udp

sudo ufw enable
sudo ufw status numbered
```

## 3. 开始前：先备份旧服务器的数据

换服务器前，**数据库和用户上传文件比程序包更重要**。在旧服务器上用有权限的账户执行；下面的 `DB_USER`、`DB_NAME`、路径都必须替换成真实值。

```bash
# 打开旧服务器终端后执行。-p 后会提示输入密码，密码不会显示在屏幕上。
mkdir -p ~/webmims-backup
mysqldump -u DB_USER -p --single-transaction --routines --triggers DB_NAME \
  > ~/webmims-backup/webmimsdb.sql
tar -czf ~/webmims-backup/webmims-files-$(date +%F).tar.gz \
  /cloud/biliver/webMims_server/photos 2>/dev/null || true
sha256sum ~/webmims-backup/*
```

如果旧系统的数据目录并非 `/cloud/biliver/webMims_server/photos`，先用 `systemctl cat WEBMIMS-Manager.service` 或 `ps -ef | grep webMims_main` 查实际目录；不要猜路径后删除或覆盖。将备份文件下载到自己电脑，再上传新服务器。确认新站可用前，不要删除旧服务器或它的备份。

## 4. 在 Windows 电脑上怎样打开命令行并打包

### 4.1 打开 PowerShell

1. 打开资源管理器，进入 `D:\Go\workspace\gin`。
2. 在文件夹空白处按住 `Shift` 并点击鼠标右键，选择“在终端中打开”；或点击地址栏，输入 `powershell` 后按回车。
3. 看到类似 `PS D:\Go\workspace\gin>` 即表示已经进入项目根目录。

先检查本机工具：

```powershell
go version
node --version
npm --version
tar --version
```

根目录和 `vms-server` 的 `go.mod` 要求 Go `1.25`；`nmm-server`、`vdm-server`、`live-server1` 要求 Go `1.22`。推荐本机使用 Go 1.25.x。前端构建推荐 Node.js 20.x LTS；若电脑没有 Node.js，请从 Node.js 官方站安装后重新打开 PowerShell。

### 4.2 在 Windows 构建可上传的 Linux 二进制和前端

在 `D:\Go\workspace\gin` 逐行执行。前四个 Go 程序中，VDM 需要海康 Linux SDK 和 CGO，不能用普通的 Windows 交叉编译代替，因此本步骤只打包已有 VDM Linux 二进制或在服务器上按第 7 节构建。

```powershell
New-Item -ItemType Directory -Force .\release\bin | Out-Null
New-Item -ItemType Directory -Force .\release\frontend | Out-Null

# 主 WebMims API：编译为 Linux amd64。
$env:CGO_ENABLED = '0'
$env:GOOS = 'linux'
$env:GOARCH = 'amd64'
go test ./...
go build -trimpath -buildvcs=false -o .\release\bin\webmims-api ./cmd/server

# VMS：同样编译为 Linux amd64。
Set-Location .\vms-server
go test ./...
go build -trimpath -buildvcs=false -o ..\release\bin\vms-server ./cmd/vms
Set-Location ..

# NMM：项目已有脚本要求的 Linux 文件名。
Set-Location .\nmm-server
go test ./...
go build -trimpath -buildvcs=false -o ..\release\bin\nmm-server-linux-amd64 .\cmd\nmm
Set-Location ..

# 前端：npm ci 必须在 package-lock.json 所在目录执行；完成后产物在 dist。
Set-Location .\webconfigurationproject-main
npm ci
npm run build
Copy-Item -Recurse -Force .\dist ..\release\frontend\dist
Set-Location ..
```

如果 `go test ./...` 因为本地已有未完成代码而失败，不要为了上线而忽略报错；先记录报错并修复。若只需要重新打包且已确认版本，可单独执行对应的 `go build`，但上线前至少应在干净环境跑过测试。

### 4.3 准备一个可上传的压缩包

这一步打的是当前源码加上 `release` 产物；不会把 `.git`、前端 `node_modules`、缓存打进去。先确认 `release\bin` 已包含 `webmims-api`、`vms-server`、`nmm-server-linux-amd64`，再执行：

```powershell
$releaseDate = Get-Date -Format 'yyyyMMdd'
$packagePath = "D:\Go\workspace\webmims-source-$releaseDate.tar.gz"
tar -czf $packagePath `
  --exclude=.git `
  --exclude=.gocache `
  --exclude=.gopath `
  --exclude=.npm-cache `
  --exclude=.cache `
  --exclude=webconfigurationproject-main/node_modules `
  --exclude=work `
  --exclude=.tmp_upgrade_inspect `
  .
Get-FileHash $packagePath -Algorithm SHA256
```

请把末尾打印出的 SHA-256 保存下来。它用于确认上传没有损坏；不要把数据库导出文件或私钥打进这个源码包。

## 5. 上传到新 Ubuntu 服务器

### 5.1 最容易理解的方式：WinSCP

1. 安装并打开 WinSCP。
2. 新建站点：文件协议选 `SFTP`，主机名填 `SERVER_IP`，端口 `22`，用户名填服务器管理员账号（常见为 `deploy` 或云厂商给出的账号）。
3. 首次连接时核对主机指纹后接受。
4. 把 `webmims-source-YYYYMMDD.tar.gz` 和第 3 节生成的数据库/文件备份上传到远端的 `/home/deploy/`。

### 5.2 命令行方式：scp

在 Windows PowerShell 项目目录执行。把方括号中的内容换成真实值；方括号本身不要保留。

```powershell
scp D:\Go\workspace\webmims-source-YYYYMMDD.tar.gz deploy@SERVER_IP:/home/deploy/
scp C:\path\to\webmimsdb.sql deploy@SERVER_IP:/home/deploy/
scp C:\path\to\webmims-files-YYYY-MM-DD.tar.gz deploy@SERVER_IP:/home/deploy/
```

首次会问 `Are you sure you want to continue connecting`，确认 IP 正确后输入 `yes`。然后输入服务器密码（输入时没有星号是正常的）。

## 6. 第一次登录 Ubuntu 与安装基础软件

### 6.1 如何登录并进入管理员模式

在 Windows PowerShell 执行：

```powershell
ssh deploy@SERVER_IP
```

登录成功后，提示符通常类似 `deploy@server:~$`。以下所有 Ubuntu 命令都在这个窗口执行。`sudo` 会要求输入当前账号的密码；密码输入不显示字符是正常的。

先创建目录、解压上传包并安装基础工具：

```bash
sudo apt update
sudo apt install -y \
  ca-certificates curl git tar unzip \
  build-essential cmake pkg-config libssl-dev \
  golang-go ffmpeg nginx mysql-server nano rsync ufw

sudo install -d -m 0755 /srv/webmims/packages /srv/webmims/releases /opt/webmims /etc/webmims
sudo mv /home/deploy/webmims-source-YYYYMMDD.tar.gz /srv/webmims/packages/
cd /srv/webmims/packages
sha256sum webmims-source-YYYYMMDD.tar.gz

# 将此处结果和 Windows 第 4.3 节记录的 SHA-256 比较，必须完全一致。
sudo tar -xzf webmims-source-YYYYMMDD.tar.gz -C /srv/webmims/releases
sudo find /srv/webmims/releases -maxdepth 2 -name go.mod -print
```

解压后若多出一层 `gin` 目录，以下将 `PROJECT_DIR` 改为实际目录。用下列命令找到它：

```bash
find /srv/webmims/releases -path '*/live-server1/deploy/install-ubuntu.sh' -print
```

假设找到的项目目录是 `/srv/webmims/releases/gin`，后文都使用：

```bash
export PROJECT_DIR=/srv/webmims/releases/gin
cd "$PROJECT_DIR"
```

## 7. 部署各个后端服务

### 7.1 安装 live-server1（必须先做）

`live-server1` 会下载锁定提交的 ZLMediaKit 源码、编译媒体内核、创建低权限账户和两个 systemd 服务。它需要网络能访问 GitHub；如果新服务器完全离线，先让网络管理员提供可访问的 Git 镜像或在有网环境完成构建后再迁移 `/opt/webmims/live-server1`。

先把公共媒体地址改为新服务器实际地址。若有域名，填域名；仅局域网使用时填服务器的 LAN IP。不要保留 `auto`，这样日后更容易确认媒体返回地址。

```bash
cd "$PROJECT_DIR/live-server1"
nano config/runtime.env
```

在 Nano 中把最后一行改为，例如：

```text
ZLM_PUBLIC_HOST=SERVER_IP
```

按 `Ctrl+O`，回车保存；按 `Ctrl+X` 退出。然后执行安装：

```bash
sudo bash deploy/install-ubuntu.sh
sudo bash scripts/smoke.sh
sudo systemctl status webmims-live-server1-zlm.service --no-pager
sudo systemctl status webmims-live-server1.service --no-pager
```

安装后的关键位置：

| 内容 | 位置 |
| --- | --- |
| ZLMediaKit 可执行文件 | `/opt/webmims/live-server1/bin/MediaServer` |
| 兼容控制层 | `/opt/webmims/live-server1/bin/live_main` |
| ZLM 配置与 secret | `/etc/webmims/live-server1/config.ini`、`api.secret` |
| 兼容层配置 | `/etc/webmims/live-server1/server.conf` |
| HLS、截图等数据 | `/var/lib/webmims/live-server1/www` |
| 服务名 | `webmims-live-server1-zlm.service`、`webmims-live-server1.service` |

不要把 `/etc/webmims/live-server1/api.secret` 发给任何人。服务日志查看命令：

```bash
sudo journalctl -u webmims-live-server1-zlm.service -u webmims-live-server1.service -n 200 --no-pager
```

### 7.2 部署 VDM（语音对讲和海康历史录像）

VDM 的海康功能依赖**完整的 Linux HCNetSDK**。当前项目只含头文件/接入代码，并不保证包含厂商的动态库；没有完整 SDK 时，`talk`、广播、回放不能上线。请从设备厂商或已有可用服务器取得同版本 Linux SDK，保持其目录完整（含 `libhcnetsdk.so`、`HCNetSDKCom/` 等）。

若 Windows 已有已验证的 `vdm-server/bin/vdm-server-linux-amd64` 和完整 SDK，直接复制它们；若没有，则在 Ubuntu 上构建：

```bash
cd "$PROJECT_DIR/vdm-server"

# 替换为你上传的完整 SDK 目录；目录中必须存在 libhcnetsdk.so 或 “库文件/libhcnetsdk.so”。
export HIKVISION_SDK_SOURCE=/srv/webmims/packages/HCNetSDK-Linux
bash scripts/build-hikvision.sh

# 安装。该脚本会复制完整 SDK 到 /opt/webmims/vdm-server-reproduced/lib/hikvision。
sudo -E bash deploy/install-parallel.sh
sudo systemctl status webmims-vdm-reproduced.service --no-pager
curl --noproxy '*' -f http://127.0.0.1:16662/vdm/voicefile
```

若构建或启动提示缺少 `.so` 文件，先执行：

```bash
ldd /opt/webmims/vdm-server-reproduced/bin/vdm-server | grep 'not found' || true
sudo journalctl -u webmims-vdm-reproduced.service -n 200 --no-pager
```

把输出交给提供 SDK 的人员处理，不能随意从不明网站下载同名动态库。

### 7.3 部署 VMS（实时视频控制）

VMS 本地默认配置的端口是 `6633`。此前 Windows/WSL 并行验证脚本使用 `16634`，那是旧环境为了避开原 VMS 的临时覆盖值；新空白 Linux 服务器应只保留一个明确端口 `6633`。

先安装二进制、配置和设备映射文件：

```bash
sudo install -d -m 0755 /opt/webmims/vms-server/{bin,config,logs}
sudo install -m 0755 "$PROJECT_DIR/release/bin/vms-server" /opt/webmims/vms-server/bin/vms-server
sudo install -m 0644 "$PROJECT_DIR/vms-server/config/server.json" /opt/webmims/vms-server/config/server.json
sudo install -m 0644 "$PROJECT_DIR/vms-server/config/devices.json" /opt/webmims/vms-server/config/devices.json
sudo nano /opt/webmims/vms-server/config/server.json
```

在 `server.json` 中确认或修改下面五项。JSON 的逗号和双引号都不能删：

```json
"serverIp": "127.0.0.1",
"serverPort": 6633,
"push": "SERVER_IP:11935",
"pull": "http://SERVER_IP",
"controlBase": "http://127.0.0.1:19003"
```

`pushLan` 与 `push` 使用相同值，`pullLan` 与 `pull` 使用相同值。若网站最终启用 HTTPS 域名，则将两个 `pull` 改为 `https://SERVER_DOMAIN`；前端页面和 `pull` 必须同为 HTTP 或同为 HTTPS，不能一个 HTTP、一个 HTTPS。

创建 systemd 服务文件：

```bash
sudo nano /etc/systemd/system/webmims-vms.service
```

粘贴以下内容，保存退出：

```ini
[Unit]
Description=WebMims VMS ZLMediaKit control service
After=network-online.target webmims-live-server1.service
Requires=webmims-live-server1.service

[Service]
Type=simple
WorkingDirectory=/opt/webmims/vms-server
Environment=VMS_CONFIG=/opt/webmims/vms-server/config/server.json
ExecStart=/opt/webmims/vms-server/bin/vms-server
Restart=on-failure
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
```

启动并验证：

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now webmims-vms.service
sudo systemctl status webmims-vms.service --no-pager
curl --noproxy '*' -f http://127.0.0.1:6633/vms/health
```

### 7.4 部署 NMM（主备 IP 检测）

NMM 不是前端语音 VDM 的替代品。它也提供 `/vdm/*` 兼容路径，因此**不在 Nginx 中公开代理它**。先以默认关闭监测的方式运行；确认数据库表、主备 IP 和写库策略后再单独开启监测。

```bash
sudo install -d -m 0755 /opt/webmims/nmm-server-reproduced/{bin,config,data,logs}
sudo install -m 0755 "$PROJECT_DIR/release/bin/nmm-server-linux-amd64" /opt/webmims/nmm-server-reproduced/bin/nmm-server
sudo install -m 0644 "$PROJECT_DIR/nmm-server/config/server.json" /opt/webmims/nmm-server-reproduced/config/server.json
sudo install -m 0644 "$PROJECT_DIR/nmm-server/deploy/nmm-reproduced.service" /etc/systemd/system/webmims-nmm-reproduced.service
sudo systemctl daemon-reload
sudo systemctl enable --now webmims-nmm-reproduced.service
curl --noproxy '*' -f http://127.0.0.1:16666/health
```

只有负责人确认需要更新 `s_mims_standby_ip` 后，才在 `/etc/systemd/system/webmims-nmm-reproduced.service.d/override.conf` 中设置 `NMM_MONITOR_ENABLED=true` 和安全保存的 `NMM_MYSQL_DSN`，然后执行 `sudo systemctl daemon-reload && sudo systemctl restart webmims-nmm-reproduced.service`。

### 7.5 恢复 MySQL 并部署主 WebMims API

本项目不包含完整生产数据库初始化脚本，不能用原始升级包里的 `server.sql` 替代你的真实业务数据库。应使用第 3 节从旧服务器导出的 `webmimsdb.sql`。

如果数据库与应用同机，`mysql-server` 已在第 6 节安装。先让数据库管理员创建数据库和最小权限账号；下面是示例，密码请改成强密码并妥善保管：

```bash
sudo mysql
```

在出现 `mysql>` 后执行：

```sql
CREATE DATABASE webmimsdb CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'webmims'@'127.0.0.1' IDENTIFIED BY 'REPLACE_WITH_A_STRONG_PASSWORD';
GRANT ALL PRIVILEGES ON webmimsdb.* TO 'webmims'@'127.0.0.1';
FLUSH PRIVILEGES;
EXIT;
```

导入旧数据（文件名按实际上传文件修改）：

```bash
mysql -u webmims -p webmimsdb < /home/deploy/webmimsdb.sql
```

安装主后端、数据目录和环境文件：

```bash
sudo install -d -m 0755 /opt/webmims/api/{bin,data,logs}
sudo install -d -m 0755 /opt/webmims/api/data/photos/{cap,screen}
sudo install -m 0755 "$PROJECT_DIR/release/bin/webmims-api" /opt/webmims/api/bin/webmims-api
sudo nano /etc/webmims/webmims-api.env
```

粘贴并按实际值替换。`AUTH_SIGNING_KEY` 需使用随机长字符串；不要使用代码中的默认值。

```text
SERVER_ADDRESS=127.0.0.1:8092
GIN_MODE=release
MYSQL_HOST=127.0.0.1
MYSQL_PORT=3306
MYSQL_USER=webmims
MYSQL_PASSWORD=REPLACE_WITH_DATABASE_PASSWORD
MYSQL_DATABASE=webmimsdb
AUTH_SIGNING_KEY=REPLACE_WITH_A_LONG_RANDOM_SECRET
VIDEO_VMS_REQUEST_TIMEOUT=15s
VIDEO_VMS_SUBJECT_SAAS=webMims
PHOTO_IMS_URLS=127.0.0.1:6622
SCREEN_CONFIG_DIR=/opt/webmims/api/data/screen-config
```

为了让上传图片、组态文件等相对路径落在固定位置，服务工作目录必须是 `/opt/webmims/api`。创建服务：

```bash
sudo nano /etc/systemd/system/webmims-api.service
```

```ini
[Unit]
Description=WebMims main API
After=network-online.target mysql.service webmims-vms.service
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/opt/webmims/api
EnvironmentFile=/etc/webmims/webmims-api.env
ExecStart=/opt/webmims/api/bin/webmims-api
Restart=on-failure
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
```

启动后端：

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now webmims-api.service
sudo systemctl status webmims-api.service --no-pager
curl --noproxy '*' -f http://127.0.0.1:8092/health
```

如果旧服务器存在上传图片、`data/screen-config` 或其他运行数据，先解压到临时目录，核对后使用 `rsync -a` 复制到 `/opt/webmims/api/data/`；不要直接覆盖整个 `/opt/webmims/api`，否则可能覆盖新二进制和环境文件。

## 8. 部署前端与 Nginx

### 8.1 前端文件放在哪里

Vue 的 `npm run build` 产物是 `webconfigurationproject-main/dist`。将它部署到 `/var/www/webmims`：

```bash
sudo install -d -m 0755 /var/www/webmims
sudo rsync -a --delete "$PROJECT_DIR/release/frontend/dist/" /var/www/webmims/
sudo find /var/www/webmims -type d -exec chmod 0755 {} \;
sudo find /var/www/webmims -type f -exec chmod 0644 {} \;
```

`--delete` 只会删除 `/var/www/webmims` 中已经不存在于新 `dist` 的旧前端文件。执行前可先用不带 `--delete` 的 `rsync -a` 预览；不要把该命令的目标写成 `/var/www` 或 `/`。

### 8.2 配置 Nginx（HTTP 首次验证版本）

先创建站点文件：

```bash
sudo nano /etc/nginx/sites-available/webmims
```

粘贴以下内容。它处理了前端、主 API、VDM、两条不同 WebSocket 和 live-server1 媒体兼容路径：

```nginx
server {
    listen 80;
    listen [::]:80;
    server_name SERVER_IP SERVER_DOMAIN;
    root /var/www/webmims;
    index index.html;
    client_max_body_size 16m;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /webMims/ {
        proxy_pass http://127.0.0.1:8092;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /vdm/ {
        proxy_pass http://127.0.0.1:16662;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # 普通业务实时消息：根 Gin 的 /ws。
    location = /ws {
        proxy_pass http://127.0.0.1:8092/ws;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_read_timeout 3600s;
    }

    # 语音对讲 PCM：VDM 的 /ws；前端生产环境会访问 /voice/ws。
    location = /voice/ws {
        proxy_pass http://127.0.0.1:16662/ws;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_read_timeout 3600s;
    }

    location ~ ^/live/.+\.flv$ {
        proxy_pass http://127.0.0.1:19001;
        proxy_http_version 1.1;
        proxy_buffering off;
        proxy_request_buffering off;
        proxy_read_timeout 1h;
    }

    location /live/ {
        proxy_pass http://127.0.0.1:19002;
        proxy_http_version 1.1;
        proxy_buffering off;
        proxy_read_timeout 1h;
    }

    location = /stat/livestat {
        proxy_pass http://127.0.0.1:19003/stat/livestat;
        proxy_buffering off;
    }
}
```

将 `SERVER_IP` 替换为真实 IP；没有域名时删掉 `SERVER_DOMAIN`，不要原样保留。启用并验证：

```bash
sudo ln -s /etc/nginx/sites-available/webmims /etc/nginx/sites-enabled/webmims
sudo rm -f /etc/nginx/sites-enabled/default
sudo nginx -t
sudo systemctl enable --now nginx
sudo systemctl reload nginx
curl -I http://127.0.0.1/
curl --noproxy '*' -f http://127.0.0.1/stat/livestat
```

### 8.3 正式 HTTPS（有域名时）

如果 `SERVER_DOMAIN` 已解析到新服务器且 `80/TCP` 已对外开放，安装证书工具并申请证书：

```bash
sudo apt install -y certbot python3-certbot-nginx
sudo certbot --nginx -d SERVER_DOMAIN
sudo certbot renew --dry-run
```

Certbot 完成后会把站点改为 HTTPS。此时编辑 `/opt/webmims/vms-server/config/server.json`，把 `pull` 和 `pullLan` 改为 `https://SERVER_DOMAIN`，然后重启 VMS：

```bash
sudo systemctl restart webmims-vms.service
```

只有内网 IP、没有可验证域名时，先保持 HTTP 完成验证；若企业已有内部 CA 证书，由网络管理员提供证书和私钥后再配 HTTPS。不要随意把自签名证书当作公网正式证书。

## 9. 首次上线检查顺序

按顺序执行。前一项失败时先修复，不要跳过后继续排查。

```bash
# 1) 所有服务是否正常。
sudo systemctl --no-pager --full status \
  webmims-live-server1-zlm.service \
  webmims-live-server1.service \
  webmims-vdm-reproduced.service \
  webmims-vms.service \
  webmims-nmm-reproduced.service \
  webmims-api.service \
  nginx.service

# 2) 应当监听的本机端口。
sudo ss -lntup | grep -E ':(8092|16662|16663|6633|16666|8554|11935|12000|16671|18080|19001|19002|19003)( |$)'

# 3) 本机健康检查。
curl --noproxy '*' -f http://127.0.0.1:8092/health
curl --noproxy '*' -f http://127.0.0.1:16666/health
curl --noproxy '*' -f http://127.0.0.1:6633/vms/health
curl --noproxy '*' -f http://127.0.0.1:16662/vdm/voicefile
curl --noproxy '*' -f http://127.0.0.1:19003/stat/livestat

# 4) 经 Nginx 的检查。
curl -I http://SERVER_IP/
curl -I http://SERVER_IP/webMims/health
curl -I http://SERVER_IP/vdm/voicefile
```

然后在浏览器打开 `http://SERVER_IP/` 或 `https://SERVER_DOMAIN/`：

1. 登录是否成功；
2. 设备列表、权限、组态页面是否有旧数据；
3. 选一台**测试摄像机**做视频点播；
4. 在浏览器开发者工具的 Network 中确认 `/webMims/video` 返回成功；
5. 确认返回的 `httpFlv`/`hls` 地址主机名是新服务器，且前端能播放；
6. 单独测试 VDM 语音对讲和历史回放；
7. 如启用 NMM 监测，先只观察日志，再确认数据库 `s_mims_standby_ip` 的状态更新符合预期。

摄像机网络验证可在新服务器执行（将 IP 改成测试摄像机地址）：

```bash
ping -c 4 CAMERA_IP
nc -vz CAMERA_IP 554
```

若 `nc` 命令不存在，安装 `sudo apt install -y netcat-openbsd`。网络不通时优先找网络管理员确认路由、防火墙和摄像机白名单，而不是修改程序端口。

## 10. 常用运行、日志、更新与回滚命令

### 查看状态和日志

```bash
sudo systemctl status webmims-api.service --no-pager
sudo journalctl -u webmims-api.service -n 200 --no-pager
sudo journalctl -u webmims-vms.service -n 200 --no-pager
sudo journalctl -u webmims-vdm-reproduced.service -n 200 --no-pager
sudo journalctl -u webmims-live-server1-zlm.service -u webmims-live-server1.service -f
sudo tail -n 100 /var/log/nginx/error.log
```

### 常规更新流程

1. 在 Windows 按第 4 节重新构建并生成一个带日期的新包。
2. 上传到 `/home/deploy/`，核对 SHA-256。
3. 解压到新的 `/srv/webmims/releases/<日期>/`，不要直接覆盖当前包。
4. 先执行测试和 `sudo nginx -t`。
5. 备份当前二进制、配置和前端：

```bash
release_tag=$(date +%F-%H%M%S)
sudo install -d -m 0755 "/srv/webmims/backup/$release_tag"
sudo cp -a /opt/webmims/api/bin/webmims-api "/srv/webmims/backup/$release_tag/"
sudo cp -a /opt/webmims/vms-server/bin/vms-server "/srv/webmims/backup/$release_tag/"
sudo cp -a /var/www/webmims "/srv/webmims/backup/$release_tag/frontend"
sudo cp -a /etc/webmims "/srv/webmims/backup/$release_tag/etc-webmims"
```

6. 复制新二进制/前端，重启受影响服务，一项项做第 9 节健康检查。

### 回滚

若新版本启动失败，停止对应服务，将 `/srv/webmims/backup/<日期>/` 中的旧文件复制回原位置，再 `sudo systemctl restart 服务名`。数据库结构变更必须先有单独 SQL 备份和回滚方案；不能把“恢复旧二进制”当作数据库回滚。

## 11. 最容易踩坑的检查表

- [ ] 新服务器是 `x86_64/amd64`；本项目当前 Linux 二进制不适用于 ARM。
- [ ] `SERVER_IP`、`SERVER_DOMAIN`、VMS 的 `push/pull` 已全部改成新服务器地址，没有残留 `127.0.0.1` 作为对外地址。
- [ ] VMS 的 `controlBase` 保持 `http://127.0.0.1:19003`；它是本机控制接口，不应改成公网地址。
- [ ] 主 WebMims 数据库中设备的 `vmsUrl` 已改为 `127.0.0.1:6633`（同机部署）；如果 VMS 分机部署，改为那台 VMS 的可达内网地址和 `6633`。
- [ ] Nginx 同时有 `/ws`（主后端）和 `/voice/ws`（VDM），没有把 NMM 代理到 `/vdm/`。
- [ ] 没把 `18080`、`19001-19003`、`16671`、`3306` 暴露到公网。
- [ ] VDM 使用了完整且已授权的海康 Linux SDK；`ldd` 不显示 `not found`。
- [ ] 完成视频、语音、历史回放、NMM（如启用）四类真实业务测试后才下线旧服务器。
- [ ] 已保存旧数据库备份、文件备份、当前版本 SHA-256、部署日期和回滚目录。

## 12. 本手册核对依据

本文由以下现有材料交叉核对后生成：5 个原始 `*_Upgrade.tar.gz` 中的 `shell/install.sh` 和 `conf/server.conf`；当前 `nmm-server`、`vdm-server`、`vms-server`、`live-server1` 的配置与安装脚本；以及 `docs/api-33-local-reproduced-services-start-stop.md`、`docs/api-42-frontend-webmims-vms-vdm-live-call-audit.md`、`docs/api-44-zlmediakit-live-server1-implementation-log.md`、`docs/api-48-original-ai-zlm-nmm-interface-and-runtime-audit.md`。

原包中的数据库 IP、账号、密码、旧公网/IP 地址均未照抄为新服务器配置。新服务器必须使用自己的数据库账号、随机密钥、证书和网络地址。
