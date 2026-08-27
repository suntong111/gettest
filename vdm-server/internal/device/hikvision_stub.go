//go:build !linux || !cgo || !hikvision

package device

// NewHikvisionDriver 在非 Linux 或未使用 hikvision 构建标签时返回明确错误。
func NewHikvisionDriver(_ string) (Driver, error) {
	return nil, ErrSDKUnavailable
}
