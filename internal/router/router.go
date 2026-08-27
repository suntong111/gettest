package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"webmims-api/internal/alarmquery"
	"webmims-api/internal/area"
	"webmims-api/internal/auth"
	"webmims-api/internal/auxiliary"
	"webmims-api/internal/behaviorjob"
	"webmims-api/internal/device"
	"webmims-api/internal/hardwareextension"
	"webmims-api/internal/homepage"
	"webmims-api/internal/logmanage"
	"webmims-api/internal/machineposition"
	appmiddleware "webmims-api/internal/middleware"
	"webmims-api/internal/preset"
	"webmims-api/internal/ptz"
	"webmims-api/internal/realtime"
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

func New(mode string, log *zap.Logger, auditLogger gin.HandlerFunc, authHandler *auth.Handler, deviceHandler *device.Handler, vmsNodeHandler *vmsnode.Handler, deviceReadRBAC gin.HandlerFunc, deviceManageRBAC gin.HandlerFunc, ptzHandler *ptz.Handler, ptzRBAC gin.HandlerFunc, presetHandler *preset.Handler, presetRBAC gin.HandlerFunc, auxiliaryHandler *auxiliary.Handler, auxiliaryRBAC gin.HandlerFunc, videoHandler *video.Handler, videoRBAC gin.HandlerFunc, userAdminHandler *useradmin.Handler, userAdminRBAC gin.HandlerFunc, areaHandler *area.Handler, areaReadRBAC gin.HandlerFunc, areaRBAC gin.HandlerFunc, alarmHandler *alarmquery.Handler, alarmQueryRBAC gin.HandlerFunc, alarmHandleRBAC gin.HandlerFunc, screenTitleHandler *screentitle.Handler, screenTitleReadRBAC gin.HandlerFunc, screenTitleWriteRBAC gin.HandlerFunc, videoSplitHandler *videosplit.Handler, videoSplitReadRBAC gin.HandlerFunc, videoSplitWriteRBAC gin.HandlerFunc, userSplitHandler *usersplit.Handler, userSplitRBAC gin.HandlerFunc, screenVideoHandler *screenvideo.Handler, screenVideoRBAC gin.HandlerFunc, systemSetHandler *systemset.Handler, voiceFileReadRBAC gin.HandlerFunc, systemSetRBAC gin.HandlerFunc, logManageHandler *logmanage.Handler, logManageRBAC gin.HandlerFunc, screenConfigHandler *screenconfig.Handler, screenConfigReadRBAC gin.HandlerFunc, screenConfigWriteRBAC gin.HandlerFunc, machinePositionHandler *machineposition.Handler, machinePositionRBAC gin.HandlerFunc, behaviorJobHandler *behaviorjob.Handler, homepageHandler *homepage.Handler, homepageRBAC gin.HandlerFunc, realtimeHandler *realtime.Handler, screenAssetHandler *screenasset.Handler, hardwareExtensionHandler *hardwareextension.Handler) *gin.Engine {
	gin.SetMode(mode)
	r := gin.New()
	r.Use(appmiddleware.CORS(), appmiddleware.RequestLogger(log), appmiddleware.Recovery(log), auditLogger)
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	// /ws 是旧前端直接连接的普通 JSON WebSocket，只推送真实报警和定位变化。
	r.GET("/ws", realtimeHandler.Connect)
	webMims := r.Group("/webMims")
	webMims.GET("/login", authHandler.LegacyLogin)
	// 路径保留 /webMims 前缀以命中现有 Vue 代理；随机文件名可供 img 标签直接读取。
	webMims.GET("/photos/screen/:name", screenAssetHandler.File)
	// deviceManage 统一保护设备 CRUD 和 VMS 节点查询，要求设备管理权限 300。
	// GET /webMims/device 同时供设备管理、主页监控和点播监控读取。
	webMims.GET("/device", deviceReadRBAC, deviceHandler.List)
	deviceManage := webMims.Group("")
	deviceManage.Use(deviceManageRBAC)
	deviceManage.POST("/device", deviceHandler.Create)
	deviceManage.PUT("/device", deviceHandler.Update)
	deviceManage.DELETE("/device", deviceHandler.Delete)
	deviceManage.GET("/vms", vmsNodeHandler.List)
	// POST /webMims/ptz 由当前 Gin 内嵌 ONVIF Client 直连摄像机，不经过 VMS。
	webMims.POST("/ptz", ptzRBAC, ptzHandler.Move)
	// GET /webMims/preset 复用PTZ的ONVIF会话，实时读取摄像机预置位且不写数据库。
	webMims.GET("/preset", presetRBAC, presetHandler.List)
	// POST /webMims/preset 按前端cmd=move请求实时调用摄像机ONVIF GotoPreset。
	webMims.POST("/preset", presetRBAC, presetHandler.Move)
	// POST /webMims/auxiliary 按原程序调用ONVIF Device.SendAuxiliaryCommand控制雨刷和灯光。
	webMims.POST("/auxiliary", auxiliaryRBAC, auxiliaryHandler.Execute)
	// POST /webMims/video 是播放器使用的真实点播入口，与 /screen/video 窗口配置 CRUD 不同。
	webMims.POST("/video", videoRBAC, videoHandler.Play)
	admin := webMims.Group("")
	admin.Use(userAdminRBAC)
	admin.GET("/user", userAdminHandler.ListUsers)
	admin.POST("/user", userAdminHandler.CreateUser)
	admin.PUT("/user", userAdminHandler.UpdateUser)
	admin.DELETE("/user", userAdminHandler.DeleteUser)
	admin.GET("/role", userAdminHandler.ListRoles)
	admin.POST("/role", userAdminHandler.CreateRole)
	admin.PUT("/role", userAdminHandler.UpdateRole)
	admin.DELETE("/role", userAdminHandler.DeleteRole)
	admin.GET("/right", userAdminHandler.ListRights)

	// areaAdmin groups all areaManage endpoints under permission 200.
	// GET /webMims/place 同时供区域管理、主页监控和点播监控构建设备树。
	webMims.GET("/place", areaReadRBAC, areaHandler.List)
	areaAdmin := webMims.Group("")
	areaAdmin.Use(areaRBAC)
	// POST /webMims/place creates one area from the existing Vue form payload.
	areaAdmin.POST("/place", areaHandler.Create)
	// PUT /webMims/place updates the area identified by the JSON placeId field.
	areaAdmin.PUT("/place", areaHandler.Update)
	// DELETE /webMims/place?id={placeId} deletes an unused leaf area.
	areaAdmin.DELETE("/place", areaHandler.Delete)

	// alarmQuery groups every endpoint used by the independent alarmQuery page under right 600.
	alarmQuery := webMims.Group("")
	alarmQuery.Use(alarmQueryRBAC)
	// GET /webMims/taskData returns the filtered and paged alarm table.
	alarmQuery.GET("/taskData", alarmHandler.List)
	// PUT /webMims/taskData additionally requires right 900 because it changes handling state.
	alarmQuery.PUT("/taskData", alarmHandleRBAC, alarmHandler.Handle)
	// GET /webMims/taskDataExport returns the current filter result as an XLSX workbook.
	alarmQuery.GET("/taskDataExport", alarmHandler.Export)
	// GET /webMims/taskData/chartShows returns chart points grouped by the requested period.
	alarmQuery.GET("/taskData/chartShows", alarmHandler.ChartShows)
	// GET /webMims/taskData/todayAlarmLevel returns today's total and four level counters.
	alarmQuery.GET("/taskData/todayAlarmLevel", alarmHandler.TodayAlarmLevel)
	// GET /webMims/taskData/bigDataAnalysis returns a deterministic analysis summary.
	alarmQuery.GET("/taskData/bigDataAnalysis", alarmHandler.BigDataAnalysis)
	// GET /webMims/algorithm supplies the alarm-type select used by this page.
	alarmQuery.GET("/algorithm", alarmHandler.AlgorithmTypes)

	// screenTitle 是 /webMims/screen/title 独立 MVC 模块的路由组。
	screenTitle := webMims.Group("/screen/title")
	// GET 供系统设置、主页大屏和监控大屏读取，因此接受权限 500、800、810 中任意一个。
	screenTitle.GET("", screenTitleReadRBAC, screenTitleHandler.List)
	// POST 只允许拥有系统设置权限 500 的用户新增标题。
	screenTitle.POST("", screenTitleWriteRBAC, screenTitleHandler.Create)
	// PUT 只允许拥有系统设置权限 500 的用户修改标题。
	screenTitle.PUT("", screenTitleWriteRBAC, screenTitleHandler.Update)
	// DELETE 只允许拥有系统设置权限 500 的用户删除标题。
	screenTitle.DELETE("", screenTitleWriteRBAC, screenTitleHandler.Delete)

	// videoSplit 是 /webMims/screen/videoSplit 独立 MVC 模块的单例配置路由组。
	videoSplit := webMims.Group("/screen/videoSplit")
	// GET 同时供系统设置和监控大屏使用，允许权限 500 或 810。
	videoSplit.GET("", videoSplitReadRBAC, videoSplitHandler.Get)
	// POST 只允许系统设置权限 500 保存最大视频数量和轮询时间。
	videoSplit.POST("", videoSplitWriteRBAC, videoSplitHandler.Save)

	// userSplit 是 /webMims/screen/userSplit 独立 MVC 模块的当前用户配置路由组。
	userSplit := webMims.Group("/screen/userSplit")
	userSplit.Use(userSplitRBAC)
	// GET 按前端 username 参数读取当前登录用户自己的分屏配置。
	userSplit.GET("", userSplitHandler.List)
	// POST 为当前登录用户新增或更新唯一的分屏配置。
	userSplit.POST("", userSplitHandler.Save)

	// screenVideo 是 /webMims/screen/video 独立 MVC 模块的视频窗口配置路由组。
	screenVideo := webMims.Group("/screen")
	screenVideo.Use(screenVideoRBAC)
	// GET 按 screenType 分页读取窗口配置。
	screenVideo.GET("/video", screenVideoHandler.List)
	// POST 新增单个窗口与设备绑定。
	screenVideo.POST("/video", screenVideoHandler.Create)
	// PUT 修改一个已有的窗口绑定。
	screenVideo.PUT("/video", screenVideoHandler.Update)
	// DELETE 按 id 删除一个窗口绑定。
	screenVideo.DELETE("/video", screenVideoHandler.Delete)
	// POST videoList 原子替换整个大屏配置，空列表表示一键停止。
	screenVideo.POST("/videoList", screenVideoHandler.Replace)

	// systemSet 是系统设置页面其余标签的独立 MVC 路由组，全部要求权限 500。
	systemSet := r.Group("")
	systemSet.Use(systemSetRBAC)
	// 机头机尾相机单例查询和保存。
	systemSet.GET("/webMims/screen/headTailVideo", systemSetHandler.GetHeadTail)
	systemSet.POST("/webMims/screen/headTailVideo", systemSetHandler.SaveHeadTail)
	// 相机定位开关单例查询和保存。
	systemSet.GET("/webMims/position/autoPositionSwitch", systemSetHandler.GetPositionSwitch)
	systemSet.POST("/webMims/position/autoPositionSwitch", systemSetHandler.SavePositionSwitch)
	// 企业信息单例查询和保存。
	systemSet.GET("/webMims/screen/companyInfo", systemSetHandler.GetCompany)
	systemSet.POST("/webMims/screen/companyInfo", systemSetHandler.SaveCompany)
	// 设备位置、设备关联、位置分析和备用 IP 列表。
	systemSet.GET("/webMims/position/devicePosition", systemSetHandler.ListDevicePositions)
	systemSet.GET("/webMims/position/positionRelation", systemSetHandler.ListRelations)
	systemSet.GET("/webMims/position/positionAnalysis", systemSetHandler.ListPositionAnalysis)
	systemSet.GET("/webMims/device/standbyIp", systemSetHandler.ListStandbyIPs)
	// 四种 Excel 上传使用前端已经写死的原路径。
	systemSet.POST("/mims/position/uploadDevicePosition", systemSetHandler.UploadDevicePosition)
	systemSet.POST("/mims/position/uploadPositionRelation", systemSetHandler.UploadPositionRelation)
	systemSet.POST("/mims/position/uploadPositionAnalysis", systemSetHandler.UploadPositionAnalysis)
	systemSet.POST("/webMims/device/uploadStandbyIp", systemSetHandler.UploadStandbyIP)
	// 广播文件读取同时供系统设置和点播监控使用；上传、删除仍只允许系统设置权限 500。
	r.GET("/vdm/voicefile", voiceFileReadRBAC, systemSetHandler.ListVoiceFiles)
	systemSet.POST("/vdm/voicefile", systemSetHandler.UploadVoiceFile)
	systemSet.DELETE("/vdm/voicefile", systemSetHandler.DeleteVoiceFile)
	systemSet.GET("/webMims/manualFile", systemSetHandler.GetManual)

	// logManage 是日志管理页面独立 MVC 路由组，只实现前端实际调用的查询和导出。
	logManage := webMims.Group("")
	logManage.Use(logManageRBAC)
	// GET syslog 按用户名和日期分页查询。
	logManage.GET("/syslog", logManageHandler.List)
	// GET syslogExport 按同一筛选条件导出全部 XLSX。
	logManage.GET("/syslogExport", logManageHandler.Export)

	// screenConfigFile 是区域组态页面 JSON 的独立 MVC 路由，只实现前端实际调用的读取和保存。
	screenConfigFile := webMims.Group("/screenConfigFile")
	// GET 同时供区域编辑页（200）和主页展示页（800）读取。
	screenConfigFile.GET("", screenConfigReadRBAC, screenConfigHandler.Get)
	// POST 只允许区域编辑权限 200 新增或覆盖页面配置。
	screenConfigFile.POST("", screenConfigWriteRBAC, screenConfigHandler.Save)
	// 组态编辑器图片上传沿用权限 200，响应 data 字段直接保存为图片 URL。
	webMims.POST("/upload", screenConfigWriteRBAC, screenAssetHandler.Upload)

	// machinePosition 是监控大屏和主页组态首次加载采煤机状态的独立只读接口。
	webMims.GET("/position/machinePosition", machinePositionRBAC, machinePositionHandler.Get)

	// behaviorJobAdmin 是设备管理权限 300 下的行为规则 CRUD 和真实摄像机抓图接口。
	behaviorJobAdmin := webMims.Group("")
	behaviorJobAdmin.Use(deviceManageRBAC)
	behaviorJobAdmin.GET("/behaviorJob", behaviorJobHandler.List)
	behaviorJobAdmin.POST("/behaviorJob", behaviorJobHandler.Create)
	behaviorJobAdmin.PUT("/behaviorJob", behaviorJobHandler.Update)
	behaviorJobAdmin.DELETE("/behaviorJob", behaviorJobHandler.Delete)
	behaviorJobAdmin.POST("/photo", behaviorJobHandler.CapturePhoto)
	// behaviorJobDevice 供设备管理和监控页面按设备读取真实规则框。
	webMims.GET("/behaviorJobDevice", deviceReadRBAC, behaviorJobHandler.ListByDevice)
	// 抓图 URL 由不可预测随机文件名组成，供 img 标签直接读取，不要求自定义 token 请求头。
	webMims.GET("/photos/cap/:name", behaviorJobHandler.GetPhoto)

	// homepageData 是组态编辑、主页和监控大屏共同使用的七个真实只读数据接口。
	homepageData := webMims.Group("")
	homepageData.Use(homepageRBAC)
	homepageData.GET("/taskData/todayDataByJobType", homepageHandler.TodayDataByJobType)
	homepageData.GET("/taskData/last7DaysCount", homepageHandler.Last7DaysCount)
	homepageData.GET("/deviceClass", homepageHandler.DeviceClasses)
	homepageData.GET("/device/count", homepageHandler.DeviceCount)
	homepageData.GET("/device/placeDevCount", homepageHandler.PlaceDeviceCount)
	homepageData.GET("/screen/lastAlarmVideo", homepageHandler.LastAlarmVideo)
	homepageData.GET("/position/machineStatusRecord", homepageHandler.MachineStatusRecords)

	// 传感器只读取现有数据库快照；真实 value 是否更新取决于外部采集程序。
	webMims.GET("/detectorList", homepageRBAC, hardwareExtensionHandler.DetectorList)
	webMims.GET("/detector", homepageRBAC, hardwareExtensionHandler.Detector)
	// 电池配置由设备管理权限维护，实时状态可被监控权限读取但当前明确返回未接协议。
	webMims.GET("/battery/status", deviceReadRBAC, hardwareExtensionHandler.BatteryStatus)
	batteryManage := webMims.Group("")
	batteryManage.Use(deviceManageRBAC)
	batteryManage.GET("/battery", hardwareExtensionHandler.BatteryConfig)
	batteryManage.POST("/battery", hardwareExtensionHandler.SaveBatteryConfig)
	batteryManage.DELETE("/battery", hardwareExtensionHandler.DeleteBatteryConfig)
	batteryManage.POST("/battery/fangDian", hardwareExtensionHandler.BatteryDischarge)

	return r
}
