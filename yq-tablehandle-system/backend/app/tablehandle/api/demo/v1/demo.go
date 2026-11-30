// Package v1 defines the HTTP request/response structures and the generated
// gRPC stubs. GoFrame binds controller methods to routes from the g.Meta tag;
// the gRPC contract lives in manifest/protobuf/demo/v1/demo.proto.
package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
)

type NotifyReq struct {
	g.Meta `path:"/demo/notify" method:"post" tags:"演示" summary:"入队飞书通知"`
	Text   string `json:"text"  v:"required|max-length:4000#text is required|text must be at most 4000 chars" dc:"飞书消息正文"`
	Title  string `json:"title" v:"max-length:128#title must be at most 128 chars" dc:"飞书卡片标题"`
	Bot    string `json:"bot"   v:"max-length:64#bot must be at most 64 chars" dc:"机器人名称，空表示默认"`
	Queue  string `json:"queue" v:"in:critical,default,low#queue must be critical, default or low" dc:"asynq 队列名"`
}

type NotifyRes struct {
	TaskId string `json:"taskId" dc:"asynq 任务 id"`
	Queue  string `json:"queue" dc:"实际入队的队列"`
}

// ListItemsFilter declares the conditions accepted by the list endpoint.
// The filtering rules (the `filter` tags read by utility/filter) live on the
// service input, model.DemoItemFilter; this struct only binds the query
type ListItemsReq struct {
	g.Meta `path:"/demo/items/list" method:"post" tags:"演示" summary:"查询演示数据"`
	model.DemoItemFilter
	Limit int `json:"limit" d:"20" v:"between:1,100#limit must be between 1 and 100" dc:"返回条数上限"`
}

type ListItemsRes struct {
	Items []model.DemoItemOutput `json:"items" dc:"示例数据列表"`
}

type CreateItemReq struct {
	g.Meta `path:"/demo/items" method:"post" tags:"演示" summary:"创建演示数据"`
	Name   string `json:"name" v:"required|max-length:128#name is required|name must be at most 128 chars" dc:"名称"`
	Remark string `json:"remark" dc:"备注"`
	BizKey string `json:"bizKey" v:"max-length:64#bizKey must be at most 64 chars" dc:"幂等键，重复提交返回同一条记录"`
}

type CreateItemRes struct {
	Id int64 `json:"id" dc:"新建记录的 id"`
}

type UpdateItemReq struct {
	g.Meta  `path:"/demo/items/update" method:"post" tags:"演示" summary:"乐观锁更新演示数据"`
	Id      int64  `json:"id"      v:"required|min:1#id is required" dc:"记录 id"`
	Name    string `json:"name"    v:"required|max-length:128#name is required|name must be at most 128 chars" dc:"名称"`
	Remark  string `json:"remark"  dc:"备注"`
	Version int    `json:"version" v:"min:0#version must be >= 0" dc:"客户端持有的版本号"`
}

type UpdateItemRes struct {
	Id      int64 `json:"id"      dc:"记录 id"`
	Version int   `json:"version" dc:"更新后的版本号"`
}

type PublishKafkaReq struct {
	g.Meta  `path:"/demo/kafka/publish" method:"post" tags:"演示" summary:"发布 Kafka 事件"`
	Key     string `json:"key" dc:"消息 key"`
	Message string `json:"message" v:"required|max-length:100000#message is required|message must be at most 100000 chars" dc:"消息正文"`
}

type PublishKafkaRes struct {
	Topic     string `json:"topic" dc:"推送到的 topic"`
	Key       string `json:"key" dc:"消息 key"`
	RequestId string `json:"requestId" dc:"请求 id"`
}
