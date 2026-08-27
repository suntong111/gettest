package logmanage

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuditLogger 创建把实际 HTTP 请求写入 sys_log 的审计中间件。
func AuditLogger(repo *Repository, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if skipAudit(c.Request.URL.Path) {
			return
		}
		entry := AuditEntry{UserID: contextUserID(c), Username: requestUsername(c), Operation: operationName(c.Request.Method, c.Request.URL.Path), Method: c.Request.Method, Params: truncate(c.Request.URL.RawQuery, 1024), IP: c.ClientIP(), Status: auditStatus(c.Writer.Status())}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := repo.InsertAudit(ctx, entry); err != nil {
			log.Error("syslog audit insert failed", zap.String("path", c.Request.URL.Path), zap.Error(err))
		}
	}
}

// requestUsername 只为登录审计提取 Basic 用户名，绝不保存或记录密码。
func requestUsername(c *gin.Context) string {
	if c.Request.URL.Path != "/webMims/login" {
		return ""
	}
	username, _, ok := c.Request.BasicAuth()
	if !ok {
		return ""
	}
	return strings.TrimSpace(username)
}

// skipAudit 排除健康检查和日志查询自身，避免查看日志产生递归噪声。
func skipAudit(path string) bool {
	return path == "/health" || path == "/webMims/syslog" || path == "/webMims/syslogExport"
}

// contextUserID 读取 RBAC 完成后保留在 Gin Context 的用户 ID。
func contextUserID(c *gin.Context) string { v, _ := c.Get("user_id"); id, _ := v.(string); return id }

// auditStatus 把 HTTP 状态码转换为数据库既有 success/fail 约定。
func auditStatus(code int) string {
	if code >= http.StatusOK && code < http.StatusBadRequest {
		return "success"
	}
	return "fail"
}

// operationName 把已知接口路径转换为可读操作名称，未知接口保留方法和路径。
func operationName(method, path string) string {
	names := map[string]string{"/webMims/login": "用户登录", "/webMims/user": "用户管理", "/webMims/role": "角色管理", "/webMims/right": "权限查询", "/webMims/place": "区域管理", "/webMims/device": "设备查询", "/webMims/ptz": "云台控制", "/webMims/video": "视频点播", "/webMims/taskData": "报警管理", "/webMims/screen/title": "标题设置", "/webMims/screen/videoSplit": "视频播放配置", "/webMims/screen/userSplit": "用户分屏设置", "/webMims/screen/video": "大屏视频配置", "/webMims/screen/videoList": "一键视频配置", "/webMims/screen/headTailVideo": "机头机尾设置", "/webMims/position/autoPositionSwitch": "相机定位开关", "/webMims/position/machinePosition": "采煤机位置查询", "/webMims/screen/companyInfo": "企业信息设置", "/webMims/screenConfigFile": "组态文件管理", "/vdm/voicefile": "广播文件管理", "/webMims/manualFile": "系统说明查看"}
	if name := names[path]; name != "" {
		return name
	}
	return method + " " + path
}

// truncate 按字节限制数据库 params 字段长度并去除无意义空白。
func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) > max {
		return value[:max]
	}
	return value
}
