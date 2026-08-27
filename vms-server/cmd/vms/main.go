package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"webmims-vms/internal/config"
	"webmims-vms/internal/live"
	"webmims-vms/internal/logger"
	"webmims-vms/internal/server"
)

// main 装配独立VMS控制服务，并在退出时回收全部codec进程。
func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	log, err := logger.New(cfg)
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	resolver, err := live.NewFileResolver(cfg.Codec.DeviceFile, cfg.Codec.AllowRequestSource)
	if err != nil {
		log.Fatal("device source resolver initialization failed", zap.Error(err))
	}
	startupGrace, _ := cfg.CodecStartupGrace()
	publishTimeout, _ := cfg.CodecPublishTimeout()
	launcher := live.NewCommandLauncher(cfg.Codec.Binary, startupGrace, log)
	verifier := live.NewHTTPPublisherVerifier(cfg.PaaS.Stat, publishTimeout)
	service := live.NewService(cfg, resolver, launcher, log, verifier)
	handler := live.NewHandler(service, log)
	router := server.NewRouter(handler, service, log, cfg.Security.RequireSubjectSaas)
	httpServer := &http.Server{Addr: cfg.Address(), Handler: router, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Info("vms server starting", zap.String("address", cfg.Address()))
		if serveErr := httpServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Fatal("vms server stopped unexpectedly", zap.Error(serveErr))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	service.StopAll()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error("vms server graceful shutdown failed", zap.Error(err))
	}
}
