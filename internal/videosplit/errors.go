package videosplit

import "errors"

var (
	// ErrNotFound 表示数据库缺少全局视频分屏单例记录。
	ErrNotFound = errors.New("video split config not found")
	// ErrInvalidParameter 表示最大视频数或轮询秒数超出允许范围。
	ErrInvalidParameter = errors.New("invalid video split parameter")
	// ErrMultipleConfigs 表示单例配置表出现了多条记录，后端拒绝猜测应修改哪条。
	ErrMultipleConfigs = errors.New("multiple video split configs")
)
