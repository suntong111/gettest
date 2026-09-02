package protos

type CommonJobRes struct {
	Result string `json:"result"`
	Uuid   string `json:"uuid"`
}

type JobInfo struct {
	Uuid             string   `json:"uuid" sql:"uuid"`
	DeviceUuid       string   `json:"deviceUuid" sql:"deviceUuid"`
	JobName          string   `json:"jobName" sql:"jobName"`
	JobType          string   `json:"jobType" sql:"jobType"`
	AreaCoordinate   string   `json:"areaCoordinate" sql:"areaCoordinate"` //标定区域座标，json字符串格式
	ExecWeek         string   `json:"execWeek" sql:"execWeek"`             //执行日期 string （2,3,4,5,6,7,1）
	ExecTime         []string `json:"execTime"`                            //执行时间 [(开始时间，结束时间),()...]
	ExecTimeStr      string   `sql:"execTime"`
	IllegalThreshold int64    `json:"illegalThreshold" sql:"illegalThreshold"` //违规阈值
	IllegalConfirm   int64    `json:"illegalConfirm" sql:"illegalConfirm"`     //违规确认时间，秒
	RepeatTime       int64    `json:"repeatTime" sql:"repeatTime"`             //重复报警间隔，秒
	Sensitivity      int64    `json:"sensitivity" sql:"sensitivity"`           //灵敏度 1~10，默认5，使用时10-x，小于1用1，大于9用9
	Enable           int64    `json:"enable" sql:"enable"`                     //0不启用，1启用
}

type JobInfoPes struct {
	Total       int64     `json:"total"`
	JobInfoList []JobInfo `json:"jobInfoList"`
}

type AlgorithmInfo struct {
	Total int      `json:"total"`
	List  []string `json:"list"`
}

type RegionPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type RegionInfo struct {
	Enable int           `json:"enable"`
	Point  []RegionPoint `json:"point"`
}

type RegionCfg struct {
	Region []RegionInfo `json:"region"`
}

type BehaviorRealTime struct {
	DeviceUuid     string         `json:"deviceUuid"`
	DeviceIp       string         `json:"deviceIp"`
	DeviceName     string         `json:"deviceName"`
	JobName        string         `json:"jobName"`
	JobType        string         `json:"jobType"`
	AlarmTime      string         `json:"alarmTime"`
	AlarmMsg       string         `json:"alarmMsg"`
	AreaCoordinate string         `json:"areaCoordinate"`
	Total          int            `json:"total"`
	Image          string         `json:"image"`
	Data           []DetectionBox `json:"data"`
}
