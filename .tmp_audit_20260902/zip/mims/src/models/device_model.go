package models

import (
	"clients"
	"dbs"
	"errors"
	"fmt"
	"os/exec"
	"protos"
	"strings"
	"sync"
	"time"

	//"strconv"
	"biliver.com/easygo"
	"github.com/satori/go.uuid"
	"golang.org/x/net/websocket"
)

//同一个设备添加多次，如摄像头分析+vms分析，或vms多种算法分析，均需添加多次设备，AnalysisType、ChannelNum不同
//一个设备最多支持一种违规
//违规画框时采用抓拍图片方式"/mims/photo"
type VideoDevice struct {
	UuId         string
	DeviceId     string
	ChannelNum   int64 //改为通道号，从1开始
	ProtocolType string
	Ip           string
	Port         int64
	Username     string
	Password     string
	DeviceName   string
	DeviceType   string
	Manufacturer string
	VmsUrl       string //192.168.1.186:6622, ws需要根据通道号重新计算端口
	AnalysisType int64  //新增，前端分析1，后端视频分析2，后端图片分析3，不分析0
	Status       string
	NvrIp        string
	NvrPassword  string
	NvrChannel   int64
	CreateTime   string
	ModifyTime   string

	OnlineTimer bool
	DeleteFlag  bool
	JobWsEnable bool //新增，jobBehavior中启用该摄像头

	wsClientConn *websocket.Conn //新增，接收告警框
}

type VideoDeviceMgr struct {
	Devicer map[string]*VideoDevice
	mutex   sync.Mutex
}

//-----------------------------------------------------------------------------

var (
	myVideoDeviceMgr = &VideoDeviceMgr{
		Devicer: make(map[string]*VideoDevice),
	}
)

//-----------------------------------------------------------------------------

func (m *VideoDeviceMgr) add(videoDevice *VideoDevice) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Devicer[videoDevice.UuId] = videoDevice

	return nil
}

func (m *VideoDeviceMgr) delete(uuid string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	device := m.Devicer[uuid]
	if device == nil {
		return nil
	}

	delete(m.Devicer, uuid)

	return nil
}

func (m *VideoDeviceMgr) get(uuid string) *VideoDevice {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.Devicer[uuid]
}

func (m *VideoDeviceMgr) findByIp(ip string) (error, string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, dev := range m.Devicer {
		if dev.Ip == ip {
			return nil, dev.UuId
		}
	}

	return errors.New("can't find " + ip), ""
}

func (m *VideoDeviceMgr) findAllByIp(ip string) (error, []*VideoDevice) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	allDevice := make([]*VideoDevice, 0)
	for i, _ := range m.Devicer {
		if m.Devicer[i].Ip == ip {
			allDevice = append(allDevice, m.Devicer[i])
		}
	}

	return nil, allDevice
}

func (m *VideoDeviceMgr) getDeviceByDeviceId(deviceId string) *VideoDevice {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, dev := range m.Devicer {
		if dev.DeviceId == deviceId {
			return dev
		}
	}

	return nil
}

func (m *VideoDeviceMgr) clearDeleteDevice() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, dev := range m.Devicer {
		if (dev.DeleteFlag == true) && (dev.OnlineTimer == true) {
			delete(m.Devicer, dev.UuId)
		}
	}

	return nil
}

//ws
func (m *VideoDeviceMgr) wsClientOpen(uuid string) error {

	//m.mutex.Lock() //不修改设备列表
	//defer m.mutex.Unlock()

	device := m.Devicer[uuid]
	if device == nil {
		return nil
	}

	var origin = "http://ai.com"
	url := ""
	if device.AnalysisType == 1 { //前端分析
		url = fmt.Sprintf("ws://%s:82/ws", device.Ip)

	} else if device.AnalysisType == 2 { //后端视频分析
		vmsAddr := strings.Split(device.VmsUrl, ":") //127.0.0.1:6633
		if len(vmsAddr) != 2 {
			return errors.New("VmsUrl error!")
		}

		port := 82 + device.ChannelNum
		url = fmt.Sprintf("ws://%s:%d/ws%d", vmsAddr[0], port, port)
	} else { //不分析
		return nil
	}

	fmt.Println("client connect ws url:%s", url)
	ws, err := websocket.Dial(url, "", origin)
	if err != nil {
		Logger.Errorf("websocket.Dial fail:%s", err.Error())
		device.wsClientConn = nil
		Logger.Infof("mims-log-level-error mims-log-class-client, 设备：%s，端口：%d ws连接失败！", device.Ip, 82+device.ChannelNum)
		return err
	}

	Logger.Infof("mims-log-level-info mims-log-class-client, 设备：%s，端口：%d ws连接成功！", device.Ip, 82+device.ChannelNum)

	device.wsClientConn = ws
	return nil
}

func (m *VideoDeviceMgr) wsClientClose(uuid string) error { //关闭连接

	//m.mutex.Lock()
	//defer m.mutex.Unlock()

	device := m.Devicer[uuid]
	if device == nil {
		return nil
	}

	//不分析的wsClientConn一直为nil
	if device.wsClientConn == nil {
		return nil
	}

	device.wsClientConn.Close()
	device.wsClientConn = nil

	fmt.Println("client close ws VmsUrl:%s, port:%d", device.VmsUrl, 82+device.ChannelNum)
	Logger.Infof("mims-log-level-info mims-log-class-client, 设备：%s，端口：%d 关闭ws连接！", device.Ip, 82+device.ChannelNum)

	return nil
}

func (m *VideoDevice) DetectDeviceOnline() {
	//OnlineTimer
	//	fmt.Println("DetectDeviceOnline") /////////////
	online := NetWorkStatus(m.Ip)
	if ((m.Status == "offline") && (online == false)) || ((m.Status == "online") && (online == true)) {
		return
	}

	if online {
		err, deviceCode := clients.GetOnvifDeviceCode(m.Ip, int(m.Port), m.Username, m.Password)
		if (err == nil) && (deviceCode != "") {
			m.Status = "online"
			m.DeviceId = deviceCode
			updateDeviceIdInMem(m.UuId, m.DeviceId, m.Status, m.Ip, m.Port)
			updateDeviceIdInDb(m.UuId, m.DeviceId, m.Status, m.Ip, m.Port)

			clients.GetOnvifProfiles(m.Ip, int(m.Port), m.Username, m.Password)

			Logger.Infof("mims-log-level-info mims-log-class-client, 设备：%s，状态：在线！", m.Ip)
		}

	} else {
		m.Status = "offline"
		m.ModifyTime = time.Now().Format("2006-01-02 15:04:05")
		updateDeviceStatusInDb(m.UuId, m.Status)

		Logger.Infof("mims-log-level-info mims-log-class-client, 设备：%s，状态：离线！", m.Ip)

		myVideoDeviceMgr.wsClientClose(m.UuId) //设备离线后，主动断开ws，等在线后重连
	}
}

//-----------------------------------------------------------------------------

func NetWorkStatus(ip string) bool {
	cmd := exec.Command("ping", ip, "-c", "1", "-W", "5") //linux
	//cmd := exec.Command("ping", ip, "-n", "1") //windows
	//	fmt.Println(ip, cmd)                       /////////////
	err := cmd.Run()
	if err != nil {
		//		fmt.Println(err.Error())
		return false
	} else {
		//		fmt.Println("Net Status , OK")
	}
	return true
}

//-----------------------------------------------------------------------------

func AddDeviceInfo(request *protos.DeviceReq, response *protos.DevicePes) error {
	//Logger.Infof("request:%v", request)

	uuId, _ := uuid.NewV4()
	uuIdStr := uuId.String()
	uuId32 := uuIdStr[0:31]

	createTime := time.Now().Format("2006-01-02 15:04:05")

	dbsDeviceInfo := &protos.DeviceInfo{}
	dbsDeviceInfo.UuId = uuId32
	dbsDeviceInfo.DeviceId = request.DeviceId
	dbsDeviceInfo.ChannelNum = request.ChannelNum
	dbsDeviceInfo.ProtocolType = request.ProtocolType
	dbsDeviceInfo.Ip = request.Ip
	dbsDeviceInfo.Port = request.Port
	dbsDeviceInfo.Username = request.UserName
	dbsDeviceInfo.Password = request.Password
	dbsDeviceInfo.DeviceName = request.DeviceName
	dbsDeviceInfo.DeviceType = request.DeviceType
	dbsDeviceInfo.Manufacturer = request.Manufacturer
	dbsDeviceInfo.VmsUrl = request.VmsUrl
	dbsDeviceInfo.AnalysisType = request.AnalysisType
	dbsDeviceInfo.NvrIp = request.NvrIp
	dbsDeviceInfo.NvrPassword = request.NvrPassword
	dbsDeviceInfo.NvrChannel = request.NvrChannel
	dbsDeviceInfo.Status = "offline"
	dbsDeviceInfo.CreateTime = createTime
	dbsDeviceInfo.ModifyTime = createTime

	err := dbs.DbAddDeviceInfo(dbsDeviceInfo)
	if err != nil {
		Logger.Errorf("DbAddDeviceInfo fail", err.Error())
		return err
	}

	var videoDevice VideoDevice
	videoDevice.UuId = uuId32
	videoDevice.DeviceId = request.DeviceId
	videoDevice.ChannelNum = request.ChannelNum
	videoDevice.ProtocolType = request.ProtocolType
	videoDevice.Ip = request.Ip
	videoDevice.Port = request.Port
	videoDevice.Username = request.UserName
	videoDevice.Password = request.Password
	videoDevice.DeviceName = request.DeviceName
	videoDevice.DeviceType = request.DeviceType
	videoDevice.Manufacturer = request.Manufacturer
	videoDevice.VmsUrl = request.VmsUrl
	videoDevice.AnalysisType = request.AnalysisType
	videoDevice.Status = "offline"
	videoDevice.NvrIp = request.NvrIp
	videoDevice.NvrPassword = request.NvrPassword
	videoDevice.NvrChannel = request.NvrChannel
	videoDevice.CreateTime = createTime
	videoDevice.ModifyTime = createTime

	myVideoDeviceMgr.add(&videoDevice)

	if videoDevice.ProtocolType == "onvif" {
		var pollInterface interface{} = &videoDevice
		easygo.StartTimerWithInterface(&videoDevice.OnlineTimer, 5000, pollInterface)
	}

	response.Result = "success"
	return nil
}

func UpdateDeviceInfo(request *protos.DeviceReq, response *protos.DevicePes) error {
	//Logger.Infof("request:%v", request)

	modifyTime := time.Now().Format("2006-01-02 15:04:05")

	device := myVideoDeviceMgr.get(request.UuId)
	if device == nil {
		return errors.New("UpdateDeviceInfo, UuId:%d is not exist")
	}

	if (device.Username != request.UserName) || (device.ProtocolType != request.ProtocolType) {
		return errors.New("UpdateDeviceInfo, Username and ProtocolType can't modify")
	}

	if device.AnalysisType != request.AnalysisType { //更改分析类型会导致ws问题
		return errors.New("UpdateDeviceInfo, AnalysisType can't modify")
	}

	jobBehavior := myJobBehaviorMgr.getByDeviceUuid(request.UuId)
	if jobBehavior != nil {
		return errors.New("设备已绑定任务，更新失败，请先解绑!")
	}

	//if (device.ProtocolType == "onvif") && (device.Ip != request.Ip) { //停止状态检测
	//	easygo.StopTimer(&device.OnlineTimer)
	//} //此处停止，device.OnlineTimer变false，下方重新开启后，device.OnlineTimer变回true，导致该定时器协程不能退出，实际会有两个协程在检测在线状态
	//状态置为offline，原有定时器会重新登录onvif

	device.DeviceId = request.DeviceId
	device.ChannelNum = request.ChannelNum
	device.Ip = request.Ip
	device.Port = request.Port
	device.Password = request.Password
	device.DeviceName = request.DeviceName
	device.DeviceType = request.DeviceType
	device.Manufacturer = request.Manufacturer
	device.VmsUrl = request.VmsUrl
	device.AnalysisType = request.AnalysisType
	device.Status = "offline"
	device.NvrIp = request.NvrIp
	device.NvrPassword = request.NvrPassword
	device.NvrChannel = request.NvrChannel
	device.ModifyTime = modifyTime

	var dbsDeviceInfo = &protos.DeviceInfo{}
	err := dbs.DbFindDeviceInfoById(request.UuId, dbsDeviceInfo)
	if err != nil {
		Logger.Errorf("DbFindDeviceInfoById fail", err.Error())
		return err
	}

	dbsDeviceInfo.DeviceId = request.DeviceId
	dbsDeviceInfo.ChannelNum = request.ChannelNum
	dbsDeviceInfo.ProtocolType = request.ProtocolType
	dbsDeviceInfo.Ip = request.Ip
	dbsDeviceInfo.Port = request.Port
	dbsDeviceInfo.Username = request.UserName
	dbsDeviceInfo.Password = request.Password
	dbsDeviceInfo.DeviceName = request.DeviceName
	dbsDeviceInfo.DeviceType = request.DeviceType
	dbsDeviceInfo.Manufacturer = request.Manufacturer
	dbsDeviceInfo.VmsUrl = request.VmsUrl
	dbsDeviceInfo.AnalysisType = request.AnalysisType
	dbsDeviceInfo.Status = "offline"
	dbsDeviceInfo.NvrIp = request.NvrIp
	dbsDeviceInfo.NvrPassword = request.NvrPassword
	dbsDeviceInfo.NvrChannel = request.NvrChannel
	dbsDeviceInfo.ModifyTime = modifyTime

	dbs.DbUpdateDeviceInfo(dbsDeviceInfo)

	//if device.ProtocolType == "onvif" {
	//	var pollInterface interface{} = &device
	//	easygo.StartTimerWithInterface(&device.OnlineTimer, 5000, pollInterface)
	//}

	response.Result = "success"
	return nil
}

func DeleteDeviceInfo(uuid string, response *protos.DevicePes) error {
	Logger.Infof("delete device: %s", uuid)

	device := myVideoDeviceMgr.get(uuid)
	if device == nil {
		return errors.New("DeleteDeviceInfo, UuId:%d is not exist")
	}

	jobBehavior := myJobBehaviorMgr.getByDeviceUuid(uuid)
	if jobBehavior != nil {
		return errors.New("设备已绑定任务，删除失败，请先解绑!")
	}

	if device.ProtocolType == "onvif" {
		//easygo.StopTimer(&device.OnlineTimer)
		//判断启用定时器则停止定时器
		if device.OnlineTimer {
			easygo.StopTimer(&device.OnlineTimer)
			device.DeleteFlag = true
		}
	}

	err := dbs.DbDeleteDeviceInfo(uuid)
	if err != nil {
		Logger.Errorf("DbDeleteDeviceInfo fail", err.Error())
		return err
	}

	//DeleteJobByDeviceUuid(uuid) //设备删除后，主动删除相关任务，并在任务删除同时关闭ws，先改为需手动解绑才能删设备
	//myVideoDeviceMgr.delete(uuid)

	response.Result = "success"
	return nil
}

func FindDeviceInfo(request *protos.PageInfo, response *protos.DeviceInfoPes) error {
	//	Logger.Info("查询设备列表")

	err, total, _, dbDeviceInfo := dbs.DbFindDeviceInfo(request.Page, request.Size)
	if err != nil {
		Logger.Info(err)
	}

	for i, _ := range dbDeviceInfo {
		jobBehavior := myJobBehaviorMgr.getByDeviceUuid(dbDeviceInfo[i].UuId)
		if jobBehavior != nil {
			dbDeviceInfo[i].JobUuId = jobBehavior.Uuid
		}
	}

	response.DeviceInfoList = dbDeviceInfo
	response.Total = total

	return nil
}

func FindDeviceUUipInfo(response *protos.DeviceInfoPes) error {
	//	Logger.Info("查询设备列表")

	err, _, _, dbDeviceInfo := dbs.DbFindDeviceInfo(0, 0)
	if err != nil {
		Logger.Info(err)
	}

	ipMap := make(map[string]*[]protos.DeviceInfo)
	for i, _ := range dbDeviceInfo {

		jobBehavior := myJobBehaviorMgr.getByDeviceUuid(dbDeviceInfo[i].UuId)
		if jobBehavior != nil {
			dbDeviceInfo[i].JobUuId = jobBehavior.Uuid
		}

		ipList, ok := ipMap[dbDeviceInfo[i].Ip]
		if ok {
			*ipList = append(*ipList, dbDeviceInfo[i])
		} else {
			newList := make([]protos.DeviceInfo, 0)
			newList = append(newList, dbDeviceInfo[i])
			ipMap[dbDeviceInfo[i].Ip] = &newList
		}
	}

	uuipList := make([]protos.DeviceInfo, 0)
	for _, v := range ipMap {
		find := 0
		for _, d := range *v {
			if d.AnalysisType == 2 { //优先使用后端视频分析的设备
				uuipList = append(uuipList, d)
				find = 1
				break
			} else if d.AnalysisType == 1 { //前端分析
				uuipList = append(uuipList, d)
				find = 1
				break
			}
		}
		if find == 0 {
			uuipList = append(uuipList, (*v)[0])
		}
	}

	response.DeviceInfoList = uuipList
	response.Total = len(uuipList)

	return nil
}

func FindDeviceInfoByIp(request *protos.DeviceReq, response *protos.DeviceInfo) error {
	//Logger.Info("查询设备")

	err := dbs.DbFindDeviceInfoByIp(request.Ip, response)

	return err
}

//-----------------------------------------------------------------------------

func initDeviceInfoData() {

	err, total, _, dbdeviceInfoList := dbs.DbFindDeviceInfo(0, 0)
	if err != nil {
		Logger.Errorf("initDeviceInfo fail", err.Error())
	}

	for _, dbV := range dbdeviceInfoList {

		var videoDevice VideoDevice
		videoDevice.UuId = dbV.UuId
		videoDevice.DeviceId = dbV.DeviceId
		videoDevice.ChannelNum = dbV.ChannelNum
		videoDevice.ProtocolType = dbV.ProtocolType
		videoDevice.Ip = dbV.Ip
		videoDevice.Port = dbV.Port
		videoDevice.Username = dbV.Username
		videoDevice.Password = dbV.Password
		videoDevice.DeviceName = dbV.DeviceName
		videoDevice.DeviceType = dbV.DeviceType
		videoDevice.Manufacturer = dbV.Manufacturer
		videoDevice.VmsUrl = dbV.VmsUrl
		videoDevice.AnalysisType = dbV.AnalysisType
		videoDevice.Status = dbV.Status
		videoDevice.NvrIp = dbV.NvrIp
		videoDevice.NvrPassword = dbV.NvrPassword
		videoDevice.NvrChannel = dbV.NvrChannel
		videoDevice.CreateTime = dbV.CreateTime
		videoDevice.ModifyTime = dbV.ModifyTime

		fmt.Println(videoDevice) //////////////////////////////
		myVideoDeviceMgr.add(&videoDevice)

		if videoDevice.ProtocolType == "onvif" {
			videoDevice.Status = "offline" //需要每次初始化获取profile
			var pollInterface interface{} = &videoDevice
			easygo.StartTimerWithInterface(&videoDevice.OnlineTimer, 5000, pollInterface)
		}

		Logger.Infof("mims-log-level-info mims-log-class-server, 加载设备：%s，ip:%s", videoDevice.DeviceName, videoDevice.Ip)
	}
	//Logger.Debugf("load device num:%d", total)
	Logger.Infof("mims-log-level-info mims-log-class-server, 加载设备数量：%d", total)
}

//-----------------------------------------------------------------------------

func updateDeviceStatusInDb(uuid string, status string) {

	var dbDeviceInfo = &protos.DeviceInfo{}
	err := dbs.DbFindDeviceInfoById(uuid, dbDeviceInfo)
	if err != nil {
		Logger.Errorf("DbFindDeviceInfoById fail", err.Error())
		return
	}
	dbDeviceInfo.ModifyTime = time.Now().Format("2006-01-02 15:04:05")
	dbDeviceInfo.Status = status
	dbs.DbUpdateDeviceInfo(dbDeviceInfo)
}

func updateDeviceIdInDb(uuid string, deviceId string, status string, ip string, port int64) {

	var dbDeviceInfo = &protos.DeviceInfo{}
	err := dbs.DbFindDeviceInfoById(uuid, dbDeviceInfo)
	if err != nil {
		Logger.Errorf("DbFindDeviceInfoById fail", err.Error())
		return
	}
	dbDeviceInfo.ModifyTime = time.Now().Format("2006-01-02 15:04:05")
	dbDeviceInfo.DeviceId = deviceId
	dbDeviceInfo.Status = status
	dbDeviceInfo.Ip = ip
	dbDeviceInfo.Port = port
	dbs.DbUpdateDeviceInfo(dbDeviceInfo)
}

//-----------------------------------------------------------------------------

func updateDeviceStatusInMem(uuid string, status string) {

	device := myVideoDeviceMgr.get(uuid)
	if device == nil {
		return
	}

	device.ModifyTime = time.Now().Format("2006-01-02 15:04:05")
	device.Status = status
}

func updateDeviceIdInMem(uuid string, deviceId string, status string, ip string, port int64) {

	device := myVideoDeviceMgr.get(uuid)
	if device == nil {
		return
	}

	device.ModifyTime = time.Now().Format("2006-01-02 15:04:05")
	device.DeviceId = deviceId
	device.Status = status
	device.Ip = ip
	device.Port = port
}

//-----------------------------------------------------------------------------

func FindVmsInfo(analysisType int64, response *protos.VmsInfo) error {

	//后端视频分析2，后端图片分析3
	if analysisType == 3 {
		photoIms := clients.GetImsInfo()

		response.Total = len(photoIms)
		response.VmsUrl = photoIms
	} else { //视频不管要不要分析，都要推流
		videoVms := clients.GetVmsInfo()

		response.Total = len(videoVms)
		response.VmsUrl = videoVms
	}

	return nil
}

//-----------------------------------------------------------------------------

func timerDeviceClearHandler() {
	myVideoDeviceMgr.clearDeleteDevice()
}

func initDeviceInfo() {

	initDeviceInfoData()

	initWs()

	var myTimerClearTask bool
	easygo.StartTimer(&myTimerClearTask, 3000, timerDeviceClearHandler)
}
