package algorithm

import (
	"errors"
	"strings"
)

// ErrAlgorithmNotMapped 表示业务任务没有可安全下发给AI的受控算法代码。
var ErrAlgorithmNotMapped = errors.New("行为任务未配置AI算法代码")

// ResolveCode 按旧WebMims的CaclImsJobType语义，把业务jobType转换成发给算法的analysis代码。
// 映射由ai-server配置提供；找不到映射时明确拒绝，避免把中文业务名或空值误传给AI。
func ResolveCode(mapping map[string]string, jobType string) (string, error) {
	jobType = strings.TrimSpace(jobType)
	if jobType == "" {
		return "", ErrAlgorithmNotMapped
	}
	code, ok := mapping[jobType]
	code = strings.TrimSpace(code)
	if !ok || code == "" {
		return "", ErrAlgorithmNotMapped
	}
	return code, nil
}
