// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoJob is the golang structure for table auto_job.
type AutoJob struct {
	Id          int64       `json:"id"          orm:"id"           description:"数据库主键"`
	Code        string      `json:"code"        orm:"code"         description:"任务编号"`
	ReleaseCode string      `json:"releaseCode" orm:"release_code" description:"使用的发布版本编号"`
	ScheduledAt *gtime.Time `json:"scheduledAt" orm:"scheduled_at" description:"决定取数窗口的计划时点"`
	StartAt     *gtime.Time `json:"startAt"     orm:"start_at"     description:"取数起点，包含"`
	EndAt       *gtime.Time `json:"endAt"       orm:"end_at"       description:"取数终点，不包含"`
	Generation  int         `json:"generation"  orm:"generation"   description:"初始任务为零，重算逐次递增"`
	State       string      `json:"state"       orm:"state"        description:"PENDING 待执行，READING 读取中，READY 快照已冻结"`
	LeaseUntil  *gtime.Time `json:"leaseUntil"  orm:"lease_until"  description:"读取租约截止，待执行时为空"`
	Fence       int64       `json:"fence"       orm:"fence"        description:"任务领取凭证，单调递增"`
	CreatedBy   int64       `json:"createdBy"   orm:"created_by"   description:"创建人编号"`
	CreatedName string      `json:"createdName" orm:"created_name" description:"创建人快照"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	UpdatedBy   int64       `json:"updatedBy"   orm:"updated_by"   description:"最近更新人编号"`
	UpdatedName string      `json:"updatedName" orm:"updated_name" description:"最近更新人快照"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"最近更新时间"`
	IsDeleted   bool        `json:"isDeleted"   orm:"is_deleted"   description:"逻辑删除标记"`
	Version     int         `json:"version"     orm:"version"      description:"乐观锁版本号"`
}
