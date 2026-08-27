package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Server       ServerConfig
	MySQL        MySQLConfig
	VideoVMS     VideoVMSConfig
	VMSNodes     VMSNodeConfig
	ONVIF        ONVIFConfig
	Auth         AuthConfig
	ScreenConfig ScreenConfig
}

// ONVIFConfig 保存当前 Gin 直连摄像机时每次 SOAP 请求的超时。
type ONVIFConfig struct {
	RequestTimeout time.Duration
}

// VMSNodeConfig 保存原 webMims 配置中的视频 VMS 与图片 IMS 节点列表。
type VMSNodeConfig struct {
	Photo []string
}

// ScreenConfig 保存组态页面 JSON 文件的本地目录配置。
type ScreenConfig struct {
	Directory string
}

type AuthConfig struct {
	SigningKey string
	Expire     time.Duration
}

// VideoVMSConfig 保存Gin调用独立VMS的部署参数。
type VideoVMSConfig struct {
	SubjectSaaS    string
	RequestTimeout time.Duration
}

type ServerConfig struct {
	Address string
	Mode    string
}

type MySQLConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func Load() (Config, error) {
	port, err := envInt("MYSQL_PORT", 3306)
	if err != nil {
		return Config{}, err
	}
	maxOpen, err := envInt("MYSQL_MAX_OPEN_CONNS", 20)
	if err != nil {
		return Config{}, err
	}
	maxIdle, err := envInt("MYSQL_MAX_IDLE_CONNS", 10)
	if err != nil {
		return Config{}, err
	}
	onvifTimeout, err := envDuration("ONVIF_REQUEST_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}
	vmsTimeout, err := envDuration("VIDEO_VMS_REQUEST_TIMEOUT", 15*time.Second)
	if err != nil {
		return Config{}, err
	}
	return Config{
		Server: ServerConfig{
			Address: env("SERVER_ADDRESS", ":8092"),
			Mode:    env("GIN_MODE", "debug"),
		},
		MySQL: MySQLConfig{
			Host:            env("MYSQL_HOST", "127.0.0.1"),
			Port:            port,
			User:            env("MYSQL_USER", "root"),
			Password:        os.Getenv("MYSQL_PASSWORD"),
			Database:        env("MYSQL_DATABASE", "webmimsdb"),
			MaxOpenConns:    maxOpen,
			MaxIdleConns:    maxIdle,
			ConnMaxLifetime: 30 * time.Minute,
		},
		VideoVMS: VideoVMSConfig{
			SubjectSaaS:    env("VIDEO_VMS_SUBJECT_SAAS", "webMims"),
			RequestTimeout: vmsTimeout,
		},
		VMSNodes: VMSNodeConfig{
			Photo: envCSV("PHOTO_IMS_URLS", "127.0.0.1:6622,192.168.1.185:6622,192.168.1.186:6622"),
		},
		ONVIF: ONVIFConfig{RequestTimeout: onvifTimeout},
		Auth: AuthConfig{
			SigningKey: env("AUTH_SIGNING_KEY", "StYU3^^R*EooLEqguuPnTeS9tSzhe9gn"),
			Expire:     30 * 24 * time.Hour,
		},
		ScreenConfig: ScreenConfig{
			Directory: env("SCREEN_CONFIG_DIR", "data/screen-config"),
		},
	}, nil
}

// envDuration 读取 Go duration 格式环境变量，并拒绝零值和负值。
func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid %s duration %q", key, value)
	}
	return parsed, nil
}

// envCSV 读取逗号分隔配置，去除空白、空节点和重复节点并保持原顺序。
func envCSV(key, fallback string) []string {
	raw := env(key, fallback)
	result := make([]string, 0)
	seen := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

// envBool 读取布尔环境变量，并在格式错误时阻止服务带错误配置启动。
func envBool(key string, fallback bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}
