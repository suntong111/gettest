// Package config 读取并校验原 live_server 的 server.conf 配置。
package config

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// Config 保持原包 server.conf 字段，并补充原二进制固定使用的 manageAddr。
type Config struct {
	AppName      string     `json:"appName"`
	ServerScheme string     `json:"serverScheme"`
	ServerIP     string     `json:"serverIp"`
	ServerPort   int        `json:"serverPort"`
	LogPath      string     `json:"logPath"`
	LogSize      int        `json:"logSize"`
	LogBackup    int        `json:"logBackup"`
	Live         LiveConfig `json:"live"`
}

// LiveConfig 保存四个原媒体服务端口和 HLS 临时目录。
type LiveConfig struct {
	Storage     string `json:"storage"`
	RTMPAddr    string `json:"rtmpAddr"`
	HTTPFLVAddr string `json:"httpFlvAddr"`
	HLSAddr     string `json:"hlsAddr"`
	ManageAddr  string `json:"manageAddr"`
}

// Load 从指定 JSON 文件加载配置；相对目录以配置文件所在目录为基准。
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read live config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode live config: %w", err)
	}
	cfg.applyDefaults(filepath.Dir(path))
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate 阻止端口冲突和缺少应用名等错误配置进入运行阶段。
func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" {
		return fmt.Errorf("appName is required")
	}
	addresses := []string{c.Live.RTMPAddr, c.Live.HTTPFLVAddr, c.Live.HLSAddr, c.Live.ManageAddr, c.AdminAddr()}
	seen := make(map[string]struct{}, len(addresses))
	for _, address := range addresses {
		if _, _, err := net.SplitHostPort(address); err != nil {
			return fmt.Errorf("invalid listen address %q: %w", address, err)
		}
		if _, exists := seen[address]; exists {
			return fmt.Errorf("duplicate listen address %q", address)
		}
		seen[address] = struct{}{}
	}
	return nil
}

// AdminAddr 生成原 serverIp/serverPort 对应的 6670 管理地址。
func (c Config) AdminAddr() string {
	host := strings.TrimSpace(c.ServerIP)
	if host == "" {
		host = "0.0.0.0"
	}
	return net.JoinHostPort(host, fmt.Sprintf("%d", c.ServerPort))
}

// applyDefaults 恢复原二进制未写入 server.conf 的固定值。
func (c *Config) applyDefaults(base string) {
	if c.ServerPort == 0 {
		c.ServerPort = 6670
	}
	if c.ServerScheme == "" {
		c.ServerScheme = "http"
	}
	if c.Live.RTMPAddr == "" {
		c.Live.RTMPAddr = "0.0.0.0:10000"
	}
	if c.Live.HTTPFLVAddr == "" {
		c.Live.HTTPFLVAddr = "0.0.0.0:10001"
	}
	if c.Live.HLSAddr == "" {
		c.Live.HLSAddr = "0.0.0.0:10002"
	}
	if c.Live.ManageAddr == "" {
		c.Live.ManageAddr = "0.0.0.0:10003"
	}
	if c.Live.Storage == "" {
		c.Live.Storage = filepath.Join(base, "..", "data", "hls")
	} else if !filepath.IsAbs(c.Live.Storage) {
		c.Live.Storage = filepath.Clean(filepath.Join(base, c.Live.Storage))
	}
	if c.LogPath == "" {
		c.LogPath = filepath.Join(base, "..", "logs", "live-server.log")
	} else if !filepath.IsAbs(c.LogPath) {
		c.LogPath = filepath.Clean(filepath.Join(base, c.LogPath))
	}
	if c.LogSize <= 0 {
		c.LogSize = 5_000_000
	}
	if c.LogBackup <= 0 {
		c.LogBackup = 10
	}
}
