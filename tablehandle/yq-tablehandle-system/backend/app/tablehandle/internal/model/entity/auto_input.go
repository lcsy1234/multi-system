// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoInput is the golang structure for table auto_input.
type AutoInput struct {
	Id          int64       `json:"id"          orm:"id"           description:"数据库主键"`
	JobCode     string      `json:"jobCode"     orm:"job_code"     description:"任务编号"`
	Seq         int64       `json:"seq"         orm:"seq"          description:"零为元数据，其余为从一开始的来源记录顺序"`
	Payload     string      `json:"payload"     orm:"payload"      description:"来源冻结数据，零号记录含字段及覆盖摘要"`
	CreatedBy   int64       `json:"createdBy"   orm:"created_by"   description:"创建人编号"`
	CreatedName string      `json:"createdName" orm:"created_name" description:"创建人快照"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	UpdatedBy   int64       `json:"updatedBy"   orm:"updated_by"   description:"最近更新人编号"`
	UpdatedName string      `json:"updatedName" orm:"updated_name" description:"最近更新人快照"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"最近更新时间"`
	IsDeleted   bool        `json:"isDeleted"   orm:"is_deleted"   description:"逻辑删除标记"`
	Version     int         `json:"version"     orm:"version"      description:"乐观锁版本号"`
}
