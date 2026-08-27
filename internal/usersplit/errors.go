package usersplit

import "errors"

var (
	// ErrInvalidParameter 表示用户名或分屏编码不符合前端协议。
	ErrInvalidParameter = errors.New("invalid user split parameter")
	// ErrForbidden 表示请求中的 username 不是当前登录用户。
	ErrForbidden = errors.New("cross-user split access forbidden")
	// ErrUserNotFound 表示 JWT 对应的数据库用户已经不存在。
	ErrUserNotFound = errors.New("user not found")
	// ErrMultipleConfigs 表示同一用户名出现多条分屏配置。
	ErrMultipleConfigs = errors.New("multiple user split configs")
)
