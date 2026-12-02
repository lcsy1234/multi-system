// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoReview is the golang structure for table auto_review.
type AutoReview struct {
	Id            int64       `json:"id"            orm:"id"             description:"数据库主键"`
	JobCode       string      `json:"jobCode"       orm:"job_code"       description:"自动任务编号"`
	GroupKey      string      `json:"groupKey"      orm:"group_key"      description:"拆表组合编号"`
	Revision      int         `json:"revision"      orm:"revision"       description:"核对及人工订正版本，从一开始"`
	State         string      `json:"state"         orm:"state"          description:"PENDING_REVIEW 待核对，CONFIRMED 已确认"`
	Workbook      []byte      `json:"workbook"      orm:"workbook"       description:"当前版本的真实 XLSX"`
	Reason        string      `json:"reason"        orm:"reason"         description:"该版本的人工订正说明"`
	ConfirmedName string      `json:"confirmedName" orm:"confirmed_name" description:"确认人名称快照"`
	ConfirmedAt   *gtime.Time `json:"confirmedAt"   orm:"confirmed_at"   description:"确认时间，待核对时为空"`
	CreatedBy     int64       `json:"createdBy"     orm:"created_by"     description:"创建人编号"`
	CreatedName   string      `json:"createdName"   orm:"created_name"   description:"创建人快照"`
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`
	UpdatedBy     int64       `json:"updatedBy"     orm:"updated_by"     description:"最近更新人编号"`
	UpdatedName   string      `json:"updatedName"   orm:"updated_name"   description:"最近更新人快照"`
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"最近更新时间"`
	IsDeleted     bool        `json:"isDeleted"     orm:"is_deleted"     description:"逻辑删除标记"`
	Version       int         `json:"version"       orm:"version"        description:"版本内乐观锁"`
}
