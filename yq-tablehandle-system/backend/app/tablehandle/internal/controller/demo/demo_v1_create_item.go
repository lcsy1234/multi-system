package demo

import (
	"context"

	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/service"
)

func (c *ControllerV1) CreateItem(ctx context.Context, req *v1.CreateItemReq) (res *v1.CreateItemRes, err error) {
	glog.Infof(ctx, "controller demo: CreateItem bizKey=%s", req.BizKey)
	id, err := service.Demo().CreateItem(ctx, model.DemoItemCreateInput{
		Name:   req.Name,
		Remark: req.Remark,
		BizKey: req.BizKey,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateItemRes{Id: id}, nil
}
