package screenvideo

// Video 是前端播放器使用的一条窗口与设备绑定关系。
type Video struct {
	UUID       string `json:"uuid"`
	DeviceUUID string `json:"deviceUuid"`
	ChannelID  int    `json:"channelId"`
	SubType    string `json:"subType"`
	ScreenType string `json:"screenType"`
}
