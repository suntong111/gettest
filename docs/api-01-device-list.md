# 接口 01：设备分页查询

## 审核范围

本接口查询设备并关联场所名称和分析任务 UUID。设备新增、修改、删除和 RBAC 已在 2026-08-24 完成，完整实现及审核记录见 `api-19-device-crud.md`。

## 路由

- 方法：`GET`
- 路径：`/webMims/device`
- 主表：`webmimsdb.s_mims_device`
- 场所表：`webmimsdb.bss_place`
- 分析任务表：`webmimsdb.s_mims_behavior_job`
- RBAC：设备管理权限 `300`；token 缺失或失效返回 HTTP 418，无权限返回 HTTP 403

## 查询参数

| 参数 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `page` | 否 | `1` | 页码，范围 1～1000000 |
| `pageSize` | 否 | `20` | 每页数量，范围 1～100 |
| `keyword` | 否 | 空 | 对 `deviceName`、`deviceId`、`ip` 做模糊查询 |
| `placeId` | 否 | 空 | 场所 ID 精确过滤 |
| `status` | 否 | 空 | 设备状态精确过滤 |
| `analysisType` | 否 | 空 | 0 不分析、1 前端分析、2 后端视频分析、3 后端图片分析 |

## 关联查询

```sql
FROM s_mims_device d
LEFT JOIN bss_place p ON p.placeId = d.placeId
LEFT JOIN (
    SELECT deviceUuid, MIN(uuid) AS uuid
    FROM s_mims_behavior_job
    GROUP BY deviceUuid
) j ON j.deviceUuid = d.uuid
```

- `placeName` 来自 `bss_place.name`。
- `jobUuId` 来自 `s_mims_behavior_job.uuid`。
- 使用 `LEFT JOIN`，设备没有场所或任务时仍会返回，关联字段为 `null`。
- 同一设备存在多条任务时，列表确定性地取 UUID 最小的一条，避免分页列表重复；完整任务通过分析任务接口查询。
- 总数查询只统计设备主表，关联表不会放大 `total`。

## 成功响应

```json
{
  "total": 3,
  "deviceInfoList": [
    {
      "uuid": "73cc80bc-0efc-456f-a997-3d5163c",
      "deviceId": "DS-2ZMN0407N20240517AARRS6FE3327385",
      "channelNum": 6,
      "protocolType": "onvif",
      "ip": "192.168.1.65",
      "port": 80,
      "userName": "admin",
      "password": "***",
      "deviceName": "192.168.1.65入侵",
      "deviceType": "ipc",
      "manufacturer": "hk",
      "vmsUrl": "127.0.0.1:6633",
      "analysisType": 2,
      "status": "offline",
      "nvrIp": "",
      "nvrPassword": "***",
      "nvrChannel": 3,
      "alarmLevel": 4,
      "placeId": "b461e073-d5c1-42ff-9ceb-996ad8d1c692",
      "placeName": "食堂",
      "createTime": "2026-05-22 14:00:04",
      "modifyTime": "2026-08-20 09:04:05",
      "jobUuId": "a52f297a-2c85-47c6-9a67-fdfd90646728"
    }
  ]
}
```

HTTP 状态码为 `200`。分页参数控制 `deviceInfoList`，`total` 表示符合筛选条件的设备总数。示例密码已脱敏，实际响应为兼容原接口会返回数据库值。

## 字段映射

- `s_mims_device`：除关联字段外的全部设备字段。
- `bss_place.name` → `placeName`。
- `s_mims_behavior_job.uuid` → `jobUuId`。

本接口为兼容现有系统返回 `userName`、`password`、`nvrPassword`。当前路由已由权限 `300` 保护；生产仍必须使用 TLS，禁止未授权访问和日志记录密码。

## 错误响应

- 参数不合法：HTTP `400`，业务码 `40001`。
- 数据库查询失败：HTTP `500`，业务码 `50001`；响应不暴露 SQL 或数据库细节。

## zap 日志

每次接口调用会产生通用请求日志和业务日志。

通用请求日志字段：

- `method`：HTTP 方法；
- `path`：请求路径；
- `query`：查询参数；
- `status`：HTTP 状态码；
- `response_bytes`：响应字节数；
- `client_ip`：客户端 IP；
- `request_id`：请求头 `X-Request-ID`；
- `latency`：接口耗时。

业务日志：

- 参数校验失败记录 Warn，包含错误原因和查询参数；
- 数据库计数、关联查询或扫描失败记录 Error，包含内部错误和过滤条件；
- 查询成功记录 Info，包含 `total`、当前页 `returned` 数量及过滤条件。

日志禁止记录 MySQL 密码、设备 `password` 和 `nvrPassword` 的字段值。发生数据库错误时，详细错误只进入服务端日志，HTTP 响应不暴露 SQL。

## 本地运行

默认连接 `root@127.0.0.1:3306/webmimsdb`，空密码，监听 `:8092`：

```powershell
go run ./cmd/server
```

其他环境通过 `MYSQL_HOST`、`MYSQL_PORT`、`MYSQL_USER`、`MYSQL_PASSWORD`、`MYSQL_DATABASE`、`SERVER_ADDRESS`、`GIN_MODE` 覆盖。

## 联调示例

```text
GET http://127.0.0.1:8092/webMims/device?page=1&pageSize=20&analysisType=2
```
