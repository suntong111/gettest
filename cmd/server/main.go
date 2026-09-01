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
	"webmims-api/config"
	"webmims-api/internal/alarmquery"
	"webmims-api/internal/area"
	"webmims-api/internal/auth"
	"webmims-api/internal/auxiliary"
	"webmims-api/internal/behaviorjob"
	"webmims-api/internal/database"
	"webmims-api/internal/device"
	"webmims-api/internal/hardwareextension"
	"webmims-api/internal/homepage"
	"webmims-api/internal/logger"
	"webmims-api/internal/logmanage"
	"webmims-api/internal/machineposition"
	appmiddleware "webmims-api/internal/middleware"
	"webmims-api/internal/preset"
	"webmims-api/internal/ptz"
	"webmims-api/internal/realtime"
	"webmims-api/internal/router"
	"webmims-api/internal/screenasset"
	"webmims-api/internal/screenconfig"
	"webmims-api/internal/screentitle"
	"webmims-api/internal/screenvideo"
	"webmims-api/internal/systemset"
	"webmims-api/internal/useradmin"
	"webmims-api/internal/usersplit"
	"webmims-api/internal/video"
	"webmims-api/internal/videosplit"
	"webmims-api/internal/vmsnode"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	log, err := logger.New(cfg.Server.Mode)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	db, err := database.Open(context.Background(), cfg.MySQL)
	if err != nil {
		log.Fatal("database initialization failed", zap.Error(err))
	}
	defer db.Close()

	deviceRepo := device.NewRepository(db)
	ptzRepo := ptz.NewRepository(db)
	ptzClient := ptz.NewONVIFClient(cfg.ONVIF.RequestTimeout)
	ptzLogic := ptz.NewLogic(ptzRepo, ptzClient)
	presetRepo := preset.NewRepository(db)
	presetLogic := preset.NewLogic(presetRepo, preset.NewONVIFReaderAdapter(ptzClient))
	auxiliaryRepo := auxiliary.NewRepository(db)
	auxiliaryLogic := auxiliary.NewLogic(auxiliaryRepo, auxiliary.NewONVIFCommanderAdapter(ptzClient))
	vmsNodeRepo := vmsnode.NewRepository(db)
	vmsNodeLogic := vmsnode.NewLogic(vmsNodeRepo, cfg.VMSNodes)
	videoRepo := video.NewRepository(db)
	videoLogic := video.NewLogic(videoRepo, video.NewVMSClient(cfg.VideoVMS))
	authRepo := auth.NewRepository(db)
	userAdminRepo := useradmin.NewRepository(db)
	areaRepo := area.NewRepository(db)
	alarmRepo := alarmquery.NewRepository(db)
	alarmLogic := alarmquery.NewLogic(alarmRepo, log)
	screenTitleRepo := screentitle.NewRepository(db)
	screenTitleLogic := screentitle.NewLogic(screenTitleRepo)
	videoSplitRepo := videosplit.NewRepository(db)
	videoSplitLogic := videosplit.NewLogic(videoSplitRepo)
	userSplitRepo := usersplit.NewRepository(db)
	userSplitLogic := usersplit.NewLogic(userSplitRepo)
	screenVideoRepo := screenvideo.NewRepository(db)
	screenVideoLogic := screenvideo.NewLogic(screenVideoRepo)
	systemSetRepo := systemset.NewRepository(db)
	systemSetLogic := systemset.NewLogic(systemSetRepo)
	logManageRepo := logmanage.NewRepository(db)
	logManageLogic := logmanage.NewLogic(logManageRepo)
	screenConfigRepo := screenconfig.NewRepository(db)
	screenConfigLogic := screenconfig.NewLogic(screenConfigRepo, screenconfig.NewStorage(cfg.ScreenConfig.Directory))
	machinePositionRepo := machineposition.NewRepository(db)
	machinePositionLogic := machineposition.NewLogic(machinePositionRepo)
	behaviorJobRepo := behaviorjob.NewRepository(db)
	behaviorJobLogic := behaviorjob.NewLogic(
		behaviorJobRepo,
		behaviorjob.NewONVIFCapturer(cfg.ONVIF.RequestTimeout*3),
		behaviorjob.NewFilePhotoStorage("data/photos/cap"),
	)
	homepageRepo := homepage.NewRepository(db)
	homepageLogic := homepage.NewLogic(homepageRepo)
	realtimeRepo := realtime.NewRepository(db)
	realtimeLogic := realtime.NewLogic(realtimeRepo, machinePositionLogic, log)
	realtimeHandler := realtime.NewHandler(realtimeLogic, log)
	screenAssetLogic := screenasset.NewLogic("data/photos/screen")
	screenAssetHandler := screenasset.NewHandler(screenAssetLogic, log)
	hardwareExtensionRepo := hardwareextension.NewRepository(db)
	hardwareExtensionLogic := hardwareextension.NewLogic(hardwareExtensionRepo)
	hardwareExtensionHandler := hardwareextension.NewHandler(hardwareExtensionLogic, log)
	deviceLogic := device.NewLogic(deviceRepo)
	engine := router.New(cfg.Server.Mode, log,
		logmanage.AuditLogger(logManageRepo, log),
		auth.NewHandler(authRepo, auth.NewTokenIssuer(cfg.Auth.SigningKey, cfg.Auth.Expire), log),
		device.NewHandler(deviceLogic, log),
		vmsnode.NewHandler(vmsNodeLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"300", "800", "810"}, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "300", log),
		ptz.NewHandler(ptzLogic, log, cfg.ONVIF.RequestTimeout*4),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"200", "800", "810"}, log),
		preset.NewHandler(presetLogic, log, cfg.ONVIF.RequestTimeout*4),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"200", "800", "810"}, log),
		auxiliary.NewHandler(auxiliaryLogic, log, cfg.ONVIF.RequestTimeout*4),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"200", "800", "810"}, log),
		video.NewHandler(videoLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"200", "800", "810"}, log),
		useradmin.NewHandler(userAdminRepo, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "100", log),
		area.NewHandler(areaRepo, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"200", "800", "810"}, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "200", log),
		alarmquery.NewHandler(alarmLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"600", "800", "810"}, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "900", log),
		screentitle.NewHandler(screenTitleLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"500", "800", "810"}, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "500", log),
		videosplit.NewHandler(videoSplitLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"500", "810"}, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "500", log),
		usersplit.NewHandler(userSplitLogic, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "810", log),
		screenvideo.NewHandler(screenVideoLogic, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "810", log),
		systemset.NewHandler(systemSetLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"500", "810"}, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "500", log),
		logmanage.NewHandler(logManageLogic, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "700", log),
		screenconfig.NewHandler(screenConfigLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"200", "800"}, log),
		appmiddleware.RequireRight(db, cfg.Auth.SigningKey, "200", log),
		machineposition.NewHandler(machinePositionLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"800", "810"}, log),
		behaviorjob.NewHandler(behaviorJobLogic, log),
		homepage.NewHandler(homepageLogic, log),
		appmiddleware.RequireAnyRight(db, cfg.Auth.SigningKey, []string{"200", "800", "810"}, log),
		realtimeHandler,
		screenAssetHandler,
		hardwareExtensionHandler,
	)
	runtimeContext, stopRuntime := context.WithCancel(context.Background())
	defer stopRuntime()
	go realtimeLogic.Run(runtimeContext)
	go device.RunOnlineCheck(runtimeContext, deviceRepo, cfg.ONVIF.RequestTimeout, log)
	server := &http.Server{Addr: cfg.Server.Address, Handler: engine, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Info("http server starting", zap.String("address", cfg.Server.Address))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("http server stopped unexpectedly", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	stopRuntime()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Error("http server shutdown failed", zap.Error(err))
	}
	log.Info("http server stopped")
}
