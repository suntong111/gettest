package behaviorjob

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeJobRepository 保存业务层测试期间收到的参数，不访问真实数据库。
type fakeJobRepository struct {
	created Job
	exec    string
	device  DeviceConnection
	list    ListResult
	err     error
}

// List 返回测试预置规则集合。
func (f *fakeJobRepository) List(_ context.Context, _ ListFilter) (ListResult, error) {
	return f.list, f.err
}

// Create 记录新增规则参数。
func (f *fakeJobRepository) Create(_ context.Context, input Job, exec string) error {
	f.created, f.exec = input, exec
	return f.err
}

// Update 记录修改规则参数。
func (f *fakeJobRepository) Update(_ context.Context, input Job, exec string) error {
	f.created, f.exec = input, exec
	return f.err
}

// Delete 返回测试预置错误。
func (f *fakeJobRepository) Delete(_ context.Context, _ string) error { return f.err }

// FindDevice 返回测试设备连接信息。
func (f *fakeJobRepository) FindDevice(_ context.Context, _ string) (DeviceConnection, error) {
	return f.device, f.err
}

// fakeCapturer 返回测试图片，不访问摄像机。
type fakeCapturer struct {
	body        []byte
	contentType string
	err         error
}

// Capture 返回测试预置抓图结果。
func (f fakeCapturer) Capture(context.Context, DeviceConnection) ([]byte, string, error) {
	return f.body, f.contentType, f.err
}

// fakeStorage 返回测试 URL 文件名。
type fakeStorage struct{ err error }

// Save 返回固定随机格式文件名。
func (f fakeStorage) Save([]byte, string) (string, error) {
	return "00112233445566778899aabbccddeeff.jpg", f.err
}

// Open 返回一张测试 JPEG。
func (f fakeStorage) Open(string) ([]byte, string, error) {
	return []byte{0xff, 0xd8, 0xff}, "image/jpeg", f.err
}

// validJob 返回与当前 Vue 表单完全一致的有效请求。
func validJob() Job {
	return Job{
		DeviceUUID: "device-1", JobName: "区域入侵", JobType: "border",
		AreaCoordinate: `{"region":[]}`, ExecWeek: "7,1,2",
		ExecTime: []string{"00:00:00~23:59:59"}, IllegalThreshold: 1,
		IllegalConfirm: 2, RepeatTime: 3, Sensitivity: 5, Enable: 1,
	}
}

// TestCreateNormalizesFrontendFields 验证新增规则会规范字段且不制造业务数据。
func TestCreateNormalizesFrontendFields(t *testing.T) {
	repo := &fakeJobRepository{}
	logic := NewLogic(repo, fakeCapturer{}, fakeStorage{})
	uuid, err := logic.Create(context.Background(), validJob())
	if err != nil {
		t.Fatal(err)
	}
	if uuid == "" || repo.created.UUID != uuid || repo.created.ExecWeek != "1,2,7" {
		t.Fatalf("新增规则规范化异常: uuid=%q input=%+v", uuid, repo.created)
	}
	if repo.exec != `["00:00:00~23:59:59"]` {
		t.Fatalf("execTime 编码异常: %s", repo.exec)
	}
}

// TestCreateRejectsInvalidArea 验证非法区域 JSON 不进入数据库。
func TestCreateRejectsInvalidArea(t *testing.T) {
	repo := &fakeJobRepository{}
	logic := NewLogic(repo, fakeCapturer{}, fakeStorage{})
	input := validJob()
	input.AreaCoordinate = `{"wrong":[]}`
	_, err := logic.Create(context.Background(), input)
	if !errors.Is(err, ErrInvalidInput) || repo.created.UUID != "" {
		t.Fatalf("应拒绝非法区域: %v", err)
	}
}

// TestCapturePhotoReturnsFrontendURL 验证抓图结果按前端要求返回站内 URL。
func TestCapturePhotoReturnsFrontendURL(t *testing.T) {
	repo := &fakeJobRepository{device: DeviceConnection{UUID: "device-1", ProtocolType: "onvif", IP: "192.0.2.1", Port: 80, UserName: "u", Password: "p"}}
	logic := NewLogic(repo, fakeCapturer{body: []byte{0xff, 0xd8, 0xff}, contentType: "image/jpeg"}, fakeStorage{})
	url, err := logic.CapturePhoto(context.Background(), "device-1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(url, "/webMims/photos/cap/") {
		t.Fatalf("抓图 URL 不兼容前端: %s", url)
	}
}

// TestLegacyNullNormalization 验证旧 NULL 规则不会令前端 JSON.parse 或数组控件崩溃。
func TestLegacyNullNormalization(t *testing.T) {
	if got := normalizeAreaForResponse(""); got != `{"region":[]}` {
		t.Fatalf("区域空值规范化错误: %s", got)
	}
	if values := decodeExecTime(""); values == nil || len(values) != 0 {
		t.Fatalf("执行时间空值必须返回空数组: %#v", values)
	}
}
