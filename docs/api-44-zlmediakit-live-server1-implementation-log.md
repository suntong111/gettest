# API 44：live-server1 ZLMediaKit 迁移实施记录

> 开始日期：2026-08-29  
> 状态：代码、冷启动、真实摄像机、Gin原入口和并行Nginx验收完成；AI、200路和正式切换待验收  
> 目标：以原版 `live_server_Upgrade.tar.gz` 的外部协议为兼容基线，将媒体内核替换为 ZLMediaKit；摄像机和 AI 使用原生 RTSP，VMS 不再为实时视频启动 FFmpeg；Vue 与 Gin 现有业务代码不修改。

## 1. 冻结边界

### 1.1 本次允许修改

- `live-server1/**`：ZLMediaKit 部署、原版兼容控制层、测试和文档；
- `vms-server/**`：只替换实时媒体启动/停止实现及相关配置、测试；
- `docs/**`：持续记录每一批实际修改和验证结果。

### 1.2 本次明确不修改

- `webconfigurationproject-main/**`：Vue 请求、播放器和返回字段消费逻辑全部保持；
- 根项目 `internal/**`：Gin `/webMims/video` 业务代码不改；
- `vdm-server/**`、`nmm-server/**`、数据库结构和数据；
- 正式 Nginx 配置，未完成并行验收前不切换上游；
- 当前 `live-server/**`，作为旧媒体实现和回滚基线保留。

### 1.3 冻结的接口字段

VMS 的 `POST /vms/video` 继续返回：

```json
{
  "url": "rtmp://媒体地址/live/流名",
  "httpFlv": "https://媒体地址/live/流名.flv",
  "hls": "https://媒体地址/live/流名.m3u8"
}
```

Gin 继续把 `url` 映射为前端已有的 `rtmp`，因此前端最终字段仍为 `rtmp/httpFlv/hls`。本次不得改名、删除或改变 JSON 类型。

## 2. 原版证据复核

已只读检查用户提供的两个升级包。原版 `live_main` 是 Go 1.15.13 ELF，内置 `github.com/protocol/rtmp`、`httpflv`、`hls` 和 `rtmprelay`，并非 ZLMediaKit。此次实现遵循“外部行为兼容、媒体内核替换为 ZLM”，不照搬旧私有媒体代码。

需要兼容的原版行为：

| 入口 | 原版用途 | ZLM 版处理 |
| --- | --- | --- |
| RTMP `10000` | 旧推流/播放兼容 | ZLM 协议输出兼容，AI 主链不使用 |
| HTTP-FLV `10001` | `/live/{stream}.flv` | 兼容层改写到 ZLM `.live.flv` |
| HLS `10002` | `/live/{stream}.m3u8` | 兼容层改写到 ZLM `hls.m3u8` |
| HTTP `10003` | `/stat/livestat`、Relay | 兼容层调用 ZLM REST API |
| HTTP `6670` | `/zms/debug/*` | 兼容层保留 |

## 3. 实施批次记录

### 批次 A：边界与记录初始化

实际修改：

- 新增本文档；
- 冻结允许修改目录、禁止修改目录和前端返回字段；
- 明确当前 `live-server` 不删除，迁移期间只作为行为基线和回滚实现。

验证：待后续批次统一执行工作区差异检查，确保禁止修改目录无变化。

### 批次 B：live-server1 ZLM媒体内核与原版兼容层

实际新增：

- `live-server1/go.mod`：建立独立Go模块，不引用LiveGo；
- `live-server1/cmd/live-main/main.go`：启动HTTP-FLV、HLS、10003管理和6670管理兼容监听；
- `live-server1/internal/config/config.go`：读取原版配置字段及ZLM连接配置；
- `live-server1/internal/zlm/client.go`：实现 `addStreamProxy/getMediaList/delStreamProxy` 和推流代理REST调用；
- `live-server1/internal/control/controller.go`：实现RTSP源校验、幂等、共享引用、就绪等待及停止清理；
- `live-server1/internal/compat/manage.go`：把ZLM状态转换成原版 `/stat/livestat`，保留 `/control/pull`、`/control/push`；
- `live-server1/internal/compat/media_proxy.go`：把旧 `.flv/.m3u8` 路径转换为ZLM真实路径；
- `live-server1/internal/compat/admin.go`：保留原版 `/zms/debug/*`；
- `live-server1/config/server.conf`：正式原版端口配置；
- `live-server1/config/server.parallel.conf`：不占用旧服务的并行验证配置；
- `live-server1/deploy/nginx-parallel.conf`：新增39088并行浏览器验证入口，不修改正式Nginx；
- `live-server1/deploy/webmims-live-server1-zlm.service`：单独管理ZLM媒体内核。

实际修改：

- `deploy/webmims-live-server1.service`：从直接启动MediaServer改为启动兼容层 `live_main`，并依赖ZLM服务；
- `deploy/install-ubuntu.sh`：同时编译、安装ZLM和兼容层，生成独立secret文件，安装两个systemd服务；
- `scripts/control.sh`、`scripts/smoke.sh`：同时检查两个服务及兼容接口；
- `README.md`：更正为“ZLM内核 + 原版兼容层”的真实结构。

安全处理：摄像机RTSP URL和ZLM上游错误正文不会进入业务错误；ZLM secret只从权限为0640的独立文件读取，不写入VMS配置。

### 批次 C：VMS取消实时FFmpeg并改用RTSP代理

实际新增：

- `vms-server/internal/live/zlmediakit_launcher.go`：实现现有 `Launcher/Process` 接口，通过live-server1安全JSON控制接口创建和停止RTSP代理；
- `vms-server/deploy/start-with-zlmediakit.ps1`：并行启动ZLM后端VMS，不要求FFmpeg，不覆盖正式VMS。

实际修改：

- `vms-server/internal/config/config.go`：新增 `media.backend=livego|zlmediakit`、控制地址和超时；按后端条件校验，旧配置缺省仍为livego；
- `vms-server/config/server.json`：目标后端设为zlmediakit；
- `vms-server/cmd/vms/main.go`：zlmediakit模式不创建 `CommandLauncher` 和LiveGo publisher verifier；
- `vms-server/internal/live/service.go`：仅分析接口从原生媒体会话读取AI输入/输出RTSP地址；
- `vms-server/internal/live/model.go`：增加带 `omitempty` 的AI RTSP字段，普通视频响应仍只有原有字段。

兼容保证：

- `POST/DELETE /vms/video` 路径、请求字段和状态码处理未改；
- 普通视频仍返回 `url/httpFlv/hls`；
- Gin代码未改，继续把 `url` 映射为前端 `rtmp`；
- Vue代码未改，继续消费 `rtmp/httpFlv/hls`；
- 本条已由批次I正式切换结果取代：VMS旧外部执行路径和旧媒体后端分支已删除。

### 批次 D：当前自动化验证

已通过：

- `vms-server: go test ./...`；
- `live-server1: GOTOOLCHAIN=local go test ./...`（Ubuntu Go 1.22）；
- ZLM拉流创建、视频轨就绪和删除请求测试；
- ZLM错误脱敏测试；
- 旧HTTP-FLV和HLS路径转换测试；
- VMS ZLM启动/停止及AI RTSP URL测试；
- 普通 `/vms/video` 响应不包含AI字段的回归断言。

首次Windows检查曾因当前机器默认Go工具链的GOROOT标准库不完整、默认GOCACHE无权限失败；改用Ubuntu本地Go 1.22及 `/tmp` 临时缓存后完成真实全量编译。该问题属于本机构建环境，不是源码测试失败。

首次Ubuntu安装执行到第4步时，ZLM已100%编译成功，但Go在WSL挂载工作区读取Git VCS状态失败，兼容层构建被Go拒绝；脚本当时尚未安装配置和systemd服务。已给部署构建增加 `-buildvcs=false`，只关闭无关的VCS元数据写入，随后重新执行安装。

## 4. 待实施批次

### 批次 E：Ubuntu并行安装与部署缺陷修复

实际安装位置：

- ZLM：`/opt/webmims/live-server1/bin/MediaServer`；
- 原版兼容层：`/opt/webmims/live-server1/bin/live_main`；
- ZLM配置：`/etc/webmims/live-server1/config.ini`；
- ZLM API secret：`/etc/webmims/live-server1/api.secret`，权限`0640`；
- systemd：`webmims-live-server1-zlm.service`和`webmims-live-server1.service`。

安装期间发现并修复了三个只在真实Ubuntu进程中暴露的问题：

1. 锁定版本的MediaServer把文件日志写到可执行文件旁的`log`目录。首次启动时目录不存在，logger高频重试并最终使进程退出。`install-ubuntu.sh`现在启动前创建专用用户可写的日志目录；ZLM systemd仅额外放行该精确目录，并增加30秒内最多5次的启动限流。
2. `set_ini_value`通过临时文件原子替换配置后，文件变成`root:root 0600`，非root的ZLM读不到配置，因而回退到无权绑定的RTSP 554。脚本现在完成全部替换后显式恢复`root:webmims-zlm 0640`，实际启动确认读取到8554。
3. 初始64位十六进制secret超过该ZLM版本接受长度。现在只生成32字符随机secret，并在重复安装时只复用格式有效的旧值；配置与独立secret文件保持一致。

另修复了本机设置`http_proxy=127.0.0.1:7877`导致内部请求被代理转走的问题：

- `scripts/smoke.sh`访问localhost时显式使用`--noproxy '*'`；
- `internal/zlm/client.go`的内部ZLM控制客户端禁用环境代理；
- `internal/compat/media_proxy.go`代理ZLM媒体资源时禁用环境代理。

实际验证结果：

- ZLM systemd为`active (running)`，专用非root用户运行；
- RTSP TCP 8554、RTMP TCP 11935、ZLM HTTP/API 18080、RTP 12000已监听；
- 兼容层19001/19002/19003/16671已监听；
- `getServerConfig`、`getMediaList`、`/stat/livestat`冒烟全部通过；
- 用明确不可达的本地RTSP地址实测了真实`addStreamProxy`失败路径：兼容控制层返回脱敏502，随后状态接口确认剩余publisher为0，没有遗留代理；
- ZLM启动日志明确显示RTSP 8554、RTMP 11935和HTTP 18080，没有再回退到554。

### 批次 F：Windows/WSL并行VMS联调

当前WSL使用`networkingMode=mirrored`。实测systemd服务不会让WSL在最后一个Windows客户端退出后继续存活，因此修改`vms-server/deploy/start-with-zlmediakit.ps1`：

- 隐藏启动`wsl.exe ... sleep infinity`保活进程；
- 控制面默认走`127.0.0.1:19003`，媒体公开地址仍使用WSL/LAN地址；
- 启动VMS前轮询`/stat/livestat`，控制层不可用则拒绝启动并清理保活进程；
- 保留并输出VMS PID与WSL保活PID，不占用正式VMS 16634。

实际验证：

- Windows侧可访问兼容状态接口，并能连接RTSP 8554；
- 新VMS完整编译成功，测试产物大小约15MB；
- 并行VMS已在16635启动；
- `GET /vms/debug/test`返回200；
- `/vms/status`缺少`X-Subject-Saas`仍返回401；
- 带鉴权头的空状态响应保持`{"list":[],"total":0}`。

Windows安全策略拒绝把新PE文件写回项目目录，Go编译只在最终复制到工作区时出现`Access denied`；同一源码输出到系统临时目录成功。未覆盖任何现有VMS二进制。

### 批次 G：最终代码验证与边界复核

通过项目级验证：

- `live-server1: go test ./...`；
- `live-server1: go vet ./...`；
- `live-server1: go build -buildvcs=false -trimpath ./cmd/live-main`；
- `vms-server: go test ./...`；
- `vms-server: go vet ./...`；
- `vms-server: go build -buildvcs=false -trimpath ./cmd/vms`；
- Ubuntu安装脚本完整执行成功；
- Ubuntu基础冒烟完整通过。

边界复核结果：

- 未修改`webconfigurationproject-main/**`；
- 未修改根项目`internal/**`及Gin `/webMims/video`；
- 未修改现有`live-server/**`；
- 未修改`vdm-server/**`、`nmm-server/**`和数据库；
- 此次边界复核时尚未安装`nginx-parallel.conf`；后续批次H在实流通过后新增独立39088站点，原28088/29088站点文件未编辑；
- 普通视频的前端字段仍为`rtmp/httpFlv/hls`，VMS字段仍为`url/httpFlv/hls`；
- AI专用`inputRtspUrl/outputRtspUrl`只出现在分析接口，普通视频响应回归测试确认不包含它们；
- 本条已由批次I正式切换结果取代：VMS现已固定为ZLMediaKit，不再保留旧运行分支。

### 批次 H：干净重启、真实摄像机和Gin全链路验证

按用户确认执行了完整冷启动与对接测试，步骤和结果如下：

1. 精确停止测试VMS和WSL保活进程，执行`wsl --terminate Ubuntu-24.04`后冷启动；两个live-server1服务均自动恢复为`active/running`和`enabled`，`NRestarts=0`，本次启动没有warning/error；完整冒烟再次通过。
2. 冷启动发现WSL镜像网络同时存在多个IPv4，原启动脚本错误使用`hostname -I`第一个地址，曾把媒体地址显示为`192.168.0.80`，而Windows默认路由的实际对外地址是`192.168.3.9`。
3. 新增`live-server1/scripts/set-public-host.sh`，只允许root传入合法IPv4，只原子更新RTSP/RTMP公开地址，并仅重启兼容控制层；安装脚本把它部署为`/opt/webmims/live-server1/bin/set_public_host`。
4. 修改`vms-server/deploy/start-with-zlmediakit.ps1`，优先使用Windows默认IPv4路由地址，启动VMS前调用上述脚本同步公开地址；找不到默认路由时才回退到WSL地址列表。
5. 通过现有Gin登录和设备接口在内存中取得数据库真实设备参数，密码没有输出或写文件。海康`192.168.100.120`经并行VMS和ZLM成功拉流；VMS返回原有`url/httpFlv/hls`三个字段。
6. 实流状态存在publisher，`clients=1`、当时`videoSpeed=64835`；兼容HLS返回200、有效`#EXTM3U`和媒体分片；兼容HTTP-FLV在5秒内收到383657字节，HTTP状态200。
7. 安装独立`/etc/nginx/sites-available/webmims-zlm-parallel.conf`并启用39088。首次实测发现通用`location ^~ /live/`屏蔽FLV正则，导致FLV被转到HLS端口并返回404；项目配置改为普通`location /live/`，`nginx -t`通过后重载。
8. 39088修复后HLS返回200，HTTP-FLV在5秒内收到361770字节且HTTP状态200；没有编辑原28088/29088站点。
9. 确认旧16634会话为0后，临时停止`vms-reproduced-next.exe`，让ZLM版VMS监听16634；现有Gin和数据库完全不改，原`POST /webMims/video`真实返回`rtmp/httpFlv/hls`并对应可读媒体。
10. 测试完成后`DELETE /vms/video`返回200，并清理由前一轮强制结束测试VMS遗留的一次引用；最终VMS会话0、ZLM publisher 0。
11. 临时ZLM版16634停止后，已恢复原`vms-reproduced-next.exe`，恢复PID为34708、会话0；16635不再监听。此次没有把系统临时目录中的测试EXE冒充正式部署。

本批次实际修改文件：

- 新增`live-server1/scripts/set-public-host.sh`；
- 修改`live-server1/deploy/install-ubuntu.sh`，安装地址同步脚本；
- 修改`vms-server/deploy/start-with-zlmediakit.ps1`，选择默认路由地址并在VMS前同步；
- 修改`live-server1/deploy/nginx-parallel.conf`，修复FLV与HLS的Nginx匹配优先级；
- 更新本文档。

## 5. 尚未冒充完成的现场验收项

真实摄像机、Gin原入口、HLS和HTTP-FLV已经通过。以下事项仍未完成：

1. AI业务程序尚未接入；本次已用临时`ai-validation-173-2`完成ZLM RTSP拉取、回推、再次拉取和清理闭环；
2. 用可控RTSP源做200路阶梯压测，记录CPU、内存、文件描述符、带宽、首帧和失败率；
3. 控制层异常崩溃后的ZLM孤儿代理自动恢复/对账尚未实现，正式200路投产前建议补充；
4. VDM历史录像仍维持原方案；它不属于本次实时VMS切换范围。

## 6. 当前运行状态与回滚

- 本地Ubuntu并行ZLM和兼容层已安装为systemd服务；
- 独立39088 Nginx站点已安装并通过实流验证；原28088/29088站点文件未改；
- 本节旧状态已由下方批次I取代；当前正式16634、Ubuntu服务和现场验收状态以批次I为准。

### 批次 I：正式切换、重启与 173-2 页面验收

本批次按用户确认执行正式切换，不再保留VMS双后端运行分支。Vue、根Gin、数据库、VDM和原`live-server/**`源码均未修改。

#### I.1 VMS旧运行路径清理

修改内容：

1. `vms-server/internal/config/config.go`
   - `codec`配置改为只保存设备源的`source`配置；
   - 删除二进制路径、启动观察时间、publisher等待时间和旧状态地址；
   - 删除旧媒体后端环境变量与校验分支，`media.backend`只允许`zlmediakit`。
2. `vms-server/cmd/vms/main.go`
   - 删除后端分支装配；启动时只创建`ZLMediaKitLauncher`。
3. 删除`vms-server/internal/live/runner.go`
   - 一并删除外部命令启动、参数拼装、子进程管理和旧publisher轮询。
4. 新增`vms-server/internal/live/launcher.go`
   - 只保留媒体会话需要的`StartSpec/Process/Launcher`抽象，不包含外部命令。
5. `vms-server/internal/live/service.go`
   - 删除publisher verifier和旧输出地址参数；
   - 会话启动、停止和日志全部改为ZLM拉流代理语义；
   - 普通响应仍保持`url/httpFlv/hls`，分析响应仍按需增加两个RTSP字段。
6. `handler.go`、`model.go`、`resolver.go`和测试同步使用媒体会话语义；为兼容既有调用方，公开错误code名称未改。
7. `vms-server/config/server.json`改为11935、39088、19003以及`source`结构。
8. 删除`vms-server/deploy/start-with-reproduced-live.ps1`；正式`start-with-zlmediakit.ps1`默认端口改为16634，并修复旧PowerShell宿主中`PSScriptRoot`为空的问题。
9. 重写`vms-server/README.md`为ZLM单一路径说明。
10. 构建正式`vms-server/vms-zlmediakit.exe`。3个未运行的旧可执行文件已可恢复地移到`backups/vms-pre-zlmediakit/`；`vms-server`目录现在只保留正式ZLM版本。

验证：

- `vms-server: go test ./...`通过；
- 对`vms-server`扫描`ffmpeg|livego|VMS_CODEC_BINARY|VMS_PAAS_STAT|CommandLauncher|PublisherVerifier|OutputURL`，结果为0；
- 运行进程只有`vms-zlmediakit.exe`，没有旧VMS或旧外部转封装进程。

#### I.2 Ubuntu冷启动与镜像路由修复

正式切换前确认旧16634会话为0，精确停止PID 34708，并执行`wsl --terminate Ubuntu-24.04`冷启动。旧`webmims-live-reproduced.service`已`disable --now`；重启后状态为`disabled/inactive`。新ZLM核心、兼容层和Nginx均为`enabled/active`。

冷启动后的第一次173-2请求真实返回502。ZLM日志证明它已经向摄像机发起RTSP，但WSL把`192.168.100.120`错误选择为`192.168.0.80`源地址；Windows到554端口正常。为避免WSL网络刷新覆盖早期systemd路由：

- 新增`live-server1/scripts/repair-mirrored-routes.sh`，只根据本机全局IPv4生成对应网段的显式源地址路由，不读取或写死摄像机IP；
- `install-ubuntu.sh`把它安装为`/opt/webmims/live-server1/bin/repair_mirrored_routes`；
- `start-with-zlmediakit.ps1`在正式VMS启动前再次执行该修复。

修复后路由为`192.168.100.120 dev eth0 src 192.168.100.112`，Ubuntu到554端口成功，原`POST /webMims/video`随即返回200。

#### I.3 live-server1浏览器兼容修复

页面首次请求39088时，Nginx已返回200且持续传输，但mpegts.js报告`Failed to fetch`。完整响应头发现兼容层返回具体Origin，Nginx又追加通配Origin，形成两个`Access-Control-Allow-Origin`，浏览器按CORS规则拒绝响应。

- `live-server1/deploy/nginx-parallel.conf`在FLV和HLS代理中隐藏上游`Access-Control-Allow-Origin`及`Access-Control-Allow-Credentials`，只由39088输出一份CORS；
- `nginx -t`通过后平滑reload，复核响应仅剩`Access-Control-Allow-Origin: *`。

同时为保持原媒体层对无音轨设备的兼容能力，`internal/compat/media_proxy.go`新增首批真实FLV标签探测：AAC/AVC sequence header不算真实媒体包，根据真实音视频标签修正文件头轨道标志；`media_proxy_test.go`增加video-only及audio+video测试。本台设备的ZLM FLV实际包含AAC raw标签，因此正确保留`0x05`。

`live-server1: go test ./...`和`go vet ./...`均通过；修复后二进制已部署到`/opt/webmims/live-server1/bin/live_main`。

#### I.4 173-2端到端结果

数据库只读确认：设备名`173-2`、设备UUID`3809b4ca-6660-42e6-baeb-8a64220`、VMS地址`127.0.0.1:16634`。设备密码只在内存中传递，没有写入文档或日志。

正式结果：

- `/webMims/video`：HTTP 200，返回字段仍为`rtmp/httpFlv/hls`；地址分别使用11935和39088；
- ZLM状态：publisher为`live/sub-lan--3809b4ca-6660-42e6-baeb-8a64220`，视频速率持续非0；
- RTSP拉流：8554 `DESCRIBE`返回200，H.264、704×576；
- HLS：39088返回200和有效`#EXTM3U`；
- HTTP-FLV：39088返回200，5秒读取450013字节；
- RTSP回推：临时把源流回推为`live/ai-validation-173-2`，目标publisher出现且可再次`DESCRIBE`；随后停止，确认测试流已消失；
- twoScreen：使用用户提供账号登录态刷新`http://localhost:8080/#/twoScreen`后，视频`readyState=4`、`videoWidth=704`、`videoHeight=576`、buffered非空；`currentTime`从38.606509推进到41.650601，3秒内前进3.044092秒，页面真实显示现场画面。

#### I.5 最终运行状态

- 正式VMS：`vms-zlmediakit.exe`，PID 32652，监听16634；
- WSL保活PID：18664；
- `webmims-live-server1-zlm.service`：enabled/active；
- `webmims-live-server1.service`：enabled/active；
- Nginx：enabled/active；
- 旧`webmims-live-reproduced.service`：disabled/inactive；
- 原包旧`LIVE-Manager.service`：disabled/inactive，10000～10003旧媒体端口已全部退出；11000～11003同样未监听；
- 正式VMS保留173-2会话供页面继续验收，临时AI回推流已经清理；
- Vue、根Gin业务代码、数据库、VDM和原28088/29088站点配置均未修改。

停止原包`LIVE-Manager`时，其旧停止脚本按进程名终止了同名的live-server1兼容进程；新服务按systemd重启策略自动恢复。为避免内存会话与ZLM代理状态不一致，随后显式清除VMS会话、重启一次ZLM核心并由twoScreen重新建流。最终复核仍为`readyState=4`、704×576，`currentTime`从61.123186推进到64.162887，3秒内前进3.039701秒。
