// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package demo

import (
	"context"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
)

type IDemoV1 interface {
	Notify(ctx context.Context, req *v1.NotifyReq) (res *v1.NotifyRes, err error)
	ListItems(ctx context.Context, req *v1.ListItemsReq) (res *v1.ListItemsRes, err error)
	CreateItem(ctx context.Context, req *v1.CreateItemReq) (res *v1.CreateItemRes, err error)
	UpdateItem(ctx context.Context, req *v1.UpdateItemReq) (res *v1.UpdateItemRes, err error)
	PublishKafka(ctx context.Context, req *v1.PublishKafkaReq) (res *v1.PublishKafkaRes, err error)
}
