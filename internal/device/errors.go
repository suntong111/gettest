package device

import "errors"

var (
	ErrInvalidInput = errors.New("设备参数不正确")
	ErrPlaceMissing = errors.New("所选区域不存在")
	ErrNotFound     = errors.New("设备不存在")
	ErrJobInUse     = errors.New("设备已配置规则，不能修改")
	ErrInUse        = errors.New("设备仍被任务或监控画面引用，不能删除")
)
