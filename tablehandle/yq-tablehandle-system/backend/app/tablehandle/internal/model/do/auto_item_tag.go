// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoItemTag is the golang structure of table auto_item_tag for DAO operations like Where/Data.
type AutoItemTag struct {
	g.Meta      `orm:"table:auto_item_tag, do:true"`
	Id          any         // 数据库主键
	JobCode     any         // 自动任务编号
	GroupKey    any         // 拆表维度摘要
	Kind        any         // 产线、产品或筛选规则
	Value       any         // 冻结检索值
	CreatedBy   any         // 创建人编号
	CreatedName any         // 创建人快照
	CreatedAt   *gtime.Time // 创建时间
	UpdatedBy   any         // 最近更新人编号
	UpdatedName any         // 最近更新人快照
	UpdatedAt   *gtime.Time // 最近更新时间
	IsDeleted   any         // 逻辑删除标记
	Version     any         // 乐观锁版本号
}
