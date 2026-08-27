package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenIssuer struct {
	key    []byte
	expire time.Duration
}

func NewTokenIssuer(key string, expire time.Duration) *TokenIssuer {
	return &TokenIssuer{key: []byte(key), expire: expire}
}

func (i *TokenIssuer) Issue(user User, role string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(i.expire)
	claims := jwt.MapClaims{
		"sub":     user.UserID,
		"name":    user.Username,
		"role_id": value(user.RoleID),
		"role":    role,
		"iat":     now.Unix(),
		"nbf":     now.Unix(),
		"exp":     expiresAt.Unix(),
		"iss":     "webmims-api",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(i.key)
	return signed, expiresAt, err
}

func value(input *string) string {
	if input == nil {
		return ""
	}
	return *input
}
