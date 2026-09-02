package dbs

import (
	"encoding/json"
	"errors"
	"fmt"
	"protos"

	"biliver.com/easygo"
	"biliver.com/easygo/dbopt"
)

type DbMysql struct {
	client dbopt.MysqlClient
}

func (c *DbMysql) Init(ip string, port int, user string, pwd string, name string) error {
	addr := fmt.Sprintf("%s:%d", ip, port)
	c.client.DbAddr = addr
	c.client.DbUser = user
	c.client.DbPasswd = pwd
	c.client.DbName = name

	err := c.client.InitDBConn()
	if err != nil {
		return err
	}
	c.client.StartQueryTimer()

	return nil
}

//====================================================================设备管理

func (c *DbMysql) addDeviceInfo(deviceInfo *protos.DeviceInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_DEVICEINFO, deviceInfo)
	if err != nil {
		return err
	}

	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) updateDeviceInfo(deviceInfo *protos.DeviceInfo) error {
	//var row DbDeviceInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_DEVICEINFO, deviceInfo)
	if err != nil {
		return err
	}

	fm.SQLUpdateByPriKey(c.client.DbConn)

	return nil
}

func (c *DbMysql) deleteDeviceInfo(uuid string) error {

	var deviceInfo protos.DeviceInfo
	deviceInfo.UuId = uuid
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_DEVICEINFO, &deviceInfo)
	if err != nil {
		return err
	}

	fm.SQLDeleteByPriKey(c.client.DbConn)

	return nil
}

func (c *DbMysql) findDeviceInfo(page int, pagesize int) (error, int, int, []protos.DeviceInfo) {

	var row protos.DeviceInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_DEVICEINFO, &row)
	if err != nil {
		return err, 0, 0, nil
	}

	ext2 := ""
	if pagesize > 0 {
		ext2 = fmt.Sprintf("limit %d,%d", (page-1)*pagesize, pagesize)
	}

	extCond := fmt.Sprintf("where (1=1) ORDER BY ip ASC %s", ext2)
	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, extCond)

	if err != nil {
		return err, 0, 0, nil
	}

	length := len(rowObj)
	if length < 1 {
		return nil, 0, 0, nil
	}

	devList := make([]protos.DeviceInfo, 0)
	for i := 0; i < length; i++ {
		var dev protos.DeviceInfo
		dev = *rowObj[i].(*protos.DeviceInfo)
		dev.CreateTime = easygo.TimeTz2Db(dev.CreateTime)
		dev.ModifyTime = easygo.TimeTz2Db(dev.ModifyTime)
		devList = append(devList, dev)
	}

	return nil, total, length, devList
}

func (c *DbMysql) findDeviceInfoById(uuid string, deviceInfo *protos.DeviceInfo) error {

	var row protos.DeviceInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_DEVICEINFO, &row)
	if err != nil {
		return err
	}

	extCond := fmt.Sprintf("where uuid='%s'", uuid)
	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, extCond)
	if err != nil {
		return err
	}
	if len(rowObj) < 1 {
		return errors.New("no device found!")
	}

	*deviceInfo = *rowObj[0].(*protos.DeviceInfo)
	deviceInfo.CreateTime = easygo.TimeTz2Db(deviceInfo.CreateTime)
	deviceInfo.ModifyTime = easygo.TimeTz2Db(deviceInfo.ModifyTime)

	return nil
}

func (c *DbMysql) findDeviceInfoByIp(ip string, deviceInfo *protos.DeviceInfo) error {

	var row protos.DeviceInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_DEVICEINFO, &row)
	if err != nil {
		return err
	}

	extCond := fmt.Sprintf("where ip='%s'", ip)
	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, extCond)
	if err != nil {
		return err
	}
	if len(rowObj) < 1 {
		return errors.New("no device found!")
	}

	*deviceInfo = *rowObj[0].(*protos.DeviceInfo)
	deviceInfo.CreateTime = easygo.TimeTz2Db(deviceInfo.CreateTime)
	deviceInfo.ModifyTime = easygo.TimeTz2Db(deviceInfo.ModifyTime)

	return nil
}

//=======================================================================违规管理

func (c *DbMysql) AddBehaviorJob(dbBehaviorJobInfo *protos.JobInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_BEHAVIOR_JOB, dbBehaviorJobInfo)
	if err != nil {
		return err
	}

	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) DeleteBehaviorJob(uuid string) error {
	var row protos.JobInfo
	row.Uuid = uuid
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_BEHAVIOR_JOB, &row)
	if err != nil {
		return err
	}

	err = fm.SQLDeleteByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) UpdateBehaviorJob(dbBehaviorJobInfo *protos.JobInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_BEHAVIOR_JOB, dbBehaviorJobInfo)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetBehaviorJob(page int, pageSize int, dbBehaviorJobInfo []protos.JobInfo) (error, int, int) {

	var row protos.JobInfo

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_BEHAVIOR_JOB, &row)
	if err != nil {
		return err, 0, 0
	}

	sqlStr := fmt.Sprintf("limit %d,%d", pageSize*(page-1), pageSize)
	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, sqlStr)

	if err != nil {
		return err, 0, 0
	}

	length := len(rowObj)
	for i := 0; i < length; i++ {
		dbBehaviorJobInfo[i] = *rowObj[i].(*protos.JobInfo)
	}

	return nil, length, total
}

func (c *DbMysql) GetBehaviorJobById(uuid string) (error, *protos.JobInfo) {

	var row protos.JobInfo

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_BEHAVIOR_JOB, &row)
	if err != nil {
		return err, nil
	}

	extCond := fmt.Sprintf("where uuid='%s'", uuid)
	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, extCond)
	if err != nil {
		return err, nil
	}
	if len(rowObj) < 1 {
		return nil, nil
	}

	jobInfo := *rowObj[0].(*protos.JobInfo)

	return nil, &jobInfo
}

//=============================taskdata=========================================

func (c *DbMysql) AddTaskData(taskData *protos.TaskData) error {

	boxes, err := json.Marshal(taskData.DetBox)
	if err != nil {
		return err
	}
	taskData.Boxes = string(boxes)

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_TASK_DATA, taskData)
	if err != nil {
		return err
	}

	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

/*
func (c *DbMysql) PutTaskData(taskData *protos.PutTaskData) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_TASK_DATA, taskData)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}
*/

func (c *DbMysql) GetTaskData(page int, pageSize int, cond *protos.GetTaskDataCond, taskData []protos.TaskData) (error, int, int) {

	var row protos.TaskData
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_TASK_DATA, &row)
	if err != nil {
		return err, 0, 0
	}

	condStr := ""
	if cond.JobId != "" {
		condStr += fmt.Sprintf("AND jobId='%s' ", cond.JobId)
	}
	if cond.JobType != "" {
		condStr += fmt.Sprintf("AND jobType='%s' ", cond.JobType)
	}
	if cond.StartTime != "" {
		condStr += fmt.Sprintf("AND createTime>='%s' ", cond.StartTime)
	}
	if cond.EndTime != "" {
		condStr += fmt.Sprintf("AND createTime<='%s' ", cond.EndTime)
	}
	//if cond.Status != "" {
	//	condStr += fmt.Sprintf("AND status='%s' ", cond.Status)
	//}
	if cond.DeviceIp != "" {
		condStr += fmt.Sprintf("AND deviceIp='%s' ", cond.DeviceIp)
	}
	if cond.DeviceName != "" {
		condStr += fmt.Sprintf("AND deviceName='%s' ", cond.DeviceName)
	}

	ext := fmt.Sprintf("where (1=1 %s) ORDER BY createTime DESC  limit %d,%d", condStr, (page-1)*pageSize, pageSize)

	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, ext)
	if err != nil {
		return err, 0, 0
	}

	length := len(rowObj)
	for i := 0; i < length; i++ {
		taskData[i] = *rowObj[i].(*protos.TaskData)
		json.Unmarshal([]byte(taskData[i].Boxes), &taskData[i].DetBox)
		taskData[i].CreateTime = easygo.TimeTz2Db(taskData[i].CreateTime)
	}

	return nil, total, length
}

func (c *DbMysql) GetTaskDataBeforeDays(day int, pageSize int, taskData []protos.TaskData) (error, int) {
	var row protos.TaskData

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_TASK_DATA, &row)
	if err != nil {
		return err, 0
	}

	ext := fmt.Sprintf("where TO_DAYS(now())-TO_DAYS(createTime)>%d ORDER BY createTime DESC limit %d,%d", day, 0, pageSize)
	rowObj, err := fm.SQLSelectAllRows(c.client.DbConn, ext)
	if err != nil {
		return err, 0
	}

	length := len(rowObj)
	for i := 0; i < length; i++ {
		taskData[i] = *rowObj[i].(*protos.TaskData)
		taskData[i].CreateTime = easygo.TimeTz2Db(taskData[i].CreateTime)
	}

	return nil, length
}

func (c *DbMysql) DeleteTaskData(uuid string) error {
	var row protos.TaskData
	row.Uuid = uuid
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_TASK_DATA, &row)
	if err != nil {
		return err
	}

	err = fm.SQLDeleteByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

// ============================================================================
// 大屏
func (c *DbMysql) AddTitle(info *protos.TitleInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_TITLE, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) PutTitle(info *protos.TitleInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_TITLE, info)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) DelTitle(uuid string) error {
	var row protos.TitleInfo
	row.Uuid = uuid
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_TITLE, &row)
	if err != nil {
		return err
	}

	err = fm.SQLDeleteByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetTitle(page int, pageSize int, screenType string) (error, int, []protos.TitleInfo) {

	var row protos.TitleInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_TITLE, &row)
	if err != nil {
		return err, 0, nil
	}

	condStr := ""
	if screenType != "" {
		condStr += fmt.Sprintf("AND screenType='%s' ", screenType)
	}

	ext2 := ""
	if pageSize > 0 {
		ext2 = fmt.Sprintf("limit %d,%d", (page-1)*pageSize, pageSize)
	}

	ext := fmt.Sprintf("where (1=1 %s) %s", condStr, ext2)
	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, ext)
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.TitleInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.TitleInfo)
		infoList = append(infoList, info)
	}

	return nil, total, infoList
}

//=============================================================最大视频数量

func (c *DbMysql) AddVideoSplit(info *protos.VideoSplitInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_VIDEO_SPLIT, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) PutVideoSplit(info *protos.VideoSplitInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_VIDEO_SPLIT, info)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetVideoSplit() (error, int, []protos.VideoSplitInfo) {

	var row protos.VideoSplitInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_VIDEO_SPLIT, &row)
	if err != nil {
		return err, 0, nil
	}

	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, "")
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.VideoSplitInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.VideoSplitInfo)
		infoList = append(infoList, info)
	}

	return nil, length, infoList
}

// =============================================================================
func (c *DbMysql) AddScreenVideo(screenVideo *protos.ScreenVideoInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_VIDEO, screenVideo)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) PutScreenVideo(screenVideo *protos.ScreenVideoInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_VIDEO, screenVideo)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) DelScreenVideo(uuid string) error {
	var row protos.ScreenVideoInfo
	row.Uuid = uuid
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_VIDEO, &row)
	if err != nil {
		return err
	}

	err = fm.SQLDeleteByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetScreenVideo(page int, pageSize int, screenType string) (error, int, []protos.ScreenVideoInfo) {

	var row protos.ScreenVideoInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_VIDEO, &row)
	if err != nil {
		return err, 0, nil
	}

	ext2 := ""
	if pageSize > 0 {
		ext2 = fmt.Sprintf("limit %d,%d", (page-1)*pageSize, pageSize)
	}

	ext := fmt.Sprintf("where screenType='%s' order by channelId asc %s", screenType, ext2)
	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, ext)
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.ScreenVideoInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.ScreenVideoInfo)
		infoList = append(infoList, info)
	}

	return nil, total, infoList
}

//=============================================================机头机尾相机

func (c *DbMysql) AddHeadTailVideo(info *protos.HeadTailVideoInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_HEAD_TAIL_VIDEO, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) PutHeadTailVideo(info *protos.HeadTailVideoInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_HEAD_TAIL_VIDEO, info)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetHeadTailVideo() (error, int, []protos.HeadTailVideoInfo) {

	var row protos.HeadTailVideoInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_HEAD_TAIL_VIDEO, &row)
	if err != nil {
		return err, 0, nil
	}

	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, "")
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.HeadTailVideoInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.HeadTailVideoInfo)
		infoList = append(infoList, info)
	}

	return nil, length, infoList
}

//=============================================================最新报警摄像头

func (c *DbMysql) AddLastAlarmVideo(info *protos.LastAlarmVideoInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_LAST_ALARM_VIDEO, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) PutLastAlarmVideo(info *protos.LastAlarmVideoInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_LAST_ALARM_VIDEO, info)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetLastAlarmVideo() (error, int, []protos.LastAlarmVideoInfo) {

	var row protos.LastAlarmVideoInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_SCREEN_LAST_ALARM_VIDEO, &row)
	if err != nil {
		return err, 0, nil
	}

	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, "")
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.LastAlarmVideoInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.LastAlarmVideoInfo)
		infoList = append(infoList, info)
	}

	return nil, length, infoList
}

//=============================================================实时煤机位置

func (c *DbMysql) AddMachinePosition(info *protos.MachinePositionInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_MACHINE, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) PutMachinePosition(info *protos.MachinePositionInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_MACHINE, info)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetMachinePosition() (error, int, []protos.MachinePositionInfo) {

	var row protos.MachinePositionInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_MACHINE, &row)
	if err != nil {
		return err, 0, nil
	}

	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, "")
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.MachinePositionInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.MachinePositionInfo)
		info.ReceiveTime = easygo.TimeTz2Db(info.ReceiveTime)
		infoList = append(infoList, info)
	}

	return nil, length, infoList
}

//=============================================================相机自动定位开关

func (c *DbMysql) AddAutoPositionSwitch(info *protos.AutoPositionSwitchInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_AUTO_SWITCH, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) PutAutoPositionSwitch(info *protos.AutoPositionSwitchInfo) error {

	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_AUTO_SWITCH, info)
	if err != nil {
		return err
	}

	err = fm.SQLUpdateByPriKey(c.client.DbConn)
	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetAutoPositionSwitch() (error, int, []protos.AutoPositionSwitchInfo) {

	var row protos.AutoPositionSwitchInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_AUTO_SWITCH, &row)
	if err != nil {
		return err, 0, nil
	}

	rowObj, err, _ := fm.SQLSelectAllRowsTotal(c.client.DbConn, "")
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.AutoPositionSwitchInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.AutoPositionSwitchInfo)
		infoList = append(infoList, info)
	}

	return nil, length, infoList
}

//=============================================================相机位置

func (c *DbMysql) AddDevicePosition(info *protos.DevicePositionInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_DEVICE, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) ClearDevicePosition() error {

	var row protos.DevicePositionInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_DEVICE, &row)
	if err != nil {
		return err
	}

	ext := "delete from " + TABLE_NAME_POSITION_DEVICE
	_, err = fm.SQLSelectList(c.client.DbConn, ext)

	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetDevicePosition(page, pageSize int) (error, int, []protos.DevicePositionInfo) {

	var row protos.DevicePositionInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_DEVICE, &row)
	if err != nil {
		return err, 0, nil
	}

	ext2 := ""
	if pageSize > 0 {
		ext2 = fmt.Sprintf("limit %d,%d", (page-1)*pageSize, pageSize)
	}

	ext := fmt.Sprintf("order by position asc %s", ext2)
	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, ext)
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.DevicePositionInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.DevicePositionInfo)
		infoList = append(infoList, info)
	}

	return nil, total, infoList
}

//=============================================================煤机位置相机关系

func (c *DbMysql) AddPositionRelation(info *protos.PositionRelationInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_RELATION, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) ClearPositionRelation() error {

	var row protos.PositionRelationInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_RELATION, &row)
	if err != nil {
		return err
	}

	ext := "delete from " + TABLE_NAME_POSITION_RELATION
	_, err = fm.SQLSelectList(c.client.DbConn, ext)

	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetPositionRelation(page, pageSize int) (error, int, []protos.PositionRelationInfo) {

	var row protos.PositionRelationInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_RELATION, &row)
	if err != nil {
		return err, 0, nil
	}

	ext2 := ""
	if pageSize > 0 {
		ext2 = fmt.Sprintf("limit %d,%d", (page-1)*pageSize, pageSize)
	}

	ext := fmt.Sprintf("order by position asc %s", ext2)
	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, ext)
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.PositionRelationInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.PositionRelationInfo)
		infoList = append(infoList, info)
	}

	return nil, total, infoList
}

//=============================================================相机位置分析

func (c *DbMysql) AddPositionAnalysis(info *protos.PositionAnalysisInfo) error {
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_ANALYSIS, info)
	if err != nil {
		return err
	}
	err = fm.SQLInsert(c.client.DbConn)
	if err != nil {
		return err
	}
	return nil
}

func (c *DbMysql) ClearPositionAnalysis() error {

	var row protos.PositionAnalysisInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_ANALYSIS, &row)
	if err != nil {
		return err
	}

	ext := "delete from " + TABLE_NAME_POSITION_ANALYSIS
	_, err = fm.SQLSelectList(c.client.DbConn, ext)

	if err != nil {
		return err
	}

	return nil
}

func (c *DbMysql) GetPositionAnalysis(page, pageSize int) (error, int, []protos.PositionAnalysisInfo) {

	var row protos.PositionAnalysisInfo
	fm, err := dbopt.NewFieldsMap(TABLE_NAME_POSITION_ANALYSIS, &row)
	if err != nil {
		return err, 0, nil
	}

	ext2 := ""
	if pageSize > 0 {
		ext2 = fmt.Sprintf("limit %d,%d", (page-1)*pageSize, pageSize)
	}

	ext := fmt.Sprintf("order by position asc %s", ext2)
	rowObj, err, total := fm.SQLSelectAllRowsTotal(c.client.DbConn, ext)
	if err != nil {
		return err, 0, nil
	}

	length := len(rowObj)
	infoList := make([]protos.PositionAnalysisInfo, 0)
	for i := 0; i < length; i++ {
		info := *rowObj[i].(*protos.PositionAnalysisInfo)
		infoList = append(infoList, info)
	}

	return nil, total, infoList
}

// ============================================================================
