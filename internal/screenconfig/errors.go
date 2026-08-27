// Package screenconfig 是 /webMims/screenConfigFile 独立的 MVC 模块。
package screenconfig

import "errors"

var (
	ErrInvalidFileName = errors.New("invalid screen config file name")
	ErrInvalidJSON     = errors.New("invalid screen config json")
	ErrPlaceNotFound   = errors.New("screen config place not found")
	ErrConfigNotFound  = errors.New("screen config file not found")
)
