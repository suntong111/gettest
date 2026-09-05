package protos

//=============================taskdat==========================================

type TaskData struct {
	Uuid       string `json:"uuid" sql:"uuid"`
	JobId      string `json:"jobId" sql:"jobId"`
	JobType    string `json:"jobType" sql:"jobType"`
	CreateTime string `json:"createTime" sql:"createTime"`
	Status     string `json:"status" sql:"status"`
	//Confirm    string         `json:"confirm" sql:"confirm"`
	DeviceIp   string         `json:"deviceIp" sql:"deviceIp"`
	DeviceName string         `json:"deviceName" sql:"deviceName"`
	Boxes      string         `json:"-" sql:"boxes"`
	DetBox     []DetectionBox `json:"detBox" sql:"-"`
	Content    string         `json:"content" sql:"content"`
	Md5        string         `json:"md5" sql:"md5"`
}

/*
type PutTaskData struct {
	Uuid    string `json:"uuid" sql:"uuid"`
	Confirm string `json:"confirm" sql:"confirm"`
}
*/

type GetTaskDataCond struct {
	JobId     string `json:"jobId"`
	JobType   string `json:"jobType"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	//Status    string `json:"status"`
	//Confirm   string `json:"confirm"`
	DeviceIp   string `json:"deviceIp"`
	DeviceName string `json:"deviceName"`
}

type GetTaskDataRes struct {
	Total        int        `json:"total"`
	TaskDataList []TaskData `json:"taskDataList"`
}
