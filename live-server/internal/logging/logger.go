// Package logging 创建 live_server 使用的结构化 zap 日志。
package logging

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// New 创建同时写控制台和滚动文件的 zap Logger，并返回可动态修改的日志级别。
func New(path string, maxBytes, backups int) (*zap.Logger, zap.AtomicLevel, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, zap.AtomicLevel{}, err
	}
	maxMB := maxBytes / (1024 * 1024)
	if maxMB < 1 {
		maxMB = 1
	}
	level := zap.NewAtomicLevelAt(zap.InfoLevel)
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	file := zapcore.AddSync(&lumberjack.Logger{Filename: path, MaxSize: maxMB, MaxBackups: backups, Compress: true})
	core := zapcore.NewTee(
		zapcore.NewCore(zapcore.NewJSONEncoder(encoderConfig), file, level),
		zapcore.NewCore(zapcore.NewConsoleEncoder(encoderConfig), zapcore.AddSync(os.Stdout), level),
	)
	return zap.New(core, zap.AddCaller()), level, nil
}
