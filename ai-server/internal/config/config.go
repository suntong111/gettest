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
	AppName        string      `json:"appName"`
	ServerIP       string      `json:"serverIp"`
	ServerPort     int         `json:"serverPort"`
	AIToken        string      `json:"aiToken"`
	SubjectSaaS    string      `json:"subjectSaas"`
	RequestTimeout string      `json:"requestTimeout"`
	MySQL          MySQLConfig `json:"mysql"`
	Media          MediaConfig `json:"media"`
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
	applyString(&cfg.AIToken, "AI_INTEGRATION_TOKEN")
	applyString(&cfg.SubjectSaaS, "AI_SUBJECT_SAAS")
	applyString(&cfg.MySQL.Host, "MYSQL_HOST")
	applyString(&cfg.MySQL.User, "MYSQL_USER")
	applyString(&cfg.MySQL.Password, "MYSQL_PASSWORD")
	applyString(&cfg.MySQL.Database, "MYSQL_DATABASE")
	applyString(&cfg.Media.ManageBase, "AI_MEDIA_MANAGE_BASE")
	applyString(&cfg.Media.HTTPFLVBase, "AI_MEDIA_HTTP_FLV_BASE")
	applyString(&cfg.Media.HLSBase, "AI_MEDIA_HLS_BASE")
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

// Validate 防止服务使用空认证、非法端口或空数据库配置启动。
func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" || strings.TrimSpace(c.ServerIP) == "" || c.ServerPort < 1 || c.ServerPort > 65535 {
		return fmt.Errorf("AI服务监听配置无效")
	}
	if strings.TrimSpace(c.AIToken) == "" {
		return fmt.Errorf("必须通过aiToken或AI_INTEGRATION_TOKEN配置AI服务令牌")
	}
	if strings.TrimSpace(c.MySQL.Host) == "" || c.MySQL.Port < 1 || strings.TrimSpace(c.MySQL.User) == "" || strings.TrimSpace(c.MySQL.Database) == "" {
		return fmt.Errorf("MySQL配置无效")
	}
	if strings.TrimSpace(c.Media.ManageBase) == "" || strings.TrimSpace(c.Media.HTTPFLVBase) == "" || strings.TrimSpace(c.Media.HLSBase) == "" {
		return fmt.Errorf("live-server1媒体地址配置无效")
	}
	if _, err := c.Timeout(); err != nil {
		return err
	}
	return nil
}

// Timeout 返回内部调用VMS时使用的超时时间。
func (c Config) Timeout() (time.Duration, error) {
	duration, err := time.ParseDuration(strings.TrimSpace(c.RequestTimeout))
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("requestTimeout格式错误")
	}
	return duration, nil
}

// Address 返回独立AI对接服务的监听地址。
func (c Config) Address() string { return c.ServerIP + ":" + strconv.Itoa(c.ServerPort) }

func applyString(target *string, name string) {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		*target = value
	}
}
