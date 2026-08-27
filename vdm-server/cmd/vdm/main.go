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

	"webmims-vdm/internal/config"
	"webmims-vdm/internal/device"
	vdmlog "webmims-vdm/internal/logger"
	"webmims-vdm/internal/media"
	"webmims-vdm/internal/playback"
	"webmims-vdm/internal/server"
	"webmims-vdm/internal/voice"
	"webmims-vdm/internal/ws"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	logger, closer, err := vdmlog.New(cfg.LogPath)
	if err != nil {
		log.Fatal(err)
	}
	defer closer.Close()
	store, err := voice.NewStore(cfg.Data.VoiceDir, cfg.Data.MetadataFile)
	if err != nil {
		logger.Fatal(err)
	}
	hub := ws.NewHub(cfg.Limits.WebSocketMaxFrameBytes, logger)
	hikvision, hikvisionErr := device.NewHikvisionDriver(cfg.Hardware.HikvisionSDKPath)
	if hikvisionErr != nil {
		logger.Printf("Hikvision SDK disabled: %v", hikvisionErr)
	}
	hardware := device.NewManager(hikvision, cfg.Hardware.HikvisionSDKPort)
	voiceService := voice.NewService(hardware, store, hub.Broadcast)
	hub.SetHandlers(voiceService.AttachWebSocket, voiceService.WritePCM, voiceService.DetachWebSocket)
	mediaRegistry := media.NewRegistry()
	playbackService := playback.NewService(hardware, mediaRegistry, cfg.Hardware.FFmpegPath, cfg.Live.Pull)
	mainServer := &http.Server{
		Addr:              cfg.Address(),
		Handler:           server.NewAPI(store, hub, voiceService, playbackService, cfg.Limits.UploadMaxBytes, logger),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	mediaServer := &http.Server{
		Addr:              cfg.Live.HTTPFLVAddr,
		Handler:           mediaRegistry.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errorsCh := make(chan error, 2)
	go func() {
		logger.Printf("VDM HTTP listen on %s", cfg.Address())
		errorsCh <- mainServer.ListenAndServe()
	}()
	go func() {
		logger.Printf("VDM HTTP-FLV listen on %s", cfg.Live.HTTPFLVAddr)
		errorsCh <- mediaServer.ListenAndServe()
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	select {
	case signalValue := <-signals:
		logger.Printf("shutdown signal=%s", signalValue)
	case serveErr := <-errorsCh:
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Printf("server failed: %v", serveErr)
		}
	}
	hub.Close()
	_ = voiceService.Close()
	_ = hardware.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = mainServer.Shutdown(ctx)
	_ = mediaServer.Shutdown(ctx)
}
