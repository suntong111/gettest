// Command nmm 启动独立 NMM 复现服务。
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"webmims-nmm/internal/config"
	"webmims-nmm/internal/logic"
	"webmims-nmm/internal/server"
)

// main 组装配置、日志、业务层、监测循环和 HTTP 服务。
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.LogPath), 0o755); err != nil {
		log.Fatal(err)
	}
	logFile, err := os.OpenFile(cfg.LogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()
	logger := log.New(logFile, "nmm ", log.Ldate|log.Ltime|log.Lmicroseconds|log.Lshortfile)
	service, err := logic.New(cfg.DataDir, logger)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := service.StartMonitor(ctx, cfg.Monitor); err != nil {
		log.Fatal(err)
	}
	httpServer := &http.Server{
		Addr:              cfg.Address(),
		Handler:           server.New(service, cfg.UploadMaxBytes, logger),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()
	logger.Printf("NMM 复现服务监听 %s", cfg.Address())
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
