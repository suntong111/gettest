package vmsnode

import "errors"

// ErrInvalidAnalysisType 表示 analysisType 缺失或不是整数。
var ErrInvalidAnalysisType = errors.New("invalid analysisType")
