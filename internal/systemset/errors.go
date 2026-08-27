// Package systemset 是系统设置页面尚未实现功能的独立 MVC 模块。
package systemset

import "errors"

var (
	// ErrInvalidParameter 表示请求字段或上传文件不符合约束。
	ErrInvalidParameter = errors.New("invalid system setting parameter")
	// ErrNotFound 表示请求的配置或文件不存在。
	ErrNotFound = errors.New("system setting not found")
	// ErrMultipleConfigs 表示单例配置表存在多条数据。
	ErrMultipleConfigs = errors.New("multiple system setting configs")
)
