// Package config 负责读取独立AI对接服务的JSON配置和部署环境变量。
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// MySQLConfig 保存WebMims现有数据库连接参数。
type MySQLConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

// MediaConfig 保存ai-server调用live-server1以及返回前端媒体地址所需配置。
type MediaConfig struct {
	ManageBase  string `json:"manageBase"`
	HTTPFLVBase string `json:"httpFlvBase"`
	HLSBase     string `json:"hlsBase"`
}

// Config 是独立AI对接服务的完整配置。
type Config struct {
	AppName          string            `json:"appName"`
	ServerIP         string            `json:"serverIp"`
	ServerPort       int               `json:"serverPort"`
	RequestTimeout   string            `json:"requestTimeout"`
	AlgorithmMapping map[string]string `json:"algorithmMapping"`
	MySQL            MySQLConfig       `json:"mysql"`
	Media            MediaConfig       `json:"media"`
	PhotosDir        string            `json:"photosDir"`
	WSBasePort       int               `json:"wsBasePort"` // WebSocket 通道基端口，最终端口=WSBasePort+channelNum
}

// Load 从AI_SERVER_CONFIG指定的文件读取配置，并应用部署环境变量覆盖。
func Load() (Config, error) {
	path := strings.TrimSpace(os.Getenv("AI_SERVER_CONFIG"))
	if path == "" {
		path = "config/server.json"
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("读取AI服务配置失败: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(body, &cfg); err != nil {
		return Config{}, fmt.Errorf("解析AI服务配置失败: %w", err)
	}
	applyString(&cfg.ServerIP, "AI_SERVER_IP")
	applyString(&cfg.MySQL.Host, "MYSQL_HOST")
	applyString(&cfg.MySQL.User, "MYSQL_USER")
	applyString(&cfg.MySQL.Password, "MYSQL_PASSWORD")
	applyString(&cfg.MySQL.Database, "MYSQL_DATABASE")
	applyString(&cfg.Media.ManageBase, "AI_MEDIA_MANAGE_BASE")
	applyString(&cfg.Media.HTTPFLVBase, "AI_MEDIA_HTTP_FLV_BASE")
	applyString(&cfg.Media.HLSBase, "AI_MEDIA_HLS_BASE")
	applyString(&cfg.PhotosDir, "AI_PHOTOS_DIR")
	if strings.TrimSpace(cfg.PhotosDir) == "" {
		cfg.PhotosDir = "photos"
	}
	if cfg.WSBasePort == 0 {
		cfg.WSBasePort = 82 // 与 mims 一致：wsPort = 82 + channelNum
	}
	if value := strings.TrimSpace(os.Getenv("AI_SERVER_PORT")); value != "" {
		cfg.ServerPort, err = strconv.Atoi(value)
		if err != nil {
			return Config{}, fmt.Errorf("AI_SERVER_PORT格式错误: %w", err)
		}
	}
	if value := strings.TrimSpace(os.Getenv("MYSQL_PORT")); value != "" {
		cfg.MySQL.Port, err = strconv.Atoi(value)
		if err != nil {
			return Config{}, fmt.Errorf("MYSQL_PORT格式错误: %w", err)
		}
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate 防止服务使用非法端口或空数据库、媒体配置启动。
func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" || strings.TrimSpace(c.ServerIP) == "" || c.ServerPort < 1 || c.ServerPort > 65535 {
		return fmt.Errorf("AI服务监听配置无效")
	}
	if strings.TrimSpace(c.MySQL.Host) == "" || c.MySQL.Port < 1 || strings.TrimSpace(c.MySQL.User) == "" || strings.TrimSpace(c.MySQL.Database) == "" {
		return fmt.Errorf("MySQL配置无效")
	}
	if strings.TrimSpace(c.Media.ManageBase) == "" || strings.TrimSpace(c.Media.HTTPFLVBase) == "" || strings.TrimSpace(c.Media.HLSBase) == "" {
		return fmt.Errorf("live-server1媒体地址配置无效")
	}
	if len(c.AlgorithmMapping) == 0 {
		return fmt.Errorf("必须配置jobType到analysis的算法映射")
	}
	for jobType, code := range c.AlgorithmMapping {
		if strings.TrimSpace(jobType) == "" || strings.TrimSpace(code) == "" {
			return fmt.Errorf("jobType到analysis的算法映射无效")
		}
	}
	if _, err := c.Timeout(); err != nil {
		return err
	}
	return nil
}

// Timeout 返回ai-server调用内部媒体或未来AI接口使用的超时时间。
func (c Config) Timeout() (time.Duration, error) {
	duration, err := time.ParseDuration(strings.TrimSpace(c.RequestTimeout))
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("requestTimeout格式错误")
	}
	return duration, nil
}

// Address 返回独立AI对接服务的监听地址。
func (c Config) Address() string { return c.ServerIP + ":" + strconv.Itoa(c.ServerPort) }

// applyString 用非空环境变量覆盖配置文件中的字符串字段。
func applyString(target *string, name string) {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		*target = value
	}
}
