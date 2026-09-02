// Package main 启动与VMS、VDM同级部署的独立AI对接服务。
package main

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"webmims-ai-server/internal/config"
	"webmims-ai-server/internal/database"
	"webmims-ai-server/internal/server"
	"webmims-ai-server/internal/task"
)

// main 加载配置（含旧MIMS jobType到analysis映射）、连接数据库、装配Gin路由并处理优雅退出。
// 对外路由为GET /health以及/internal/ai/tasks的POST、GET、DELETE，具体语义在server.New注册处注释。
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
	engine := server.New("release", handler)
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
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Error("独立AI对接服务停止失败", zap.Error(err))
	}
}
