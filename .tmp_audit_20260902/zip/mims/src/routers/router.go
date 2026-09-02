package routers

import (
	"controllers"

	"biliver.com/easygo"
)

var (
	Logger   = easygo.Logger
	Configer = easygo.EConfig
)

func init() {
	r := easygo.NewRouter()
	// 使用过滤器进行鉴权
	r.Use(controllers.AuthHandler)
	//r.Use(controllers.PrivateAuthHandler)

	// raw 接口不需要鉴权
	r.AddRaw("/mims/debug/", controllers.DebugHandler)

	//device
	r.Add("/mims/vms", controllers.VmsInfoHandler)
	r.Add("/mims/device", controllers.DeviceInfoHandler)
	//r.Add("/mims/deviceByIp", controllers.DeviceInfoByIpHandler)
	r.Add("/mims/ptz", controllers.DevicePtzHandler)
	r.Add("/mims/preset", controllers.DevicePresetHandler)
	r.Add("/mims/osd", controllers.DeviceOsdHandler)
	r.Add("/mims/auxiliary", controllers.DeviceAuxiliaryHandler)

	//video
	r.Add("/mims/video", controllers.VideoHandler)
	r.Add("/mims/photo", controllers.PhotoHandler)

	//behaviorJob
	r.Add("/mims/behaviorJob", controllers.BehaviorJobHandler)
	r.Add("/mims/algorithm", controllers.AlgorithmHandler)

	//taskdata
	r.Add("/mims/taskData", controllers.TaskDataHandler)
	r.Add("/mims/taskDataExport", controllers.TaskDataExprotHandler)

	//screen
	r.Add("/mims/screen/title", controllers.TitleHandler)
	r.Add("/mims/screen/videoSplit", controllers.ScreenVideoSplitHandler)
	r.Add("/mims/screen/video", controllers.ScreenVideoHandler)
	r.Add("/mims/screen/headTailVideo", controllers.HeadTailVideoHandler)
	r.Add("/mims/screen/lastAlarmVideo", controllers.LastAlarmVideoHandler)

	//position
	r.Add("/mims/position/machinePosition", controllers.MachinePositionHandler)
	r.Add("/mims/position/autoPositionSwitch", controllers.AutoPositionSwitchHandler)
	r.Add("/mims/position/devicePosition", controllers.DevicePositionHandler)
	r.Add("/mims/position/uploadDevicePosition", controllers.AddDevicePositionExcelHandler)
	r.Add("/mims/position/positionRelation", controllers.PositionRelationHandler)
	r.Add("/mims/position/uploadPositionRelation", controllers.AddPositionRelationExcelHandler)
	r.Add("/mims/position/positionAnalysis", controllers.PositionAnalysisHandler)
	r.Add("/mims/position/uploadPositionAnalysis", controllers.AddPositionAnalysisExcelHandler)
	r.Add("/mims/position/currentAnalysisDevice", controllers.CurrentAnalysisDeviceHandler)

	//log
	r.Add("/mims/log/analysis", controllers.LogAnalysisHandler)

	//r.Add("/mims/behaviorJob/getPhoto", controllers.DevicePhotoHandler)
	//r.Add("/mims/behaviorJob/roi", controllers.BehaviorJobRoiHandler)
	//r.Add("/mims/behaviorJob/image", controllers.BehaviorJobImageHandler)

	r.Enable()
}
