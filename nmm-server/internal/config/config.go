// Package config 负责加载 NMM 独立服务配置。
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// Monitor 是双 IP 存活监测配置；默认关闭，避免未经确认修改业务数据库。
type Monitor struct {
	Enabled            bool   `json:"enabled"`
	IntervalSeconds    int    `json:"intervalSeconds"`
	PingTimeoutSeconds int    `json:"pingTimeoutSeconds"`
	MySQLDSN           string `json:"mysqlDsn"`
}

// Config 是服务运行所需的全部配置。
type Config struct {
	AppName        string  `json:"appName"`
	ServerIP       string  `json:"serverIp"`
	ServerPort     int     `json:"serverPort"`
	LogPath        string  `json:"logPath"`
	DataDir        string  `json:"dataDir"`
	UploadMaxBytes int64   `json:"uploadMaxBytes"`
	Monitor        Monitor `json:"monitor"`
}

// Load 从 NMM_CONFIG 指定文件加载配置，并允许环境变量覆盖部署参数。
func Load() (Config, error) {
	path := os.Getenv("NMM_CONFIG")
	if path == "" {
		path = "config/server.json"
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("读取配置 %s 失败: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(body, &cfg); err != nil {
		return Config{}, fmt.Errorf("解析配置 %s 失败: %w", path, err)
	}
	if value := os.Getenv("NMM_PORT"); value != "" {
		cfg.ServerPort, err = strconv.Atoi(value)
		if err != nil {
			return Config{}, fmt.Errorf("NMM_PORT 必须是整数: %w", err)
		}
	}
	if value := os.Getenv("NMM_MYSQL_DSN"); value != "" {
		cfg.Monitor.MySQLDSN = value
	}
	if value := os.Getenv("NMM_MONITOR_ENABLED"); value != "" {
		cfg.Monitor.Enabled, err = strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("NMM_MONITOR_ENABLED 必须是布尔值: %w", err)
		}
	}
	if cfg.ServerIP == "" || cfg.ServerPort < 1 || cfg.ServerPort > 65535 {
		return Config{}, fmt.Errorf("serverIp/serverPort 配置无效")
	}
	if cfg.UploadMaxBytes <= 0 {
		cfg.UploadMaxBytes = 8 << 20
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "data"
	}
	if cfg.LogPath == "" {
		cfg.LogPath = filepath.Join("logs", "server.log")
	}
	if cfg.Monitor.IntervalSeconds <= 0 {
		cfg.Monitor.IntervalSeconds = 10
	}
	if cfg.Monitor.PingTimeoutSeconds <= 0 {
		cfg.Monitor.PingTimeoutSeconds = 1
	}
	return cfg, nil
}

// Address 返回 HTTP 监听地址。
func (c Config) Address() string { return c.ServerIP + ":" + strconv.Itoa(c.ServerPort) }
