package config

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

// Config 保留原 live_server 的公开配置结构，并增加独立的 ZLMediaKit 连接配置。
type Config struct {
	AppName      string           `json:"appName"`
	ServerScheme string           `json:"serverScheme"`
	ServerIP     string           `json:"serverIp"`
	ServerPort   int              `json:"serverPort"`
	LogPath      string           `json:"logPath"`
	LogSize      int              `json:"logSize"`
	LogBackup    int              `json:"logBackup"`
	Live         LiveConfig       `json:"live"`
	ZLMediaKit   ZLMediaKitConfig `json:"zlmediakit"`
}

type LiveConfig struct {
	Storage     string `json:"storage"`
	RTMPAddr    string `json:"rtmpAddr"`
	HTTPFLVAddr string `json:"httpFlvAddr"`
	HLSAddr     string `json:"hlsAddr"`
	ManageAddr  string `json:"manageAddr"`
}

type ZLMediaKitConfig struct {
	APIBase        string `json:"apiBase"`
	MediaHTTPBase  string `json:"mediaHttpBase"`
	SecretFile     string `json:"secretFile"`
	VHost          string `json:"vhost"`
	App            string `json:"app"`
	RTSPPublicBase string `json:"rtspPublicBase"`
	RTMPPublicBase string `json:"rtmpPublicBase"`
	RequestTimeout string `json:"requestTimeout"`
	ReadyTimeout   string `json:"readyTimeout"`
	RetryCount     int    `json:"retryCount"`
	RTPType        int    `json:"rtpType"`
}

func Load(path string) (Config, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read live-server1 config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(body, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode live-server1 config: %w", err)
	}
	applyOverride(&cfg.ZLMediaKit.APIBase, "LIVE_SERVER1_ZLM_API_BASE")
	applyOverride(&cfg.ZLMediaKit.MediaHTTPBase, "LIVE_SERVER1_ZLM_MEDIA_HTTP_BASE")
	applyOverride(&cfg.ZLMediaKit.SecretFile, "LIVE_SERVER1_ZLM_SECRET_FILE")
	applyOverride(&cfg.ZLMediaKit.RTSPPublicBase, "LIVE_SERVER1_RTSP_PUBLIC_BASE")
	applyOverride(&cfg.ZLMediaKit.RTMPPublicBase, "LIVE_SERVER1_RTMP_PUBLIC_BASE")
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" || c.ServerPort < 1 || c.ServerPort > 65535 {
		return fmt.Errorf("invalid live-server1 identity")
	}
	for _, address := range []string{c.Live.RTMPAddr, c.Live.HTTPFLVAddr, c.Live.HLSAddr, c.Live.ManageAddr, c.AdminAddr()} {
		if _, _, err := net.SplitHostPort(address); err != nil {
			return fmt.Errorf("invalid listen address %q: %w", address, err)
		}
	}
	for name, raw := range map[string]string{"apiBase": c.ZLMediaKit.APIBase, "mediaHttpBase": c.ZLMediaKit.MediaHTTPBase, "rtspPublicBase": c.ZLMediaKit.RTSPPublicBase, "rtmpPublicBase": c.ZLMediaKit.RTMPPublicBase} {
		parsed, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("invalid zlmediakit %s", name)
		}
	}
	if c.ZLMediaKit.SecretFile == "" || c.ZLMediaKit.VHost == "" || c.ZLMediaKit.App == "" {
		return fmt.Errorf("zlmediakit secretFile, vhost and app are required")
	}
	if c.ZLMediaKit.RTPType < 0 || c.ZLMediaKit.RTPType > 2 {
		return fmt.Errorf("invalid zlmediakit rtpType")
	}
	if _, err := c.ZLMediaKit.RequestDuration(); err != nil {
		return err
	}
	if _, err := c.ZLMediaKit.ReadyDuration(); err != nil {
		return err
	}
	return nil
}

func (c Config) AdminAddr() string {
	return net.JoinHostPort(c.ServerIP, fmt.Sprintf("%d", c.ServerPort))
}

func (c ZLMediaKitConfig) RequestDuration() (time.Duration, error) {
	return positiveDuration(c.RequestTimeout, "requestTimeout")
}

func (c ZLMediaKitConfig) ReadyDuration() (time.Duration, error) {
	return positiveDuration(c.ReadyTimeout, "readyTimeout")
}

func positiveDuration(raw, name string) (time.Duration, error) {
	duration, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("invalid zlmediakit %s", name)
	}
	return duration, nil
}

func applyOverride(target *string, name string) {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		*target = value
	}
}
