# API 18：设备管理分析节点列表 `/webMims/vms`

> **2026-08-25数据库来源更新**：用户确认采用数据库方案后，视频VMS列表已从`VIDEO_VMS_URLS`改为查询新表`s_mims_vms_node`，并已插入唯一记录`127.0.0.1:16634`。图片IMS（`analysisType=3`）仍使用`PHOTO_IMS_URLS`。下文原“配置来源”内容保留为历史实现说明，不再代表当前视频VMS来源。

## 0. 当前实现

数据库新增：

```sql
CREATE TABLE s_mims_vms_node (
  vmsUrl varchar(64) NOT NULL PRIMARY KEY
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO s_mims_vms_node(vmsUrl)
VALUES ('127.0.0.1:16634');
```

当前真实接口：

```http
GET /webMims/vms?analysisType=2
```

```json
{
  "total": 1,
  "vmsUrlList": ["127.0.0.1:16634"]
}
```

处理规则：

- `analysisType=3`：继续读取图片IMS配置；
- 其他合法整数：查询`s_mims_vms_node`并按`vmsUrl`排序；
- 数据库失败：HTTP 500，不回退到写死列表；
- RBAC仍为设备管理权限300；
- 前端没有修改。

当前`internal/vmsnode`生产模块为5个文件：`model.go/repository.go/logic.go/handler.go/errors.go`。新增幂等数据工具`cmd/import-vms-node/main.go`，重复执行不会产生重复节点。

摄像头UUID`93c2b7fa-55d2-4ae7-a614-543f1d9e1983`仍保持`vmsUrl=127.0.0.1:6633`、`ip=192.168.100.120`，本次没有修改设备记录，等待用户在设备管理页面选择16634后保存。

## 1. 本次完成内容

本次新增设备管理页面实际调用的只读接口：

```text
GET /webMims/vms?analysisType={整数}
```

前端没有修改。没有新增数据库表或字段，没有修改设备数据，也没有虚构 POST、PUT、DELETE。该功能在原 `webMims_main` 中本身就是配置查询，不是数据库 CRUD；因此严格实现前端需要的 GET，而不是为了凑 CRUD 增加无调用依据的写接口。

## 2. 原程序证据

已在 Ubuntu 启动附件中的原服务并实测：

- `analysisType=3`：返回 `server.conf` 的 `photoIms`；
- 其他合法整数：返回 `server.conf` 的 `videoVms`；
- 参数缺失或不是整数：HTTP 400；
- 原成功响应固定为 `{total,vmsUrlList}`；
- 二进制函数及日志包含 `vms_client.go`、`videoVms`、`photoIms`；
- 此接口不访问摄像机、VMS HTTP API或数据库。

原程序的判断并不是“只有 2 才返回视频 VMS”，而是“只有 3 返回图片 IMS，其余整数全部返回视频 VMS”。Gin 已按此行为复现。

## 3. 请求与响应

### 视频分析

```http
GET /webMims/vms?analysisType=2
token: {JWT}
```

```json
{
  "total": 3,
  "vmsUrlList": [
    "127.0.0.1:6633",
    "192.168.1.185:6633",
    "192.168.1.186:6633"
  ]
}
```

### 图片分析

```http
GET /webMims/vms?analysisType=3
token: {JWT}
```

```json
{
  "total": 3,
  "vmsUrlList": [
    "127.0.0.1:6622",
    "192.168.1.185:6622",
    "192.168.1.186:6622"
  ]
}
```

`total` 始终等于实际返回数组长度，不单独写死。

## 4. 参数与错误

| 情况 | HTTP | 响应 |
| --- | --- | --- |
| `analysisType` 为整数 | 200 | `{total,vmsUrlList}` |
| 参数缺失 | 400 | `{"code":"mimsErrorArgs","msg":"get analysisType error"}` |
| 参数不是整数 | 400 | 同上 |
| 未登录或 token 失效 | 418 | 沿用现有登录失效格式 |
| 无设备管理权限 | 403 | `{"msg":"无权执行此操作"}` |

Gin 没有复刻原程序把 `strconv.Atoi` 内部错误拼进响应的做法，避免把内部实现细节返回给前端；业务码和稳定消息格式保持兼容。

## 5. RBAC

接口要求权限：

```text
300：设备管理
```

原因是该接口服务于设备新增/编辑表单，VMS/IMS 内网节点也不应向未登录用户公开。

## 6. 配置与数据来源

新增环境变量：

```text
VIDEO_VMS_URLS=127.0.0.1:6633,192.168.1.185:6633,192.168.1.186:6633
PHOTO_IMS_URLS=127.0.0.1:6622,192.168.1.185:6622,192.168.1.186:6622
```

配置读取会：

- 按逗号拆分；
- 去除首尾空白；
- 去除空节点；
- 去重并保持原顺序。

默认值来自附件原 `webMims_server/conf/server.conf`，用于复现原环境，不是数据库数据，也不是随机伪造数据。部署到其他现场时必须用环境变量替换成真实节点。

## 7. 文件与 MVC

独立功能模块共 5 个 Go 文件：

| 文件 | 内容 |
| --- | --- |
| `internal/vmsnode/model.go` | 原响应模型 |
| `internal/vmsnode/logic.go` | analysisType 节点选择规则 |
| `internal/vmsnode/handler.go` | 独立 Gin Handler、Swagger 注释和 zap 日志 |
| `internal/vmsnode/errors.go` | 参数业务错误 |
| `internal/vmsnode/logic_test.go` | 0、2、3、4 类型映射单元测试 |

其他接入位置：

| 文件 | 修改 |
| --- | --- |
| `config/config.go` | 增加 `VMSNodeConfig`、两个环境变量和 CSV 解析 |
| `internal/router/router.go` | 注册 GET 路由并添加中文路由注释、权限 300 |
| `cmd/server/main.go` | 创建 Logic、Handler 并注入 RBAC |

没有 Repository 文件，因为该接口不查询数据库。为了形式增加空 Repository 会制造不存在的数据来源，不符合 MVC 职责。

## 8. zap 日志

成功日志：

```text
vms node list query succeeded
operator、analysis_type、total
```

参数错误日志：

```text
vms node list validation failed
operator、analysis_type、error
```

不记录数据库密码、设备账号、设备密码、VMS 密钥或摄像机地址凭据。

## 9. 硬件和后续对接

本接口只告诉设备表单“允许选择哪些分析服务节点”，不直接访问硬件：

```text
设备表单选择 vmsUrl
  -> POST/PUT /webMims/device 保存到 s_mims_device.vmsUrl
  -> POST /webMims/video 根据设备 UUID 读取 vmsUrl
  -> 调用 http://{vmsUrl}/vms/live
  -> VMS 再通过 ONVIF/RTSP/GB28181 对接摄像机或 NVR
```

因此本接口可在没有摄像机时正常使用。节点能出现在列表中不代表节点在线；如果后续需要健康检查，应增加独立的 VMS 状态接口或后台探测，不能改变本接口已经被前端依赖的响应格式。

## 10. 缺失、固定和未伪造的数据

### 当前没有的数据

- 数据库没有 VMS/IMS 节点配置表；
- 没有节点名称、负载、健康状态、版本和权重；
- 没有 VMS API 鉴权信息；
- 没有在线探测结果。

### 当前固定默认值

- 三个视频 VMS 默认节点来自原升级包；
- 三个图片 IMS 默认节点来自原升级包；
- 正式部署应通过环境变量覆盖。

### 没有伪造

- `total` 根据数组实时计算；
- 没有假装节点在线；
- 没有调用不存在的硬件；
- 没有把节点写入错误的数据库字段；
- 没有增加前端未调用的写接口。

## 11. 本次未完成范围

- 设备 POST、PUT、DELETE；
- VMS 节点在线检测；
- `/vms/live` 点播协议接入；
- PTZ、预置位、辅助控制；
- 图片 IMS 服务部署。

以上应继续按照一个接口审核通过后再开发下一个。
