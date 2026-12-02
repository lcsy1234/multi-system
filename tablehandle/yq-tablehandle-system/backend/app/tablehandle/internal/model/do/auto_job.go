// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoJob is the golang structure of table auto_job for DAO operations like Where/Data.
type AutoJob struct {
	g.Meta      `orm:"table:auto_job, do:true"`
	Id          any         // 数据库主键
	Code        any         // 任务编号
	ReleaseCode any         // 使用的发布版本编号
	ScheduledAt *gtime.Time // 决定取数窗口的计划时点
	StartAt     *gtime.Time // 取数起点，包含
	EndAt       *gtime.Time // 取数终点，不包含
	Generation  any         // 初始任务为零，重算逐次递增
	State       any         // PENDING 待执行，READING 读取中，READY 快照已冻结
	LeaseUntil  *gtime.Time // 读取租约截止，待执行时为空
	Fence       any         // 任务领取凭证，单调递增
	CreatedBy   any         // 创建人编号
	CreatedName any         // 创建人快照
	CreatedAt   *gtime.Time // 创建时间
	UpdatedBy   any         // 最近更新人编号
	UpdatedName any         // 最近更新人快照
	UpdatedAt   *gtime.Time // 最近更新时间
	IsDeleted   any         // 逻辑删除标记
	Version     any         // 乐观锁版本号
}
