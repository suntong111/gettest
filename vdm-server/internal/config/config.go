// Package config loads the JSON configuration used by the reproduced VDM service.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config retains the externally visible fields from the original server.conf
// and adds explicit paths and limits needed by the source reproduction.
type Config struct {
	AppName      string         `json:"appName"`
	ServerScheme string         `json:"serverScheme"`
	ServerIP     string         `json:"serverIp"`
	ServerPort   int            `json:"serverPort"`
	LogPath      string         `json:"logPath"`
	LogSize      int            `json:"logSize"`
	LogBackup    int            `json:"logBackup"`
	Live         LiveConfig     `json:"live"`
	Data         DataConfig     `json:"data"`
	Limits       LimitsConfig   `json:"limits"`
	Hardware     HardwareConfig `json:"hardware"`
}

// LiveConfig controls the companion HTTP-FLV listener and public playback base URL.
type LiveConfig struct {
	HTTPFLVAddr string `json:"httpFlvAddr"`
	Pull        string `json:"pull"`
}

// DataConfig controls persistent voice files and their metadata index.
type DataConfig struct {
	VoiceDir     string `json:"voiceDir"`
	MetadataFile string `json:"metadataFile"`
}

// LimitsConfig bounds multipart uploads and WebSocket frames.
type LimitsConfig struct {
	UploadMaxBytes         int64 `json:"uploadMaxBytes"`
	WebSocketMaxFrameBytes int64 `json:"websocketMaxFrameBytes"`
}

// HardwareConfig 配置厂商 SDK 运行目录和不修改前端时的端口适配。
type HardwareConfig struct {
	HikvisionSDKPath string `json:"hikvisionSdkPath"`
	HikvisionSDKPort int    `json:"hikvisionSdkPort"`
	FFmpegPath       string `json:"ffmpegPath"`
}

// Load reads VDM_CONFIG (default config/server.json) and applies deployment overrides.
func Load() (Config, error) {
	path := strings.TrimSpace(os.Getenv("VDM_CONFIG"))
	if path == "" {
		path = "config/server.json"
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read vdm config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(body, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode vdm config: %w", err)
	}
	applyString(&cfg.ServerIP, "VDM_SERVER_IP")
	applyString(&cfg.Live.HTTPFLVAddr, "VDM_HTTP_FLV_ADDR")
	applyString(&cfg.Live.Pull, "VDM_PULL")
	applyString(&cfg.Data.VoiceDir, "VDM_VOICE_DIR")
	applyString(&cfg.Data.MetadataFile, "VDM_METADATA_FILE")
	applyString(&cfg.Hardware.HikvisionSDKPath, "VDM_HIKVISION_SDK_PATH")
	applyString(&cfg.Hardware.FFmpegPath, "VDM_FFMPEG_PATH")
	if value := strings.TrimSpace(os.Getenv("VDM_SERVER_PORT")); value != "" {
		port, parseErr := strconv.Atoi(value)
		if parseErr != nil {
			return Config{}, fmt.Errorf("invalid VDM_SERVER_PORT: %w", parseErr)
		}
		cfg.ServerPort = port
	}
	if value := strings.TrimSpace(os.Getenv("VDM_HIKVISION_SDK_PORT")); value != "" {
		port, parseErr := strconv.Atoi(value)
		if parseErr != nil {
			return Config{}, fmt.Errorf("invalid VDM_HIKVISION_SDK_PORT: %w", parseErr)
		}
		cfg.Hardware.HikvisionSDKPort = port
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate rejects configurations that cannot safely serve the compatibility API.
func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" || strings.TrimSpace(c.ServerIP) == "" || c.ServerPort < 1 || c.ServerPort > 65535 {
		return fmt.Errorf("invalid vdm identity or HTTP address")
	}
	if strings.TrimSpace(c.Live.HTTPFLVAddr) == "" || strings.TrimSpace(c.Live.Pull) == "" {
		return fmt.Errorf("vdm HTTP-FLV address and pull URL are required")
	}
	if strings.TrimSpace(c.Data.VoiceDir) == "" || strings.TrimSpace(c.Data.MetadataFile) == "" {
		return fmt.Errorf("vdm voice paths are required")
	}
	if c.Limits.UploadMaxBytes <= 0 || c.Limits.WebSocketMaxFrameBytes <= 0 {
		return fmt.Errorf("vdm limits must be positive")
	}
	if c.Hardware.HikvisionSDKPort < 1 || c.Hardware.HikvisionSDKPort > 65535 {
		return fmt.Errorf("invalid Hikvision SDK port")
	}
	if strings.TrimSpace(c.Hardware.FFmpegPath) == "" {
		return fmt.Errorf("ffmpeg path is required")
	}
	return nil
}

// Address returns the main HTTP listener address.
func (c Config) Address() string { return c.ServerIP + ":" + strconv.Itoa(c.ServerPort) }

func applyString(target *string, name string) {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		*target = value
	}
}
