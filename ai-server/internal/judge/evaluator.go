package judge

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// weekDayMap 把 Go 的 Weekday（Sunday=0..Saturday=6）映射到 mims 的 ExecWeek 取值（Sunday=1）。
var weekDayMap = map[time.Weekday]string{
	time.Monday:    "2",
	time.Tuesday:   "3",
	time.Wednesday: "4",
	time.Thursday:  "5",
	time.Friday:    "6",
	time.Saturday:  "7",
	time.Sunday:    "1",
}

// CheckActive 判断任务在当前时间是否处于启用时段（移植自 mims checkJobBehaviorActive）。
func (j *RuntimeJob) CheckActive(now time.Time) bool {
	if j.cfg.Enable == 0 {
		return false
	}
	weekNow, ok := weekDayMap[now.Weekday()]
	if !ok {
		return false
	}
	nowTimeStr := now.Format("15:04:05")
	for _, wd := range strings.Split(j.cfg.ExecWeek, ",") {
		if strings.TrimSpace(wd) != weekNow {
			continue
		}
		for _, et := range strings.Split(j.cfg.ExecTime, ",") {
			dur := strings.Split(strings.TrimSpace(et), "~")
			if len(dur) != 2 {
				continue
			}
			start, end := dur[0], dur[1]
			if nowTimeStr > start && nowTimeStr < end {
				return true
			}
		}
	}
	return false
}

// pointInPolygon 射线法判断点是否在多边形内（移植自 mims cn_PnPoly）。
// 返回 1 表示在区域内；无启用区域时返回 1（与 mims 一致，默认可用）。
func pointInPolygon(px, py float32, region RegionCfg) int {
	enableNum := 0
	for _, reg := range region.Region {
		if reg.Enable != 1 || len(reg.Point) == 0 {
			continue
		}
		enableNum++
		cn := 0
		v := make([]RegionPoint, len(reg.Point)+1)
		copy(v, reg.Point)
		v[len(reg.Point)] = reg.Point[0]
		for i := 0; i < len(v)-1; i++ {
			if (float64(v[i].Y) <= float64(py) && float64(v[i+1].Y) > float64(py)) ||
				(float64(v[i].Y) > float64(py) && float64(v[i+1].Y) <= float64(py)) {
				vt := (float64(py) - float64(v[i].Y)) / (float64(v[i+1].Y) - float64(v[i].Y))
				if float64(px) < float64(v[i].X)+vt*(float64(v[i+1].X)-float64(v[i].X)) {
					cn++
				}
			}
		}
		if cn&1 == 1 {
			return 1
		}
	}
	if enableNum == 0 {
		return 1
	}
	return 0
}

// Evaluate 对一帧检测结果执行二判，返回是否需要告警。
// 完整移植自 mims WsMessageHandle + commonJobRealTimeCheck：时段校验、wst 匹配、重复抑制、
// 灵敏度阈值过滤、框中心 ROI 判定、持续确认（IllegalConfirm）后报警。
func (j *RuntimeJob) Evaluate(frame DetectionFrame, now time.Time) (AlarmResult, error) {
	res := AlarmResult{
		JobID:      j.cfg.JobID,
		JobType:    j.cfg.JobType,
		AlgCode:    j.cfg.AlgCode,
		Image:      frame.Image,
		DeviceIP:   j.cfg.DeviceIP,
		DeviceName: j.cfg.DeviceName,
	}
	if !j.CheckActive(now) {
		return res, nil
	}
	if frame.Wst != j.cfg.AlgCode {
		return res, nil
	}
	// 重复抑制：距上次告警不足 (RepeatTime-IllegalConfirm) 秒则本帧不再分析/上报
	if j.LastAlarmTimeMs > 0 {
		alarmNeedDur := int64(0)
		if j.cfg.RepeatTime > j.cfg.IllegalConfirm {
			alarmNeedDur = int64((j.cfg.RepeatTime - j.cfg.IllegalConfirm) * 1000)
		}
		if now.UnixMilli()-j.LastAlarmTimeMs < alarmNeedDur {
			return res, nil
		}
	}
	rule, ok := RuleForAlgCode(j.cfg.AlgCode)
	if !ok {
		return res, fmt.Errorf("不支持的算法码: %s", j.cfg.AlgCode)
	}
	var region RegionCfg
	if err := json.Unmarshal([]byte(j.cfg.AreaCoordinate), &region); err != nil {
		return res, fmt.Errorf("解析标定区域失败: %w", err)
	}
	countIn := int64(0)
	illegalBoxes := make([]DetectionBox, 0)
	for _, box := range frame.Boxes {
		for _, tc := range rule.TargetClass {
			if box.Class != tc {
				continue
			}
			// 灵敏度 1~10，默认5，使用时 10-x，小于 0.1 用 0.1，大于 0.9 用 0.9
			threshold := float32(10-j.cfg.Sensitivity) / 10.0
			if threshold < 0.1 {
				threshold = 0.1
			} else if threshold > 0.9 {
				threshold = 0.9
			}
			if box.Score > threshold {
				cx := 0.5*box.W + box.X
				cy := 0.5*box.H + box.Y
				if pointInPolygon(cx, cy, region) == 1 {
					countIn++
					illegalBoxes = append(illegalBoxes, box)
				}
			}
		}
	}
	nowMs := now.UnixMilli()
	if rule.BigCompare {
		// 实际目标数量大于指定数量算违规
		if countIn <= int64(j.cfg.IllegalThreshold) {
			j.LastIllegalTimeMs = 0
			j.IsIllegal = JobStatusNormal
			return res, nil
		}
	} else {
		// 实际目标数量小于指定数量算违规
		if countIn >= int64(j.cfg.IllegalThreshold) {
			j.LastIllegalTimeMs = 0
			j.IsIllegal = JobStatusNormal
			return res, nil
		}
	}
	// 进入违规状态：首次违规记录时间戳，后续帧维持以完成持续确认
	if j.LastIllegalTimeMs == 0 {
		j.LastIllegalTimeMs = nowMs
	}
	if nowMs-j.LastIllegalTimeMs >= int64(j.cfg.IllegalConfirm)*1000 {
		j.LastAlarmTimeMs = nowMs
		j.LastIllegalTimeMs = 0
		j.IsIllegal = JobStatusIllegal
		res.Alarmed = true
		res.Boxes = illegalBoxes
		res.Content = rule.Content
	}
	return res, nil
}
