package demo

import (
	"context"

	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/service"
)

func (c *ControllerV1) UpdateItem(ctx context.Context, req *v1.UpdateItemReq) (res *v1.UpdateItemRes, err error) {
	glog.Infof(ctx, "controller demo: UpdateItem id=%d", req.Id)
	if err := service.Demo().UpdateItem(ctx, model.DemoItemUpdateInput{
		Id:      req.Id,
		Name:    req.Name,
		Remark:  req.Remark,
		Version: req.Version,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateItemRes{Id: req.Id, Version: req.Version + 1}, nil
}
