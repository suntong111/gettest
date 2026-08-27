// Package vmsnode 提供设备管理页面使用的 VMS/IMS 节点查询接口。
package vmsnode

// ListResult 是前端分析地址下拉框要求的原接口响应格式。
type ListResult struct {
	Total      int      `json:"total"`
	VMSURLList []string `json:"vmsUrlList"`
}
