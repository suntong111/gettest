package config

import "testing"

// TestValidateWithoutAIToken 验证ai-server按当前兼容要求不依赖服务令牌启动。
func TestValidateWithoutAIToken(t *testing.T) {
	cfg := Config{
		AppName:          "ai-server",
		ServerIP:         "127.0.0.1",
		ServerPort:       16634,
		RequestTimeout:   "20s",
		AlgorithmMapping: map[string]string{"安全帽检测": "safehat"},
		MySQL:            MySQLConfig{Host: "127.0.0.1", Port: 3306, User: "root", Database: "webmimsdb"},
		Media:            MediaConfig{ManageBase: "http://127.0.0.1:19003", HTTPFLVBase: "https://127.0.0.1:39088", HLSBase: "https://127.0.0.1:39088"},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("无AI Token的合法配置不应被拒绝: %v", err)
	}
}

// TestValidateRejectsInvalidAlgorithmMapping 验证未配置或配置空算法代码时服务拒绝启动。
func TestValidateRejectsInvalidAlgorithmMapping(t *testing.T) {
	cfg := Config{
		AppName:        "ai-server",
		ServerIP:       "127.0.0.1",
		ServerPort:     16634,
		RequestTimeout: "20s",
		MySQL:          MySQLConfig{Host: "127.0.0.1", Port: 3306, User: "root", Database: "webmimsdb"},
		Media:          MediaConfig{ManageBase: "http://127.0.0.1:19003", HTTPFLVBase: "https://127.0.0.1:39088", HLSBase: "https://127.0.0.1:39088"},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("缺少算法映射时应拒绝启动")
	}
	cfg.AlgorithmMapping = map[string]string{"安全帽检测": " "}
	if err := cfg.Validate(); err == nil {
		t.Fatal("空算法代码应拒绝启动")
	}
}
