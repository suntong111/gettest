package models

import (
	"dbs"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"protos"
	"strconv"
	"sync"
	"time"

	//	"biliver.com/easygo"
	"github.com/excelize-master"
	"github.com/satori/go.uuid"
	"golang.org/x/net/websocket"
)

type DevicePositionMgr struct {
	Position map[string]*protos.DevicePositionInfo
	mutex    sync.Mutex
}

type PositionRelationMgr struct {
	Relation map[string]*protos.PositionRelationInfo
	mutex    sync.Mutex
}

type PositionAnalysisMgr struct {
	Position map[string]*protos.PositionAnalysisInfo
	mutex    sync.Mutex
}

//-----------------------------------------------------------------------------

var (
	myDevicePositionMgr = &DevicePositionMgr{
		Position: make(map[string]*protos.DevicePositionInfo),
	}
	myPositionRelationMgr = &PositionRelationMgr{
		Relation: make(map[string]*protos.PositionRelationInfo),
	}
	myPositionAnalysisMgr = &PositionAnalysisMgr{
		Position: make(map[string]*protos.PositionAnalysisInfo),
	}

	myVmsVideoAnaDevice = make([]string, 0)

	myMachineReceiveTime      string
	myMachineStatus           string
	myMachinePosition         int64
	myMachineDirection        int64
	myMachineDirectionStopMin int64
	myMachineValidDirection   int64
	myPositionListenPort      int64
	myAutoSwitch              int64
	myFreePreset              int64
	myWorkingDirection        int64
	myBackSpragEnable         int64

	myFrontSpragDeviceId string
	myBackSpragDeviceId  string

	myMaxPosition int64
	myMinPosition int64

	mySpragPairNum int
	myAnalysisMode int
)

//-----------------------------------------------------------------------------

func (m *DevicePositionMgr) add(info *protos.DevicePositionInfo) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Position[info.Uuid] = info

	if info.Position > myMaxPosition {
		myMaxPosition = info.Position
	}
	if info.Position < myMinPosition {
		myMinPosition = info.Position
	}

	return nil
}

func (m *DevicePositionMgr) clear() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Position = make(map[string]*protos.DevicePositionInfo)

	return nil
}

func (m *DevicePositionMgr) findByPosition(position int64) (error, *protos.DevicePositionInfo) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for id, p := range m.Position {
		if p.Position == position {
			return nil, m.Position[id]
		}
	}

	return errors.New("can't find position"), nil
}

func (m *DevicePositionMgr) findContinuousPosition(direction string, num int, position int64) []*protos.DevicePositionInfo {

	findPosition := make([]*protos.DevicePositionInfo, 0)

	err, continuousIp := caclDeviceIpByPosition(position)
	if err != nil {
		return findPosition
	}
	//fmt.Println("--------------------------direction,num,position,myMaxPosition", direction, num, position, myMaxPosition) ////////
	if direction == "big" {
		for i := position + 1; i <= myMaxPosition; i++ {
			for id, p := range m.Position {
				if p.Position == i {
					//fmt.Println("big--------------------------i,p.DeviceIp", i, p.DeviceIp) ////////
					if p.DeviceIp != continuousIp {
						findPosition = append(findPosition, m.Position[id])
						if len(findPosition) >= num {
							//fmt.Println("--------------------------findPosition", findPosition) ////////
							return findPosition
						}
						continuousIp = p.DeviceIp
					}
					break
				}
			}
		}
	} else if direction == "small" {
		for i := position - 1; i >= myMinPosition; i-- {
			for id, p := range m.Position {
				if p.Position == i {
					if p.DeviceIp != continuousIp {
						findPosition = append(findPosition, m.Position[id])
						if len(findPosition) >= num {
							return findPosition
						}
						continuousIp = p.DeviceIp
					}
					break
				}
			}
		}
	}

	return findPosition
}

//-----------------------------------------------------------------------------

func (m *PositionRelationMgr) add(info *protos.PositionRelationInfo) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Relation[info.Uuid] = info

	return nil
}

func (m *PositionRelationMgr) clear() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Relation = make(map[string]*protos.PositionRelationInfo)

	return nil
}

func (m *PositionRelationMgr) findByPosition(position int64) (error, *protos.PositionRelationInfo) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for id, r := range m.Relation {
		if r.Position == position {
			return nil, m.Relation[id]
		}
	}

	return errors.New("can't find position"), nil
}

//-----------------------------------------------------------------------------

func (m *PositionAnalysisMgr) add(info *protos.PositionAnalysisInfo) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Position[info.Uuid] = info
	myAnalysisMode = 1

	return nil
}

func (m *PositionAnalysisMgr) clear() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Position = make(map[string]*protos.PositionAnalysisInfo)
	myAnalysisMode = 0

	return nil
}

func (m *PositionAnalysisMgr) findByPosition(position int64) (error, []*protos.PositionAnalysisInfo) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	infoList := make([]*protos.PositionAnalysisInfo, 0)
	for id, p := range m.Position {
		if p.Position == position {
			infoList = append(infoList, m.Position[id])
		}
	}

	return nil, infoList
}

// ==============================================================================

func SaveMachinePosition(position, direction int64) error {

	err, _, infoList := dbs.DbGetMachinePosition()
	if err != nil {
		return err
	}

	request := &protos.MachinePositionInfo{}
	request.Position = position
	request.Direction = direction
	request.ReceiveTime = time.Now().Format("2006-01-02 15:04:05")

	if len(infoList) == 0 {
		uuid, _ := uuid.NewV4()
		request.Uuid = uuid.String()
		err := dbs.DbAddMachinePosition(request)
		if err != nil {
			return err
		}

	} else {
		request.Uuid = infoList[0].Uuid
		err := dbs.DbPutMachinePosition(request)
		if err != nil {
			return err
		}
	}

	return nil
}

func caclDeviceUuidByPosition(position int64) (error, string) {

	err, devPosition := findDevicePosition(position)
	if err != nil {
		return err, ""
	}

	_, devList := myVideoDeviceMgr.findAllByIp(devPosition.DeviceIp)
	if len(devList) == 0 {
		return errors.New("no device found"), ""
	} else {
		preUuid := ""
		for _, dev := range devList {
			if dev.AnalysisType == 2 { //优先返回后端视频分析
				//return nil, dev.UuId //旧版直接返回，只取同一ip的第一个视频分析设备

				analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(dev.UuId) //新增,取护帮分析设备
				if analysis == "sprag_fold" {
					return nil, dev.UuId
				}
				preUuid = dev.UuId
			}
		}
		if preUuid != "" {
			return nil, preUuid //新增，优先返回护帮，没有护帮返回视频分析，没有视频分析返回普通uuid
		}

		return nil, devList[0].UuId
	}
}

func caclDeviceIpByPosition(position int64) (error, string) {

	err, devPosition := findDevicePosition(position)
	if err != nil {
		return err, ""
	}

	return nil, devPosition.DeviceIp
}

func caclAnalysisVideoUuidByPosition(position int64) (error, string) {

	err, devPosition := findDevicePosition(position)
	if err != nil {
		return err, ""
	}

	_, devList := myVideoDeviceMgr.findAllByIp(devPosition.DeviceIp)
	if len(devList) == 0 {
		return errors.New("no device found"), ""
	} else {
		preUuid := ""
		for _, dev := range devList {
			if dev.AnalysisType == 2 { //返回后端视频分析
				//return nil, dev.UuId //旧版直接返回，只取同一ip的第一个视频分析设备
				analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(dev.UuId) //新增,取护帮分析设备
				if analysis == "sprag_fold" {
					return nil, dev.UuId
				}
				preUuid = dev.UuId
			}
		}
		if preUuid != "" {
			return nil, preUuid //新增，优先返回护帮，没有护帮返回视频分析
		}

		return errors.New("analysisType is not video"), ""
	}
}

func caclAllAnalysisVideoUuidByOne(uuid string) (error, []string) {

	device := myVideoDeviceMgr.get(uuid)
	if device == nil {
		errStr := fmt.Sprintf("can't find device: %s", uuid)
		return errors.New(errStr), nil
	}

	ids := make([]string, 0)
	_, devList := myVideoDeviceMgr.findAllByIp(device.Ip)
	for _, dev := range devList {
		ids = append(ids, dev.UuId)
	}

	return nil, ids
}

//无数据返回失败
func GetMachinePosition(response *protos.CurrentPositionInfo) error {

	err, _, infoList := dbs.DbGetMachinePosition()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		return nil
	} else {

		err, positionRelation := findPositionRelation(infoList[0].Position)
		if err != nil {
			return err
		}

		trace1Position := int64(-1)
		trace2Position := int64(-1)
		trace3Position := int64(-1)
		trace4Position := int64(-1)
		chute1Position := int64(-1)
		chute2Position := int64(-1)
		chute3Position := int64(-1)
		chute4Position := int64(-1)
		if infoList[0].Direction == 0 { //add new
			infoList[0].Direction = myMachineValidDirection
		}
		if infoList[0].Direction == 1 { //0左，1右，2停机？停机是否要播放视频？
			response.SpragPosition = positionRelation.LeftFrontSprag
			response.BackSpragPosition = positionRelation.LeftBackSprag
			trace1Position = positionRelation.LeftTrace1
			trace2Position = positionRelation.LeftTrace2
			trace3Position = positionRelation.LeftTrace3
			trace4Position = positionRelation.LeftTrace4
			chute1Position = positionRelation.LeftChute1
			chute2Position = positionRelation.LeftChute2
			chute3Position = positionRelation.LeftChute3
			chute4Position = positionRelation.LeftChute4
		} else if infoList[0].Direction == 2 {
			response.SpragPosition = positionRelation.RightFrontSprag
			response.BackSpragPosition = positionRelation.RightBackSprag
			trace1Position = positionRelation.RightTrace1
			trace2Position = positionRelation.RightTrace2
			trace3Position = positionRelation.RightTrace3
			trace4Position = positionRelation.RightTrace4
			chute1Position = positionRelation.RightChute1
			chute2Position = positionRelation.RightChute2
			chute3Position = positionRelation.RightChute3
			chute4Position = positionRelation.RightChute4
		}

		_, spragDeviceId := caclDeviceUuidByPosition(response.SpragPosition)
		response.SpragDeviceUuid = spragDeviceId
		if spragDeviceId != "" {
			response.SpragDeviceIp = myVideoDeviceMgr.Devicer[spragDeviceId].Ip
			response.SpragDeviceStatus = myVideoDeviceMgr.Devicer[spragDeviceId].Status
		}

		_, backSpragDeviceId := caclDeviceUuidByPosition(response.BackSpragPosition)
		response.BackSpragDeviceUuid = backSpragDeviceId
		if backSpragDeviceId != "" {
			response.BackSpragDeviceIp = myVideoDeviceMgr.Devicer[backSpragDeviceId].Ip
			response.BackSpragDeviceStatus = myVideoDeviceMgr.Devicer[backSpragDeviceId].Status
		}

		_, trace1DeviceId := caclDeviceUuidByPosition(trace1Position)
		response.Trace1DeviceUuid = trace1DeviceId

		_, trace2DeviceId := caclDeviceUuidByPosition(trace2Position)
		response.Trace2DeviceUuid = trace2DeviceId

		_, trace3DeviceId := caclDeviceUuidByPosition(trace3Position)
		response.Trace3DeviceUuid = trace3DeviceId

		_, trace4DeviceId := caclDeviceUuidByPosition(trace4Position)
		response.Trace4DeviceUuid = trace4DeviceId

		_, chute1DeviceId := caclDeviceUuidByPosition(chute1Position)
		response.Chute1DeviceUuid = chute1DeviceId

		_, chute2DeviceId := caclDeviceUuidByPosition(chute2Position)
		response.Chute2DeviceUuid = chute2DeviceId

		_, chute3DeviceId := caclDeviceUuidByPosition(chute3Position)
		response.Chute3DeviceUuid = chute3DeviceId

		_, chute4DeviceId := caclDeviceUuidByPosition(chute4Position)
		response.Chute4DeviceUuid = chute4DeviceId

		response.MachinePosition = infoList[0].Position
		response.Direction = infoList[0].Direction
		response.MachineStatus = myMachineStatus
	}

	return nil
}

// ==============================================================================

func PostAutoPositionSwitch(request *protos.AutoPositionSwitchInfo, response *protos.UuidRes) error {

	err, _, infoList := dbs.DbGetAutoPositionSwitch()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		uuid, _ := uuid.NewV4()
		request.Uuid = uuid.String()
		err := dbs.DbAddAutoPositionSwitch(request)
		if err != nil {
			return err
		}

		response.Uuid = request.Uuid
	} else {
		request.Uuid = infoList[0].Uuid
		err := dbs.DbPutAutoPositionSwitch(request)
		if err != nil {
			return err
		}

		response.Uuid = request.Uuid
	}

	//myPositionListenPort = request.PositionListenPort
	myAutoSwitch = request.AutoSwitch
	myFreePreset = request.FreePreset
	myWorkingDirection = request.WorkingDirection
	myBackSpragEnable = request.BackSpragEnable

	return nil
}

//uuid为空，则无数据，未配置
func GetAutoPositionSwitch(response *protos.AutoPositionSwitchInfo) error {

	err, _, infoList := dbs.DbGetAutoPositionSwitch()
	if err != nil {
		return err
	}

	if len(infoList) == 0 {
		return nil
	} else {
		response.Uuid = infoList[0].Uuid
		response.PositionListenPort = infoList[0].PositionListenPort
		response.AutoSwitch = infoList[0].AutoSwitch
		response.FreePreset = infoList[0].FreePreset
		response.WorkingDirection = infoList[0].WorkingDirection
		response.BackSpragEnable = infoList[0].BackSpragEnable
	}

	return nil
}

// ==============================================================================

func LoadDevicePositionExcel(r io.Reader, response *protos.DevicePes) error {

	xlsx, err := excelize.OpenReader(r)
	if err != nil {
		response.Result = "fail"
		return err
	}

	rows, _ := xlsx.GetRows("Sheet1")
	if len(rows) < 1 {
		response.Result = "fail"
		return errors.New("rows num < 1")
	}

	titleStartRow := 0
	positionIndex := -1
	deviceIpIndex := -1

	//查找表头起始行号
	endfor := false
	for n, row := range rows {
		for _, item := range row {
			if item == "位置编号" {
				if len(row) < 2 {
					response.Result = "fail"
					return errors.New("column num < 2")
				}
				titleStartRow = n
				endfor = true
				break
			}
		}

		if endfor {
			break
		}
	}

	//查找所需列号
	for key, item := range rows[titleStartRow] {
		if item == "位置编号" {
			positionIndex = key
		}
		if item == "摄像头" {
			deviceIpIndex = key
		}
	}

	maxIndex := 0
	if positionIndex == -1 {
		response.Result = "fail"
		return errors.New("column 位置编号 not found")
	} else if positionIndex > maxIndex {
		maxIndex = positionIndex
	}
	if deviceIpIndex == -1 {
		response.Result = "fail"
		return errors.New("column 摄像头 not found")
	} else if deviceIpIndex > maxIndex {
		maxIndex = deviceIpIndex
	}

	dbs.DbClearDevicePosition()

	//startRowLen := len(rows[titleStartRow])
	for i, row := range rows {
		if i <= titleStartRow {
			continue
		}

		if len(row) < maxIndex+1 {
			continue
		}

		positionNum, err := strconv.Atoi(row[positionIndex])
		if err != nil {
			return err
		}

		info := &protos.DevicePositionInfo{}
		uuid, _ := uuid.NewV4()
		info.Uuid = uuid.String()
		info.Position = int64(positionNum)
		info.DeviceIp = row[deviceIpIndex]

		err = dbs.DbAddDevicePosition(info)
		if err != nil {
			response.Result = "fail"
			return err
		}
	}

	//同步到内存，并提供内存查询接口
	_, _, infoList := dbs.DbGetDevicePosition(0, 0)
	if len(infoList) > 0 {
		myDevicePositionMgr.clear()
		myMaxPosition = 0
		myMinPosition = 1000
		for i := 0; i < len(infoList); i++ {
			myDevicePositionMgr.add(&infoList[i])
		}
	}

	response.Result = "success"
	return nil
}

func findDevicePosition(position int64) (error, *protos.DevicePositionInfo) {

	return myDevicePositionMgr.findByPosition(position)
}

func GetDevicePosition(page int, pageSize int, response *protos.GetDevicePositionRes) error {

	err, total, infoList := dbs.DbGetDevicePosition(page, pageSize)
	if err != nil {
		return err
	}

	response.InfoList = infoList
	response.Total = total

	return nil
}

// ==============================================================================

func LoadPositionRelationExcel(r io.Reader, response *protos.DevicePes) error {

	xlsx, err := excelize.OpenReader(r)
	if err != nil {
		response.Result = "fail"
		return err
	}

	rows, _ := xlsx.GetRows("Sheet1")
	if len(rows) < 1 {
		response.Result = "fail"
		return errors.New("rows num < 1")
	}

	titleStartRow := 0
	positionIndex := -1
	leftFrontSpragIndex := -1
	leftFrontSpragPresetIndex := -1
	leftBackSpragIndex := -1
	leftBackSpragPresetIndex := -1
	leftFreeIndex := -1
	rightFrontSpragIndex := -1
	rightFrontSpragPresetIndex := -1
	rightBackSpragIndex := -1
	rightBackSpragPresetIndex := -1
	rightFreeIndex := -1
	leftTrace1Index := -1
	leftTrace1PresetIndex := -1
	leftTrace2Index := -1
	leftTrace2PresetIndex := -1
	leftTrace3Index := -1
	leftTrace3PresetIndex := -1
	leftTrace4Index := -1
	leftTrace4PresetIndex := -1
	rightTrace1Index := -1
	rightTrace1PresetIndex := -1
	rightTrace2Index := -1
	rightTrace2PresetIndex := -1
	rightTrace3Index := -1
	rightTrace3PresetIndex := -1
	rightTrace4Index := -1
	rightTrace4PresetIndex := -1
	leftChute1Index := -1
	leftChute1PresetIndex := -1
	leftChute2Index := -1
	leftChute2PresetIndex := -1
	leftChute3Index := -1
	leftChute3PresetIndex := -1
	leftChute4Index := -1
	leftChute4PresetIndex := -1
	rightChute1Index := -1
	rightChute1PresetIndex := -1
	rightChute2Index := -1
	rightChute2PresetIndex := -1
	rightChute3Index := -1
	rightChute3PresetIndex := -1
	rightChute4Index := -1
	rightChute4PresetIndex := -1

	//查找表头起始行号
	endfor := false
	for n, row := range rows {
		for _, item := range row {
			if item == "煤机位置" {
				if len(row) < 43 {
					response.Result = "fail"
					return errors.New("column num < 43")
				}
				titleStartRow = n
				endfor = true
				break
			}
		}

		if endfor {
			break
		}
	}

	//查找所需列号
	for key, item := range rows[titleStartRow] {
		if item == "煤机位置" {
			positionIndex = key
		}
		if item == "左前摄像头" {
			leftFrontSpragIndex = key
		}
		if item == "左前预置位" {
			leftFrontSpragPresetIndex = key
		}
		if item == "左后摄像头" {
			leftBackSpragIndex = key
		}
		if item == "左后预置位" {
			leftBackSpragPresetIndex = key
		}
		if item == "左空闲摄像头" {
			leftFreeIndex = key
		}
		if item == "右前摄像头" {
			rightFrontSpragIndex = key
		}
		if item == "右前预置位" {
			rightFrontSpragPresetIndex = key
		}
		if item == "右后摄像头" {
			rightBackSpragIndex = key
		}
		if item == "右后预置位" {
			rightBackSpragPresetIndex = key
		}
		if item == "右空闲摄像头" {
			rightFreeIndex = key
		}
		if item == "左向跟机1" {
			leftTrace1Index = key
		}
		if item == "左向跟机预置位1" {
			leftTrace1PresetIndex = key
		}
		if item == "左向跟机2" {
			leftTrace2Index = key
		}
		if item == "左向跟机预置位2" {
			leftTrace2PresetIndex = key
		}
		if item == "左向跟机3" {
			leftTrace3Index = key
		}
		if item == "左向跟机预置位3" {
			leftTrace3PresetIndex = key
		}
		if item == "左向跟机4" {
			leftTrace4Index = key
		}
		if item == "左向跟机预置位4" {
			leftTrace4PresetIndex = key
		}
		if item == "右向跟机1" {
			rightTrace1Index = key
		}
		if item == "右向跟机预置位1" {
			rightTrace1PresetIndex = key
		}
		if item == "右向跟机2" {
			rightTrace2Index = key
		}
		if item == "右向跟机预置位2" {
			rightTrace2PresetIndex = key
		}
		if item == "右向跟机3" {
			rightTrace3Index = key
		}
		if item == "右向跟机预置位3" {
			rightTrace3PresetIndex = key
		}
		if item == "右向跟机4" {
			rightTrace4Index = key
		}
		if item == "右向跟机预置位4" {
			rightTrace4PresetIndex = key
		}
		if item == "左向顺槽1" {
			leftChute1Index = key
		}
		if item == "左向顺槽预置位1" {
			leftChute1PresetIndex = key
		}
		if item == "左向顺槽2" {
			leftChute2Index = key
		}
		if item == "左向顺槽预置位2" {
			leftChute2PresetIndex = key
		}
		if item == "左向顺槽3" {
			leftChute3Index = key
		}
		if item == "左向顺槽预置位3" {
			leftChute3PresetIndex = key
		}
		if item == "左向顺槽4" {
			leftChute4Index = key
		}
		if item == "左向顺槽预置位4" {
			leftChute4PresetIndex = key
		}
		if item == "右向顺槽1" {
			rightChute1Index = key
		}
		if item == "右向顺槽预置位1" {
			rightChute1PresetIndex = key
		}
		if item == "右向顺槽2" {
			rightChute2Index = key
		}
		if item == "右向顺槽预置位2" {
			rightChute2PresetIndex = key
		}
		if item == "右向顺槽3" {
			rightChute3Index = key
		}
		if item == "右向顺槽预置位3" {
			rightChute3PresetIndex = key
		}
		if item == "右向顺槽4" {
			rightChute4Index = key
		}
		if item == "右向顺槽预置位4" {
			rightChute4PresetIndex = key
		}
	}

	maxIndex := 0
	if positionIndex == -1 {
		response.Result = "fail"
		return errors.New("column 煤机位置 not found")
	} else if positionIndex > maxIndex {
		maxIndex = positionIndex
	}
	if leftFrontSpragIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左前摄像头 not found")
	} else if leftFrontSpragIndex > maxIndex {
		maxIndex = leftFrontSpragIndex
	}
	if leftFrontSpragPresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左前预置位 not found")
	} else if leftFrontSpragPresetIndex > maxIndex {
		maxIndex = leftFrontSpragPresetIndex
	}
	if leftBackSpragIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左后摄像头 not found")
	} else if leftBackSpragIndex > maxIndex {
		maxIndex = leftBackSpragIndex
	}
	if leftBackSpragPresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左后预置位 not found")
	} else if leftBackSpragPresetIndex > maxIndex {
		maxIndex = leftBackSpragPresetIndex
	}
	if leftFreeIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左空闲摄像头 not found")
	} else if leftFreeIndex > maxIndex {
		maxIndex = leftFreeIndex
	}
	if rightFrontSpragIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右前摄像头 not found")
	} else if rightFrontSpragIndex > maxIndex {
		maxIndex = rightFrontSpragIndex
	}
	if rightFrontSpragPresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右前预置位 not found")
	} else if rightFrontSpragPresetIndex > maxIndex {
		maxIndex = rightFrontSpragPresetIndex
	}
	if rightBackSpragIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右后摄像头 not found")
	} else if rightBackSpragIndex > maxIndex {
		maxIndex = rightBackSpragIndex
	}
	if rightBackSpragPresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右后预置位 not found")
	} else if rightBackSpragPresetIndex > maxIndex {
		maxIndex = rightBackSpragPresetIndex
	}
	if rightFreeIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右空闲摄像头 not found")
	} else if rightFreeIndex > maxIndex {
		maxIndex = rightFreeIndex
	}
	if leftTrace1Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机1 not found")
	} else if leftTrace1Index > maxIndex {
		maxIndex = leftTrace1Index
	}
	if leftTrace1PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机预置位1 not found")
	} else if leftTrace1PresetIndex > maxIndex {
		maxIndex = leftTrace1PresetIndex
	}
	if leftTrace2Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机2 not found")
	} else if leftTrace2Index > maxIndex {
		maxIndex = leftTrace2Index
	}
	if leftTrace2PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机预置位2 not found")
	} else if leftTrace2PresetIndex > maxIndex {
		maxIndex = leftTrace2PresetIndex
	}
	if leftTrace3Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机3 not found")
	} else if leftTrace3Index > maxIndex {
		maxIndex = leftTrace3Index
	}
	if leftTrace3PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机预置位3 not found")
	} else if leftTrace3PresetIndex > maxIndex {
		maxIndex = leftTrace3PresetIndex
	}
	if leftTrace4Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机4 not found")
	} else if leftTrace4Index > maxIndex {
		maxIndex = leftTrace4Index
	}
	if leftTrace4PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向跟机预置位4 not found")
	} else if leftTrace4PresetIndex > maxIndex {
		maxIndex = leftTrace4PresetIndex
	}
	if rightTrace1Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机1 not found")
	} else if rightTrace1Index > maxIndex {
		maxIndex = rightTrace1Index
	}
	if rightTrace1PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机预置位1 not found")
	} else if rightTrace1PresetIndex > maxIndex {
		maxIndex = rightTrace1PresetIndex
	}
	if rightTrace2Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机2 not found")
	} else if rightTrace2Index > maxIndex {
		maxIndex = rightTrace2Index
	}
	if rightTrace2PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机预置位2 not found")
	} else if rightTrace2PresetIndex > maxIndex {
		maxIndex = rightTrace2PresetIndex
	}
	if rightTrace3Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机3 not found")
	} else if rightTrace3Index > maxIndex {
		maxIndex = rightTrace3Index
	}
	if rightTrace3PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机预置位3 not found")
	} else if rightTrace3PresetIndex > maxIndex {
		maxIndex = rightTrace3PresetIndex
	}
	if rightTrace4Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机4 not found")
	} else if rightTrace4Index > maxIndex {
		maxIndex = rightTrace4Index
	}
	if rightTrace4PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向跟机预置位4 not found")
	} else if rightTrace4PresetIndex > maxIndex {
		maxIndex = rightTrace4PresetIndex
	}
	if leftChute1Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽1 not found")
	} else if leftChute1Index > maxIndex {
		maxIndex = leftChute1Index
	}
	if leftChute1PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽预置位1 not found")
	} else if leftChute1PresetIndex > maxIndex {
		maxIndex = leftChute1PresetIndex
	}
	if leftChute2Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽2 not found")
	} else if leftChute2Index > maxIndex {
		maxIndex = leftChute2Index
	}
	if leftChute2PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽预置位2 not found")
	} else if leftChute2PresetIndex > maxIndex {
		maxIndex = leftChute2PresetIndex
	}
	if leftChute3Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽3 not found")
	} else if leftChute3Index > maxIndex {
		maxIndex = leftChute3Index
	}
	if leftChute3PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽预置位3 not found")
	} else if leftChute3PresetIndex > maxIndex {
		maxIndex = leftChute3PresetIndex
	}
	if leftChute4Index == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽4 not found")
	} else if leftChute4Index > maxIndex {
		maxIndex = leftChute4Index
	}
	if leftChute4PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 左向顺槽预置位4 not found")
	} else if leftChute4PresetIndex > maxIndex {
		maxIndex = leftChute4PresetIndex
	}
	if rightChute1Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽1 not found")
	} else if rightChute1Index > maxIndex {
		maxIndex = rightChute1Index
	}
	if rightChute1PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽预置位1 not found")
	} else if rightChute1PresetIndex > maxIndex {
		maxIndex = rightChute1PresetIndex
	}
	if rightChute2Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽2 not found")
	} else if rightChute2Index > maxIndex {
		maxIndex = rightChute2Index
	}
	if rightChute2PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽预置位2 not found")
	} else if rightChute2PresetIndex > maxIndex {
		maxIndex = rightChute2PresetIndex
	}
	if rightChute3Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽3 not found")
	} else if rightChute3Index > maxIndex {
		maxIndex = rightChute3Index
	}
	if rightChute3PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽预置位3 not found")
	} else if rightChute3PresetIndex > maxIndex {
		maxIndex = rightChute3PresetIndex
	}
	if rightChute4Index == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽4 not found")
	} else if rightChute4Index > maxIndex {
		maxIndex = rightChute4Index
	}
	if rightChute4PresetIndex == -1 {
		response.Result = "fail"
		return errors.New("column 右向顺槽预置位4 not found")
	} else if rightChute4PresetIndex > maxIndex {
		maxIndex = rightChute4PresetIndex
	}

	dbs.DbClearPositionRelation()

	//startRowLen := len(rows[titleStartRow])
	for i, row := range rows {
		if i <= titleStartRow {
			continue
		}

		if len(row) < maxIndex+1 {
			continue
		}

		positionNum, err := strconv.Atoi(row[positionIndex])
		if err != nil {
			return err
		}

		leftFrontSpragNum, err := strconv.Atoi(row[leftFrontSpragIndex])
		if err != nil {
			return err
		}
		leftFrontSpragPresetNum, err := strconv.Atoi(row[leftFrontSpragPresetIndex])
		if err != nil {
			return err
		}
		leftBackSpragNum, err := strconv.Atoi(row[leftBackSpragIndex])
		if err != nil {
			return err
		}
		leftBackSpragPresetNum, err := strconv.Atoi(row[leftBackSpragPresetIndex])
		if err != nil {
			return err
		}
		leftFreeNum, err := strconv.Atoi(row[leftFreeIndex])
		if err != nil {
			return err
		}

		rightFrontSpragNum, err := strconv.Atoi(row[rightFrontSpragIndex])
		if err != nil {
			return err
		}
		rightFrontSpragPresetNum, err := strconv.Atoi(row[rightFrontSpragPresetIndex])
		if err != nil {
			return err
		}
		rightBackSpragNum, err := strconv.Atoi(row[rightBackSpragIndex])
		if err != nil {
			return err
		}
		rightBackSpragPresetNum, err := strconv.Atoi(row[rightBackSpragPresetIndex])
		if err != nil {
			return err
		}
		rightFreeNum, err := strconv.Atoi(row[rightFreeIndex])
		if err != nil {
			return err
		}

		leftTrace1Num, err := strconv.Atoi(row[leftTrace1Index])
		if err != nil {
			return err
		}
		leftTrace1PresetNum, err := strconv.Atoi(row[leftTrace1PresetIndex])
		if err != nil {
			return err
		}

		leftTrace2Num, err := strconv.Atoi(row[leftTrace2Index])
		if err != nil {
			return err
		}
		leftTrace2PresetNum, err := strconv.Atoi(row[leftTrace2PresetIndex])
		if err != nil {
			return err
		}

		leftTrace3Num, err := strconv.Atoi(row[leftTrace3Index])
		if err != nil {
			return err
		}
		leftTrace3PresetNum, err := strconv.Atoi(row[leftTrace3PresetIndex])
		if err != nil {
			return err
		}

		leftTrace4Num, err := strconv.Atoi(row[leftTrace4Index])
		if err != nil {
			return err
		}
		leftTrace4PresetNum, err := strconv.Atoi(row[leftTrace4PresetIndex])
		if err != nil {
			return err
		}
		rightTrace1Num, err := strconv.Atoi(row[rightTrace1Index])
		if err != nil {
			return err
		}
		rightTrace1PresetNum, err := strconv.Atoi(row[rightTrace1PresetIndex])
		if err != nil {
			return err
		}

		rightTrace2Num, err := strconv.Atoi(row[rightTrace2Index])
		if err != nil {
			return err
		}
		rightTrace2PresetNum, err := strconv.Atoi(row[rightTrace2PresetIndex])
		if err != nil {
			return err
		}

		rightTrace3Num, err := strconv.Atoi(row[rightTrace3Index])
		if err != nil {
			return err
		}
		rightTrace3PresetNum, err := strconv.Atoi(row[rightTrace3PresetIndex])
		if err != nil {
			return err
		}

		rightTrace4Num, err := strconv.Atoi(row[rightTrace4Index])
		if err != nil {
			return err
		}
		rightTrace4PresetNum, err := strconv.Atoi(row[rightTrace4PresetIndex])
		if err != nil {
			return err
		}

		leftChute1Num, err := strconv.Atoi(row[leftChute1Index])
		if err != nil {
			return err
		}
		leftChute1PresetNum, err := strconv.Atoi(row[leftChute1PresetIndex])
		if err != nil {
			return err
		}

		leftChute2Num, err := strconv.Atoi(row[leftChute2Index])
		if err != nil {
			return err
		}
		leftChute2PresetNum, err := strconv.Atoi(row[leftChute2PresetIndex])
		if err != nil {
			return err
		}

		leftChute3Num, err := strconv.Atoi(row[leftChute3Index])
		if err != nil {
			return err
		}
		leftChute3PresetNum, err := strconv.Atoi(row[leftChute3PresetIndex])
		if err != nil {
			return err
		}

		leftChute4Num, err := strconv.Atoi(row[leftChute4Index])
		if err != nil {
			return err
		}
		leftChute4PresetNum, err := strconv.Atoi(row[leftChute4PresetIndex])
		if err != nil {
			return err
		}

		rightChute1Num, err := strconv.Atoi(row[rightChute1Index])
		if err != nil {
			return err
		}
		rightChute1PresetNum, err := strconv.Atoi(row[rightChute1PresetIndex])
		if err != nil {
			return err
		}

		rightChute2Num, err := strconv.Atoi(row[rightChute2Index])
		if err != nil {
			return err
		}
		rightChute2PresetNum, err := strconv.Atoi(row[rightChute2PresetIndex])
		if err != nil {
			return err
		}

		rightChute3Num, err := strconv.Atoi(row[rightChute3Index])
		if err != nil {
			return err
		}
		rightChute3PresetNum, err := strconv.Atoi(row[rightChute3PresetIndex])
		if err != nil {
			return err
		}

		rightChute4Num, err := strconv.Atoi(row[rightChute4Index])
		if err != nil {
			return err
		}
		rightChute4PresetNum, err := strconv.Atoi(row[rightChute4PresetIndex])
		if err != nil {
			return err
		}

		info := &protos.PositionRelationInfo{}
		uuid, _ := uuid.NewV4()
		info.Uuid = uuid.String()
		info.Position = int64(positionNum)
		info.LeftFrontSprag = int64(leftFrontSpragNum)
		info.LeftFrontSpragPreset = int64(leftFrontSpragPresetNum)
		info.LeftBackSprag = int64(leftBackSpragNum)
		info.LeftBackSpragPreset = int64(leftBackSpragPresetNum)
		info.LeftFree = int64(leftFreeNum)
		info.RightFrontSprag = int64(rightFrontSpragNum)
		info.RightFrontSpragPreset = int64(rightFrontSpragPresetNum)
		info.RightBackSprag = int64(rightBackSpragNum)
		info.RightBackSpragPreset = int64(rightBackSpragPresetNum)
		info.RightFree = int64(rightFreeNum)
		info.LeftTrace1 = int64(leftTrace1Num)
		info.LeftTrace1Preset = int64(leftTrace1PresetNum)
		info.LeftTrace2 = int64(leftTrace2Num)
		info.LeftTrace2Preset = int64(leftTrace2PresetNum)
		info.LeftTrace3 = int64(leftTrace3Num)
		info.LeftTrace3Preset = int64(leftTrace3PresetNum)
		info.LeftTrace4 = int64(leftTrace4Num)
		info.LeftTrace4Preset = int64(leftTrace4PresetNum)
		info.RightTrace1 = int64(rightTrace1Num)
		info.RightTrace1Preset = int64(rightTrace1PresetNum)
		info.RightTrace2 = int64(rightTrace2Num)
		info.RightTrace2Preset = int64(rightTrace2PresetNum)
		info.RightTrace3 = int64(rightTrace3Num)
		info.RightTrace3Preset = int64(rightTrace3PresetNum)
		info.RightTrace4 = int64(rightTrace4Num)
		info.RightTrace4Preset = int64(rightTrace4PresetNum)
		info.LeftChute1 = int64(leftChute1Num)
		info.LeftChute1Preset = int64(leftChute1PresetNum)
		info.LeftChute2 = int64(leftChute2Num)
		info.LeftChute2Preset = int64(leftChute2PresetNum)
		info.LeftChute3 = int64(leftChute3Num)
		info.LeftChute3Preset = int64(leftChute3PresetNum)
		info.LeftChute4 = int64(leftChute4Num)
		info.LeftChute4Preset = int64(leftChute4PresetNum)
		info.RightChute1 = int64(rightChute1Num)
		info.RightChute1Preset = int64(rightChute1PresetNum)
		info.RightChute2 = int64(rightChute2Num)
		info.RightChute2Preset = int64(rightChute2PresetNum)
		info.RightChute3 = int64(rightChute3Num)
		info.RightChute3Preset = int64(rightChute3PresetNum)
		info.RightChute4 = int64(rightChute4Num)
		info.RightChute4Preset = int64(rightChute4PresetNum)

		err = dbs.DbAddPositionRelation(info)
		if err != nil {
			response.Result = "fail"
			return err
		}
	}

	//同步到内存，并提供内存查询接口
	_, _, infoList := dbs.DbGetPositionRelation(0, 0)
	if len(infoList) > 0 {
		myPositionRelationMgr.clear()
		for i := 0; i < len(infoList); i++ {
			myPositionRelationMgr.add(&infoList[i])
		}
	}

	response.Result = "success"
	return nil
}

func findPositionRelation(position int64) (error, *protos.PositionRelationInfo) {

	return myPositionRelationMgr.findByPosition(position)
}

func GetPositionRelation(page int, pageSize int, response *protos.GetPositionRelationRes) error {

	err, total, infoList := dbs.DbGetPositionRelation(page, pageSize)
	if err != nil {
		return err
	}

	response.InfoList = infoList
	response.Total = total

	return nil
}

// ==============================================================================

func LoadPositionAnalysisExcel(r io.Reader, response *protos.DevicePes) error {

	xlsx, err := excelize.OpenReader(r)
	if err != nil {
		response.Result = "fail"
		return err
	}

	rows, _ := xlsx.GetRows("Sheet1")
	if len(rows) < 1 {
		response.Result = "fail"
		return errors.New("rows num < 1")
	}

	titleStartRow := 0
	positionIndex := -1
	deviceIdIndex := -1

	//查找表头起始行号
	endfor := false
	for n, row := range rows {
		for _, item := range row {
			if item == "位置编号" {
				if len(row) < 2 {
					response.Result = "fail"
					return errors.New("column num < 2")
				}
				titleStartRow = n
				endfor = true
				break
			}
		}

		if endfor {
			break
		}
	}

	//查找所需列号
	for key, item := range rows[titleStartRow] {
		if item == "位置编号" {
			positionIndex = key
		}
		if item == "分析设备编号" {
			deviceIdIndex = key
		}
	}

	maxIndex := 0
	if positionIndex == -1 {
		response.Result = "fail"
		return errors.New("column 位置编号 not found")
	} else if positionIndex > maxIndex {
		maxIndex = positionIndex
	}
	if deviceIdIndex == -1 {
		response.Result = "fail"
		return errors.New("column 分析设备编号 not found")
	} else if deviceIdIndex > maxIndex {
		maxIndex = deviceIdIndex
	}

	dbs.DbClearPositionAnalysis()

	//startRowLen := len(rows[titleStartRow])
	for i, row := range rows {
		if i <= titleStartRow {
			continue
		}

		if len(row) < maxIndex+1 {
			continue
		}

		positionNum, err := strconv.Atoi(row[positionIndex])
		if err != nil {
			return err
		}

		info := &protos.PositionAnalysisInfo{}
		uuid, _ := uuid.NewV4()
		info.Uuid = uuid.String()
		info.Position = int64(positionNum)
		info.DeviceId = row[deviceIdIndex]

		err = dbs.DbAddPositionAnalysis(info)
		if err != nil {
			response.Result = "fail"
			return err
		}
	}

	//同步到内存，并提供内存查询接口
	_, _, infoList := dbs.DbGetPositionAnalysis(0, 0)
	if len(infoList) > 0 {
		myPositionAnalysisMgr.clear()
		for i := 0; i < len(infoList); i++ {
			myPositionAnalysisMgr.add(&infoList[i])
		}
	}

	response.Result = "success"
	return nil
}

func findPositionAnalysis(position int64) (error, []*protos.PositionAnalysisInfo) {

	return myPositionAnalysisMgr.findByPosition(position)
}

func GetPositionAnalysis(page int, pageSize int, response *protos.GetPositionAnalysisRes) error {

	err, total, infoList := dbs.DbGetPositionAnalysis(page, pageSize)
	if err != nil {
		return err
	}

	response.InfoList = infoList
	response.Total = total

	return nil
}

//----------------------------------------------------------------------

func loadDevicePosition() {

	_, _, infoList := dbs.DbGetDevicePosition(0, 0)
	if len(infoList) > 0 {
		myMaxPosition = 0
		myMinPosition = 1000
		for i := 0; i < len(infoList); i++ {
			myDevicePositionMgr.add(&infoList[i])
		}
	}

	Logger.Infof("mims-log-level-info mims-log-class-server, 加载设备位置数量：%d", len(infoList))
}

func loadPositionRelation() {

	_, _, infoList := dbs.DbGetPositionRelation(0, 0)
	if len(infoList) > 0 {
		for i := 0; i < len(infoList); i++ {
			myPositionRelationMgr.add(&infoList[i])
		}
	}

	Logger.Infof("mims-log-level-info mims-log-class-server, 加载位置关系数量：%d", len(infoList))

	///////////////////

	myMachineDirectionStopMin = 0

	mySpragPairNum = Configer.GetInt("paas", "spragPairNum")
	if mySpragPairNum == 0 {
		mySpragPairNum = 1
	}

	myMachineReceiveTime = ""
	myMachineStatus = "outTime"
	myMachinePosition = -1
	_, _, positionList := dbs.DbGetMachinePosition()
	if len(positionList) > 0 {
		myMachinePosition = positionList[0].Position
		myMachineDirection = positionList[0].Direction
		if myMachineDirection == 0 { //初始化上次为停机状态，则默认此次从左开始
			myMachineValidDirection = 1
		} else {
			myMachineValidDirection = myMachineDirection
		}
		myMachineReceiveTime = positionList[0].ReceiveTime

		//初始化确定要视频分析的摄像头，并推流分析
		vmsVideoControl(positionList[0].Position, myMachineValidDirection)
	}

	switchInfo := &protos.AutoPositionSwitchInfo{}
	GetAutoPositionSwitch(switchInfo)
	if switchInfo.Uuid != "" {
		myPositionListenPort = switchInfo.PositionListenPort
		myAutoSwitch = switchInfo.AutoSwitch
		myFreePreset = switchInfo.FreePreset
		myWorkingDirection = switchInfo.WorkingDirection
		myBackSpragEnable = switchInfo.BackSpragEnable

		//数据库获取监听端口
		go WsServerPosition(myPositionListenPort)
	}
}

func loadPositionAnalysis() {

	myAnalysisMode = 0
	_, _, infoList := dbs.DbGetPositionAnalysis(0, 0)
	if len(infoList) > 0 {
		for i := 0; i < len(infoList); i++ {
			myPositionAnalysisMgr.add(&infoList[i])
		}
	}

	Logger.Infof("mims-log-level-info mims-log-class-server, 加载设备分析数量：%d", len(infoList))
}

//-----------------------------------------------------------------------------
/*
{
    "type":"request",
    "method":"PutPostion",
    "seq":111,
    "body":{
        "postion":1,
        "direction":0,
        "state":0
    }
}
*/

func PositionHandle(ws *websocket.Conn) {

	var err error
	Logger.Infof("mims-log-level-info mims-log-class-server, WsServerPosition 煤机连接成功！")

	//id := gWsMgr.Add(ws)  //不用回信息？
	for {

		var reply string

		//websocket接受信息
		if err = websocket.Message.Receive(ws, &reply); err != nil {
			Logger.Infof("mims-log-level-info mims-log-class-server, WsServerPosition 煤机断开连接！")
			break
		}

		//Logger.Infof("mims-log-level-info mims-log-class-position, 煤机信息：%s", reply) /////////

		wsInfo := &protos.ReceivePositionInfo{}
		err = json.Unmarshal([]byte(reply), wsInfo)
		if err == nil {
			//if (wsInfo.MsgType == "response") && ((wsInfo.Method == "Position") || (wsInfo.Method == "Postion")) {
			if (wsInfo.MsgType == "request") && (wsInfo.Method == "PutPostion") {

				timeNowStr := time.Now().Format("2006-01-02 15:04:05")
				timeNow, _ := time.Parse("2006-01-02 15:04:05", timeNowStr) //cst时间转utc时间
				if myMachineReceiveTime != "" {
					t1, err := time.Parse("2006-01-02 15:04:05", myMachineReceiveTime)
					if err == nil {
						tDur := timeNow.Sub(t1)
						if tDur.Seconds() <= float64(5.0) { //5秒未接收到数据算离线
							myMachineStatus = "normal"
							//Logger.Errorf("myMachineStatus=normal tDur.Seconds() %f, timeNow:%v, ReceiveTime:%v, tDur:%v", tDur.Seconds(), timeNow, t1, tDur) ////////
						} else {
							myMachineStatus = "outTime"
							//Logger.Errorf("myMachineStatus=outTime tDur.Seconds() %f, timeNowStr:%s, ReceiveTime:%s", tDur.Seconds(), timeNowStr, myMachineReceiveTime) ////////
						}
					}
				}
				myMachineReceiveTime = timeNowStr

				//此处判断煤机方向与工作面方向是否匹配，使用和保存前先转换好（0是停止，1是向左、2是向右），后续获取均为转换后数据
				if myWorkingDirection == 1 { //工作面方向，0与煤机相同，1与煤机相反
					if wsInfo.Body.Direction == 1 {
						wsInfo.Body.Direction = 2
					} else if wsInfo.Body.Direction == 2 {
						wsInfo.Body.Direction = 1
					}
				}
				if (myMachinePosition != wsInfo.Body.Position) || (myMachineDirection != wsInfo.Body.Direction) {

					myMachineDirectionStopMin = 0

					direction := wsInfo.Body.Direction
					if wsInfo.Body.Direction == 0 { //停机状态使用上次方向显示视频
						direction = myMachineValidDirection
					} else {
						myMachineValidDirection = wsInfo.Body.Direction
					}

					//重新确定要视频分析的摄像头
					vmsVideoControl(wsInfo.Body.Position, direction)

					//数据库获取是否服务控制预置位，相关摄像头预置位转动
					if myAutoSwitch == 1 {
						positionMovePreset(wsInfo.Body.Position, direction)
					}

					//通知客户端位置发生变化
					SendPositionInfoToClient(wsInfo.Body.Position, direction, wsInfo.Body.Direction)

					Logger.Infof("mims-log-level-info mims-log-class-position, 煤机信息变化：%s", reply) /////////
					SaveMachinePosition(wsInfo.Body.Position, wsInfo.Body.Direction)
					myMachinePosition = wsInfo.Body.Position
					myMachineDirection = wsInfo.Body.Direction
				}
			}
		}
	}

	//gWsMgr.Del(id)
}

func WsServerPosition(port int64) {

	http.Handle("/", websocket.Handler(PositionHandle))
	portStr := fmt.Sprintf(":%d", port)
	err := http.ListenAndServe(portStr, nil)
	if err != nil {
		Logger.Infof("mims-log-level-error mims-log-class-server, WsServerPosition 端口：%d 监听失败！", port)
	}

	Logger.Infof("mims-log-level-info mims-log-class-server, WsServerPosition 端口：%d 监听成功！", port)
}

//通过ip查找设备uuid，找到的可能不是本算法对应设备，客户端播放时算法框叠加可能不对，如有多个需要结合分析类型为后端视频分析
//问题2.onvif会登录两遍（无影响）
func SendPositionInfoToClient(position, direction, realDirection int64) error {

	err, positionRelation := findPositionRelation(position)
	if err != nil {
		return err
	}

	positionInfo := &protos.CurrentPositionInfo{}

	trace1Position := int64(-1)
	trace2Position := int64(-1)
	trace3Position := int64(-1)
	trace4Position := int64(-1)
	chute1Position := int64(-1)
	chute2Position := int64(-1)
	chute3Position := int64(-1)
	chute4Position := int64(-1)
	if direction == 1 { //0是停止，1是向左、2是向右
		positionInfo.SpragPosition = positionRelation.LeftFrontSprag
		positionInfo.BackSpragPosition = positionRelation.LeftBackSprag
		trace1Position = positionRelation.LeftTrace1
		trace2Position = positionRelation.LeftTrace2
		trace3Position = positionRelation.LeftTrace3
		trace4Position = positionRelation.LeftTrace4
		chute1Position = positionRelation.LeftChute1
		chute2Position = positionRelation.LeftChute2
		chute3Position = positionRelation.LeftChute3
		chute4Position = positionRelation.LeftChute4
	} else if direction == 2 {
		positionInfo.SpragPosition = positionRelation.RightFrontSprag
		positionInfo.BackSpragPosition = positionRelation.RightBackSprag
		trace1Position = positionRelation.RightTrace1
		trace2Position = positionRelation.RightTrace2
		trace3Position = positionRelation.RightTrace3
		trace4Position = positionRelation.RightTrace4
		chute1Position = positionRelation.RightChute1
		chute2Position = positionRelation.RightChute2
		chute3Position = positionRelation.RightChute3
		chute4Position = positionRelation.RightChute4
	}

	_, spragDeviceId := caclDeviceUuidByPosition(positionInfo.SpragPosition)
	positionInfo.SpragDeviceUuid = spragDeviceId
	if spragDeviceId != "" {
		positionInfo.SpragDeviceIp = myVideoDeviceMgr.Devicer[spragDeviceId].Ip
		positionInfo.SpragDeviceStatus = myVideoDeviceMgr.Devicer[spragDeviceId].Status
	}

	_, backSpragDeviceId := caclDeviceUuidByPosition(positionInfo.BackSpragPosition)
	positionInfo.BackSpragDeviceUuid = backSpragDeviceId
	if backSpragDeviceId != "" {
		positionInfo.BackSpragDeviceIp = myVideoDeviceMgr.Devicer[backSpragDeviceId].Ip
		positionInfo.BackSpragDeviceStatus = myVideoDeviceMgr.Devicer[backSpragDeviceId].Status
	}

	_, trace1DeviceId := caclDeviceUuidByPosition(trace1Position)
	positionInfo.Trace1DeviceUuid = trace1DeviceId

	_, trace2DeviceId := caclDeviceUuidByPosition(trace2Position)
	positionInfo.Trace2DeviceUuid = trace2DeviceId

	_, trace3DeviceId := caclDeviceUuidByPosition(trace3Position)
	positionInfo.Trace3DeviceUuid = trace3DeviceId

	_, trace4DeviceId := caclDeviceUuidByPosition(trace4Position)
	positionInfo.Trace4DeviceUuid = trace4DeviceId

	_, chute1DeviceId := caclDeviceUuidByPosition(chute1Position)
	positionInfo.Chute1DeviceUuid = chute1DeviceId

	_, chute2DeviceId := caclDeviceUuidByPosition(chute2Position)
	positionInfo.Chute2DeviceUuid = chute2DeviceId

	_, chute3DeviceId := caclDeviceUuidByPosition(chute3Position)
	positionInfo.Chute3DeviceUuid = chute3DeviceId

	_, chute4DeviceId := caclDeviceUuidByPosition(chute4Position)
	positionInfo.Chute4DeviceUuid = chute4DeviceId

	positionInfo.MachinePosition = position
	positionInfo.Direction = realDirection
	positionInfo.MachineStatus = myMachineStatus

	bs, err := json.Marshal(positionInfo)
	if err == nil {
		WsBroadcast("machinePosition", bs)
	}

	return nil
}

func positionMovePreset(position, direction int64) error {

	err, positionRelation := findPositionRelation(position)
	if err != nil {
		return err
	}

	frontSpragPosition := int64(-1)
	backSpragPosition := int64(-1)
	freePosition := int64(-1)
	trace1Position := int64(-1)
	trace2Position := int64(-1)
	trace3Position := int64(-1)
	trace4Position := int64(-1)
	chute1Position := int64(-1)
	chute2Position := int64(-1)
	chute3Position := int64(-1)
	chute4Position := int64(-1)
	frontSpragPreset := int64(-1)
	backSpragPreset := int64(-1)
	trace1Preset := int64(-1)
	trace2Preset := int64(-1)
	trace3Preset := int64(-1)
	trace4Preset := int64(-1)
	chute1Preset := int64(-1)
	chute2Preset := int64(-1)
	chute3Preset := int64(-1)
	chute4Preset := int64(-1)
	if direction == 1 { //0是停止，1是向左、2是向右，停机是否要播放视频（延续上次）
		frontSpragPosition = positionRelation.LeftFrontSprag
		backSpragPosition = positionRelation.LeftBackSprag
		freePosition = positionRelation.LeftFree
		trace1Position = positionRelation.LeftTrace1
		trace2Position = positionRelation.LeftTrace2
		trace3Position = positionRelation.LeftTrace3
		trace4Position = positionRelation.LeftTrace4
		chute1Position = positionRelation.LeftChute1
		chute2Position = positionRelation.LeftChute2
		chute3Position = positionRelation.LeftChute3
		chute4Position = positionRelation.LeftChute4
		frontSpragPreset = positionRelation.LeftFrontSpragPreset
		backSpragPreset = positionRelation.LeftBackSpragPreset
		trace1Preset = positionRelation.LeftTrace1Preset
		trace2Preset = positionRelation.LeftTrace2Preset
		trace3Preset = positionRelation.LeftTrace3Preset
		trace4Preset = positionRelation.LeftTrace4Preset
		chute1Preset = positionRelation.LeftChute1Preset
		chute2Preset = positionRelation.LeftChute2Preset
		chute3Preset = positionRelation.LeftChute3Preset
		chute4Preset = positionRelation.LeftChute4Preset
	} else if direction == 2 {
		frontSpragPosition = positionRelation.RightFrontSprag
		backSpragPosition = positionRelation.RightBackSprag
		freePosition = positionRelation.RightFree
		trace1Position = positionRelation.RightTrace1
		trace2Position = positionRelation.RightTrace2
		trace3Position = positionRelation.RightTrace3
		trace4Position = positionRelation.RightTrace4
		chute1Position = positionRelation.RightChute1
		chute2Position = positionRelation.RightChute2
		chute3Position = positionRelation.RightChute3
		chute4Position = positionRelation.RightChute4
		frontSpragPreset = positionRelation.RightFrontSpragPreset
		backSpragPreset = positionRelation.RightBackSpragPreset
		trace1Preset = positionRelation.RightTrace1Preset
		trace2Preset = positionRelation.RightTrace2Preset
		trace3Preset = positionRelation.RightTrace3Preset
		trace4Preset = positionRelation.RightTrace4Preset
		chute1Preset = positionRelation.RightChute1Preset
		chute2Preset = positionRelation.RightChute2Preset
		chute3Preset = positionRelation.RightChute3Preset
		chute4Preset = positionRelation.RightChute4Preset
	}

	_, frontSpragDeviceIp := caclDeviceIpByPosition(frontSpragPosition)
	if frontSpragDeviceIp != "" {
		//err := PtzOnvifPresetSet(request.Ip, request.Channel, request.Cmd, request.Index, request.Name)
		go PtzOnvifPresetSet(frontSpragDeviceIp, 1, "move", int(frontSpragPreset), "")
	}

	_, backSpragDeviceIp := caclDeviceIpByPosition(backSpragPosition)
	if backSpragDeviceIp != "" {
		go PtzOnvifPresetSet(backSpragDeviceIp, 1, "move", int(backSpragPreset), "")
	}

	_, freeDeviceIp := caclDeviceIpByPosition(freePosition)
	if freeDeviceIp != "" {
		go PtzOnvifPresetSet(freeDeviceIp, 1, "move", int(myFreePreset), "")
	}

	_, trace1DeviceIp := caclDeviceIpByPosition(trace1Position)
	if trace1DeviceIp != "" {
		go PtzOnvifPresetSet(trace1DeviceIp, 1, "move", int(trace1Preset), "")
	}

	_, trace2DeviceIp := caclDeviceIpByPosition(trace2Position)
	if trace2DeviceIp != "" {
		go PtzOnvifPresetSet(trace2DeviceIp, 1, "move", int(trace2Preset), "")
	}

	_, trace3DeviceIp := caclDeviceIpByPosition(trace3Position)
	if trace3DeviceIp != "" {
		go PtzOnvifPresetSet(trace3DeviceIp, 1, "move", int(trace3Preset), "")
	}

	_, trace4DeviceIp := caclDeviceIpByPosition(trace4Position)
	if trace4DeviceIp != "" {
		go PtzOnvifPresetSet(trace4DeviceIp, 1, "move", int(trace4Preset), "")
	}

	_, chute1DeviceIp := caclDeviceIpByPosition(chute1Position)
	if chute1DeviceIp != "" {
		go PtzOnvifPresetSet(chute1DeviceIp, 1, "move", int(chute1Preset), "")
	}

	_, chute2DeviceIp := caclDeviceIpByPosition(chute2Position)
	if chute2DeviceIp != "" {
		go PtzOnvifPresetSet(chute2DeviceIp, 1, "move", int(chute2Preset), "")
	}

	_, chute3DeviceIp := caclDeviceIpByPosition(chute3Position)
	if chute3DeviceIp != "" {
		go PtzOnvifPresetSet(chute3DeviceIp, 1, "move", int(chute3Preset), "")
	}

	_, chute4DeviceIp := caclDeviceIpByPosition(chute4Position)
	if chute4DeviceIp != "" {
		go PtzOnvifPresetSet(chute4DeviceIp, 1, "move", int(chute4Preset), "")
	}

	return nil
}

//-------------------------------------------------------
func vmsVideoControl(position, direction int64) error {

	newVmsVideoAnaDevice := make([]string, 0)
	addVideoAnaDevice := make([]string, 0)
	deleteVideoAnaDevice := make([]string, 0)

	err, positionRelation := findPositionRelation(position)
	if err != nil {
		return err
	}

	frontSpragPosition := int64(-1)
	backSpragPosition := int64(-1)
	bigPosition := int64(-1)
	smallPosition := int64(-1)
	bigPositionId := ""
	smallPositionId := ""

	if direction == 1 { //0是停止，1是向左、2是向右，停机是否要播放视频？停机是否要分析护帮并报警？（延续上次有效方向）
		frontSpragPosition = positionRelation.LeftFrontSprag
		backSpragPosition = positionRelation.LeftBackSprag
	} else if direction == 2 {
		frontSpragPosition = positionRelation.RightFrontSprag
		backSpragPosition = positionRelation.RightBackSprag
	}

	_, frontSpragDeviceId := caclAnalysisVideoUuidByPosition(frontSpragPosition)
	if frontSpragDeviceId != "" {
		//newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, frontSpragDeviceId)
		myFrontSpragDeviceId = frontSpragDeviceId
	}

	_, backSpragDeviceId := caclAnalysisVideoUuidByPosition(backSpragPosition)
	if backSpragDeviceId != "" {
		//newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, backSpragDeviceId)
		myBackSpragDeviceId = backSpragDeviceId
	}

	//new
	Logger.Infof("------------vmsVideoControl, myAnalysisMode:%d", myAnalysisMode)
	if myAnalysisMode == 1 { //手动分析配置，使用位置分析表分析
		_, positionAnalysisList := findPositionAnalysis(position)
		for _, positionAnalysis := range positionAnalysisList {
			newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, positionAnalysis.DeviceId)
			Logger.Infof("------------vmsVideoControl, position:%d, positionAnalysis:%s, %s", position, positionAnalysis.Uuid, positionAnalysis.DeviceId)
		}

	} else { //未配置位置分析表，则使用煤机位置动态分析
		if (frontSpragPosition == 0) || (backSpragPosition == 0) {
			if (frontSpragPosition == 0) && (backSpragPosition == 0) {
				return nil
			}

			validSpragPosition := int64(-1)
			validSpragPositionId := ""
			if frontSpragPosition == 0 {
				validSpragPosition = backSpragPosition
				validSpragPositionId = backSpragDeviceId
			} else {
				validSpragPosition = frontSpragPosition
				validSpragPositionId = frontSpragDeviceId
			}

			if (myMaxPosition - position) > (position - myMinPosition) { //煤机靠近最小位置
				bigPosition = validSpragPosition
				smallPosition = 0
				bigPositionId = validSpragPositionId
				smallPositionId = ""
			} else { //煤机靠近最大位置
				bigPosition = 0
				smallPosition = validSpragPosition
				bigPositionId = ""
				smallPositionId = validSpragPositionId
			}
		} else {
			if frontSpragPosition >= backSpragPosition {
				bigPosition = frontSpragPosition
				smallPosition = backSpragPosition
				bigPositionId = frontSpragDeviceId
				smallPositionId = backSpragDeviceId
			} else {
				bigPosition = backSpragPosition
				smallPosition = frontSpragPosition
				bigPositionId = backSpragDeviceId
				smallPositionId = frontSpragDeviceId
			}
		}

		Logger.Infof("------------vmsVideoControl, position:%d, direction:%d, frontSpragDeviceId:%s, backSpragDeviceId:%s, frontSpragPosition:%d, backSpragPosition:%d,", position, direction, frontSpragDeviceId, backSpragDeviceId, frontSpragPosition, backSpragPosition) ///////
		Logger.Infof("------------vmsVideoControl, bigPosition:%d, smallPosition:%d", bigPosition, smallPosition)                                                                                                                                                            ///////

		extAnaDevNum := mySpragPairNum //正式为3
		extAnaDevDoubleNum := extAnaDevNum * 2
		bigPositionList := myDevicePositionMgr.findContinuousPosition("big", extAnaDevDoubleNum, bigPosition)
		smallPositionList := myDevicePositionMgr.findContinuousPosition("small", extAnaDevDoubleNum, smallPosition)

		smallNum := 0
		bigNum := 0
		if len(bigPositionList) >= len(smallPositionList) {
			if len(smallPositionList) < extAnaDevNum {
				smallNum = len(smallPositionList)
			} else {
				smallNum = extAnaDevNum
			}
			bigNum = extAnaDevDoubleNum - smallNum
			if bigNum > len(bigPositionList) {
				bigNum = len(bigPositionList)
			}

			for i := smallNum - 1; i >= 0; i-- {
				_, sId := caclAnalysisVideoUuidByPosition(smallPositionList[i].Position)
				if sId != "" {
					newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, sId)
				}
			}

			if smallPositionId != "" {
				newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, smallPositionId)
			}
			if bigPositionId != "" {
				newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, bigPositionId)
			}

			for j := 0; j < bigNum; j++ {
				_, bId := caclAnalysisVideoUuidByPosition(bigPositionList[j].Position)
				if bId != "" {
					newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, bId)
				}
			}

		} else {
			if len(bigPositionList) < extAnaDevNum {
				smallNum = len(bigPositionList)
			} else {
				smallNum = extAnaDevNum
			}
			bigNum = extAnaDevDoubleNum - smallNum
			if bigNum > len(smallPositionList) {
				bigNum = len(smallPositionList)
			}

			for j := bigNum - 1; j >= 0; j-- {
				_, bId := caclAnalysisVideoUuidByPosition(smallPositionList[j].Position)
				if bId != "" {
					newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, bId)
				}
			}

			if smallPositionId != "" {
				newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, smallPositionId)
			}
			if bigPositionId != "" {
				newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, bigPositionId)
			}

			for i := 0; i < smallNum; i++ {
				_, sId := caclAnalysisVideoUuidByPosition(bigPositionList[i].Position)
				if sId != "" {
					newVmsVideoAnaDevice = append(newVmsVideoAnaDevice, sId)
				}
			}
		}
	}

	for _, newId := range newVmsVideoAnaDevice {
		existFlagNew := 0
		for _, oldId := range myVmsVideoAnaDevice {
			if newId == oldId {
				existFlagNew = 1
				break
			}
		}
		if existFlagNew == 0 {
			addVideoAnaDevice = append(addVideoAnaDevice, newId)
		}
	}

	for _, oldId := range myVmsVideoAnaDevice {
		existFlagOld := 0
		for _, newId := range newVmsVideoAnaDevice {
			if newId == oldId {
				existFlagOld = 1
				break
			}
		}
		if existFlagOld == 0 {
			deleteVideoAnaDevice = append(deleteVideoAnaDevice, oldId)
		}
	}

	Logger.Infof("------------vmsVideoControl, newVmsVideoAnaDevice:%+v", newVmsVideoAnaDevice) ///////
	Logger.Infof("------------vmsVideoControl, deleteVideoAnaDevice:%+v", deleteVideoAnaDevice) ///////
	Logger.Infof("------------vmsVideoControl, addVideoAnaDevice:%+v", addVideoAnaDevice)       ///////

	//deleteVideoAnaDevice 中设备要关闭视频
	for _, delDev := range deleteVideoAnaDevice {

		if myAnalysisMode == 1 { //手动分析配置只关闭某个位置的一路分析视频
			StopVmsAnalysisVideo(delDev)
		} else {
			_, ids := caclAllAnalysisVideoUuidByOne(delDev) //新增，关闭某个位置的所有分析视频
			for _, id := range ids {
				StopVmsAnalysisVideo(id)
			}
		}
	}

	//关闭视频时会校验设备是否在myVmsVideoAnaDevice中，需在关闭后更新myVmsVideoAnaDevice
	//打开视频时会校验设备是否在myVmsVideoAnaDevice中，需在打开前更新myVmsVideoAnaDevice
	myVmsVideoAnaDevice = newVmsVideoAnaDevice

	//addVideoAnaDevice 中设备要打开视频
	for _, addDev := range addVideoAnaDevice {
		if myAnalysisMode == 1 { //手动分析配置只打开某个位置的一路分析视频
			StartVmsAnalysisVideo(addDev)
		} else {
			_, ids := caclAllAnalysisVideoUuidByOne(addDev) //新增，打开某个位置的所有分析视频
			for _, id := range ids {
				StartVmsAnalysisVideo(id)
			}
		}
	}

	return nil
}

func isRealtimePlayVideo(uuid string) bool {

	for _, dev := range myVmsVideoAnaDevice {
		if dev == uuid {
			return true
		}

		if myAnalysisMode == 0 { //自动跟机分析再查找所有视频
			_, ids := caclAllAnalysisVideoUuidByOne(dev) //新增，比对某个位置的所有分析视频
			for _, id := range ids {
				if id == uuid {
					return true
				}
			}
		}
	}

	return false
}

func GetCurrentAnalysisDevice(response *protos.CurrentAnalysisDeviceResp) error {

	for _, devUuid := range myVmsVideoAnaDevice {
		device := myVideoDeviceMgr.get(devUuid)
		if device != nil {
			if myAnalysisMode == 1 { //手动分析配置
				info := protos.AnalysisDeviceInfo{}
				info.Uuid = device.UuId
				info.Ip = device.Ip
				info.Name = device.DeviceName
				if info.Uuid == myFrontSpragDeviceId {
					info.Type = "frontSprag"
				} else if info.Uuid == myBackSpragDeviceId {
					info.Type = "backSprag"
				} else {
					analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(info.Uuid)
					if analysis == "sprag_fold" {
						info.Type = "sprag"
					}
				}
				response.InfoList = append(response.InfoList, info)

			} else { //自动跟机分析
				_, devList := myVideoDeviceMgr.findAllByIp(device.Ip)
				for _, dev := range devList {
					info := protos.AnalysisDeviceInfo{}
					info.Uuid = dev.UuId
					info.Ip = dev.Ip
					info.Name = dev.DeviceName
					if info.Uuid == myFrontSpragDeviceId {
						info.Type = "frontSprag"
					} else if info.Uuid == myBackSpragDeviceId {
						info.Type = "backSprag"
					} else {
						analysis := myJobBehaviorMgr.getJobTypeImsByDeviceUuid(info.Uuid)
						if analysis == "sprag_fold" {
							info.Type = "sprag"
						}
					}
					response.InfoList = append(response.InfoList, info)
				}
			}
		}
	}

	response.Total = len(response.InfoList)
	return nil
}
