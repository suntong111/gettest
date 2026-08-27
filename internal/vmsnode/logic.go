package vmsnode

import (
	"context"

	"webmims-api/config"
)

// VideoNodeFinder 定义业务层需要的数据库VMS节点查询能力。
type VideoNodeFinder interface {
	ListVideoNodes(ctx context.Context) ([]string, error)
}

// Logic 负责按照原 webMims 规则选择视频 VMS 或图片 IMS 节点。
type Logic struct {
	repo  VideoNodeFinder
	photo []string
}

// NewLogic 创建节点查询业务层；视频节点来自数据库，图片IMS保留原配置来源。
func NewLogic(repo VideoNodeFinder, cfg config.VMSNodeConfig) *Logic {
	return &Logic{
		repo:  repo,
		photo: append([]string(nil), cfg.Photo...),
	}
}

// List 返回指定分析类型的节点；类型3使用图片IMS，其余类型查询数据库视频VMS。
func (l *Logic) List(ctx context.Context, analysisType int) (ListResult, error) {
	if analysisType == 3 {
		items := append([]string(nil), l.photo...)
		return ListResult{Total: len(items), VMSURLList: items}, nil
	}
	items, err := l.repo.ListVideoNodes(ctx)
	if err != nil {
		return ListResult{}, err
	}
	return ListResult{Total: len(items), VMSURLList: items}, nil
}
