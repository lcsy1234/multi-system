// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoReview is the golang structure of table auto_review for DAO operations like Where/Data.
type AutoReview struct {
	g.Meta        `orm:"table:auto_review, do:true"`
	Id            any         // 数据库主键
	JobCode       any         // 自动任务编号
	GroupKey      any         // 拆表组合编号
	Revision      any         // 核对及人工订正版本，从一开始
	State         any         // PENDING_REVIEW 待核对，CONFIRMED 已确认
	Workbook      []byte      // 当前版本的真实 XLSX
	Reason        any         // 该版本的人工订正说明
	ConfirmedName any         // 确认人名称快照
	ConfirmedAt   *gtime.Time // 确认时间，待核对时为空
	CreatedBy     any         // 创建人编号
	CreatedName   any         // 创建人快照
	CreatedAt     *gtime.Time // 创建时间
	UpdatedBy     any         // 最近更新人编号
	UpdatedName   any         // 最近更新人快照
	UpdatedAt     *gtime.Time // 最近更新时间
	IsDeleted     any         // 逻辑删除标记
	Version       any         // 版本内乐观锁
}
