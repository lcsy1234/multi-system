// Package model holds the input/output structures shared by the service
// layer. The generated do/ and entity/ packages live in subdirectories.
package model

import (
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"multi-system/yq-tablehandle-system/backend/utility/filter"
)

// DemoItemFilter is the query condition for listing demo items. Every query
// struct in model ends with Filter and implements filter.QueryBuilder by
// embedding Build, so call sites pass it straight into filter.Build.
type DemoItemFilter struct {
	Name   string `json:"name"   filter:"like"   dc:"按名称模糊筛选"`
	Remark string `json:"remark" filter:"like"   dc:"按备注模糊筛选"`
	IdFrom int64  `json:"idFrom" filter:"gte,id" dc:"只取 id 大于等于该值的记录"`
}

// Build adapts the filter to utility/filter's QueryBuilder.
func (f *DemoItemFilter) Build(m *gdb.Model) *gdb.Model {
	return filter.BuildFilter(f, m)
}

// DemoItemOutput is one demo item as handed back across the service boundary.
// It deliberately mirrors a subset of entity.DemoItem: callers get a contract,
// not the table row.
type DemoItemOutput struct {
	Id        int64       `json:"id"        dc:"主键"`
	Name      string      `json:"name"      dc:"名称"`
	Remark    string      `json:"remark"    dc:"备注"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" dc:"更新时间"`
}

// DemoItemCreateInput is the service-level input for creating a demo item.
type DemoItemCreateInput struct {
	Name   string `json:"name"   dc:"名称"`
	Remark string `json:"remark" dc:"备注"`
	// BizKey 是可选幂等键：重复提交同一 BizKey 返回同一条记录。
	BizKey string `json:"bizKey" dc:"幂等键，重复提交返回同一条记录"`
}

// DemoItemUpdateInput 是乐观锁更新的入参：Version 为客户端持有的版本号。
type DemoItemUpdateInput struct {
	Id      int64  `json:"id"      dc:"主键"`
	Name    string `json:"name"    dc:"名称"`
	Remark  string `json:"remark"  dc:"备注"`
	Version int    `json:"version" dc:"客户端持有的版本号"`
}

// DemoNotifyInput 是入队飞书通知的 service 入参。
type DemoNotifyInput struct {
	Text  string `json:"text"  dc:"消息正文"`
	Title string `json:"title" dc:"卡片标题"`
	Bot   string `json:"bot"   dc:"机器人名称，空表示默认"`
	Queue string `json:"queue" dc:"asynq 队列，空表示 default"`
}

// DemoNotifyOutput 是通知入队结果。
type DemoNotifyOutput struct {
	TaskId string `json:"taskId" dc:"asynq 任务 id"`
	Queue  string `json:"queue"  dc:"实际入队的队列"`
}

// DemoPublishInput 是发布 Kafka 事件的 service 入参。
type DemoPublishInput struct {
	Key     string `json:"key"     dc:"消息 key，空表示用 requestId"`
	Message string `json:"message" dc:"消息正文"`
}

// DemoPublishOutput 是 Kafka 发布结果。
type DemoPublishOutput struct {
	Topic     string `json:"topic"     dc:"topic"`
	Key       string `json:"key"       dc:"实际使用的 key"`
	RequestId string `json:"requestId" dc:"请求 id"`
}
