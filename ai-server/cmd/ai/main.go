// Package main 启动与VMS、VDM同级部署的独立AI对接服务。
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"webmims-ai-server/internal/config"
	"webmims-ai-server/internal/database"
	"webmims-ai-server/internal/ingest"
	"webmims-ai-server/internal/judge"
	"webmims-ai-server/internal/server"
	"webmims-ai-server/internal/task"
)

// main 加载配置（含旧MIMS jobType到analysis映射）、连接数据库、装配Gin路由并处理优雅退出。
// 对外HTTP路由：GET /health、/internal/ai/tasks 的 POST/GET/DELETE、/internal/ai/detections（HTTP 形式结果接入）、
// /internal/ai/alarms/stream（前端告警广播）。
// 另有与 mims 一致的 WebSocket 检测结果接入：每个通道独立监听 wsBasePort+channelNum 端口。
func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	log, _ := zap.NewProduction()
	defer log.Sync()
	db, err := database.Open(context.Background(), cfg.MySQL)
	if err != nil {
		log.Fatal("AI服务数据库初始化失败", zap.Error(err))
	}
	defer db.Close()
	timeout, _ := cfg.Timeout()
	repo := task.NewRepository(db)
	media := task.NewMediaClient(timeout, cfg.Media.ManageBase, cfg.Media.HTTPFLVBase, cfg.Media.HLSBase)
	// 服务器模式按旧WebMims /vms/video规则准备设备取流参数；正式AI地址和HTTP协议未审核前不发送请求。
	service := task.NewService(repo, media, cfg.AlgorithmMapping)
	handler := task.NewHandler(service, log)

	// 加载启用的行为任务，初始化二判运行时（结果接入与告警闭环的核心）。
	sse := ingest.NewSSEHub()
	saver := &ingest.FileImageSaver{Dir: cfg.PhotosDir}
	hub := ingest.NewHub(repo, saver, sse, log, cfg.WSBasePort)
	if details, err := repo.LoadActiveJobs(context.Background()); err != nil {
		log.Warn("加载活跃行为任务失败，告警闭环将不可用", zap.Error(err))
	} else {
		jobConfigs := make([]judge.JobConfig, 0, len(details))
		for _, d := range details {
			algCode, ok := cfg.AlgorithmMapping[d.JobType]
			if !ok {
				log.Warn("行为任务缺少算法码映射，已跳过", zap.String("jobType", d.JobType))
				continue
			}
			jobConfigs = append(jobConfigs, judge.JobConfig{
				JobID:            d.JobID,
				DeviceUUID:       d.DeviceUUID,
				JobType:          d.JobType,
				AlgCode:          algCode,
				AreaCoordinate:   d.AreaCoordinate,
				ExecWeek:         d.ExecWeek,
				ExecTime:         d.ExecTime,
				IllegalThreshold: d.IllegalThreshold,
				IllegalConfirm:   d.IllegalConfirm,
				RepeatTime:       d.RepeatTime,
				Sensitivity:      d.Sensitivity,
				Enable:           d.Enable,
				DeviceIP:         d.Device.IP,
				DeviceName:       d.Device.DeviceName,
				Channel:          d.Device.ChannelNum,
			})
		}
		hub.LoadJobs(jobConfigs)
		log.Info("已加载二判任务", zap.Int("count", len(jobConfigs)))
	}

	// 按 mims 契约：每个通道独立 WebSocket 监听端口 = wsBasePort + channelNum。
	var wsServers []*http.Server
	for _, ch := range hub.Channels() {
		port := cfg.WSBasePort + ch
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err != nil {
			log.Error("启动WebSocket监听失败", zap.Int("channel", ch), zap.Int("port", port), zap.Error(err))
			continue
		}
		srv := &http.Server{Handler: hub.WSChannelHandler(ch), ReadHeaderTimeout: 5 * time.Second}
		wsServers = append(wsServers, srv)
		go func(srv *http.Server, ln net.Listener) {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Error("WebSocket服务异常退出", zap.Error(err))
			}
		}(srv, ln)
		log.Info("WebSocket检测结果接入已启动", zap.Int("channel", ch), zap.Int("port", port))
	}

	engine := server.New("release", handler, hub, sse)
	httpServer := &http.Server{Addr: cfg.Address(), Handler: engine, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Info("独立AI对接服务启动", zap.String("address", cfg.Address()))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("独立AI对接服务异常退出", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, srv := range wsServers {
		_ = srv.Shutdown(ctx)
	}
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error("独立AI对接服务停止失败", zap.Error(err))
	}
}
