package protos

//=======================================标题
type TitleInfo struct {
	Uuid       string `json:"uuid" sql:"uuid"`
	ScreenType string `json:"screenType" sql:"screenType"` //0主标题，1~n子标题，按屏幕类型，1四画面、2智能监控画面、3自动跟机画面、4顺槽支架监控、5手动控制监控
	Content    string `json:"content" sql:"content"`
}

type UuidRes struct {
	Uuid string `json:"uuid"`
}

type GetTitleRes struct {
	Total     int         `json:"total"`
	TitleList []TitleInfo `json:"titleList"`
}

//=======================================最大视频数量

type VideoSplitInfo struct {
	Uuid           string `json:"uuid" sql:"uuid"`
	MaxVideoNum    int64  `json:"maxVideoNum" sql:"maxVideoNum"`       //最大视频数量，用于智能监控画面中画面分割页数计算
	VideoSplitType int64  `json:"videoSplitType" sql:"videoSplitType"` //画面分割类型，如4画面，9画面，16画面，类型由前端自行定义
	PollInterval   int64  `json:"pollInterval" sql:"pollInterval"`     //视频切换间隔，单位秒
}

//=======================================视频位置

type ScreenVideoInfo struct {
	Uuid       string `json:"uuid" sql:"uuid"`
	ChannelId  int64  `json:"channelId" sql:"channelId"` //第几路视频，不能超过最大视频数量
	DeviceUuid string `json:"deviceUuid" sql:"deviceUuid"`
	SubType    string `json:"subType" sql:"subType"`
	ScreenType string `json:"screenType" sql:"screenType"` // "" "screen6"
}

type GetScreenVideoRes struct {
	Total           int               `json:"total"`
	ScreenVideoList []ScreenVideoInfo `json:"screenVideoList"`
}

//=======================================机头机尾相机

type HeadTailVideoInfo struct {
	Uuid           string `json:"uuid" sql:"uuid"`
	HeadDeviceUuid string `json:"headDeviceUuid" sql:"headDeviceUuid"`
	HeadSubType    string `json:"headSubType" sql:"headSubType"`
	HeadDeviceIp   string `json:"headDeviceIp"`
	TailDeviceUuid string `json:"tailDeviceUuid" sql:"tailDeviceUuid"`
	TailSubType    string `json:"tailSubType" sql:"tailSubType"`
	TailDeviceIp   string `json:"tailDeviceIp"`
	PollInterval   int64  `json:"pollInterval" sql:"pollInterval"` //机头机尾相机视频切换间隔，单位秒
}

//=======================================最新报警摄像头

type LastAlarmVideoInfo struct {
	Uuid       string `json:"uuid" sql:"uuid"`
	DeviceUuid string `json:"deviceUuid" sql:"deviceUuid"`
	DeviceIp   string `json:"deviceIp"`
	DeviceName string `json:"deviceName"`
}

// ===========================================================================
