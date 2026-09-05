package dbs

import (
	"protos"

	"biliver.com/easygo"
)

var (
	Logger   = easygo.Logger
	Configer = easygo.EConfig
)

var myDbMgr = &DbMysql{}
var mySqlite3DbMgr = &DbSqlite3{}

type DbMgr interface {
	Init(ip string, port int, user string, pwd string, name string) error
}

type DbDataCallback func(name string, data interface{})

var myDbDataCallback DbDataCallback = nil

/**
*func: 初始化数据库

*param:
*@cb: 查询数据库回调接口
*return:

**/
func DbOpen(cb DbDataCallback) error {

	dbIp := Configer.GetString("saas", "dbIp")
	dbPort := Configer.GetInt("saas", "dbPort")
	dbUser := Configer.GetString("saas", "dbUser")
	dbPwd := Configer.GetString("saas", "dbPwd")
	err := myDbMgr.Init(dbIp, dbPort, dbUser, dbPwd, "mimsdb")
	if err != nil {
		Logger.Errorf("open mysql db failed:%s", err.Error())
		return err
	}
	myDbDataCallback = cb

	return nil
}

func SQLite3DbOpen() error {

	err := mySqlite3DbMgr.Init(Configer.GetString("saas", "dbFilePath"), "", "", "ems_sqlite3")
	//err := mySqlite3DbMgr.Init("D:/GoSpace/EMSModule/src/dbs/ems_sqlite3.db", "", "", "ems_sqlite3")
	if err != nil {
		Logger.Errorf("open sqlite3 db failed:%s", err.Error())
		return err
	}

	return nil
}

func SQLite3DbClose() error {
	return mySqlite3DbMgr.Close()
}

//====================================================================设备管理

func DbAddDeviceInfo(device *protos.DeviceInfo) error {
	return myDbMgr.addDeviceInfo(device)
}

func DbUpdateDeviceInfo(device *protos.DeviceInfo) error {
	return myDbMgr.updateDeviceInfo(device)
}

func DbDeleteDeviceInfo(uuid string) error {
	return myDbMgr.deleteDeviceInfo(uuid)
}

func DbFindDeviceInfo(page int, pagesize int) (error, int, int, []protos.DeviceInfo) {
	return myDbMgr.findDeviceInfo(page, pagesize)
}

func DbFindDeviceInfoById(uuid string, deviceInfo *protos.DeviceInfo) error {
	return myDbMgr.findDeviceInfoById(uuid, deviceInfo)
}

func DbFindDeviceInfoByIp(ip string, deviceInfo *protos.DeviceInfo) error {
	return myDbMgr.findDeviceInfoByIp(ip, deviceInfo)
}

//====================================================================违规管理

func DbAddBehaviorJob(dbBehaviorJobInfo *protos.JobInfo) error {
	err := myDbMgr.AddBehaviorJob(dbBehaviorJobInfo)
	if err != nil {
		Logger.Errorf("DbAddBehaviorJob db failed:%s", err.Error())
		return err
	}
	return nil
}

func DbDeleteBehaviorJob(uuid string) error {
	err := myDbMgr.DeleteBehaviorJob(uuid)
	if err != nil {
		Logger.Errorf("DbDeleteBehaviorJob db failed:%s", err.Error())
		return err
	}
	return nil
}

func DbUpdateBehaviorJob(dbBehaviorJobInfo *protos.JobInfo) error {
	err := myDbMgr.UpdateBehaviorJob(dbBehaviorJobInfo)
	if err != nil {
		Logger.Errorf("DbUpdateStudentDevice db failed:%s", err.Error())
		return err
	}
	return nil
}

func DbGetBehaviorJob(page int, pageSize int, dbBehaviorJobInfo []protos.JobInfo) (error, int, int) {
	err, length, total := myDbMgr.GetBehaviorJob(page, pageSize, dbBehaviorJobInfo)
	if err != nil {
		Logger.Errorf("DbGetBehaviorJob db failed:%s", err.Error())
		return err, 0, 0
	}
	return nil, length, total
}

func DbGetBehaviorJobById(uuid string) (error, *protos.JobInfo) {
	return myDbMgr.GetBehaviorJobById(uuid)
}

//=============================taskdata=========================================

func DbAddTaskData(taskData *protos.TaskData) error {
	err := myDbMgr.AddTaskData(taskData)
	if err != nil {
		Logger.Errorf("DbTaskData db failed:%s", err.Error())
		return err
	}
	return nil
}

/*
func DbPutTaskData(taskData *protos.PutTaskData) error {
	err := myDbMgr.PutTaskData(taskData)
	if err != nil {
		Logger.Errorf("DbPutTaskData db failed:%s", err.Error())
		return err
	}
	return nil
}
*/

func DbGetTaskData(page int, pageSize int, cond *protos.GetTaskDataCond, taskData []protos.TaskData) (error, int, int) {
	err, total, length := myDbMgr.GetTaskData(page, pageSize, cond, taskData)
	if err != nil {
		Logger.Errorf("DbGetTaskData db failed:%s", err.Error())
		return err, 0, 0
	}
	return nil, total, length
}

func DbGetTaskDataBeforeDays(day int, pageSize int, taskData []protos.TaskData) (error, int) {
	err, length := myDbMgr.GetTaskDataBeforeDays(day, pageSize, taskData)
	if err != nil {
		Logger.Errorf("DbGetTaskDataBeforeDays db failed:%s", err.Error())
		return err, 0
	}

	return nil, length
}
func DbDeleteTaskData(uuid string) error {
	err := myDbMgr.DeleteTaskData(uuid)
	if err != nil {
		Logger.Errorf("DbDeleteTaskData db failed:%s", err.Error())
		return err
	}
	return nil
}

/*
func DbUpdateTaskData(dbtaskdata *DbTaskData) error {
	err := myDbMgr.UpdateTaskData(dbtaskdata)
	if err != nil {
		Logger.Errorf("DbUpdateTaskData db failed:%s", err.Error())
		return err
	}
	return nil
}

func DbFindTaskData(createDate, startTime, endTime, jobgroup string, pagenum, pagesize int) (error, []DbTaskData, int) {
	err, leave, total := myDbMgr.FindTaskData(createDate, startTime, endTime, jobgroup, pagenum, pagesize)
	if err != nil {
		Logger.Errorf("DbFindTaskData db failed:%s", err.Error())
		return err, nil, 0
	}
	return nil, leave, total
}

func DbFindTaskDataById(id, pagenum, pagesize int) (error, []DbTaskData) {
	err, leave := myDbMgr.FindTaskDataById(id, pagenum, pagesize)
	if err != nil {
		Logger.Errorf("DbFindTaskData db failed:%s", err.Error())
		return err, nil
	}
	return nil, leave
}

func DbFindTaskNameByGroup(group string) (string, error) {
	task, err := myDbMgr.FindTaskNameByGroup(group)
	if err != nil {
		Logger.Errorf("DbFindTaskNameByGroup db failed:%s", err.Error())
		return "", err
	}
	return task, nil
}
*/
// ===========================================================================
// 大屏标题

func DbAddTitle(info *protos.TitleInfo) error {
	return myDbMgr.AddTitle(info)
}

func DbPutTitle(info *protos.TitleInfo) error {
	return myDbMgr.PutTitle(info)
}

func DbDelTitle(uuid string) error {
	return myDbMgr.DelTitle(uuid)
}

func DbGetTitle(page int, pageSize int, screenType string) (error, int, []protos.TitleInfo) {
	return myDbMgr.GetTitle(page, pageSize, screenType)
}

//=============================================================最大视频数量

func DbAddVideoSplit(info *protos.VideoSplitInfo) error {
	return myDbMgr.AddVideoSplit(info)
}

func DbPutVideoSplit(info *protos.VideoSplitInfo) error {
	return myDbMgr.PutVideoSplit(info)
}

func DbGetVideoSplit() (error, int, []protos.VideoSplitInfo) {
	return myDbMgr.GetVideoSplit()
}

//==============================================================================

func DbAddScreenVideo(screenVideo *protos.ScreenVideoInfo) error {
	return myDbMgr.AddScreenVideo(screenVideo)
}

func DbPutScreenVideo(screenVideo *protos.ScreenVideoInfo) error {
	return myDbMgr.PutScreenVideo(screenVideo)
}

func DbDelScreenVideo(uuid string) error {
	return myDbMgr.DelScreenVideo(uuid)
}

func DbGetScreenVideo(page int, pageSize int, screenType string) (error, int, []protos.ScreenVideoInfo) {
	return myDbMgr.GetScreenVideo(page, pageSize, screenType)
}

//=============================================================机头机尾相机

func DbAddHeadTailVideo(info *protos.HeadTailVideoInfo) error {
	return myDbMgr.AddHeadTailVideo(info)
}

func DbPutHeadTailVideo(info *protos.HeadTailVideoInfo) error {
	return myDbMgr.PutHeadTailVideo(info)
}

func DbGetHeadTailVideo() (error, int, []protos.HeadTailVideoInfo) {
	return myDbMgr.GetHeadTailVideo()
}

//=============================================================最新报警摄像头

func DbAddLastAlarmVideo(info *protos.LastAlarmVideoInfo) error {
	return myDbMgr.AddLastAlarmVideo(info)
}

func DbPutLastAlarmVideo(info *protos.LastAlarmVideoInfo) error {
	return myDbMgr.PutLastAlarmVideo(info)
}

func DbGetLastAlarmVideo() (error, int, []protos.LastAlarmVideoInfo) {
	return myDbMgr.GetLastAlarmVideo()
}

//=============================================================实时煤机位置

func DbAddMachinePosition(info *protos.MachinePositionInfo) error {
	return myDbMgr.AddMachinePosition(info)
}

func DbPutMachinePosition(info *protos.MachinePositionInfo) error {
	return myDbMgr.PutMachinePosition(info)
}

func DbGetMachinePosition() (error, int, []protos.MachinePositionInfo) {
	return myDbMgr.GetMachinePosition()
}

//=============================================================相机自动定位开关

func DbAddAutoPositionSwitch(info *protos.AutoPositionSwitchInfo) error {
	return myDbMgr.AddAutoPositionSwitch(info)
}

func DbPutAutoPositionSwitch(info *protos.AutoPositionSwitchInfo) error {
	return myDbMgr.PutAutoPositionSwitch(info)
}

func DbGetAutoPositionSwitch() (error, int, []protos.AutoPositionSwitchInfo) {
	return myDbMgr.GetAutoPositionSwitch()
}

//=============================================================相机位置

func DbAddDevicePosition(info *protos.DevicePositionInfo) error {
	return myDbMgr.AddDevicePosition(info)
}

func DbClearDevicePosition() error {
	return myDbMgr.ClearDevicePosition()
}

func DbGetDevicePosition(page, pageSize int) (error, int, []protos.DevicePositionInfo) {
	return myDbMgr.GetDevicePosition(page, pageSize)
}

//=============================================================煤机位置相机关系

func DbAddPositionRelation(info *protos.PositionRelationInfo) error {
	return myDbMgr.AddPositionRelation(info)
}

func DbClearPositionRelation() error {
	return myDbMgr.ClearPositionRelation()
}

func DbGetPositionRelation(page, pageSize int) (error, int, []protos.PositionRelationInfo) {
	return myDbMgr.GetPositionRelation(page, pageSize)
}

//=============================================================相机位置分析

func DbAddPositionAnalysis(info *protos.PositionAnalysisInfo) error {
	return myDbMgr.AddPositionAnalysis(info)
}

func DbClearPositionAnalysis() error {
	return myDbMgr.ClearPositionAnalysis()
}

func DbGetPositionAnalysis(page, pageSize int) (error, int, []protos.PositionAnalysisInfo) {
	return myDbMgr.GetPositionAnalysis(page, pageSize)
}
