package protos

type PostOnvifVideoReq struct {
	Uuid         string `json:"uuid"`
	Ip           string `json:"ip"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Manufacturer string `json:"manufacturer"`
	SubType      string `json:"subType"` //main:主码流 sub:辅码流
	ChannelId    int    `json:"channelId"`
	PushModel    string `json:"pushModel"` //推流模式,lan:本地 wan:外网
	Analysis     string `json:"analysis"`
	DeviceType   string `json:"deviceType"`
	WsPort       int    `json:"wsPort"` //新增，vms对后端分析视频的ws监听端口
}

type PostOnvifVideoRes struct {
	Url     string `json:"url"`
	Hls     string `json:"hls"`
	HttpFlv string `json:"httpFlv"`
}

type DeleteOnvifVideoReq struct { //新增，vms通过uuid查找并关闭对后端分析视频的ws监听端口
	Uuid      string `json:"uuid"`
	SubType   string `json:"subType"` //main:主码流 sub:辅码流
	ChannelId int    `json:"channelId"`
	PushModel string `json:"pushModel"` //推流模式,lan:本地 wan:外网
	Analysis  string `json:"analysis"`
}

type PostVideoReq struct {
	Cmd       string `json:"cmd"`       //"play"，"stop"
	Uuid      string `json:"uuid"`      //设备uuid
	SubType   string `json:"subType"`   //main:主码流 sub:辅码流
	PushModel string `json:"pushModel"` //推流模式,lan:本地 wan:外网
	Analysis  string `json:"analysis"`  //智能分析, ""不分析
}

type PostVideoRes struct {
	Rtmp    string `json:"rtmp"`
	HttpFlv string `json:"httpFlv"`
	Hls     string `json:"hls"`
}

//==============================================================================

type PostPhotoReq struct {
	Uuid string `json:"uuid"` //从通道uuid改为设备uuid
	//SubType   string `json:"subType"`   //main:主码流 sub:辅码流
	//PushModel string `json:"pushModel"` //推流模式,lan:本地 wan:外网
}

type PostPhotoRes struct {
	Url string `json:"url"`
}
