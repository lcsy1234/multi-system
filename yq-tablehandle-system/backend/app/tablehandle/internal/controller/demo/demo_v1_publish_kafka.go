package demo

import (
	"context"

	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/service"
)

func (c *ControllerV1) PublishKafka(ctx context.Context, req *v1.PublishKafkaReq) (res *v1.PublishKafkaRes, err error) {
	glog.Infof(ctx, "controller demo: PublishKafka key=%s", req.Key)
	out, err := service.Demo().PublishEvent(ctx, model.DemoPublishInput{
		Key:     req.Key,
		Message: req.Message,
	})
	if err != nil {
		return nil, err
	}
	return &v1.PublishKafkaRes{Topic: out.Topic, Key: out.Key, RequestId: out.RequestId}, nil
}
