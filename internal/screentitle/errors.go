package screentitle

import "errors"

var (
	// ErrNotFound 表示指定 UUID 的标题记录不存在。
	ErrNotFound = errors.New("screen title not found")
	// ErrDuplicate 表示相同 screenType 的标题已经存在。
	ErrDuplicate = errors.New("screen title type duplicated")
	// ErrInvalidParameter 表示标题参数不满足长度或必填规则。
	ErrInvalidParameter = errors.New("invalid screen title parameter")
)
