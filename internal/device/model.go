package device

type Device struct {
	UUID         string  `json:"uuid"`
	DeviceID     *string `json:"deviceId"`
	ChannelNum   *int    `json:"channelNum"`
	ProtocolType *string `json:"protocolType"`
	IP           *string `json:"ip"`
	Port         *int    `json:"port"`
	UserName     *string `json:"userName"`
	Password     *string `json:"password"`
	DeviceName   *string `json:"deviceName"`
	DeviceType   *string `json:"deviceType"`
	Manufacturer *string `json:"manufacturer"`
	VMSURL       *string `json:"vmsUrl"`
	AnalysisType *int    `json:"analysisType"`
	Status       *string `json:"status"`
	NVRIP        *string `json:"nvrIp"`
	NVRPassword  *string `json:"nvrPassword"`
	NVRChannel   *int    `json:"nvrChannel"`
	AlarmLevel   *int    `json:"alarmLevel"`
	PlaceID      *string `json:"placeId"`
	PlaceName    *string `json:"placeName"`
	CreateTime   *string `json:"createTime"`
	ModifyTime   *string `json:"modifyTime"`
	JobUUID      *string `json:"jobUuId"`
}

type ListFilter struct {
	Page         int
	PageSize     int
	Keyword      string
	PlaceID      string
	Status       string
	AnalysisType *int
}

type ListResult struct {
	Total          int64    `json:"total"`
	DeviceInfoList []Device `json:"deviceInfoList"`
}

// SaveInput 表示设备新增和修改接口共用的前端表单参数。
type SaveInput struct {
	UUID         string `json:"uuid"`
	DeviceID     string `json:"deviceId"`
	ChannelNum   int    `json:"channelNum"`
	ProtocolType string `json:"protocolType"`
	IP           string `json:"ip"`
	Port         int    `json:"port"`
	UserName     string `json:"userName"`
	Password     string `json:"password"`
	DeviceName   string `json:"deviceName"`
	DeviceType   string `json:"deviceType"`
	Manufacturer string `json:"manufacturer"`
	VMSURL       string `json:"vmsUrl"`
	AnalysisType int    `json:"analysisType"`
	NVRIP        string `json:"nvrIp"`
	NVRPassword  string `json:"nvrPassword"`
	NVRChannel   int    `json:"nvrChannel"`
	AlarmLevel   *int   `json:"alarmLevel"`
	PlaceID      string `json:"placeId"`
}
