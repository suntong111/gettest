package auth

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"hash/crc32"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type userRepository interface {
	FindByUsername(context.Context, string) (User, error)
	UpdateLastLogin(context.Context, string) error
}

type Handler struct {
	repo   userRepository
	tokens *TokenIssuer
	log    *zap.Logger
}

func NewHandler(repo userRepository, tokens *TokenIssuer, log *zap.Logger) *Handler {
	return &Handler{repo: repo, tokens: tokens, log: log}
}

// LegacyLogin matches webconfigurationproject-main's existing GET + HTTP Basic contract.
func (h *Handler) LegacyLogin(c *gin.Context) {
	username, password, ok := c.Request.BasicAuth()
	if !ok || username == "" || password == "" {
		h.log.Warn("webMims login basic auth missing", zap.String("client_ip", c.ClientIP()))
		c.Header("WWW-Authenticate", `Basic realm="webMims"`)
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "用户名或密码不能为空"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	user, err := h.repo.FindByUsername(ctx, username)
	if errors.Is(err, ErrUserNotFound) || (err == nil && !passwordMatches(password, user.PasswordMD5)) {
		h.log.Warn("webMims login rejected", zap.String("username", username), zap.String("client_ip", c.ClientIP()))
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "用户名或密码错误"})
		return
	}
	if err != nil {
		h.log.Error("webMims login user query failed", zap.String("username", username), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
		return
	}

	role := roleFor(user.RightString)
	token, expiresAt, err := h.tokens.Issue(user, role)
	if err != nil {
		h.log.Error("webMims login token creation failed", zap.String("username", username), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
		return
	}
	if err := h.repo.UpdateLastLogin(ctx, user.UserID); err != nil {
		h.log.Error("webMims login time update failed", zap.String("user_id", user.UserID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "服务繁忙"})
		return
	}

	rightIDs := make([]string, 0)
	if user.RightString != nil {
		for _, rightID := range strings.Split(*user.RightString, ",") {
			if trimmed := strings.TrimSpace(rightID); trimmed != "" {
				rightIDs = append(rightIDs, trimmed)
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"token":    token,
		"userId":   user.UserID,
		"username": user.Username,
		"rolename": value(user.RoleName),
		"roleId":   value(user.RoleID),
		"rightId":  rightIDs,
		"shopList": []gin.H{},
	})
	h.log.Info("webMims login succeeded",
		zap.String("user_id", user.UserID), zap.String("username", user.Username),
		zap.String("role_id", value(user.RoleID)), zap.Int("right_count", len(rightIDs)),
		zap.String("client_ip", c.ClientIP()), zap.Time("expires_at", expiresAt))
}

func (h *Handler) Login(c *gin.Context) {
	var request LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		h.log.Warn("login request validation failed", zap.Error(err), zap.String("client_ip", c.ClientIP()))
		respond(c, http.StatusBadRequest, 1001, "请求参数错误", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	user, err := h.repo.FindByUsername(ctx, request.Username)
	if errors.Is(err, ErrUserNotFound) {
		h.log.Warn("login rejected", zap.String("username", request.Username), zap.String("reason", "user_not_found"), zap.String("client_ip", c.ClientIP()))
		respond(c, http.StatusBadRequest, 1003, "用户名不存在", nil)
		return
	}
	if err != nil {
		h.log.Error("login user query failed", zap.String("username", request.Username), zap.Error(err))
		respond(c, http.StatusInternalServerError, 1005, "服务繁忙", nil)
		return
	}
	if !passwordMatches(request.Password, user.PasswordMD5) {
		h.log.Warn("login rejected", zap.String("username", request.Username), zap.String("reason", "invalid_password"), zap.String("client_ip", c.ClientIP()))
		respond(c, http.StatusBadRequest, 1004, "用户名或密码错误", nil)
		return
	}

	role := roleFor(user.RightString)
	token, expiresAt, err := h.tokens.Issue(user, role)
	if err != nil {
		h.log.Error("login token creation failed", zap.String("username", request.Username), zap.Error(err))
		respond(c, http.StatusInternalServerError, 1005, "服务繁忙", nil)
		return
	}
	if err := h.repo.UpdateLastLogin(ctx, user.UserID); err != nil {
		h.log.Error("login last time update failed", zap.String("user_id", user.UserID), zap.Error(err))
		respond(c, http.StatusInternalServerError, 1005, "服务繁忙", nil)
		return
	}

	data := gin.H{
		"token":      token,
		"expires_at": expiresAt.Format("2006-01-02 15:04:05"),
		"user": gin.H{
			"id":       compatibilityID(user.UserID),
			"userId":   user.UserID,
			"username": user.Username,
			"roles":    []string{role},
		},
		"menulist": menuFor(role),
	}
	h.log.Info("login succeeded", zap.String("user_id", user.UserID), zap.String("username", user.Username), zap.String("role", role), zap.String("client_ip", c.ClientIP()), zap.Time("expires_at", expiresAt))
	respond(c, http.StatusOK, 1000, "success", data)
}

func passwordMatches(password, expectedMD5 string) bool {
	sum := md5.Sum([]byte(password))
	actual := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(actual)), []byte(strings.ToLower(expectedMD5))) == 1
}

func roleFor(rights *string) string {
	if rights != nil {
		for _, right := range strings.Split(*rights, ",") {
			if strings.TrimSpace(right) == "100" {
				return "admin"
			}
		}
	}
	return "user"
}

func compatibilityID(userID string) uint32 { return crc32.ChecksumIEEE([]byte(userID)) }

func respond(c *gin.Context, status, code int, message string, data any) {
	c.JSON(status, gin.H{"code": code, "msg": message, "message": message, "data": data})
}

func menuFor(role string) []Menu {
	base := []Menu{
		{Name: "数据中心", URL: "/dashboard", Icon: "Monitor"},
		{Name: "设备管理", URL: "/equipment", Icon: "Magnet"},
		{Name: "报警管理", URL: "/alarm", Icon: "Phone"},
		{Name: "分析板管理", URL: "/document", Icon: "Document"},
		{Name: "电子地图", URL: "/map", Icon: "MapLocation"},
		{Name: "系统设置", URL: "/system", Icon: "Setting"},
		{Name: "个人中心", URL: "/personal", Icon: "User"},
	}
	if role != "admin" {
		return append(base[:5], base[6])
	}
	users := Menu{Name: "用户管理", URL: "/chargingstation", Icon: "User", Children: []Menu{
		{Name: "用户列表", URL: "/user/user_list", Icon: "Files"},
		{Name: "操作日志", URL: "/user/user_log", Icon: "Document"},
		{Name: "权限管理", URL: "/user/user_purview", Icon: "CreditCard"},
	}}
	return append(base[:1], append([]Menu{users}, base[1:]...)...)
}
