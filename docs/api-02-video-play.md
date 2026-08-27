# 接口 02：视频点播

> 当前完整实现、字段映射、Ubuntu 28088部署、实机证据和缺失项见`docs/api-25-webmims-video-vms.md`。旧ZLMediaKit兼容实现已移除。

## 路由

- 方法：`POST`
- 路径：`/webMims/video`
- RBAC：权限`200/800/810`任一
- 设备表：`webmimsdb.s_mims_device`
- 下游：独立VMS `POST /vms/video`

## 前端请求

```json
{
  "cmd": "play",
  "subType": "sub",
  "pushModel": "lan",
  "uuid": "93c2b7fa-55d2-4ae7-a614-543f1d9e1983"
}
```

当前只实现Vue真实使用的`cmd=play`；`subType`只接受`main/sub`，`pushModel`只接受`lan/wan`。

## 处理流程

1. Gin校验请求和RBAC；
2. 按UUID查询设备IP、端口、账号、密码、厂家、类型、VMS节点及NVR字段；
3. Gin按原webMims模型调用独立`POST /vms/video`；
4. VMS从摄像机取RTSP并推送到Ubuntu`live_main:10000`；
5. VMS确认目标publisher存在后返回`url/httpFlv/hls`；
6. Gin把`url`转换为前端字段`rtmp`。

## 成功响应

```json
{
  "rtmp": "rtmp://172.28.161.22:10000/live/sub-lan--93c2b7fa-55d2-4ae7-a614-543f1d9e1983",
  "httpFlv": "https://127.0.0.1:28088/live/sub-lan--93c2b7fa-55d2-4ae7-a614-543f1d9e1983.flv",
  "hls": "https://127.0.0.1:28088/live/sub-lan--93c2b7fa-55d2-4ae7-a614-543f1d9e1983.m3u8"
}
```

播放地址是动态会话结果。数据库没有对应流实例字段，本次不新增字段，也不把地址写入`s_mims_screen_video`或备用RTSP字段。

## 当前验证

- 正式Gin`8092`返回HTTP 200；
- 海康`192.168.100.120`真实取流；
- publisher存在且`clients=1`；
- 28088 HTTPS FLV返回200并持续产生媒体字节；
- HLS返回有效m3u8和ts分片；
- 无Token返回418；
- `go test ./...`和`go vet ./...`通过；
- 前端文件未修改。

## VMS节点来源

视频VMS下拉列表来自数据库`s_mims_vms_node`，当前包含`127.0.0.1:16634`。点播使用每台设备自身的`s_mims_device.vmsUrl`，代码不再读取`VIDEO_VMS_ENDPOINT_OVERRIDE`或`VIDEO_VMS_URLS`。

当前海康设备仍保存原`127.0.0.1:6633`，等待用户在设备管理页面选择16634并保存；本次没有修改摄像头记录。
