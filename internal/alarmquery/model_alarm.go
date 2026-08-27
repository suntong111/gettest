// Package alarmquery implements the alarmQuery page as an independent MVC module.
package alarmquery

// DetectionBox describes one detection rectangle stored in s_mims_task_data.boxes.
type DetectionBox struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Score float64 `json:"score"`
	Class int     `json:"class"`
}

// Alarm is one row returned in the frontend taskDataList.
type Alarm struct {
	UUID        string         `json:"uuid"`
	JobID       string         `json:"jobId"`
	JobType     string         `json:"jobType"`
	CreateTime  string         `json:"createTime"`
	Status      string         `json:"status"`
	Confirm     string         `json:"confirm"`
	ConfirmUser string         `json:"confirmUser"`
	ProcessUser string         `json:"processUser"`
	Suggestion  string         `json:"suggestion"`
	ConfirmTime string         `json:"confirmTime"`
	AlarmLevel  int            `json:"alarmLevel"`
	PlaceID     string         `json:"placeId"`
	DeviceIP    string         `json:"deviceIp"`
	DeviceName  string         `json:"deviceName"`
	DetBox      []DetectionBox `json:"detBox"`
	Content     string         `json:"content"`
	MD5         string         `json:"md5"`
}

// alarmRecord is the persistence model before boxes JSON is decoded by Logic.
type alarmRecord struct {
	Alarm
	Boxes string
}
