// Package logmanage 是日志管理页面独立的 MVC 模块。
package logmanage

import "errors"

var (
	// ErrInvalidParameter 表示分页或日期筛选参数无效。
	ErrInvalidParameter = errors.New("invalid syslog parameter")
)
