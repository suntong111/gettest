package homepage

import (
	"context"
	"reflect"
	"testing"
	"time"
)

type fakeRepository struct {
	dateRows   []DateCount
	countCodes []string
	place      PlaceDeviceResult
}

// TodayAlarmStats 返回单元测试专用的模拟报警统计。
func (f *fakeRepository) TodayAlarmStats(context.Context, time.Time, time.Time) (TodayAlarmResult, error) {
	return TodayAlarmResult{Total: 2, List: []AlarmTypeCount{{JobType: "测试类型", Count: 2}}}, nil
}

// AlarmCountsByDate 返回单元测试配置的模拟日期计数。
func (f *fakeRepository) AlarmCountsByDate(context.Context, time.Time, time.Time) ([]DateCount, error) {
	return f.dateRows, nil
}

// DeviceClasses 返回单元测试使用的空设备分类。
func (f *fakeRepository) DeviceClasses(context.Context) (DeviceClassResult, error) {
	return DeviceClassResult{List: []DeviceClass{}}, nil
}

// DeviceCount 记录 Logic 清理后的设备类型参数。
func (f *fakeRepository) DeviceCount(_ context.Context, codes []string) (DeviceCountResult, error) {
	f.countCodes = codes
	return DeviceCountResult{}, nil
}

// PlaceDeviceCount 返回单元测试设置的区域统计计数。
func (f *fakeRepository) PlaceDeviceCount(context.Context) (PlaceDeviceResult, error) {
	return f.place, nil
}

// LastAlarmVideo 返回单元测试使用的空报警视频。
func (f *fakeRepository) LastAlarmVideo(context.Context) (AlarmVideo, error) {
	return AlarmVideo{}, nil
}

// MachineStatusRecords 返回单元测试使用的空状态列表。
func (f *fakeRepository) MachineStatusRecords(context.Context, PageFilter) (MachineStatusResult, error) {
	return MachineStatusResult{List: []MachineStatusRecord{}}, nil
}

// TestLast7DaysFillsRealZeroDates 验证缺少报警的日期补真实零计数。
func TestLast7DaysFillsRealZeroDates(t *testing.T) {
	repo := &fakeRepository{dateRows: []DateCount{{Date: "2026-08-25", Count: 3}}}
	logic := NewLogic(repo)
	logic.now = func() time.Time { return time.Date(2026, 8, 27, 12, 0, 0, 0, time.Local) }
	result, err := logic.Last7DaysCount(context.Background())
	if err != nil || len(result.List) != 7 {
		t.Fatalf("unexpected result: %#v err=%v", result, err)
	}
	if result.List[0].Date != "2026-08-21" || result.List[4].Count != 3 || result.List[6].Date != "2026-08-27" {
		t.Fatalf("unexpected timeline: %#v", result.List)
	}
}

// TestDeviceCountNormalizesCodes 验证设备类型参数去空格并去重。
func TestDeviceCountNormalizesCodes(t *testing.T) {
	repo := &fakeRepository{}
	logic := NewLogic(repo)
	if _, err := logic.DeviceCount(context.Background(), " ipc, nvr,ipc "); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(repo.countCodes, []string{"ipc", "nvr"}) {
		t.Fatalf("unexpected codes: %#v", repo.countCodes)
	}
}

// TestPlaceDevicePercent 验证重点区域占比仅由真实计数派生。
func TestPlaceDevicePercent(t *testing.T) {
	logic := NewLogic(&fakeRepository{place: PlaceDeviceResult{TotalDevCount: 12, KeyPlaceDevCount: 3}})
	result, err := logic.PlaceDeviceCount(context.Background())
	if err != nil || result.KeyPlaceDevPercent != 0.25 {
		t.Fatalf("unexpected result: %#v err=%v", result, err)
	}
}

// TestMachineStatusRejectsInvalidPage 验证非法分页不会查询数据库。
func TestMachineStatusRejectsInvalidPage(t *testing.T) {
	logic := NewLogic(&fakeRepository{})
	if _, err := logic.MachineStatusRecords(context.Background(), 0, 5); err != ErrInvalidParameter {
		t.Fatalf("unexpected error: %v", err)
	}
}
