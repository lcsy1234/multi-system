package demo

import (
	"context"

	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/service"
)

func (c *ControllerV1) Notify(ctx context.Context, req *v1.NotifyReq) (res *v1.NotifyRes, err error) {
	glog.Infof(ctx, "controller demo: Notify queue=%s bot=%s", req.Queue, req.Bot)
	out, err := service.Demo().Notify(ctx, model.DemoNotifyInput{
		Text:  req.Text,
		Title: req.Title,
		Bot:   req.Bot,
		Queue: req.Queue,
	})
	if err != nil {
		return nil, err
	}
	return &v1.NotifyRes{TaskId: out.TaskId, Queue: out.Queue}, nil
}
