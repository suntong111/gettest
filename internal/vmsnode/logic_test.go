package vmsnode

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"webmims-api/config"
)

// fakeVideoNodeFinder 返回受控数据库节点。
type fakeVideoNodeFinder struct {
	nodes []string
	err   error
}

// ListVideoNodes 实现测试查询接口。
func (f fakeVideoNodeFinder) ListVideoNodes(context.Context) ([]string, error) {
	return append([]string(nil), f.nodes...), f.err
}

// TestLogicList 验证类型3使用图片配置、其余类型使用数据库视频节点。
func TestLogicList(t *testing.T) {
	logic := NewLogic(fakeVideoNodeFinder{nodes: []string{"127.0.0.1:16634"}}, config.VMSNodeConfig{Photo: []string{"ims-a:6622"}})
	tests := []struct {
		analysisType int
		want         []string
	}{
		{analysisType: 0, want: []string{"127.0.0.1:16634"}},
		{analysisType: 2, want: []string{"127.0.0.1:16634"}},
		{analysisType: 3, want: []string{"ims-a:6622"}},
		{analysisType: 4, want: []string{"127.0.0.1:16634"}},
	}
	for _, test := range tests {
		result, err := logic.List(context.Background(), test.analysisType)
		if err != nil || result.Total != len(test.want) || !reflect.DeepEqual(result.VMSURLList, test.want) {
			t.Fatalf("analysisType=%d got=%+v error=%v want=%v", test.analysisType, result, err, test.want)
		}
	}
}

// TestLogicListPropagatesDatabaseError 验证视频节点查询失败不会回退到写死列表。
func TestLogicListPropagatesDatabaseError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	logic := NewLogic(fakeVideoNodeFinder{err: wantErr}, config.VMSNodeConfig{})
	if _, err := logic.List(context.Background(), 2); !errors.Is(err, wantErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}
