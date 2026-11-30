package demo

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
)

// toProtoDemoItems converts service-layer outputs into proto messages.
func toProtoDemoItems(items []model.DemoItemOutput) []*v1.DemoItem {
	out := make([]*v1.DemoItem, 0, len(items))
	for _, item := range items {
		out = append(out, toProtoDemoItem(item))
	}
	return out
}

// toProtoDemoItem converts one output; nil timestamps stay nil so clients can
// tell "not set" from the zero time.
func toProtoDemoItem(item model.DemoItemOutput) *v1.DemoItem {
	out := &v1.DemoItem{
		Id:     item.Id,
		Name:   item.Name,
		Remark: item.Remark,
	}
	if item.CreatedAt != nil {
		out.CreatedAt = timestamppb.New(item.CreatedAt.Time)
	}
	if item.UpdatedAt != nil {
		out.UpdatedAt = timestamppb.New(item.UpdatedAt.Time)
	}
	return out
}
