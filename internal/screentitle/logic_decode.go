package screentitle

import (
	"regexp"
	"strconv"
)

var legacyUnicodePattern = regexp.MustCompile(`u([0-9a-fA-F]{4})`)

// decodeLegacyUnicode 把数据库旧值 u6807u9898 转换为前端能够匹配的中文“标题”。
func decodeLegacyUnicode(value string) string {
	return legacyUnicodePattern.ReplaceAllStringFunc(value, func(segment string) string {
		code, err := strconv.ParseInt(segment[1:], 16, 32)
		if err != nil {
			return segment
		}
		return string(rune(code))
	})
}
