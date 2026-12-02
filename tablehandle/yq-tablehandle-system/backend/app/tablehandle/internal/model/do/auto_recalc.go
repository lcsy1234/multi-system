// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoRecalc is the golang structure of table auto_recalc for DAO operations like Where/Data.
type AutoRecalc struct {
	g.Meta      `orm:"table:auto_recalc, do:true"`
	Id          any         // 数据库主键
	JobCode     any         // 重算产生的子任务编号
	ParentCode  any         // 对照的原任务编号
	RequestKey  any         // 重算操作的幂等键
	CreatedBy   any         // 创建人编号
	CreatedName any         // 创建人快照
	CreatedAt   *gtime.Time // 创建时间
	UpdatedBy   any         // 最近更新人编号
	UpdatedName any         // 最近更新人快照
	UpdatedAt   *gtime.Time // 最近更新时间
	IsDeleted   any         // 逻辑删除标记
	Version     any         // 乐观锁版本号
}
