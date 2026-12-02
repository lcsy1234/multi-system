// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoSchedule is the golang structure for table auto_schedule.
type AutoSchedule struct {
	Id           int64       `json:"id"           orm:"id"            description:"数据库主键"`
	TemplateCode string      `json:"templateCode" orm:"template_code" description:"模板编号与计划业务键"`
	ReleaseCode  string      `json:"releaseCode"  orm:"release_code"  description:"当前发布版本编号"`
	Enabled      bool        `json:"enabled"      orm:"enabled"       description:"计划是否启用"`
	NextAt       *gtime.Time `json:"nextAt"       orm:"next_at"       description:"下一次计划执行时点"`
	CreatedBy    int64       `json:"createdBy"    orm:"created_by"    description:"创建人编号"`
	CreatedName  string      `json:"createdName"  orm:"created_name"  description:"创建人快照"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	UpdatedBy    int64       `json:"updatedBy"    orm:"updated_by"    description:"最近更新人编号"`
	UpdatedName  string      `json:"updatedName"  orm:"updated_name"  description:"最近更新人快照"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"最近更新时间"`
	IsDeleted    bool        `json:"isDeleted"    orm:"is_deleted"    description:"逻辑删除标记"`
	Version      int         `json:"version"      orm:"version"       description:"乐观锁版本号"`
}
