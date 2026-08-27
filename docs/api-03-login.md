# 接口 03：Web组态前端登录

## 本次纠正记录

第一次实现时误按 `aiVideoMonitorProject/StreamGuard` 的登录方式增加了 `POST /mims/v1/user/login`。实际正在运行的是当前目录下的 `webconfigurationproject-main`，它使用 `GET /webMims/login` 和 HTTP Basic认证。现已完成以下纠正：

- 新增实际前端需要的 `GET /webMims/login`；
- 从路由中移除错误对接的 `POST /mims/v1/user/login`；
- 登录响应改为前端直接解构的扁平结构，不使用 `{code, data}` 包装；
- 保留数据库用户、角色、权限关联、JWT签发、登录时间更新及 zap日志；
- 未修改任何 Vue、TypeScript或前端配置文件。

## 前端现有调用

前端 `src/api/login/login.ts` 的实际调用等价于：

```ts
axios.get('/webMims/login', {
  auth: {
    username: account.name,
    password: account.password
  }
})
```

Vue开发服务器在 `localhost:8080` 运行，并通过 `vue.config.js` 代理：

```text
/webMims/* → http://127.0.0.1:8092/webMims/*
```

因此 Gin必须监听 `127.0.0.1:8092` 或 `0.0.0.0:8092`。

## 路由和认证方式

- 方法：`GET`
- 路径：`/webMims/login`
- 请求体：无
- 认证：HTTP Basic

请求头示意：

```text
Authorization: Basic base64(username:password)
```

禁止把用户名和密码放入 URL查询参数。

## 数据库查询

```sql
SELECT u.userId, u.username, u.password,
       u.roleId, r.rolename, r.rightString
FROM bss_user u
LEFT JOIN bss_role r ON r.roleId = u.roleId
WHERE u.username = ?
```

- `bss_user.password` 使用数据库现有的小写 MD5摘要格式校验；
- `bss_user.roleId` 关联 `bss_role.roleId`；
- `bss_role.rightString` 按逗号拆分成响应中的 `rightId` 数组；
- 登录成功更新 `bss_user.lastLoginTime`。

本地 admin 密码摘要对应明文 `123456`。

## 成功响应

HTTP状态码：`200`

```json
{
  "token": "<JWT>",
  "userId": "b2e12560-452c-4ecf-bbc2-8665c4b44093",
  "username": "admin",
  "rolename": "管理员",
  "roleId": "2b9944ff-ff2e-4924-adc2-626add57443c",
  "rightId": ["100", "200", "300", "500", "600", "700", "800", "810", "900"],
  "shopList": []
}
```

字段与前端 `ILoginResult` 完全一致。前端保存 `token` 和用户信息后跳转到 `/screen`，路由守卫使用 `rightId` 判断页面权限。

当前数据库没有商铺表，因此 `shopList` 返回空数组，不能返回 `null`。

## 失败响应

### 未提供 Basic认证

HTTP状态码：`401`

```json
{"msg":"用户名或密码不能为空"}
```

同时返回 `WWW-Authenticate: Basic realm="webMims"`。

### 用户名或密码错误

HTTP状态码：`401`

```json
{"msg":"用户名或密码错误"}
```

### 数据库或Token异常

HTTP状态码：`500`

```json
{"msg":"服务繁忙"}
```

## JWT

- 算法：HS256；
- 默认有效期：30天；
- 载荷包含真实用户 UUID、用户名、角色 ID和角色类型；
- 后续前端请求会把Token放到 `token` 请求头；
- 签名密钥可以通过 `AUTH_SIGNING_KEY` 设置，生产环境必须覆盖默认值。

## zap日志

每次请求由通用中间件记录：

- `method`、`path`、`query`；
- HTTP状态码、响应字节数；
- 客户端 IP、`X-Request-ID`、接口耗时。

登录业务日志记录：

- 缺少Basic认证：Warn；
- 用户不存在或密码错误：Warn，只记录用户名和客户端 IP；
- 数据库、JWT或登录时间更新失败：Error；
- 登录成功：Info，记录用户 UUID、用户名、角色 ID、权限数量、客户端 IP和Token过期时间。

日志明确禁止记录：

- Authorization请求头；
- 明文密码或MD5摘要；
- 完整JWT。

## 启动和联调

```powershell
$env:SERVER_ADDRESS = "127.0.0.1:8092"
go run ./cmd/server
```

直接测试：

```powershell
$pair = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes("admin:123456"))
Invoke-RestMethod `
  -Method Get `
  -Uri "http://127.0.0.1:8092/webMims/login" `
  -Headers @{ Authorization = "Basic $pair" }
```

## 2026-08-22 实际验证记录

- 发现 `8092` 上运行的是修改前启动的旧版 `main.exe`，旧进程没有加载 `/webMims/login`，因此前端出现404；
- 已停止旧后端并以当前代码重新启动，前端8080进程未修改、未停止；
- 直接请求 `http://127.0.0.1:8092/webMims/login`：HTTP 200，返回用户、角色、9个权限和JWT；
- 经Vue代理请求 `http://localhost:8080/webMims/login`：HTTP 200，返回结构一致；
- `shopList` 已确认是空数组而不是 `null`；
- 当前Gin正在 `0.0.0.0:8092` 监听。
