package models

import (
	"clients"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/ioutil"
	"os"
	"protos"
	"sync"
	"time"
)

//=================================================================================

type DeviceIpPicNum struct {
	PicNum string
	mutex  sync.Mutex
}

type DevicePicMgr struct {
	Pic   map[string]*DeviceIpPicNum
	mutex sync.Mutex
}

//---------------------------------------------var

var (
	myDevicePicMgr = &DevicePicMgr{
		Pic: make(map[string]*DeviceIpPicNum),
	}
)

//---------------------------------------------DevicePicMgr

func (m *DevicePicMgr) initIp(ip string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	_, ok := m.Pic[ip]
	if ok == false {
		picNew := &DeviceIpPicNum{}
		picNew.PicNum = ""
		m.Pic[ip] = picNew
	}

	return nil
}

func (m *DevicePicMgr) set(ip string, pic *DeviceIpPicNum) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Pic[ip] = pic

	return nil
}

func (m *DevicePicMgr) get(ip string) *DeviceIpPicNum {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	pic, ok := m.Pic[ip]

	if ok {
		return pic
	} else {
		return nil
	}
}

//=================================================================================

func DevicePictureCapture(ip string, filename string) error {

	err, deviceId := myVideoDeviceMgr.findByIp(ip)
	if err != nil {
		Logger.Debugf("DevicePictureCapture can't find ip %s", ip)
		return err
	}

	device := myVideoDeviceMgr.get(deviceId)
	if device == nil || device.Status != "online" {
		return errors.New("device can't find or not online")
	}

	err, snapUrl := clients.GetOnvifSnapshotUri(device.Ip, int(device.Port), device.Username, device.Password, 0) //通道0 1效果一样
	if err != nil {
		return err
	}

	err = clients.UrlFileDownloadWithCmd(snapUrl, filename, device.Username, device.Password)
	if err != nil {
		return err
	}

	return nil
}

func CopyFile(dstName, srcName string) (written int64, err error) {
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

func pictureDetectRealTime(jobBehavior *JobBehavior) {

	device := myVideoDeviceMgr.get(jobBehavior.DeviceUuid)
	if device == nil {
		return
	}
	if (device.AnalysisType != 3) || (device.VmsUrl == "") {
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

	filename := jobBehavior.DeviceIp + jobBehavior.JobType + ".jpg"
	srcFile := "../photos/" + filename

	picPtr := myDevicePicMgr.get(jobBehavior.DeviceIp)
	if picPtr == nil {
		Logger.Errorf("myDevicePicMgr.get %s nil", jobBehavior.DeviceIp)
		return
	}

	picPtr.mutex.Lock() ///////该ip加锁，抓图时间较长，防止抓图过程中其他任务使用图片
	//Logger.Errorf("-------------GbsPhotoCapture start: %s", jobBehavior.JobName) //////////////////////

	pic := picPtr.PicNum
	picTime := time.Now().Format("2006-01-02_15:04:05.999")

	//初始公共为空, 公共不为空、上次不为空、公共和上次相同
	if (pic == "") || ((pic != "") && (jobBehavior.LastPic != "") && (jobBehavior.LastPic == pic)) {

		err := DevicePictureCapture(jobBehavior.DeviceIp, srcFile)
		if err != nil {
			Logger.Errorf("DevicePictureCapture fail %s: %s", jobBehavior.DeviceIp, err.Error())
			picPtr.mutex.Unlock()
			return
		}
		picPtr.PicNum = picTime
		myDevicePicMgr.set(jobBehavior.DeviceIp, picPtr) //设置公共
		jobBehavior.LastPic = picTime                    //设置1号

	} else { //公共不为空、上次为空，公共不为空、上次不为空、公共和上次不同
		jobBehavior.LastPic = pic //设置上次
	}

	//Logger.Errorf("-------------GbsPhotoCapture end: %s", jobBehavior.JobName) //////////////////////
	picPtr.mutex.Unlock() /////////

	detResult := &protos.ImsDetectionResult{}
	err := clients.ImsPhotoTest(device.VmsUrl, jobBehavior.JobTypeIms, jobBehavior.DeviceIp+jobBehavior.JobType, "0.5", srcFile, detResult)
	if err != nil {
		Logger.Errorf("ImsPhotoTest fail: %s", err.Error())
		return
	}

	needAlarm := false
	jobType := jobBehavior.JobTypeIms
	content := ""

	detectionBox := make([]protos.DetectionBox, 0)
	for _, box := range detResult.DetBox {
		det := protos.DetectionBox{}
		det.X = box.X
		det.Y = box.Y
		det.W = box.W
		det.H = box.H
		det.Score = box.Score
		det.Class = box.Class
		detectionBox = append(detectionBox, det)
	}

	var invalidBoxes []protos.DetectionBox
	switch {
	case jobType == "invade": //
		//0人
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("警戒区内人数：", detectionBox, true, targetClass, jobBehavior)
		content = "警戒区内有人闯入！"
	case jobType == "border": //
		//0 none, 1 white, 2 blue, 3 red, 4 yellow 安全帽
		targetClass := []int{0, 1, 2, 3, 4}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("警戒区内人数：", detectionBox, true, targetClass, jobBehavior)
		content = "警戒区内有人闯入！"
	case jobType == "safehat":
		//0未戴安全帽,1戴安全帽,2未穿工服,3穿工服
		//targetClass := []int{0, 2}
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("安全帽工服异常：", detectionBox, true, targetClass, jobBehavior)
		content = "安全帽工服异常！"
	case jobType == "block":
		//0大块煤
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("大块煤数量：", detectionBox, true, targetClass, jobBehavior)
	//case jobType == "heapblock":
	//	needAlarm, invalidBoxes, content = heapblockJobIllegalCheck(detectionBox, jobBehavior)

	case jobType == "sprag":
		//0护帮
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("护帮数量：", detectionBox, true, targetClass, jobBehavior)
	case jobType == "sprag_fold":
		//0全收起，1三级收起，2三级半展开，3全展开
		targetClass := []int{0, 1, 2, 3}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("护帮数量：", detectionBox, true, targetClass, jobBehavior)
	case jobType == "belt":
		//0皮带站人？
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("皮带站人：", detectionBox, true, targetClass, jobBehavior)
		content = "有人闯入，请马上停止皮带！"
	case jobType == "impurity":
		//0异物石块
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck("异物石块：", detectionBox, true, targetClass, jobBehavior)
		content = "有异物石块！"
	case jobType == "chain":
		//0倾斜 1水平
		targetClass := []int{0}
		needAlarm, invalidBoxes, content = commonJobRealTimeCheck(" ", detectionBox, true, targetClass, jobBehavior)
		content = "刮板机拉斜，请停机！"
	default:
		Logger.Debugf("jobType : %s not support", jobType)
		return
	}

	//Logger.Debugf("=====needAlarm:%v, detResult:%v", needAlarm, detResult) ////////

	if needAlarm {
		md5 := time.Now().Format("2006-01-02_15:04:05.999") + "_" + jobBehavior.Uuid + ".jpg"
		alarmFile := "../photos/" + md5
		CopyFile(alarmFile, srcFile)

		ff, _ := ioutil.ReadFile(srcFile)
		imgBase64 := base64.StdEncoding.EncodeToString([]byte(ff))

		addTaskData(jobBehavior.Uuid, jobBehavior.IsIllegal, jobBehavior.JobType, device.Ip, device.DeviceName, invalidBoxes, content, md5)
		//Logger.Debugf("=====jobBehavior.Uuid: %s, len(invalidBoxes): %d", jobBehavior.Uuid, len(invalidBoxes)) ///////////
		SaveLastAlarmVideo(jobBehavior.DeviceUuid)

		behaviorAlarm := protos.BehaviorRealTime{}
		behaviorAlarm.DeviceUuid = jobBehavior.DeviceUuid
		behaviorAlarm.AlarmMsg = content
		behaviorAlarm.Total = len(invalidBoxes)
		behaviorAlarm.Image = imgBase64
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
