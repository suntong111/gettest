# API 36：VDM 在 WSL mirrored networking 下自动选择摄像机网段

完成日期：2026-08-28（Asia/Shanghai）

## 1. 本次改了什么

本次没有修改前端、Gin、VDM Go代码、Nginx和数据库。

只修改了 VDM 的 Ubuntu/WSL 部署配置：

1. 新增自动路由脚本；
2. 给复现版 VDM systemd 服务增加 `ExecStartPre`；
3. VDM 每次启动或重启时先枚举 WSL 当前所有全局 IPv4 地址；
4. 自动为每个本机网段写入同网段的首选源地址；
5. 然后启动 VDM。

脚本不读取摄像机清单，也不包含 `192.168.100.120` 等摄像机地址。

## 2. 为什么换摄像机不需要重新配置

路由按网段生成，不按单台摄像机生成。例如：

```text
192.168.100.0/24 -> eth0 -> src 192.168.100.112
192.168.138.0/24 -> eth0 -> src 192.168.138.106
192.168.1.0/24   -> eth0 -> src 192.168.1.223
```

因此从 `192.168.100.120` 换成 `192.168.100.121`、`.122` 或同网段其他任意设备，都不需要执行命令或修改脚本。

如果摄像机位于 WSL 已经镜像进来的另一个网段，脚本也会在 VDM 启动时自动发现该网段。只有 Windows/WSL 本身没有该网段网卡地址时，脚本才无法凭空建立可达链路；此时要先处理电脑网卡、VLAN或现场网络，而不是往脚本中添加摄像机IP。

## 3. 文件位置

### 3.1 Gin工作区中的源文件

```text
D:\Go\workspace\gin\vdm-server\deploy\repair-mirrored-routes.sh
D:\Go\workspace\gin\vdm-server\deploy\webmims-vdm-reproduced-mirrored-routes.conf
D:\Go\workspace\gin\vdm-server\deploy\install-parallel.sh
```

### 3.2 Ubuntu实际安装位置

```text
/opt/webmims/vdm-server-reproduced/scripts/repair-mirrored-routes.sh
/etc/systemd/system/webmims-vdm-reproduced.service.d/10-mirrored-routes.conf
```

复现版 VDM 主目录：

```text
/opt/webmims/vdm-server-reproduced
```

复现版服务名：

```text
webmims-vdm-reproduced.service
```

## 4. 脚本的工作方式

脚本执行：

```bash
ip -o -4 addr show scope global
```

取得当前网卡、IP和掩码，使用 Python 标准库 `ipaddress` 计算网段，然后执行：

```bash
ip route replace <自动计算的网段> dev <自动发现的网卡> src <该网段本机IP> metric 50
```

这里的 `<网段>`、`<网卡>` 和 `<该网段本机IP>` 都是运行时自动计算值，不是摄像机配置。

systemd Drop-In 内容为：

```ini
[Unit]
Wants=network-online.target
After=network-online.target

[Service]
ExecStartPre=/opt/webmims/vdm-server-reproduced/scripts/repair-mirrored-routes.sh
```

`ExecStartPre` 成功后才启动 VDM。如果脚本缺少 `ip`、缺少 `python3` 或找不到任何全局 IPv4 地址，服务会停止启动，避免在错误网络状态下继续产生难以识别的海康 `code=7`。

## 5. 启动、停止和重启

进入 VDM 目录：

```bash
cd /opt/webmims/vdm-server-reproduced
```

启动：

```bash
sudo systemctl start webmims-vdm-reproduced.service
```

停止：

```bash
sudo systemctl stop webmims-vdm-reproduced.service
```

重启：

```bash
sudo systemctl restart webmims-vdm-reproduced.service
```

查看状态：

```bash
sudo systemctl status webmims-vdm-reproduced.service --no-pager -l
```

查看最近日志：

```bash
sudo journalctl -u webmims-vdm-reproduced.service -n 100 --no-pager
```

持续查看日志：

```bash
sudo journalctl -u webmims-vdm-reproduced.service -f
```

WSL或Windows重启后，systemd 会自动启动该服务，并在 VDM 启动前自动重新生成路由。

## 6. 换摄像机时怎么操作

正常换摄像机时，在 Ubuntu 中不需要执行任何命令：

1. 在现有设备管理页面维护摄像机真实IP、账号、密码、厂家和通道；
2. 厂家为海康时应使用系统已经识别的海康标识；
3. 在监控页面把目标分屏换成该设备；
4. 点击开始对讲。

VDM收到前端传入的目标IP后，Linux内核会按目标所属网段选择脚本已经生成的同网段源地址。

只有以下情况建议重启 VDM：

- Windows新增加或删除了网卡/VLAN；
- WSL得到的本机IP发生变化；
- WSL从休眠恢复后网卡状态异常；
- 修改了脚本或 systemd 配置。

此时只执行：

```bash
sudo systemctl restart webmims-vdm-reproduced.service
```

不需要传摄像机IP，也不需要为每台摄像机运行脚本。

## 7. 怎么打开、查看和修改脚本

只读查看：

```bash
sudo less /opt/webmims/vdm-server-reproduced/scripts/repair-mirrored-routes.sh
```

直接打印：

```bash
sudo cat /opt/webmims/vdm-server-reproduced/scripts/repair-mirrored-routes.sh
```

使用 nano 打开：

```bash
sudo nano /opt/webmims/vdm-server-reproduced/scripts/repair-mirrored-routes.sh
```

推荐修改工作区源文件，而不是只修改安装副本：

```bash
cd /mnt/d/Go/workspace/gin/vdm-server
nano deploy/repair-mirrored-routes.sh
```

修改源文件后重新安装脚本并重启：

```bash
sudo install -D -m 0755 \
  /mnt/d/Go/workspace/gin/vdm-server/deploy/repair-mirrored-routes.sh \
  /opt/webmims/vdm-server-reproduced/scripts/repair-mirrored-routes.sh
sudo systemctl restart webmims-vdm-reproduced.service
```

手工单独执行脚本用于排障：

```bash
sudo /opt/webmims/vdm-server-reproduced/scripts/repair-mirrored-routes.sh
```

正常换摄像机不需要手工执行这条命令。

## 8. 路由和设备端口排查

查看到某台摄像机实际使用哪个源地址：

```bash
ip route get 192.168.100.120
```

正确示例：

```text
192.168.100.120 dev eth0 src 192.168.100.112
```

测试海康 SDK 端口：

```bash
nc -vz -w 3 192.168.100.120 8000
```

测试HTTP和RTSP端口：

```bash
nc -vz -w 3 192.168.100.120 80
nc -vz -w 3 192.168.100.120 554
```

海康错误码：

- `code=1`：用户名或密码错误；
- `code=7`：连接设备失败，优先检查路由、防火墙和SDK端口；
- 端口可达不代表设备一定支持语音对讲，还需要检查设备型号、通道和音频能力。

## 9. 2026-08-28实际验证结果

VDM重启时自动生成了：

```text
192.168.0.0/24   dev eth0 src 192.168.0.80
192.168.1.0/24   dev eth0 src 192.168.1.223
192.168.100.0/24 dev eth0 src 192.168.100.112
192.168.138.0/24 dev eth0 src 192.168.138.106
192.168.3.0/24   dev eth2 src 192.168.3.9
```

`173-2 / 192.168.100.120` 验证：

- 80端口连接成功；
- 554端口连接成功；
- 8000端口连接成功；
- `POST /vdm/playvoice` 返回 `{"format":"g711a"}`；
- WebSocket发送10帧、每帧320字节的静音PCM成功；
- WebSocket正常关闭，对讲会话完成关闭释放；
- VDM服务保持 `active`。

另一个数据库测试地址 `192.168.138.173` 已经正确选择源地址 `192.168.138.106`，但目标80端口超时、8000端口不可达。这说明自动路由选择已经生效，但该目标设备当前离线、地址不真实、网络被阻断或没有开启相应端口。路由脚本不会把离线设备伪装成在线。

## 10. 仍需注意的数据问题

当前数据库不是完整的100多台真实设备清单：

- `173-1` 和 `173-2` 都配置为 `192.168.100.120`；
- `173-3` 至 `173-7` 都配置为 `192.168.138.173`；
- 多条记录厂家为 `other`，不能进入海康SDK驱动；
- 摄像机名称不会自动推导IP，必须保存真实设备资料。

这些属于设备基础数据问题，不应通过修改WSL路由或在VDM中写死IP解决。

海康设备当前默认使用 VDM 配置项 `hikvisionSdkPort=8000`。大多数海康设备可以共用该默认值；如果现场确有非8000设备，后续应增加“默认8000、仅按IP配置例外端口”的VDM配置能力，而不是给每台设备复制一条相同配置。
