package algorithm

import (
	"errors"
	"testing"
)

// TestResolveCode 验证旧MIMS业务任务名称能转换成VMS曾使用的analysis代码。
func TestResolveCode(t *testing.T) {
	mapping := map[string]string{
		"区域入侵": "border", "安全帽检测": "safehat", "大块煤检测": "block",
		"堆煤检测": "heapblock", "护帮检测": "sprag", "护帮分级": "sprag_fold",
		"皮带站人": "belt", "异物石块": "impurity", "刮板机检测": "chain",
	}
	for jobType, want := range mapping {
		code, err := ResolveCode(mapping, " "+jobType+" ")
		if err != nil || code != want {
			t.Fatalf("jobType=%q算法映射错误: code=%q want=%q err=%v", jobType, code, want, err)
		}
	}
}

// TestResolveCodeRejectsUnknownJob 验证未配置任务不会绕过受控映射直接发给AI。
func TestResolveCodeRejectsUnknownJob(t *testing.T) {
	tests := []string{"", "未配置算法"}
	for _, jobType := range tests {
		if _, err := ResolveCode(map[string]string{"安全帽检测": "safehat"}, jobType); !errors.Is(err, ErrAlgorithmNotMapped) {
			t.Fatalf("jobType=%q应返回未映射错误，实际: %v", jobType, err)
		}
	}
	if _, err := ResolveCode(map[string]string{"安全帽检测": " "}, "安全帽检测"); !errors.Is(err, ErrAlgorithmNotMapped) {
		t.Fatalf("空算法代码应返回未映射错误，实际: %v", err)
	}
}
