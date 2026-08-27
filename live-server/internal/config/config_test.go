package config

import "testing"

// TestValidateRejectsDuplicateAddress 验证错误配置不会让两个协议抢占同一端口。
func TestValidateRejectsDuplicateAddress(t *testing.T) {
	cfg := Config{AppName: "live", ServerIP: "127.0.0.1", ServerPort: 16670, Live: LiveConfig{RTMPAddr: "127.0.0.1:11000", HTTPFLVAddr: "127.0.0.1:11000", HLSAddr: "127.0.0.1:11002", ManageAddr: "127.0.0.1:11003"}}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected duplicate listen address error")
	}
}

// TestAdminAddr 验证原 serverIp/serverPort 能稳定生成管理监听地址。
func TestAdminAddr(t *testing.T) {
	cfg := Config{ServerIP: "0.0.0.0", ServerPort: 6670}
	if got := cfg.AdminAddr(); got != "0.0.0.0:6670" {
		t.Fatalf("AdminAddr()=%q", got)
	}
}
