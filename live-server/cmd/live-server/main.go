// Command live-server 启动独立 RTMP、HTTP-FLV、HLS 和状态服务。
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"webmims-live/internal/config"
	"webmims-live/internal/logging"
	"webmims-live/internal/media"
)

// main 加载原格式配置，初始化 zap，并在 SIGINT/SIGTERM 时关闭监听器。
func main() {
	configPath := os.Getenv("LIVE_SERVER_CONFIG")
	if configPath == "" {
		configPath = "config/server.conf"
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatal(err)
	}
	logger, logLevel, err := logging.New(cfg.LogPath, cfg.LogSize, cfg.LogBackup)
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if err := media.New(cfg, logger, logLevel).Run(ctx); err != nil {
		logger.Fatal("live server stopped", zap.Error(err))
	}
}
