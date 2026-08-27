// Package machineposition 是 GET /webMims/position/machinePosition 独立的 MVC 模块。
package machineposition

import "errors"

var ErrNotFound = errors.New("machine position not found")
