package protos

//=======================================实时煤机位置

type MachinePositionInfo struct {
	Uuid        string `json:"uuid" sql:"uuid"`
	Position    int64  `json:"position" sql:"position"`
	Direction   int64  `json:"direction" sql:"direction"`
	ReceiveTime string `json:"receiveTime" sql:"receiveTime"`
}

//=======================================相机自动定位开关

type AutoPositionSwitchInfo struct {
	Uuid               string `json:"uuid" sql:"uuid"`
	PositionListenPort int64  `json:"positionListenPort" sql:"positionListenPort"` //煤机位置监听端口，服务重启生效
	AutoSwitch         int64  `json:"autoSwitch" sql:"autoSwitch"`                 //预置位转动控制开关，0关，1开, 实时生效
	FreePreset         int64  `json:"freePreset" sql:"freePreset"`                 //空闲相机预置位，实时生效
	WorkingDirection   int64  `json:"workingDirection" sql:"workingDirection"`     //工作面方向，0与煤机相同，1与煤机相反
	BackSpragEnable    int64  `json:"backSpragEnable" sql:"backSpragEnable"`       //后护帮是否判断，0不判断，1判断
}

//=======================================煤机位置相机关系对应表

type ReceivePositionBody struct {
	Position  int64 `json:"postion"`
	Direction int64 `json:"direction"`
	State     int64 `json:"state"`
}

type ReceivePositionInfo struct {
	MsgType string              `json:"type"`
	Method  string              `json:"method"`
	Seq     int                 `json:"seq"`
	Body    ReceivePositionBody `json:"body"`
}

//-------------------------------------------------

type DevicePositionInfo struct {
	Uuid     string `json:"uuid" sql:"uuid"`
	Position int64  `json:"position" sql:"position"`
	DeviceIp string `json:"deviceIp" sql:"deviceIp"`
}

type GetDevicePositionRes struct {
	Total    int                  `json:"total"`
	InfoList []DevicePositionInfo `json:"infoList"`
}

type PositionRelationInfo struct {
	Uuid                  string `json:"uuid" sql:"uuid"`
	Position              int64  `json:"position" sql:"position"`
	LeftFrontSprag        int64  `json:"leftFrontSprag" sql:"leftFrontSprag"`
	LeftFrontSpragPreset  int64  `json:"leftFrontSpragPreset" sql:"leftFrontSpragPreset"`
	LeftBackSprag         int64  `json:"leftBackSprag" sql:"leftBackSprag"`
	LeftBackSpragPreset   int64  `json:"leftBackSpragPreset" sql:"leftBackSpragPreset"`
	LeftFree              int64  `json:"leftFree" sql:"leftFree"`
	RightFrontSprag       int64  `json:"rightFrontSprag" sql:"rightFrontSprag"`
	RightFrontSpragPreset int64  `json:"rightFrontSpragPreset" sql:"rightFrontSpragPreset"`
	RightBackSprag        int64  `json:"rightBackSprag" sql:"rightBackSprag"`
	RightBackSpragPreset  int64  `json:"rightBackSpragPreset" sql:"rightBackSpragPreset"`
	RightFree             int64  `json:"rightFree" sql:"rightFree"`
	LeftTrace1            int64  `json:"leftTrace1" sql:"leftTrace1"`
	LeftTrace1Preset      int64  `json:"leftTrace1Preset" sql:"leftTrace1Preset"`
	LeftTrace2            int64  `json:"leftTrace2" sql:"leftTrace2"`
	LeftTrace2Preset      int64  `json:"leftTrace2Preset" sql:"leftTrace2Preset"`
	LeftTrace3            int64  `json:"leftTrace3" sql:"leftTrace3"`
	LeftTrace3Preset      int64  `json:"leftTrace3Preset" sql:"leftTrace3Preset"`
	LeftTrace4            int64  `json:"leftTrace4" sql:"leftTrace4"`
	LeftTrace4Preset      int64  `json:"leftTrace4Preset" sql:"leftTrace4Preset"`
	RightTrace1           int64  `json:"rightTrace1" sql:"rightTrace1"`
	RightTrace1Preset     int64  `json:"rightTrace1Preset" sql:"rightTrace1Preset"`
	RightTrace2           int64  `json:"rightTrace2" sql:"rightTrace2"`
	RightTrace2Preset     int64  `json:"rightTrace2Preset" sql:"rightTrace2Preset"`
	RightTrace3           int64  `json:"rightTrace3" sql:"rightTrace3"`
	RightTrace3Preset     int64  `json:"rightTrace3Preset" sql:"rightTrace3Preset"`
	RightTrace4           int64  `json:"rightTrace4" sql:"rightTrace4"`
	RightTrace4Preset     int64  `json:"rightTrace4Preset" sql:"rightTrace4Preset"`
	LeftChute1            int64  `json:"leftChute1" sql:"leftChute1"`
	LeftChute1Preset      int64  `json:"leftChute1Preset" sql:"leftChute1Preset"`
	LeftChute2            int64  `json:"leftChute2" sql:"leftChute2"`
	LeftChute2Preset      int64  `json:"leftChute2Preset" sql:"leftChute2Preset"`
	LeftChute3            int64  `json:"leftChute3" sql:"leftChute3"`
	LeftChute3Preset      int64  `json:"leftChute3Preset" sql:"leftChute3Preset"`
	LeftChute4            int64  `json:"leftChute4" sql:"leftChute4"`
	LeftChute4Preset      int64  `json:"leftChute4Preset" sql:"leftChute4Preset"`
	RightChute1           int64  `json:"rightChute1" sql:"rightChute1"`
	RightChute1Preset     int64  `json:"rightChute1Preset" sql:"rightChute1Preset"`
	RightChute2           int64  `json:"rightChute2" sql:"rightChute2"`
	RightChute2Preset     int64  `json:"rightChute2Preset" sql:"rightChute2Preset"`
	RightChute3           int64  `json:"rightChute3" sql:"rightChute3"`
	RightChute3Preset     int64  `json:"rightChute3Preset" sql:"rightChute3Preset"`
	RightChute4           int64  `json:"rightChute4" sql:"rightChute4"`
	RightChute4Preset     int64  `json:"rightChute4Preset" sql:"rightChute4Preset"`
}

type GetPositionRelationRes struct {
	Total    int                    `json:"total"`
	InfoList []PositionRelationInfo `json:"infoList"`
}

type PositionAnalysisInfo struct {
	Uuid     string `json:"uuid" sql:"uuid"`
	Position int64  `json:"position" sql:"position"`
	DeviceId string `json:"deviceId" sql:"deviceId"`
}

type GetPositionAnalysisRes struct {
	Total    int                    `json:"total"`
	InfoList []PositionAnalysisInfo `json:"infoList"`
}

// ===========================================================================

//当前位置信息
type CurrentPositionInfo struct {
	MachinePosition       int64  `json:"machinePosition"` //煤机位置
	Direction             int64  `json:"direction"`       //煤机方向
	MachineStatus         string `json:"machineStatus"`   //煤机状态，outTime, normal
	SpragPosition         int64  `json:"spragPosition"`   //前护帮相机位置
	SpragDeviceUuid       string `json:"spragDeviceUuid"`
	SpragDeviceIp         string `json:"spragDeviceIp"`
	SpragDeviceStatus     string `json:"spragDeviceStatus"` //前护帮相机状态
	BackSpragPosition     int64  `json:"backSpragPosition"` //后护帮相机位置
	BackSpragDeviceUuid   string `json:"backSpragDeviceUuid"`
	BackSpragDeviceIp     string `json:"backSpragDeviceIp"`
	BackSpragDeviceStatus string `json:"backSpragDeviceStatus"` //后护帮相机状态
	Trace1DeviceUuid      string `json:"trace1DeviceUuid"`      //跟踪相机1
	Trace2DeviceUuid      string `json:"trace2DeviceUuid"`
	Trace3DeviceUuid      string `json:"trace3DeviceUuid"`
	Trace4DeviceUuid      string `json:"trace4DeviceUuid"`
	Chute1DeviceUuid      string `json:"chute1DeviceUuid"` //顺槽支架相机1
	Chute2DeviceUuid      string `json:"chute2DeviceUuid"`
	Chute3DeviceUuid      string `json:"chute3DeviceUuid"`
	Chute4DeviceUuid      string `json:"chute4DeviceUuid"`
}

//当前分析设备
type AnalysisDeviceInfo struct {
	Uuid string `json:"uuid"`
	Ip   string `json:"ip"`
	Name string `json:"name"`
	Type string `json:"type"` //frontSprag,backSprag
}

type CurrentAnalysisDeviceResp struct {
	Total    int                  `json:"total"`
	InfoList []AnalysisDeviceInfo `json:"infoList"`
}
