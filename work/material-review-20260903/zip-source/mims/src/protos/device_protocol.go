package protos

type DeviceReq struct {
	UuId         string `json:"uuid"`
	DeviceId     string `json:"deviceId"`
	ChannelNum   int64  `json:"channelNum"`
	ProtocolType string `json:"protocolType"`
	Ip           string `json:"ip"`
	Port         int64  `json:"port"`
	UserName     string `json:"userName"`
	Password     string `json:"password"`
	DeviceName   string `json:"deviceName"`
	DeviceType   string `json:"deviceType"`
	Manufacturer string `json:"manufacturer"`
	VmsUrl       string `json:"vmsUrl"`
	AnalysisType int64  `json:"analysisType"`
	Status       string `json:"status"`
	NvrIp        string `json:"nvrIp"`
	NvrPassword  string `json:"nvrPassword" sql:"nvrPassword"`
	NvrChannel   int64  `json:"nvrChannel"`
}

type DeviceInfo struct {
	UuId         string `json:"uuid" sql:"uuid"`
	DeviceId     string `json:"deviceId" sql:"deviceId"`
	ChannelNum   int64  `json:"channelNum" sql:"channelNum"`
	ProtocolType string `json:"protocolType" sql:"protocolType"`
	Ip           string `json:"ip" sql:"ip"`
	Port         int64  `json:"port" sql:"port"`
	Username     string `json:"userName" sql:"userName"`
	Password     string `json:"password" sql:"password"`
	DeviceName   string `json:"deviceName" sql:"deviceName"`
	DeviceType   string `json:"deviceType" sql:"deviceType"`
	Manufacturer string `json:"manufacturer" sql:"manufacturer"`
	VmsUrl       string `json:"vmsUrl" sql:"vmsUrl"`
	AnalysisType int64  `json:"analysisType" sql:"analysisType"`
	Status       string `json:"status" sql:"status"`
	NvrIp        string `json:"nvrIp" sql:"nvrIp"`
	NvrPassword  string `json:"nvrPassword" sql:"nvrPassword"`
	NvrChannel   int64  `json:"nvrChannel" sql:"nvrChannel"`
	CreateTime   string `json:"createTime" sql:"createTime"`
	ModifyTime   string `json:"modifyTime" sql:"modifyTime"`
	JobUuId      string `json:"jobUuId"`
}

type PageInfo struct {
	Page int `json:"page"`
	Size int `json:"size"`
}

type DeviceInfoPes struct {
	Total          int          `json:"total"`
	DeviceInfoList []DeviceInfo `json:"deviceInfoList"`
}

type DevicePes struct {
	Result string `json:"result"`
}

type VmsInfo struct {
	Total  int      `json:"total"`
	VmsUrl []string `json:"vmsUrlList"`
}

//----------------------------------------------------------------------------

type DevicePtz struct {
	Uuid  string `json:"uuid"` //从通道uuid改为设备uuid
	Cmd   string `json:"cmd"`
	Speed int    `json:"speed"`
	Step  bool   `json:"step"`
	Stop  bool   `json:"stop"`
}

type DevicePreset struct {
	Channel int    `json:"channel"` //1开始
	Uuid    string `json:"uuid"`    //从通道uuid改为设备uuid
	Cmd     string `json:"cmd"`
	Index   int    `json:"index"`
	Name    string `json:"name"`
}

type DevicePresetGetReq struct {
	Channel int    `json:"channel"`
	Uuid    string `json:"uuid"` //从通道uuid改为设备uuid
}

type PresetInfo struct {
	Index int     `json:"index"`
	Name  string  `json:"name"`
	PosX  float32 `json:"posX"`
	PosY  float32 `json:"posY"`
	Zoom  float32 `json:"zoom"`
}

type PresetInfoList struct {
	Total      int          `json:"total"`
	PresetList []PresetInfo `json:"presetsList"`
}

type DeviceOSDsGetReq struct {
	Channel int    `json:"channel"`
	Ip      string `json:"ip"`
}

type OSDInfo struct {
	OsdToken string `json:"osdToken"`
	PosX     string `json:"posX"`
	PosY     string `json:"posY"`
	Text     string `json:"text"`
}

type OSDInfoList struct {
	Total   int       `json:"total"`
	OSDList []OSDInfo `json:"OSDList"`
}

type OSDInfoCreateReq struct {
	Ip      string `json:"ip"`
	Channel int    `json:"channel"`
	PosX    string `json:"posX"`
	PosY    string `json:"posY"`
	Text    string `json:"text"`
}

type OSDInfoCreateRes struct {
	OsdToken string `json:"osdToken"`
	Result   string `json:"result"`
}

type OSDInfoUpdateReq struct {
	Ip       string `json:"ip"`
	Channel  int    `json:"channel"`
	OsdToken string `json:"osdToken"`
	PosX     string `json:"posX"`
	PosY     string `json:"posY"`
	Text     string `json:"text"`
}

type OSDInfoDeleteReq struct {
	Ip       string `json:"ip"`
	OsdToken string `json:"osdToken"`
}

//------------------------------------

//Wiper雨刷,IRLamper红外灯; 没有项目：加热器Heater,风扇Fan
type AuxiliaryCommandReq struct {
	Uuid string `json:"uuid"` //从通道uuid改为设备uuid
	Cmd  string `json:"cmd"`  //tt:Wiper|On或tt:Wiper|Off
}
