package models

import (
	"dbs"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"protos"
	"strings"
	"sync"
	"time"

	//"io/ioutil"
	//"strconv"
	"biliver.com/easygo"
	"github.com/satori/go.uuid"
	"golang.org/x/net/websocket"
)

//=================================================================================

const (
	JobStatusNormal  = "normal"
	JobStatusIllegal = "illegal"
)

type WsMgr struct {
	Conn  map[int]*websocket.Conn
	Mutex sync.Mutex
	Id    int
}

type JobBehavior struct {
	Uuid             string
	DeviceUuid       string ///
	JobName          string
	JobType          string
	DeviceName       string ///
	DeviceIp         string ///
	VmsUrl           string ///
	AnalysisType     int64  ///
	AreaCoordinate   string
	ExecWeek         string
	ExecTime         []string
	ExecTimeStr      string
	IllegalThreshold int64 //触发违规所需目标数量
	IllegalConfirm   int64 //违规确认时间，秒
	RepeatTime       int64 //重复报警间隔，秒
	Sensitivity      int64 //灵敏度
	Enable           int64

	PollTimer  bool
	DeleteFlag bool
	JobTypeIms string

	//RealIllegalCounter int64
	LastIllegalTimeMs int64 //上次违规时间戳（毫秒），当前时间-上次违规时间 是否 大于 违规确认时间，大于则报警
	//RealRepeatCounter  int64
	LastAlarmTimeMs int64  //上次报警时间戳（毫秒），当前时间-上次报警时间 是否 大于 （重复报警间隔-违规确认时间），大于则可报警
	LastPic         string //新增

	IsIllegal string
}

//time.Now().Unix() //输出：时间戳（秒） ： 1665807442
//time.Now().UnixMilli()	//输出：时间戳（毫秒）： 1665807442207
//time.Now().UnixNano() //输出：时间戳（纳秒）： 1665807442207974500
//time.Now().Format("2006-01-02_03:04:05.000")

type JobBehaviorMgr struct {
	Job   map[string]*JobBehavior
	mutex sync.Mutex
}

/*
type HeapBlockBox struct {
	X                 float32
	Y                 float32
	LastIllegalTimeMs int64
}

type HeapBlockArr struct {
	Uuid           string
	HeapBlockArray []HeapBlockBox
}

type HeapBlockChannel struct {
	Channel map[string]*HeapBlockArr
	mutex   sync.Mutex
}
*/

//---------------------------------------------var

var (
	myJobBehaviorMgr = &JobBehaviorMgr{
		Job: make(map[string]*JobBehavior),
	}

	gWsMgr = &WsMgr{
		Conn: make(map[int]*websocket.Conn),
		Id:   0,
	}
	/*
		myHeapBlockOffset  int
		myHeapBlockChannel = &HeapBlockChannel{
			Channel: make(map[string]*HeapBlockArr),
		}
	*/

	myLocalImgUrl string
)

//---------------------------------------------websoket

func (w *WsMgr) Add(ws *websocket.Conn) int {
	w.Mutex.Lock()
	defer w.Mutex.Unlock()

	w.Id++
	w.Conn[w.Id] = ws

	return w.Id
}

func (w *WsMgr) Del(id int) {

	w.Mutex.Lock()
	defer w.Mutex.Unlock()

	delete(w.Conn, id)
}

func (w *WsMgr) Broadcast(wst string, data []byte) {

	w.Mutex.Lock()
	defer w.Mutex.Unlock()

	wsMsg := &protos.WsMsgSend{}
	wsMsg.Wst = wst
	wsMsg.Data = data

	bs, err := json.Marshal(wsMsg)
	//fmt.Println("Broadcast111111", err, len(w.Conn)) ///////////
	if err != nil {
		return
	}

	for _, v := range w.Conn {
		//Logger.Infof("------ web Broadcast: %s", string(bs))
		websocket.Message.Send(v, string(bs))
	}
}

func WsBroadcast(wst string, data []byte) {

	gWsMgr.Broadcast(wst, data)
}

//---------------------------------------------heapBlock
/*
func (m *HeapBlockChannel) add(arr *HeapBlockArr) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Channel[arr.Uuid] = arr

	return nil
}

func (m *HeapBlockChannel) del(uuid string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	channel := m.Channel[uuid]
	if channel == nil {
		return nil
	}

	channel.HeapBlockArray = nil
	delete(m.Channel, uuid)

	return nil
}

func (m *HeapBlockChannel) get(uuid string) *HeapBlockArr {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.Channel[uuid]
}
*/

//---------------------------------------------jobBehavior

func (m *JobBehaviorMgr) add(jobBehavior *JobBehavior) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Job[jobBehavior.Uuid] = jobBehavior

	return nil
}

func (m *JobBehaviorMgr) delete(uuid string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	jobBehavior := m.Job[uuid]
	if jobBehavior == nil {
		return nil
	}

	delete(m.Job, uuid)

	return nil
}

func (m *JobBehaviorMgr) get(uuid string) *JobBehavior {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.Job[uuid]
}

func (m *JobBehaviorMgr) getByDeviceUuid(deviceUuid string) *JobBehavior {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for id, _ := range m.Job {
		if m.Job[id].DeviceUuid == deviceUuid {
			return m.Job[id]
		}
	}

	return nil
}

func (m *JobBehaviorMgr) getJobTypeImsByDeviceUuid(deviceUuid string) string {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, job := range m.Job {
		if job.DeviceUuid == deviceUuid {
			return job.JobTypeIms
		}
	}

	return ""
}

func (m *JobBehaviorMgr) clearDeleteJob() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, job := range m.Job {
		if (job.AnalysisType == 3) && (job.DeleteFlag == true) && (job.PollTimer == true) {
			delete(m.Job, job.Uuid)
		}
	}

	return nil
}

//----------------------------------------------------------------------------

func (m *JobBehavior) PoolJobBehavior() {

	active := checkJobBehaviorActive(m)
	if active {
		if m.AnalysisType == 3 { //后端图片分析
			pictureDetectRealTime(m)
		}
	}
}

//=================================================================================

func CaclImsJobType(jobType string) string {

	algorithmStr := Configer.GetString("paas", "algorithm")
	algorithm := strings.Split(algorithmStr, ",")

	for _, alg := range algorithm {
		algSplit := strings.Split(alg, "-")
		if algSplit[0] == jobType {
			if len(algSplit) < 2 {
				return algSplit[0]
			} else {
				return algSplit[1]
			}
		}
	}

	return ""
}

func AddJobRuntime(request *protos.JobInfo, response *protos.CommonJobRes) error {

	Logger.Debugf("request:%+v", request)

	device := myVideoDeviceMgr.Devicer[request.DeviceUuid]
	if device == nil {
		return errors.New("can't find device by DeviceUuid")
	}

	uuid, _ := uuid.NewV4()
	request.Uuid = uuid.String()

	var jobBehavior JobBehavior
	jobBehavior.Uuid = request.Uuid
	jobBehavior.DeviceUuid = request.DeviceUuid
	jobBehavior.JobName = request.JobName
	jobBehavior.JobType = request.JobType
	jobBehavior.DeviceName = device.DeviceName
	jobBehavior.DeviceIp = device.Ip
	jobBehavior.VmsUrl = device.VmsUrl
	jobBehavior.AnalysisType = device.AnalysisType
	jobBehavior.AreaCoordinate = request.AreaCoordinate
	jobBehavior.ExecWeek = request.ExecWeek
	jobBehavior.ExecTime = request.ExecTime
	jobBehavior.ExecTimeStr = ""
	for _, e := range request.ExecTime {
		if jobBehavior.ExecTimeStr == "" {
			jobBehavior.ExecTimeStr = e
		} else {
			jobBehavior.ExecTimeStr = jobBehavior.ExecTimeStr + "," + e
		}
	}
	request.ExecTimeStr = jobBehavior.ExecTimeStr
	jobBehavior.IllegalThreshold = request.IllegalThreshold
	jobBehavior.IllegalConfirm = request.IllegalConfirm
	jobBehavior.RepeatTime = request.RepeatTime
	jobBehavior.Sensitivity = request.Sensitivity
	jobBehavior.Enable = request.Enable
	jobBehavior.LastIllegalTimeMs = 0
	jobBehavior.LastAlarmTimeMs = 0
	jobBehavior.IsIllegal = JobStatusNormal
	jobBehavior.JobTypeIms = CaclImsJobType(jobBehavior.JobType)

	//db变量赋值，写入db
	err := dbs.DbAddBehaviorJob(request)
	if err != nil {
		return err
	}

	myJobBehaviorMgr.add(&jobBehavior)
	fmt.Println("AddJobRuntime")

	//if jobBehavior.JobTypeIms == "heapblock" {
	//	heapArr := &HeapBlockArr{Uuid: jobBehavior.Uuid}
	//	myHeapBlockChannel.add(heapArr)
	//}

	//前端分析相机，也要手动添加job，推流由界面视频触发
	//if jobBehavior.AnalysisType == 2 { //后端分析，需要推流，并告知vms开启ws监听，前端相机自己启动ws监听
	//	StartVmsAnalysisVideo(jobBehavior.DeviceUuid)
	//}
	if (jobBehavior.AnalysisType == 1) || (jobBehavior.AnalysisType == 2) {
		device.JobWsEnable = true //使能ws连接
	}
	if jobBehavior.AnalysisType == 3 { //后端图片分析，开启定时器
		pollTime := 10
		var pollInterface interface{} = &jobBehavior
		easygo.StartTimerWithInterface(&jobBehavior.PollTimer, time.Duration(pollTime)*100, pollInterface)

		myDevicePicMgr.initIp(jobBehavior.DeviceIp) ///
	}

	response.Result = "success"
	response.Uuid = jobBehavior.Uuid
	return nil
}

func addJobFromDb(dbBehaviorJobInfo *protos.JobInfo) {

	device := myVideoDeviceMgr.Devicer[dbBehaviorJobInfo.DeviceUuid]
	if device == nil {
		return
	}

	var jobBehavior JobBehavior
	jobBehavior.Uuid = dbBehaviorJobInfo.Uuid
	jobBehavior.DeviceUuid = dbBehaviorJobInfo.DeviceUuid
	jobBehavior.JobName = dbBehaviorJobInfo.JobName
	jobBehavior.JobType = dbBehaviorJobInfo.JobType
	jobBehavior.DeviceName = device.DeviceName
	jobBehavior.DeviceIp = device.Ip
	jobBehavior.VmsUrl = device.VmsUrl
	jobBehavior.AnalysisType = device.AnalysisType
	jobBehavior.AreaCoordinate = dbBehaviorJobInfo.AreaCoordinate
	jobBehavior.ExecWeek = dbBehaviorJobInfo.ExecWeek
	jobBehavior.ExecTimeStr = dbBehaviorJobInfo.ExecTimeStr
	splitStr := strings.Split(jobBehavior.ExecTimeStr, ",")
	for _, execStr := range splitStr {
		jobBehavior.ExecTime = append(jobBehavior.ExecTime, execStr)
	}

	jobBehavior.IllegalThreshold = dbBehaviorJobInfo.IllegalThreshold
	jobBehavior.IllegalConfirm = dbBehaviorJobInfo.IllegalConfirm
	jobBehavior.RepeatTime = dbBehaviorJobInfo.RepeatTime
	jobBehavior.Sensitivity = dbBehaviorJobInfo.Sensitivity
	jobBehavior.Enable = dbBehaviorJobInfo.Enable
	jobBehavior.LastIllegalTimeMs = 0
	jobBehavior.LastAlarmTimeMs = 0
	jobBehavior.IsIllegal = JobStatusNormal
	jobBehavior.JobTypeIms = CaclImsJobType(jobBehavior.JobType)

	myJobBehaviorMgr.add(&jobBehavior)

	//if jobBehavior.JobTypeIms == "heapblock" {
	//	heapArr := &HeapBlockArr{Uuid: jobBehavior.Uuid}
	//	myHeapBlockChannel.add(heapArr)
	//}

	//前端分析相机，也要手动添加job，推流由界面视频触发
	//if jobBehavior.AnalysisType == 2 { //后端分析，需要推流，并告知vms开启ws监听，前端相机自己启动ws监听
	//	StartVmsAnalysisVideo(jobBehavior.DeviceUuid)
	//}
	if (device.AnalysisType == 1) || (device.AnalysisType == 2) {
		device.JobWsEnable = true //使能ws连接
	}
	if jobBehavior.AnalysisType == 3 { //后端图片分析，开启定时器
		pollTime := 10
		var pollInterface interface{} = &jobBehavior
		easygo.StartTimerWithInterface(&jobBehavior.PollTimer, time.Duration(pollTime)*100, pollInterface)

		myDevicePicMgr.initIp(jobBehavior.DeviceIp) ///
	}

	Logger.Debugf("JobBehavior name:%s", jobBehavior.JobName)
}

func DeleteJobRuntime(uuid string) error {
	jobBehavior := myJobBehaviorMgr.get(uuid)
	if jobBehavior == nil {
		return nil
	}

	//删除数据库
	err := dbs.DbDeleteBehaviorJob(uuid)
	if err != nil {
		return err
	}

	myVideoDeviceMgr.wsClientClose(jobBehavior.DeviceUuid) //任务删除后，ws主动断开
	if jobBehavior.AnalysisType == 2 {                     //后端分析，关闭vms视频和ws监听
		StopVmsAnalysisVideo(jobBehavior.DeviceUuid)
	}

	//if jobBehavior.JobTypeIms == "heapblock" {
	//	myHeapBlockChannel.del(uuid)
	//}

	device := myVideoDeviceMgr.Devicer[jobBehavior.DeviceUuid]
	if device != nil {
		device.JobWsEnable = false //停止下次ws连接
	}

	if jobBehavior.AnalysisType == 3 { //后端图片分析，需先等定时器关闭
		//判断启用定时器则停止定时器
		if jobBehavior.PollTimer {
			easygo.StopTimer(&jobBehavior.PollTimer)
			jobBehavior.DeleteFlag = true
		}
		//删除内存，统一删除，此处删除会导致定时器中用到jobBehavior.PollTimer时jobBehavior不存在崩掉
	} else {
		myJobBehaviorMgr.delete(uuid)
	}

	return nil
}

/*
func DeleteJobByDeviceUuid(deviceUuid string) error {

	jobBehavior := myJobBehaviorMgr.getByDeviceUuid(deviceUuid)
	if jobBehavior == nil {
		return nil
	}

	//删除数据库
	err := dbs.DbDeleteBehaviorJob(jobBehavior.Uuid)
	if err != nil {
		return err
	}

	myVideoDeviceMgr.wsClientClose(deviceUuid) //任务删除后，ws主动断开
	if jobBehavior.AnalysisType == 2 {         //后端分析，关闭vms视频和ws监听
		StopVmsAnalysisVideo(jobBehavior.DeviceUuid)
	}

	myJobBehaviorMgr.delete(jobBehavior.Uuid)

	return nil
}
*/

func UpdateJobRuntime(request *protos.JobInfo, response *protos.CommonJobRes) error {

	oldJobBehavior := myJobBehaviorMgr.get(request.Uuid)
	if oldJobBehavior == nil {
		return errors.New("can not find request.Uuid")
	}

	//修改不再重新推流，ws监听，ws连接，相关参数不允许修改
	if oldJobBehavior.DeviceUuid != request.DeviceUuid { //涉及ip，关联ws改动，不允许更换设备
		return errors.New("device can not be modfied")
	}

	if oldJobBehavior.JobType != request.JobType { //分析类型不能换，涉及推流
		return errors.New("jobType can not be modfied")
	}

	device := myVideoDeviceMgr.Devicer[request.DeviceUuid]
	if device == nil {
		return errors.New("can't find device by DeviceUuid")
	}

	oldJobBehavior.JobName = request.JobName
	oldJobBehavior.JobType = request.JobType
	oldJobBehavior.DeviceName = device.DeviceName
	oldJobBehavior.DeviceIp = device.Ip
	oldJobBehavior.VmsUrl = device.VmsUrl
	oldJobBehavior.AnalysisType = device.AnalysisType
	oldJobBehavior.AreaCoordinate = request.AreaCoordinate
	oldJobBehavior.ExecWeek = request.ExecWeek
	oldJobBehavior.ExecTime = request.ExecTime
	oldJobBehavior.ExecTimeStr = ""
	for _, e := range request.ExecTime {
		if oldJobBehavior.ExecTimeStr == "" {
			oldJobBehavior.ExecTimeStr = e
		} else {
			oldJobBehavior.ExecTimeStr = oldJobBehavior.ExecTimeStr + "," + e
		}
	}
	request.ExecTimeStr = oldJobBehavior.ExecTimeStr
	oldJobBehavior.IllegalThreshold = request.IllegalThreshold
	oldJobBehavior.IllegalConfirm = request.IllegalConfirm
	oldJobBehavior.RepeatTime = request.RepeatTime
	oldJobBehavior.Sensitivity = request.Sensitivity
	oldJobBehavior.Enable = request.Enable
	oldJobBehavior.LastIllegalTimeMs = 0
	oldJobBehavior.LastAlarmTimeMs = 0
	oldJobBehavior.IsIllegal = JobStatusNormal
	oldJobBehavior.JobTypeIms = CaclImsJobType(oldJobBehavior.JobType)

	myDevicePicMgr.initIp(device.Ip) ///

	//db变量赋值，写入db
	err := dbs.DbUpdateBehaviorJob(request)
	if err != nil {
		return err
	}

	fmt.Println("UpdateJobRuntime")

	response.Result = "success"
	response.Uuid = request.Uuid
	return nil
}

/*
func FindJobRuntime(page int, pageSize int, response *protos.JobInfoPes) error {

	if (page <= 0) || (pageSize <= 0) {
		return errors.New("page or pageSize <= 0")
	}

	dbBehaviorJobInfo := make([]protos.JobInfo, pageSize)
	err, length, total := dbs.DbGetBehaviorJob(page, pageSize, dbBehaviorJobInfo)
	if err != nil {
		return err
	}
	for n, dbV := range dbBehaviorJobInfo {
		if n >= length {
			break
		}

		jobInfo := dbV
		splitStr := strings.Split(dbV.ExecTimeStr, ",")
		for _, execStr := range splitStr {
			jobInfo.ExecTime = append(jobInfo.ExecTime, execStr)
		}

		response.JobInfoList = append(response.JobInfoList, jobInfo)
	}

	response.Total = int64(total)

	return nil
}
*/

func FindJobRuntime(id string, response *protos.JobInfoPes) error {

	_, jobInfoDb := dbs.DbGetBehaviorJobById(id)
	if jobInfoDb != nil {
		jobInfo := *jobInfoDb
		splitStr := strings.Split(jobInfo.ExecTimeStr, ",")
		for _, execStr := range splitStr {
			jobInfo.ExecTime = append(jobInfo.ExecTime, execStr)
		}

		response.JobInfoList = append(response.JobInfoList, jobInfo)
		response.Total = int64(1)
	}

	return nil
}

func loadJobBehaviorPage(page int, pageSize int) (error, int) {
	dbBehaviorJobInfo := make([]protos.JobInfo, pageSize)

	err, length, total := dbs.DbGetBehaviorJob(page, pageSize, dbBehaviorJobInfo)
	if err != nil {
		return err, 0
	}

	for n, job := range dbBehaviorJobInfo {
		if n >= length {
			break
		}
		//		fmt.Println("dbBehaviorJobInfo: ", job) /////////////
		addJob := job
		addJobFromDb(&addJob)
	}

	return nil, total
}

func loadJobBehavior() {

	page := 1
	pageSize := 100
	total := pageSize
	for page = 1; (page-1)*pageSize < total; page++ {
		err, num := loadJobBehaviorPage(page, pageSize)
		if err != nil {
			Logger.Errorf("load jobBehavior page err:%s", err.Error())
			return
		}
		total = num
	}
	//Logger.Debugf("load loadJobBehavior num:%d", total)
	Logger.Infof("mims-log-level-info mims-log-class-server, 加载违规任务数量：%d", total)
}

func checkJobBehaviorActive(job *JobBehavior) bool {

	if job == nil {
		return false
	}

	if job.Enable == 0 {
		return false
	}

	var weekDayMap = map[string]string{
		"Monday":    "2",
		"Tuesday":   "3",
		"Wednesday": "4",
		"Thursday":  "5",
		"Friday":    "6",
		"Saturday":  "7",
		"Sunday":    "1",
	}
	nowTime := time.Now()
	weekNow := weekDayMap[nowTime.Weekday().String()]
	nowTimeStr := nowTime.Format("15:04:05")

	weekNums := strings.Split(job.ExecWeek, ",")
	for _, weekDay := range weekNums {
		if weekDay == weekNow {
			for _, execTime := range job.ExecTime {
				timeDur := strings.Split(execTime, "~")
				if len(timeDur) != 2 {
					return false
				}
				startTime := timeDur[0]
				endTime := timeDur[1]

				if (nowTimeStr > startTime) && (nowTimeStr < endTime) {
					return true
				}
			}
		}
	}

	return false
}

func cn_PnPoly(pointX, pointY float32, regionCfg *protos.RegionCfg) int {

	P := protos.RegionPoint{X: float64(pointX), Y: float64(pointY)}
	enableNum := int(0)
	for _, region := range regionCfg.Region {
		if (region.Enable == 1) && (len(region.Point) > 0) {
			enableNum++

			cn := int(0) // the  crossing number counter
			V := region.Point
			V = append(V, region.Point[0])
			// loop through all edges of the polygon
			for i := 0; i < (len(V) - 1); i++ { // edge from V[i]  to V[i+1]
				if ((V[i].Y <= P.Y) && (V[i+1].Y > P.Y)) || ((V[i].Y > P.Y) && (V[i+1].Y <= P.Y)) { // a downward crossing
					// compute  the actual edge-ray intersect x-coordinate
					vt := (P.Y - V[i].Y) / (V[i+1].Y - V[i].Y)
					if P.X < V[i].X+vt*(V[i+1].X-V[i].X) { // P.x < intersect
						cn++ // a valid crossing of y=P.y right of P.x
					}
				}
			}
			result := (cn & 1) // 0 if even (out), and 1 if  odd (in)
			if result == 1 {
				return result
			}
		}
	}

	if enableNum == 0 {
		return 1
	}

	return 0
}

//	IllegalThreshold int64 //触发违规所需目标数量
//	IllegalConfirm   int64 //违规确认时间，秒
//	RepeatTime       int64 //重复报警间隔，秒
//	LastIllegalTimeMs int64 //上次违规时间戳（毫秒），当前时间-上次违规时间 是否 大于 违规确认时间，大于则报警
//	LastAlarmTimeMs int64 //上次报警时间戳（毫秒），当前时间-上次报警时间 是否 大于 （重复报警间隔-违规确认时间），大于则可报警

func commonJobRealTimeCheck(preContent string, boxes []protos.DetectionBox, bigCompare bool, targetClass []int, job *JobBehavior) (bool, []protos.DetectionBox, string) {

	regionCfg := &protos.RegionCfg{}
	err := json.Unmarshal([]byte(job.AreaCoordinate), regionCfg)
	if err != nil {
		Logger.Errorf("cn_PnPoly, can't parse body, %s", err.Error())
		return false, nil, ""
	}

	countIn := int64(0)
	illegalBoxes := make([]protos.DetectionBox, 0)
	for _, box := range boxes {
		for _, tclass := range targetClass {
			if box.Class == tclass { //是目标类型
				threshold := float32(0.0)
				//灵敏度 1~10，默认5，使用时10-x，小于1用1，大于9用9
				threshold = float32(10-job.Sensitivity) / float32(10)
				if threshold < 0.1 {
					threshold = 0.1
				} else if threshold > 0.9 {
					threshold = 0.9
				}

				if box.Score > threshold { //分数符合要求
					pointX := 0.5*box.W + box.X
					pointY := 0.5*box.H + box.Y
					isIn := cn_PnPoly(pointX, pointY, regionCfg)

					if isIn == 1 { //在违规区域内
						countIn++
						illegalBoxes = append(illegalBoxes, box)
					}
				}
			}
		}
	}

	nowUnixMilli := time.Now().UnixNano() / 1000000
	if bigCompare { //实际目标数量大于指定数量算违规
		if countIn <= job.IllegalThreshold {
			job.LastIllegalTimeMs = 0       //中间有一次没检测到，则重新计算
			job.IsIllegal = JobStatusNormal //界面状态显示合格
			return false, nil, ""           //不需要报警
		} else {
			if job.LastIllegalTimeMs == 0 { //只在第一次违规记录，防止被覆盖
				job.LastIllegalTimeMs = nowUnixMilli //记录上次违规时间戳
				//fmt.Println("job.LastIllegalTimeMs", job.LastIllegalTimeMs) ////////
			}
		}
	} else { //实际目标数量小于指定数量算违规
		if countIn >= job.IllegalThreshold {
			job.LastIllegalTimeMs = 0       //中间有一次没检测到，则重新计算
			job.IsIllegal = JobStatusNormal //界面状态显示合格
			return false, nil, ""           //不需要报警
		} else {
			if job.LastIllegalTimeMs == 0 { //只在第一次违规记录，防止被覆盖
				job.LastIllegalTimeMs = nowUnixMilli //记录上次违规时间戳
			}
		}
	}

	//非违规上面已返回，此处本次已经违规
	//fmt.Println("----------", nowUnixMilli-job.LastIllegalTimeMs, job.IllegalConfirm*1000) ////////
	if (nowUnixMilli - job.LastIllegalTimeMs) >= (job.IllegalConfirm * 1000) { //达到违规确认时间
		job.LastAlarmTimeMs = nowUnixMilli //记录上次报警时间
		job.LastIllegalTimeMs = 0          //本轮违规结束，开启下一轮检测
		job.IsIllegal = JobStatusIllegal   //界面状态显示违规
		content := fmt.Sprintf("%s%d", preContent, countIn)
		return true, illegalBoxes, content //认为违规
	}

	return false, nil, ""
}

/*
func heapblockContinuityCheck(jobUuid string, newHeap []HeapBlockBox) int64 {

	heapBlockArr := myHeapBlockChannel.get(jobUuid)
	if heapBlockArr == nil {
		return 0
	}

	if len(newHeap) == 0 {
		heapBlockArr.HeapBlockArray = nil //某次没有发现大块煤，记录全清空，包含LastIllegalTimeMs
		return 0
	}

	//fmt.Println("heapBlockArr.HeapBlockArray", len(heapBlockArr.HeapBlockArray)) //////

	nowUnixMilli := time.Now().UnixNano() / 1000000
	offset := float64(myHeapBlockOffset) / float64(100.0)
	tmpHeapBoxes := make([]HeapBlockBox, 0)
	maxIllegalTimeMs := int64(0)
	for _, newH := range newHeap {
		if len(heapBlockArr.HeapBlockArray) > 0 {
			find := 0
			for _, oldH := range heapBlockArr.HeapBlockArray {
				absX := math.Abs(float64(newH.X - oldH.X))
				absY := math.Abs(float64(newH.Y - oldH.Y))
				if (absX < offset) && (absY < offset) { //新与旧匹配部分，旧的计数+1
					tmp := newH
					tmp.LastIllegalTimeMs = oldH.LastIllegalTimeMs //框没有移动，使用上一个框的时间
					illegalTimeMsDur := nowUnixMilli - oldH.LastIllegalTimeMs

					tmpHeapBoxes = append(tmpHeapBoxes, tmp)
					if illegalTimeMsDur > maxIllegalTimeMs { //找出框没有移动的最长时间
						maxIllegalTimeMs = illegalTimeMsDur
					}
					find = 1
				}
				//fmt.Println("absX, absY, oldH.maxIllegalTimeMs, maxIllegalTimeMs", absX, absY, oldH.maxIllegalTimeMs, maxIllegalTimeMs) //////
			}
			if find == 0 { //新的需要全部加入，包括匹配不成功
				tmp := newH
				tmp.LastIllegalTimeMs = nowUnixMilli
				tmpHeapBoxes = append(tmpHeapBoxes, tmp)
			}
		} else { //旧的为空时，新的全部填入
			tmp := newH
			tmp.LastIllegalTimeMs = nowUnixMilli
			tmpHeapBoxes = append(tmpHeapBoxes, tmp)
		}
	}

	//fmt.Println("tmpHeapBoxes", len(tmpHeapBoxes)) //////

	heapBlockArr.HeapBlockArray = nil
	heapBlockArr.HeapBlockArray = tmpHeapBoxes

	return maxIllegalTimeMs
}

func heapblockStatusClear(jobUuid string) bool {

	heapBlockArr := myHeapBlockChannel.get(jobUuid)
	if heapBlockArr == nil {
		return false
	}

	heapBlockArr.HeapBlockArray = nil
	return true
}

func heapblockJobIllegalCheck(boxes []protos.DetectionBox, job *JobBehavior) (bool, []protos.DetectionBox, string) {

	regionCfg := &protos.RegionCfg{}
	err := json.Unmarshal([]byte(job.AreaCoordinate), regionCfg)
	if err != nil {
		Logger.Errorf("cn_PnPoly, can't parse body, %s", err.Error())
		return false, nil, ""
	}

	illegalBoxes := make([]protos.DetectionBox, 0)
	heapBoxes := make([]HeapBlockBox, 0)
	for _, box := range boxes {
		if box.Class == 0 { //大块煤

			threshold := float32(0.0)
			//灵敏度 1~10，默认5，使用时10-x，小于1用1，大于9用9
			threshold = float32(10-job.Sensitivity) / float32(10)
			if threshold < 0.1 {
				threshold = 0.1
			} else if threshold > 0.9 {
				threshold = 0.9
			}

			if box.Score > threshold { //分数符合要求
				pointX := 0.5*box.W + box.X
				pointY := 0.5*box.H + box.Y
				isIn := cn_PnPoly(pointX, pointY, regionCfg)

				if isIn == 1 { //在违规区域内
					illegalBoxes = append(illegalBoxes, box)

					heap := HeapBlockBox{X: pointX, Y: pointY}
					heapBoxes = append(heapBoxes, heap)
				}
			}
		}
	}

	maxIllegalTimeMs := heapblockContinuityCheck(job.Uuid, heapBoxes)

	nowUnixMilli := time.Now().UnixNano() / 1000000
	if maxIllegalTimeMs < (job.IllegalConfirm * 1000) {
		job.IsIllegal = JobStatusNormal //界面状态显示合格
		return false, nil, ""           //认为正常
	} else { //有煤块未移动达到几秒
		heapblockStatusClear(job.Uuid)     //重新计数，避免频繁报警
		job.LastAlarmTimeMs = nowUnixMilli //记录上次报警时间
		job.IsIllegal = JobStatusIllegal   //界面状态显示违规
		content := fmt.Sprintf("识别到堆煤，持续监测时间：%d秒", int(maxIllegalTimeMs)/1000)
		return true, illegalBoxes, content //认为违规
	}

	return false, nil, ""
}
*/

func spragFoldJobRealTimeCheck(preContent string, boxes []protos.DetectionBox, bigCompare bool, job *JobBehavior) (bool, []protos.DetectionBox, string) {

	targetClass := make([]int, 0)
	content := ""

	if myMachineDirection == 0 { //煤机停止时，不报警
		return false, nil, ""
	}

	if myMachineDirectionStopMin >= 10 { //同一个煤机位置超过10分钟，不报警
		return false, nil, ""
	}

	//start 正式版
	if myBackSpragEnable == 0 { //只判断前护帮
		if job.DeviceUuid == myFrontSpragDeviceId {
			targetClass = []int{1, 2, 3, 4} //前护帮要收起，展开违规 //0全收起，1三级收起，2三级半展开，3全展开，4一级展开
			content = "前护帮未收起"
		} else {
			return false, nil, ""
		}
	} else { //判断前后护帮
		if job.DeviceUuid == myFrontSpragDeviceId {
			targetClass = []int{1, 2, 3, 4} //前护帮要收起，展开违规
			content = "前护帮未收起"
		} else if job.DeviceUuid == myBackSpragDeviceId {
			targetClass = []int{0} //后护帮要展开，收起违规
			content = "后护帮未展开"
		} else {
			return false, nil, ""
		}
	}
	//end 正式版

	/*
		//start 演示版本
		targetClass = []int{1, 2, 3, 4} //前护帮要收起，展开违规 //0全收起，1三级收起，2三级半展开，3全展开
		content = "护帮未收起"
		//end 演示版本
	*/
	regionCfg := &protos.RegionCfg{}
	err := json.Unmarshal([]byte(job.AreaCoordinate), regionCfg)
	if err != nil {
		Logger.Errorf("cn_PnPoly, can't parse body, %s", err.Error())
		return false, nil, ""
	}

	countIn := int64(0)
	illegalBoxes := make([]protos.DetectionBox, 0)
	for _, box := range boxes {
		for _, tclass := range targetClass {
			if box.Class == tclass { //是目标类型
				threshold := float32(0.0)
				//灵敏度 1~10，默认5，使用时10-x，小于1用1，大于9用9
				threshold = float32(10-job.Sensitivity) / float32(10)
				if threshold < 0.1 {
					threshold = 0.1
				} else if threshold > 0.9 {
					threshold = 0.9
				}

				if box.Score > threshold { //分数符合要求
					pointX := 0.5*box.W + box.X
					pointY := 0.5*box.H + box.Y
					isIn := cn_PnPoly(pointX, pointY, regionCfg)
					if isIn == 1 { //在违规区域内
						countIn++
						illegalBoxes = append(illegalBoxes, box)
					}
				}
			}
		}
	}

	nowUnixMilli := time.Now().UnixNano() / 1000000
	if bigCompare { //实际目标数量大于指定数量算违规
		if countIn <= job.IllegalThreshold {
			job.LastIllegalTimeMs = 0       //中间有一次没检测到，则重新计算
			job.IsIllegal = JobStatusNormal //界面状态显示合格
			return false, nil, ""           //不需要报警
		} else {
			if job.LastIllegalTimeMs == 0 { //只在第一次违规记录，防止被覆盖
				job.LastIllegalTimeMs = nowUnixMilli //记录上次违规时间戳
				//fmt.Println("job.LastIllegalTimeMs", job.LastIllegalTimeMs) ////////
			}
		}
	} else { //实际目标数量小于指定数量算违规
		if countIn >= job.IllegalThreshold {
			job.LastIllegalTimeMs = 0       //中间有一次没检测到，则重新计算
			job.IsIllegal = JobStatusNormal //界面状态显示合格
			return false, nil, ""           //不需要报警
		} else {
			if job.LastIllegalTimeMs == 0 { //只在第一次违规记录，防止被覆盖
				job.LastIllegalTimeMs = nowUnixMilli //记录上次违规时间戳
			}
		}
	}

	//非违规上面已返回，此处本次已经违规
	//fmt.Println("----------", nowUnixMilli-job.LastIllegalTimeMs, job.IllegalConfirm*1000) ////////
	if (nowUnixMilli - job.LastIllegalTimeMs) >= (job.IllegalConfirm * 1000) { //达到违规确认时间
		job.LastAlarmTimeMs = nowUnixMilli //记录上次报警时间
		job.LastIllegalTimeMs = 0          //本轮违规结束，开启下一轮检测
		job.IsIllegal = JobStatusIllegal   //界面状态显示违规
		//content := fmt.Sprintf("%s%d", preContent, countIn) //////////

		return true, illegalBoxes, content //认为违规
	}

	return false, nil, ""
}

func WsMessageHandle(deviceUuid string, wsInfo *protos.WsMsg) {

	device := myVideoDeviceMgr.get(deviceUuid)
	if device == nil {
		return
	}
	if device.JobWsEnable == false {
		return
	}

	jobBehavior := myJobBehaviorMgr.getByDeviceUuid(deviceUuid)
	if jobBehavior == nil {
		return
	}

	active := checkJobBehaviorActive(jobBehavior)
	if active == false {
		return
	}

	if wsInfo.Wst != jobBehavior.JobTypeIms {
		return
	}

	//上次报警时间戳（毫秒），当前时间-上次报警时间 是否 大于 （重复报警间隔-违规确认时间），大于则可报警
	nowUnixMilli := time.Now().UnixNano() / 1000000
	if jobBehavior.LastAlarmTimeMs > 0 { //第一次报警之前，需要每次判断
		alarmNeedDur := int64(0)
		if jobBehavior.RepeatTime > jobBehavior.IllegalConfirm {
			alarmNeedDur = (jobBehavior.RepeatTime - jobBehavior.IllegalConfirm) * 1000
		}

		//报警间隔期间不分析、不上报
		if (nowUnixMilli - jobBehavior.LastAlarmTimeMs) < alarmNeedDur {
			return
		}
	}

	needAlarm := false
	jobType := jobBehavior.JobTypeIms
	content := ""
	var invalidBoxes []protos.DetectionBox
	switch {
	case jobType == "invade": //
		//0人
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("警戒区内人数：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
		content = "警戒区内有人闯入！"
	case jobType == "border": //
		//0 none, 1 white, 2 blue, 3 red, 4 yellow 安全帽
		targetClass := []int{0, 1, 2, 3, 4}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("警戒区内人数：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
		content = "警戒区内有人闯入！"
	case jobType == "safehat":
		//0未戴安全帽,1戴安全帽,2未穿工服,3穿工服
		//targetClass := []int{0, 2}
		//needAlarm, invalidBoxes, content = commonJobRealTimeCheck("安全帽工服异常：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("未戴安全帽：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
		content = "安全帽工服异常！"
	case jobType == "block":
		//0大块煤
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("大块煤数量：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
	//case jobType == "heapblock":
	//	needAlarm, invalidBoxes, content = heapblockJobIllegalCheck(wsInfo.Data.DetBox, jobBehavior)

	case jobType == "sprag":
		//0护帮
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("护帮数量：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
	case jobType == "sprag_fold":
		//0全收起，1三级收起，2三级半展开，3全展开
		//targetClass := []int{0, 1, 2, 3}
		needAlarm, invalidBoxes, content = spragFoldJobRealTimeCheck("护帮数量：", wsInfo.Data.DetBox, true, jobBehavior)
	case jobType == "belt":
		//0皮带站人？
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("皮带站人：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
		content = "有人闯入，请马上停止皮带！"
	case jobType == "impurity":
		//0异物石块
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("异物石块：", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
		content = "有异物石块！"
	case jobType == "chain":
		//0倾斜 1水平
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck(" ", wsInfo.Data.DetBox, true, targetClass, jobBehavior)
		content = "刮板机拉斜，请停机！"
	default:
		Logger.Debugf("jobType : %s not support", jobType)
		return
	}

	if needAlarm {

		md5 := time.Now().Format("2006-01-02_15:04:05.999") + "_" + jobBehavior.Uuid + ".jpg"
		photoFile := "../photos/" + md5
		sDec, err := base64.StdEncoding.DecodeString(wsInfo.Data.Image)
		if err != nil {
			fmt.Printf("Error decoding string: %s ", err.Error())
			return
		}

		newFile, err := os.Create(photoFile)
		if err != nil {
			return
		}
		defer newFile.Close()
		_, err = newFile.Write(sDec)
		if err != nil {
			return
		}

		device := myVideoDeviceMgr.get(deviceUuid)
		if device == nil {
			return
		}

		addTaskData(jobBehavior.Uuid, jobBehavior.IsIllegal, jobBehavior.JobType, device.Ip, device.DeviceName, invalidBoxes, content, md5)
		//Logger.Debugf("=====jobBehavior.Uuid: %s, len(invalidBoxes): %d", jobBehavior.Uuid, len(invalidBoxes)) ///////////
		SaveLastAlarmVideo(deviceUuid)

		behaviorAlarm := protos.BehaviorRealTime{}
		behaviorAlarm.DeviceUuid = deviceUuid
		behaviorAlarm.AlarmMsg = content
		behaviorAlarm.Total = len(invalidBoxes)
		behaviorAlarm.Image = wsInfo.Data.Image
		behaviorAlarm.Data = invalidBoxes
		behaviorAlarm.AreaCoordinate = jobBehavior.AreaCoordinate
		behaviorAlarm.JobName = jobBehavior.JobName
		behaviorAlarm.JobType = jobBehavior.JobType
		behaviorAlarm.DeviceName = jobBehavior.DeviceName
		behaviorAlarm.DeviceIp = jobBehavior.DeviceIp
		behaviorAlarm.AlarmTime = time.Now().Format("2006-01-02 15:04:05")
		bs, err := json.Marshal(behaviorAlarm)
		if err == nil {
			WsBroadcast(jobBehavior.JobTypeIms, bs)
			//Logger.Infof("------ send Message: ip:%s, jobName:%s, alarmTime:%s, alarmMsg:%s", behaviorAlarm.DeviceIp, behaviorAlarm.JobName, behaviorAlarm.AlarmTime, behaviorAlarm.AlarmMsg)
			Logger.Infof("mims-log-level-info mims-log-class-message, 设备：%s，告警名称：%s，告警类型：%s，告警信息：%s", behaviorAlarm.DeviceIp, behaviorAlarm.JobName, behaviorAlarm.JobType, behaviorAlarm.AlarmMsg)
		} else {
			Logger.Errorf("json.Marshal(behaviorAlarm) failed, " + err.Error())
		}
	}
}

/*
func GetDevicePhoto(ip string, response *protos.GetDevicePhotoRes) error {

	filename := ip + "_mark.jpg"
	srcFile := "../conf/view/image/" + filename

	err, url := clients.GbsPhotoCapture(channelId)
	if (err != nil) || (url == "") {
		Logger.Errorf("mark GbsPhotoCapture fail %s", err.Error())
		return err
	}

	err = clients.GbsPhotoDownload(url, srcFile)
	if err != nil {
		Logger.Errorf("mark gbs photo down img %s", err.Error())
		return err
	}

	response.Url = "/mss/view/image/" + filename

	return nil
}

func CopyFile(dstName, srcName string) (written int64, err error) {

	os.Remove(dstName)

	src, err := os.Open(srcName)
	if err != nil {
		return 0, err
	}
	defer src.Close()
	dst, err := os.OpenFile(dstName, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return 0, err
	}
	defer dst.Close()
	return io.Copy(dst, src)
}
*/

func GetAlgorithmInfo(response *protos.AlgorithmInfo) error {

	algorithmStr := Configer.GetString("paas", "algorithm")

	algorithm := strings.Split(algorithmStr, ",")

	algs := make([]string, 0)
	for _, alg := range algorithm {
		algSplit := strings.Split(alg, "-")
		algs = append(algs, algSplit[0])
	}

	response.Total = len(algs)
	response.List = algs

	return nil
}

//---------------------------------------------websoket

func Echo(ws *websocket.Conn) {

	var err error
	//Logger.Debugf("connect ===== %+v", ws)
	Logger.Infof("mims-log-level-info mims-log-class-server, /ws 端口：%d 客户端连接成功！", 81)

	id := gWsMgr.Add(ws)
	for {

		var reply string

		//websocket接受信息
		if err = websocket.Message.Receive(ws, &reply); err != nil {
			Logger.Infof("mims-log-level-info mims-log-class-server, /ws 端口：%d 客户端断开连接！", 81)
			break
		}

		//msg := "received:" + reply
		//fmt.Println("send to client:" + msg)

		//这里是发送消息
		//if err = websocket.Message.Send(ws, msg); err != nil {
		//	fmt.Println("send failed:", err)
		//	break
		//}
	}

	gWsMgr.Del(id)
}

func WsServer() {
	http.Handle("/ws", websocket.Handler(Echo))
	err := http.ListenAndServe(":81", nil)
	if err != nil {
		Logger.Errorf("WsServer, ListenAndServe fail:%s", err.Error())
		Logger.Infof("mims-log-level-error mims-log-class-server, /ws 端口：%d 监听失败！", 81)
		panic("ListenAndServe: " + err.Error())
	}

	Logger.Infof("mims-log-level-info mims-log-class-server, /ws 端口：%d 监听成功！", 81)
}

func timerJobClearHandler() {
	myJobBehaviorMgr.clearDeleteJob()
}

//---------------------------------------------init

func init() {

	//myHeapBlockOffset = Configer.GetInt("paas", "heapBlockOffset")
	//if myHeapBlockOffset <= 0 {
	//	myHeapBlockOffset = 6
	//}

	myLocalImgUrl = "/mims/photos/"

	var myTimerClearTask bool
	easygo.StartTimer(&myTimerClearTask, 3000, timerJobClearHandler)

	go WsServer()
}
