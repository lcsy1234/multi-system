// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
)

type (
	IDemo interface {
		// ListItems 按 id 倒序返回演示数据，并按 in 过滤。
		//
		// limit <= 0 时使用 DefaultListLimit，超过 MaxListLimit 会被截断；
		// in 的空字段会被忽略，零值 filter 表示不加额外条件。
		ListItems(ctx context.Context, in model.DemoItemFilter, limit int) (items []model.DemoItemOutput, err error)
		// CreateItem 新增一条演示数据并返回 id。
		//
		// 传入 BizKey 时，重复提交会返回已存在的 id，不会重复插入；名称重复返回
		// consts.CodeDemoNameDuplicated。写入在事务内完成，提交后才投递 demo:echo；
		// 投递失败只记日志，不回滚已提交数据。创建/更新时间和操作人字段都在代码里
		// 显式写入（操作人暂为 0/空串）。
		CreateItem(ctx context.Context, in model.DemoItemCreateInput) (id int64, err error)
		// UpdateItem 用乐观锁更新名称与备注。
		//
		// in.Version 必须与库中版本一致；版本过期返回 consts.CodeDemoVersionConflict，
		// 而不是覆盖别人的并发修改。
		UpdateItem(ctx context.Context, in model.DemoItemUpdateInput) error
		// Notify 将飞书通知入队，默认队列为 consts.QueueDefault。
		//
		// 控制器只做参数转交；队列选择、requestId 注入与任务构造都收在 service 内。
		Notify(ctx context.Context, in model.DemoNotifyInput) (out model.DemoNotifyOutput, err error)
		// PublishEvent 发布一条 Kafka 事件；key 为空时回退到 requestId。
		PublishEvent(ctx context.Context, in model.DemoPublishInput) (out model.DemoPublishOutput, err error)
	}
)

var (
	localDemo IDemo
)

func Demo() IDemo {
	if localDemo == nil {
		panic("implement not found for interface IDemo, forgot register?")
	}
	return localDemo
}

func RegisterDemo(i IDemo) {
	localDemo = i
}
