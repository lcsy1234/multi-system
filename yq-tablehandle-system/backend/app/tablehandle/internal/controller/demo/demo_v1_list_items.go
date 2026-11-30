package demo

import (
	"context"

	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/service"
)

func (c *ControllerV1) ListItems(ctx context.Context, req *v1.ListItemsReq) (res *v1.ListItemsRes, err error) {
	glog.Infof(ctx, "controller demo: ListItems limit=%d", req.Limit)
	// Querying lives in the service layer: the controller only translates
	// between the API request and the service input.
	items, err := service.Demo().ListItems(ctx, req.DemoItemFilter, req.Limit)
	if err != nil {
		return nil, err
	}
	return &v1.ListItemsRes{Items: items}, nil
}
