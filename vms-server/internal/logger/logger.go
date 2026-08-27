// Package logger 创建同时写控制台和轮转文件的VMS zap日志。
package logger

import (
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"webmims-vms/internal/config"
)

// New 按原logPath、logSize和logBackup配置创建结构化日志。
func New(cfg config.Config) (*zap.Logger, error) {
	path := filepath.Clean(cfg.LogPath)
	if path == "." || path == "" {
		return nil, fmt.Errorf("invalid logPath")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}
	maxSizeMB := cfg.LogSize / (1024 * 1024)
	if maxSizeMB < 1 {
		maxSizeMB = 1
	}
	backups := cfg.LogBackup
	if backups < 1 {
		backups = 1
	}
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoder := zapcore.NewJSONEncoder(encoderConfig)
	fileWriter := zapcore.AddSync(&lumberjack.Logger{Filename: path, MaxSize: maxSizeMB, MaxBackups: backups, Compress: true})
	consoleWriter := zapcore.Lock(os.Stderr)
	core := zapcore.NewTee(
		zapcore.NewCore(encoder, fileWriter, zap.InfoLevel),
		zapcore.NewCore(encoder, consoleWriter, zap.InfoLevel),
	)
	return zap.New(core, zap.AddCaller()), nil
}
