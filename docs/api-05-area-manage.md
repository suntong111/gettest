# 接口 05：区域管理 CRUD 与 RBAC

## 1. 本次开发结论

对接页面：`http://localhost:8080/#/main/areaManage`

本次严格读取现有前端代码后开发 Gin 后端，没有修改 `webconfigurationproject-main` 下的任何文件，也没有修改数据库表或字段。

前端实际只调用同一个地址的四种 HTTP 方法：

| 功能 | 方法 | URL | 前端期望响应 |
| --- | --- | --- | --- |
| 区域列表 | GET | `/webMims/place` | `{total, placeList}` |
| 新增区域 | POST | `/webMims/place` | `{msg}` |
| 修改区域 | PUT | `/webMims/place` | `{msg}` |
| 删除区域 | DELETE | `/webMims/place?id={placeId}` | `{msg}` |

区域管理导航在前端配置的权限编号为 `200`，所以四个接口统一校验 RBAC 权限 `200`。

## 2. 前端契约来源

本次以这些现有前端文件为准：

```text
webconfigurationproject-main/src/api/main/area-manage/area-manage.ts
webconfigurationproject-main/src/views/main/area-manage/area-manage.vue
webconfigurationproject-main/src/views/main/area-manage/config/form.config.ts
webconfigurationproject-main/src/views/main/area-manage/config/columns.config.ts
webconfigurationproject-main/src/components/crud/src/crud.vue
```

确认出的关键行为：

- 页面发送 `page=1&pageSize=1000`；
- 页面要求响应名是 `placeList`，不能改成 `data`、`list` 或其他包装；
- 新增/编辑字段是 `name`、`pid`、`mainPage`、`keyPlace`；
- 编辑时整行数据会带回 `placeId`；
- 删除参数是查询参数 `id=row.placeId`；
- 前端使用 `listToTreeSelect(placeList, 'placeId', 'name', 'pid')` 自己生成树。

因此后端返回平铺数组，不能提前返回嵌套 `children`，否则会破坏前端现有树转换逻辑。

## 3. 新增和修改的后端文件

| 文件 | 具体内容 |
| --- | --- |
| `internal/area/model.go` | 定义区域返回模型和新增/编辑入参，JSON 字段完全匹配前端 |
| `internal/area/repository.go` | 实现 `bss_place` 列表、创建、修改、删除及层级、引用校验 |
| `internal/area/handler.go` | 实现四个 Gin Handler、参数校验、响应格式、错误映射和 zap 业务日志 |
| `internal/router/router.go` | 注册四个 `/webMims/place` 路由并挂载区域 RBAC |
| `cmd/server/main.go` | 初始化区域 Repository、Handler 和权限编号 `200` 的 RBAC |
| `docs/api-05-area-manage.md` | 本次开发记录、接口说明、字段映射、日志及验证结果 |

每一个新增 Gin 接口都写了两层注释：

1. Handler 上方的 Go 说明注释，说明方法、URL 和职责；
2. Swagger 兼容注释，包括 `@Summary`、`@Tags`、`@Param`、`@Success`、`@Failure`、`@Router`；
3. `router.go` 的每一条 Gin 路由上方也写明方法、路径和用途。

## 4. 数据库字段对应

现有表结构：`webmimsdb.bss_place`。

| 前端字段 | 数据库字段 | 说明 |
| --- | --- | --- |
| `placeId` | `bss_place.placeId` | 主键；新增时由后端生成 UUID |
| `pid` | `bss_place.pid` | 上级区域 ID；顶层区域存 `NULL` |
| `name` | `bss_place.name` | 区域名称 |
| `mainPage` | `bss_place.mainPage` | 主区域标记，响应规范化为 `0/1` |
| `keyPlace` | `bss_place.keyPlace` | 重点区域标记，响应规范化为 `0/1` |
| `areaCoordinate` | `bss_place.areaCoordinate` | 保留已有区域坐标数据，编辑时可原样带回 |
| `configFile` | `bss_place.configFile` | 保留已有组态文件字段，编辑时可原样带回 |
| `createTime` | `bss_place.createTime` | 新增时写入 `NOW()`，返回格式为年月日时分秒 |

数据库已有旧数据的 `mainPage`、`keyPlace` 可能为 `NULL`。列表接口通过 `COALESCE(..., 0)` 返回数字 `0`，确保前端使用 `=== 1` 判断时行为稳定，但没有批量修改数据库旧数据。

## 5. 通用认证与区域 RBAC

所有区域接口都要求请求头：

```text
token: <GET /webMims/login 返回的 JWT>
```

RBAC 流程：

1. 校验 JWT 使用 HS256、签名正确且未过期；
2. 从 JWT `sub` 读取当前 `userId`；
3. 实时查询 `bss_user.roleId`；
4. 关联 `bss_role.rightString`；
5. 必须包含权限编号 `200`。

权限每次请求都查数据库，角色权限变更后立即生效。

| 场景 | HTTP 状态 | 响应 |
| --- | --- | --- |
| token 缺失、无效、过期或用户不存在 | 418 | `{"msg":"登录状态失效，请重新登录"}` |
| 当前角色没有权限 `200` | 403 | `{"msg":"无权执行此操作"}` |

## 6. GET `/webMims/place`：区域列表

请求：

```http
GET /webMims/place?page=1&pageSize=1000
token: <JWT>
```

参数：

| 参数 | 必填 | 范围 | 说明 |
| --- | --- | --- | --- |
| `page` | 否 | 大于等于 1 | 默认 1 |
| `pageSize` | 否 | 1～10000 | 默认 1000，兼容该页面和全局区域下拉调用 |

成功响应：

```json
{
  "total": 2,
  "placeList": [
    {
      "placeId": "父区域UUID",
      "pid": null,
      "name": "厂区",
      "mainPage": 1,
      "keyPlace": 0,
      "areaCoordinate": null,
      "configFile": null,
      "createTime": "2026-08-22 09:10:00"
    },
    {
      "placeId": "子区域UUID",
      "pid": "父区域UUID",
      "name": "一号车间",
      "mainPage": 0,
      "keyPlace": 1,
      "areaCoordinate": null,
      "configFile": null,
      "createTime": "2026-08-22 09:11:00"
    }
  ]
}
```

前端根据第二条记录的 `pid=父区域UUID` 将它显示为第一条记录的子节点。

## 7. POST `/webMims/place`：新增区域

顶层区域：

```http
POST /webMims/place
Content-Type: application/json
token: <JWT>

{
  "name": "厂区",
  "mainPage": 1,
  "keyPlace": 0
}
```

子区域：

```json
{
  "name": "一号车间",
  "pid": "父区域UUID",
  "mainPage": 0,
  "keyPlace": 1
}
```

成功：

```json
{"msg":"新增成功"}
```

新增时后端会：

- 去除名称首尾空格；
- 生成标准 UUID；
- 空字符串 `pid` 转成数据库 `NULL`；
- 校验上级区域真实存在；
- 校验同一个上级下没有同名区域；
- 未传开关时按 `0` 处理；
- `mainPage=1` 时在同一个事务内取消其他区域的主区域标记；
- 写入 `createTime=NOW()`。

## 8. PUT `/webMims/place`：修改区域

```http
PUT /webMims/place
Content-Type: application/json
token: <JWT>

{
  "placeId": "区域UUID",
  "name": "修改后的区域名称",
  "pid": "上级区域UUID",
  "mainPage": 0,
  "keyPlace": 1,
  "areaCoordinate": null,
  "configFile": null
}
```

成功：

```json
{"msg":"修改成功"}
```

修改时除新增校验外，还会沿父链检查层级循环：

- 不能把自己选为自己的上级；
- 不能把自己的下级选为自己的上级；
- 不能引用不存在的上级区域。

发生层级循环返回 HTTP 409：

```json
{"msg":"上级区域不能是自身或自身的下级"}
```

## 9. DELETE `/webMims/place`：删除区域

```http
DELETE /webMims/place?id={placeId}
token: <JWT>
```

成功：

```json
{"msg":"删除成功"}
```

删除前检查真实数据库引用：

| 检查 | 数据来源 | 失败响应 |
| --- | --- | --- |
| 是否有下级区域 | `bss_place.pid` | HTTP 409：`区域存在下级区域，不能删除` |
| 是否被设备引用 | `s_mims_device.placeId` | HTTP 409：`区域正在被设备或任务使用，不能删除` |
| 是否被任务数据引用 | `s_mims_task_data.placeId` | HTTP 409：`区域正在被设备或任务使用，不能删除` |

这样不会因删除区域造成设备列表、任务或树结构出现悬空引用。要删除父区域，需要先处理引用并从最下级区域开始删除。

## 10. 错误响应

| 状态码 | 使用场景 |
| --- | --- |
| 400 | JSON、分页、开关值错误，名称为空，上级不存在 |
| 403 | 当前角色没有区域管理权限 `200` |
| 404 | 要修改或删除的区域不存在 |
| 409 | 同级重名、父子循环、有子区域、被设备或任务引用 |
| 418 | 登录 token 失效 |
| 500 | 数据库或服务器异常 |

响应始终使用前端能直接处理的 `{ "msg": "..." }`，没有增加 `{code,data}` 外层包装。

## 11. zap 日志

四个接口全部经过全局请求日志，记录：

- HTTP 方法和路径；
- 查询参数；
- HTTP 状态码和响应大小；
- 客户端 IP、请求 ID、耗时。

区域业务日志另外记录：

- 列表总数和本次返回数量；
- 新增区域名称、父区域和操作者 `userId`；
- 修改区域 `placeId`、父区域和操作者 `userId`；
- 删除区域 `placeId` 和操作者 `userId`；
- 参数拒绝、数据库异常；
- token 无效和 RBAC 权限拒绝。

不会在日志中写入完整 token。

## 12. 本地联调结果

验证日期：2026-08-22。

- `gofmt`：完成；
- `go test ./...`：通过；
- `go vet ./...`：通过；
- Gin 已注册 GET、POST、PUT、DELETE 四条 `/webMims/place` 路由；
- 通过前端开发服务器 `http://localhost:8080/webMims/...` 代理完成测试，不是只测 8092 直连；
- 现有区域列表：HTTP 200，返回 `total=6` 和平铺 `placeList`；
- 临时父区域新增：成功；
- 临时子区域新增：成功，返回的 `pid` 正确指向父区域；
- `keyPlace=1` 数字格式：正确；
- 子区域修改：成功；
- 把父区域挂到自己的子区域下：HTTP 409；
- 父区域仍有子区域时删除：HTTP 409；
- 没有权限 `200` 的临时用户访问列表：HTTP 403；
- 按子区域、父区域顺序删除：成功；
- 验证完成后临时区域剩余数为 0；
- 临时 RBAC 用户和角色已删除，没有留下测试数据；
- 浏览器未保存登录状态时会正常跳转 `/login`；接口本身已通过同一 8080 代理验证。

