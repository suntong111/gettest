// Package config 读取与原vms_server/conf/server.conf兼容的JSON配置。
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 是VMS控制服务的完整运行配置。
type Config struct {
	AppName      string         `json:"appName"`
	ServerScheme string         `json:"serverScheme"`
	ServerIP     string         `json:"serverIp"`
	ServerPort   int            `json:"serverPort"`
	LogPath      string         `json:"logPath"`
	LogSize      int            `json:"logSize"`
	LogBackup    int            `json:"logBackup"`
	PaaS         PaaSConfig     `json:"paas"`
	GB28181      GB28181Config  `json:"gb28181"`
	Codec        CodecConfig    `json:"codec"`
	Security     SecurityConfig `json:"security"`
}

// PaaSConfig 保存原VMS的推流入口和对外播放入口。
type PaaSConfig struct {
	Push    string `json:"push"`
	PushLAN string `json:"pushLan"`
	Pull    string `json:"pull"`
	PullLAN string `json:"pullLan"`
	Stat    string `json:"stat"`
}

// GB28181Config 保留原配置中的RTP地址和端口范围。
type GB28181Config struct {
	InternalIP   string `json:"internalIp"`
	PublicIP     string `json:"publicIp"`
	RTPPortBegin int    `json:"rtpPortBegin"`
	RTPPortEnd   int    `json:"rtpPortEnd"`
}

// CodecConfig 保存外部codec执行器及设备源映射配置。
type CodecConfig struct {
	Binary             string `json:"binary"`
	DeviceFile         string `json:"deviceFile"`
	StartupGrace       string `json:"startupGrace"`
	PublishTimeout     string `json:"publishTimeout"`
	AllowRequestSource bool   `json:"allowRequestSource"`
}

// SecurityConfig 控制是否强制Swagger声明的X-Subject-Saas请求头。
type SecurityConfig struct {
	RequireSubjectSaas bool `json:"requireSubjectSaas"`
}

// Load 从VMS_CONFIG指定文件加载配置，并应用少量部署环境变量覆盖。
func Load() (Config, error) {
	path := strings.TrimSpace(os.Getenv("VMS_CONFIG"))
	if path == "" {
		path = "config/server.json"
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read vms config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(body, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode vms config: %w", err)
	}
	if value := strings.TrimSpace(os.Getenv("VMS_SERVER_IP")); value != "" {
		cfg.ServerIP = value
	}
	if value := strings.TrimSpace(os.Getenv("VMS_SERVER_PORT")); value != "" {
		port, parseErr := strconv.Atoi(value)
		if parseErr != nil {
			return Config{}, fmt.Errorf("invalid VMS_SERVER_PORT: %w", parseErr)
		}
		cfg.ServerPort = port
	}
	if value := strings.TrimSpace(os.Getenv("VMS_CODEC_BINARY")); value != "" {
		cfg.Codec.Binary = value
	}
	if value := strings.TrimSpace(os.Getenv("VMS_DEVICE_FILE")); value != "" {
		cfg.Codec.DeviceFile = value
	}
	applyStringOverride(&cfg.PaaS.Push, "VMS_PAAS_PUSH")
	applyStringOverride(&cfg.PaaS.PushLAN, "VMS_PAAS_PUSH_LAN")
	applyStringOverride(&cfg.PaaS.Pull, "VMS_PAAS_PULL")
	applyStringOverride(&cfg.PaaS.PullLAN, "VMS_PAAS_PULL_LAN")
	applyStringOverride(&cfg.PaaS.Stat, "VMS_PAAS_STAT")
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate 拒绝无法安全启动或无法生成媒体地址的配置。
func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" || strings.TrimSpace(c.ServerIP) == "" || c.ServerPort < 1 || c.ServerPort > 65535 {
		return fmt.Errorf("invalid vms server identity or address")
	}
	if strings.TrimSpace(c.PaaS.Push) == "" || strings.TrimSpace(c.PaaS.PushLAN) == "" || strings.TrimSpace(c.PaaS.Pull) == "" || strings.TrimSpace(c.PaaS.PullLAN) == "" || strings.TrimSpace(c.PaaS.Stat) == "" {
		return fmt.Errorf("vms paas push/pull addresses are required")
	}
	if strings.TrimSpace(c.Codec.Binary) == "" || strings.TrimSpace(c.Codec.DeviceFile) == "" {
		return fmt.Errorf("vms codec binary and device file are required")
	}
	if _, err := c.CodecStartupGrace(); err != nil {
		return err
	}
	if _, err := c.CodecPublishTimeout(); err != nil {
		return err
	}
	return nil
}

// CodecPublishTimeout 解析等待live_server出现publisher的最长时间。
func (c Config) CodecPublishTimeout() (time.Duration, error) {
	duration, err := time.ParseDuration(strings.TrimSpace(c.Codec.PublishTimeout))
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("invalid codec publishTimeout %q", c.Codec.PublishTimeout)
	}
	return duration, nil
}

// applyStringOverride 使用非空环境变量覆盖部署地址。
func applyStringOverride(target *string, name string) {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		*target = value
	}
}

// CodecStartupGrace 解析外部codec启动后的快速失败观察时间。
func (c Config) CodecStartupGrace() (time.Duration, error) {
	duration, err := time.ParseDuration(strings.TrimSpace(c.Codec.StartupGrace))
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("invalid codec startupGrace %q", c.Codec.StartupGrace)
	}
	return duration, nil
}

// Address 返回HTTP服务监听地址。
func (c Config) Address() string { return c.ServerIP + ":" + strconv.Itoa(c.ServerPort) }
