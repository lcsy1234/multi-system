// Package logic wires the service implementations into internal/service.
// Controllers depend only on the generated interfaces, never on logic types.
package logic

import (
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/demo"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/service"
)

func init() {
	service.RegisterDemo(demo.New())
}
