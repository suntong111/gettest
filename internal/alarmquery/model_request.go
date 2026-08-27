package alarmquery

// QueryFilter contains every search condition sent by the alarmQuery forms.
type QueryFilter struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	StartTime  string `form:"startTime"`
	EndTime    string `form:"endTime"`
	JobType    string `form:"jobType"`
	DeviceName string `form:"deviceName"`
	PlaceID    string `form:"placeId"`
	Confirm    string `form:"confirm"`
	AlarmLevel int    `form:"alarmLevel"`
}

// HandleInput is the existing frontend payload for confirm, recover and false alarm actions.
type HandleInput struct {
	UUID        string `json:"uuid" binding:"required"`
	Cmd         string `json:"cmd" binding:"required"`
	ConfirmUser string `json:"confirmUser"`
	ProcessUser string `json:"processUser"`
	Suggestion  string `json:"suggestion"`
	AlarmLevel  int    `json:"alarmLevel"`
}

// ChartFilter extends the common filters with the requested aggregation period.
type ChartFilter struct {
	QueryFilter
	Period string `form:"period"`
}
