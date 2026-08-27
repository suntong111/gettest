# 接口 04：用户管理 CRUD 与 RBAC

## 开发范围

本次只修改 Gin 后端，没有修改 `webconfigurationproject-main` 下的任何 Vue、TypeScript、路由、状态管理或代理配置。

对接页面：`http://localhost:8080/#/main/userManage`

前端现有 API 文件：

```text
webconfigurationproject-main/src/api/main/user-manage/user-manage.ts
```

后端完全沿用前端已经写死的 URL、HTTP 方法、请求字段和响应结构。本次共开发 9 个接口：

| 功能 | 方法 | URL | 成功响应关键字段 |
| --- | --- | --- | --- |
| 用户列表 | GET | `/webMims/user` | `total`、`userList` |
| 新增用户 | POST | `/webMims/user` | `msg` |
| 修改用户 | PUT | `/webMims/user` | `msg` |
| 删除用户 | DELETE | `/webMims/user?id={userId}` | `msg` |
| 角色列表 | GET | `/webMims/role` | `total`、`roleList` |
| 新增角色 | POST | `/webMims/role` | `msg` |
| 修改角色 | PUT | `/webMims/role` | `msg` |
| 删除角色 | DELETE | `/webMims/role?id={roleId}` | `msg` |
| 权限列表 | GET | `/webMims/right` | `total`、`rightList` |

## 修改和新增的后端文件

| 文件 | 内容 |
| --- | --- |
| `internal/useradmin/model.go` | 定义前端需要的用户、角色、权限 JSON 字段及新增/修改入参 |
| `internal/useradmin/repository.go` | 实现 `bss_user`、`bss_role`、`bss_right` 查询和用户/角色 CRUD |
| `internal/useradmin/handler.go` | 参数绑定、分页校验、前端响应格式、业务错误映射、zap 业务日志 |
| `internal/middleware/rbac.go` | 校验请求头 `token`，查询当前用户最新角色权限，校验权限编号 `100` |
| `internal/router/router.go` | 注册 9 个 `/webMims` 路由并统一挂载 RBAC 中间件 |
| `cmd/server/main.go` | 初始化用户管理 Repository、Handler、RBAC 并注入路由 |
| `docs/api-04-user-role-rbac.md` | 本接口开发记录、字段映射、调用方式与验证结果 |

## 通用认证与 RBAC

这 9 个接口都需要前端登录后已有的 JWT：

```text
token: <GET /webMims/login 返回的 token>
```

每次请求都按以下顺序检查：

1. 校验 JWT 签名、算法和有效期；
2. 从 JWT 的 `sub` 取得当前 `userId`；
3. 实时查询 `bss_user.roleId` 关联 `bss_role.rightString`；
4. 检查当前角色是否包含用户管理权限编号 `100`。

权限不是只读取登录时 JWT 内的旧快照，因此管理员修改角色后，下一次请求立即生效。

| 场景 | HTTP 状态 | 响应 |
| --- | --- | --- |
| token 缺失、伪造、过期或用户已不存在 | 418 | `{"msg":"登录状态失效，请重新登录"}` |
| 用户存在但没有权限 `100` | 403 | `{"msg":"无权执行此操作"}` |

## 1. 用户列表

```http
GET /webMims/user?page=1&pageSize=10
token: <JWT>
```

`page` 从 1 开始；`pageSize` 允许 1～10000，以兼容前端页面的实际请求。

成功响应：

```json
{
  "total": 1,
  "userList": [
    {
      "userId": "b2e12560-452c-4ecf-bbc2-8665c4b44093",
      "username": "admin",
      "roleId": "2b9944ff-ff2e-4924-adc2-626add57443c",
      "rolename": "管理员",
      "nickname": "管理员",
      "telphone": "13800000000",
      "createTime": "2026-08-01 10:00:00",
      "modifyTime": "2026-08-01 10:00:00",
      "lastLoginTime": "2026-08-22 09:00:00"
    }
  ]
}
```

查询关联：

```sql
FROM bss_user u
LEFT JOIN bss_role r ON r.roleId = u.roleId
```

`rolename` 不是用户表字段，而是通过 `bss_user.roleId = bss_role.roleId` 关联展示。

## 2. 新增用户

```http
POST /webMims/user
Content-Type: application/json
token: <JWT>

{
  "nickname": "测试用户",
  "username": "test_user",
  "password": "123456",
  "roleId": "2b9944ff-ff2e-4924-adc2-626add57443c",
  "telphone": "13800000000"
}
```

后端生成 UUID，确认 `roleId` 在 `bss_role` 存在，然后写入 `bss_user`。密码沿用当前数据库和登录接口的兼容格式，以小写 MD5 摘要落库；日志不会记录密码、摘要或 token。

```json
{"msg":"新增成功"}
```

用户名重复返回 HTTP 409：`{"msg":"名称已存在"}`。

## 3. 修改用户

```http
PUT /webMims/user
Content-Type: application/json
token: <JWT>

{
  "userId": "用户UUID",
  "nickname": "修改后的昵称",
  "username": "test_user",
  "roleId": "角色UUID",
  "telphone": "13900000000"
}
```

前端编辑框不允许修改用户名，因此后端按 `userId + username` 定位，只修改 `roleId`、`nickname`、`telphone`、`modifyTime`，不覆盖密码。

```json
{"msg":"修改成功"}
```

## 4. 删除用户

```http
DELETE /webMims/user?id={userId}
token: <JWT>
```

```json
{"msg":"删除成功"}
```

保护规则：当前登录用户不能删除自己，返回 HTTP 409：`{"msg":"不能删除当前登录用户"}`。

## 5. 角色列表

```http
GET /webMims/role?page=1&pageSize=9999
token: <JWT>
```

成功响应保持前端要求的 `desc` 和 `rightId` 命名：

```json
{
  "total": 2,
  "roleList": [
    {
      "roleId": "角色UUID",
      "rolename": "管理员",
      "desc": "系统管理员",
      "rightId": ["100", "200", "300"],
      "createTime": "2026-08-01 10:00:00",
      "modifyTime": "2026-08-01 10:00:00"
    }
  ]
}
```

数据库映射：`desc ← bss_role.mdesc`，`rightId ← bss_role.rightString` 按英文逗号拆分。

## 6. 新增角色

```http
POST /webMims/role
Content-Type: application/json
token: <JWT>

{
  "rolename": "值班员",
  "desc": "监控值班角色",
  "rightId": ["600", "700"]
}
```

后端校验每个权限编号都存在于 `bss_right.rightId`，生成角色 UUID，并把数组转换为 `bss_role.rightString`。

```json
{"msg":"新增成功"}
```

## 7. 修改角色

```http
PUT /webMims/role
Content-Type: application/json
token: <JWT>

{
  "roleId": "角色UUID",
  "rolename": "高级值班员",
  "desc": "修改后的说明",
  "rightId": ["100", "600", "700"]
}
```

```json
{"msg":"修改成功"}
```

修改 `rightString` 后，RBAC 下一次请求立即使用新权限。

## 8. 删除角色

```http
DELETE /webMims/role?id={roleId}
token: <JWT>
```

```json
{"msg":"删除成功"}
```

如果仍有 `bss_user.roleId` 引用该角色，不执行删除并返回 HTTP 409：

```json
{"msg":"角色正在被用户使用，不能删除"}
```

## 9. 权限列表

```http
GET /webMims/right?page=1&pageSize=10000
token: <JWT>
```

```json
{
  "total": 9,
  "rightList": [
    {
      "rightId": "100",
      "rightname": "用户管理",
      "parentId": null,
      "url": null,
      "createTime": "2026-08-01 10:00:00",
      "modifyTime": "2026-08-01 10:00:00"
    }
  ]
}
```

权限数据直接来自 `bss_right`。该页面只读取权限供角色表单选择，本次没有增加权限字典的增删改接口，避免前端未定义操作破坏系统权限编号。

## 数据库字段对应关系

| 前端字段 | 数据库表.字段 | 处理方式 |
| --- | --- | --- |
| `userId` | `bss_user.userId` | 新增时后端生成 UUID |
| `username` | `bss_user.username` | 唯一账号 |
| `password` | `bss_user.password` | MD5 兼容摘要，只写入不返回 |
| `roleId` | `bss_user.roleId` | 关联角色 |
| `nickname` | `bss_user.nickname` | 直接对应 |
| `telphone` | `bss_user.telphone` | 保留前端既有拼写 |
| `rolename` | `bss_role.rolename` | 用户列表通过 LEFT JOIN 得到 |
| `desc` | `bss_role.mdesc` | 字段名转换 |
| `rightId` | `bss_role.rightString` | 数组与逗号字符串双向转换 |
| 权限对象 | `bss_right` 对应字段 | 直接查询返回 |

没有修改任何数据库表和字段，也没有执行建表或字段迁移。

## zap 日志

全局请求日志会覆盖全部 9 个接口，记录：HTTP 方法、路径、状态码、耗时、客户端 IP。业务层另外记录：

- 用户/角色/权限列表成功数量；
- 用户新增、修改、删除及操作者 `userId`；
- 角色新增、修改、删除、权限编号及操作者 `userId`；
- token 拒绝、用户失效、RBAC 无权限；
- 数据库或接口异常。

密码、密码摘要和完整 token 均不写入日志。

## 本地验证结果

验证日期：2026-08-22。

- `go test ./...`：通过；
- 通过前端开发服务器 `localhost:8080` 的 `/webMims` 代理验证，而不是只测试 8092 直连；
- 登录用户：`admin`；
- 用户列表：HTTP 200，返回 `total=1`、`userList`；
- 角色列表：使用前端实际参数 `pageSize=9999`，HTTP 200；
- 权限列表：使用前端实际参数 `pageSize=10000`，HTTP 200；
- 临时角色：新增、查询、修改、删除均成功；
- 临时用户：新增、查询、修改、登录、删除均成功；
- 临时用户角色未配置权限 `100` 时访问用户列表：HTTP 403；
- 验证结束后临时用户和临时角色剩余数量均为 0，未留下测试数据。

