package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"webmims-live-zlm/internal/compat"
	"webmims-live-zlm/internal/config"
	"webmims-live-zlm/internal/control"
	"webmims-live-zlm/internal/zlm"
)

func main() {
	configPath := os.Getenv("LIVE_SERVER1_CONFIG")
	if configPath == "" {
		configPath = "config/server.conf"
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatal(err)
	}
	client, err := zlm.New(cfg.ZLMediaKit)
	if err != nil {
		log.Fatal(err)
	}
	controller := control.New(cfg, client)
	flv, err := compat.NewFLVProxy(cfg.ZLMediaKit.MediaHTTPBase)
	if err != nil {
		log.Fatal(err)
	}
	hls, err := compat.NewHLSProxy(cfg.ZLMediaKit.MediaHTTPBase)
	if err != nil {
		log.Fatal(err)
	}
	servers := []*http.Server{
		{Addr: cfg.Live.HTTPFLVAddr, Handler: flv, ReadHeaderTimeout: 5 * time.Second},
		{Addr: cfg.Live.HLSAddr, Handler: hls, ReadHeaderTimeout: 5 * time.Second},
		{Addr: cfg.Live.ManageAddr, Handler: compat.NewManageHandler(controller), ReadHeaderTimeout: 5 * time.Second},
		{Addr: cfg.AdminAddr(), Handler: compat.NewAdminHandler(), ReadHeaderTimeout: 5 * time.Second},
	}
	errChannel := make(chan error, len(servers))
	for _, server := range servers {
		go func(server *http.Server) {
			if serveErr := server.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				errChannel <- serveErr
			}
		}(server)
	}
	log.Printf("live-server1 compatibility layer started: flv=%s hls=%s manage=%s admin=%s", cfg.Live.HTTPFLVAddr, cfg.Live.HLSAddr, cfg.Live.ManageAddr, cfg.AdminAddr())
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errChannel:
		log.Printf("live-server1 listener failed: %v", err)
	case <-stop:
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = controller.StopAll(ctx)
	for _, server := range servers {
		_ = server.Shutdown(ctx)
	}
}
