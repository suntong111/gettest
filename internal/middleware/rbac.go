package middleware

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

// RequireRight 校验 JWT，并要求当前用户拥有指定的单个权限编号。
func RequireRight(db *sql.DB, signingKey, requiredRight string, log *zap.Logger) gin.HandlerFunc {
	return RequireAnyRight(db, signingKey, []string{requiredRight}, log)
}

// RequireAnyRight 校验 JWT，并要求当前用户至少拥有给定权限编号中的一个。
// 该方法用于同一读取接口被多个页面权限共同消费的场景。
func RequireAnyRight(db *sql.DB, signingKey string, requiredRights []string, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken := strings.TrimSpace(c.GetHeader("token"))
		if rawToken == "" {
			c.AbortWithStatusJSON(418, gin.H{"msg": "登录状态失效，请重新登录"})
			return
		}
		parsed, err := jwt.Parse(rawToken, func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(signingKey), nil
		})
		if err != nil || !parsed.Valid {
			log.Warn("rbac token rejected", zap.String("path", c.Request.URL.Path), zap.Error(err))
			c.AbortWithStatusJSON(418, gin.H{"msg": "登录状态失效，请重新登录"})
			return
		}
		claims, ok := parsed.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(418, gin.H{"msg": "登录状态失效，请重新登录"})
			return
		}
		userID, _ := claims["sub"].(string)
		if userID == "" {
			c.AbortWithStatusJSON(418, gin.H{"msg": "登录状态失效，请重新登录"})
			return
		}
		var rights sql.NullString
		err = db.QueryRowContext(c.Request.Context(), `SELECT r.rightString
FROM bss_user u LEFT JOIN bss_role r ON r.roleId=u.roleId WHERE u.userId=?`, userID).Scan(&rights)
		if err != nil {
			log.Warn("rbac user rejected", zap.String("user_id", userID), zap.Error(err))
			c.AbortWithStatusJSON(418, gin.H{"msg": "登录状态失效，请重新登录"})
			return
		}
		if !containsAnyRight(rights.String, requiredRights) {
			log.Warn("rbac permission denied", zap.String("user_id", userID), zap.Strings("required_rights", requiredRights), zap.String("path", c.Request.URL.Path))
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "无权执行此操作"})
			return
		}
		c.Set("user_id", userID)
		c.Next()
	}
}

// containsAnyRight 判断逗号分隔的角色权限是否命中任意一个目标权限。
func containsAnyRight(rights string, requiredRights []string) bool {
	for _, requiredRight := range requiredRights {
		if containsRight(rights, requiredRight) {
			return true
		}
	}
	return false
}

// containsRight 判断逗号分隔的角色权限中是否包含指定权限编号。
func containsRight(rights, required string) bool {
	for _, right := range strings.Split(rights, ",") {
		if strings.TrimSpace(right) == required {
			return true
		}
	}
	return false
}
