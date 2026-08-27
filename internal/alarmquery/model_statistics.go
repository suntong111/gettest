package alarmquery

// JobTypeCount is one stacked-bar series value for one time period.
type JobTypeCount struct {
	JobType string `json:"jobType"`
	Count   int    `json:"count"`
}

// TaskChart is one x-axis period and all alarm type counts in that period.
type TaskChart struct {
	Period      string         `json:"period"`
	JobTypeList []JobTypeCount `json:"jobTypeList"`
}

// TodayAlarmLevel contains the exact counter names consumed by statistics.vue.
type TodayAlarmLevel struct {
	TodayAlarmCount  int `json:"todayAlarmCount"`
	AlarmLevel1Count int `json:"alarmLevel1Count"`
	AlarmLevel2Count int `json:"alarmLevel2Count"`
	AlarmLevel3Count int `json:"alarmLevel3Count"`
	AlarmLevel4Count int `json:"alarmLevel4Count"`
}
