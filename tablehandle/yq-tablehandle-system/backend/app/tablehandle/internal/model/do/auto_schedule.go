// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoSchedule is the golang structure of table auto_schedule for DAO operations like Where/Data.
type AutoSchedule struct {
	g.Meta       `orm:"table:auto_schedule, do:true"`
	Id           any         // 数据库主键
	TemplateCode any         // 模板编号与计划业务键
	ReleaseCode  any         // 当前发布版本编号
	Enabled      any         // 计划是否启用
	NextAt       *gtime.Time // 下一次计划执行时点
	CreatedBy    any         // 创建人编号
	CreatedName  any         // 创建人快照
	CreatedAt    *gtime.Time // 创建时间
	UpdatedBy    any         // 最近更新人编号
	UpdatedName  any         // 最近更新人快照
	UpdatedAt    *gtime.Time // 最近更新时间
	IsDeleted    any         // 逻辑删除标记
	Version      any         // 乐观锁版本号
}
