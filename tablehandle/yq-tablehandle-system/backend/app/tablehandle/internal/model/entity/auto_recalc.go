// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoRecalc is the golang structure for table auto_recalc.
type AutoRecalc struct {
	Id          int64       `json:"id"          orm:"id"           description:"数据库主键"`
	JobCode     string      `json:"jobCode"     orm:"job_code"     description:"重算产生的子任务编号"`
	ParentCode  string      `json:"parentCode"  orm:"parent_code"  description:"对照的原任务编号"`
	RequestKey  string      `json:"requestKey"  orm:"request_key"  description:"重算操作的幂等键"`
	CreatedBy   int64       `json:"createdBy"   orm:"created_by"   description:"创建人编号"`
	CreatedName string      `json:"createdName" orm:"created_name" description:"创建人快照"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	UpdatedBy   int64       `json:"updatedBy"   orm:"updated_by"   description:"最近更新人编号"`
	UpdatedName string      `json:"updatedName" orm:"updated_name" description:"最近更新人快照"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"最近更新时间"`
	IsDeleted   bool        `json:"isDeleted"   orm:"is_deleted"   description:"逻辑删除标记"`
	Version     int         `json:"version"     orm:"version"      description:"乐观锁版本号"`
}
