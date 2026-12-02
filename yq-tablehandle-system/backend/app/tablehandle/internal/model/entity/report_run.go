// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ReportRun is the golang structure for table report_run.
type ReportRun struct {
	Id              int64       `json:"id"              orm:"id"               description:"数据库主键"`
	Code            string      `json:"code"            orm:"code"             description:"台账编号及幂等键"`
	Name            string      `json:"name"            orm:"name"             description:"显示名称"`
	Source          string      `json:"source"          orm:"source"           description:"数据源名称"`
	CreatedBy       int64       `json:"createdBy"       orm:"created_by"       description:"创建人标识，0 表示未知"`
	CreatedName     string      `json:"createdName"     orm:"created_name"     description:"创建人姓名快照"`
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       description:"创建时间，旧模板可能未知"`
	UpdatedBy       int64       `json:"updatedBy"       orm:"updated_by"       description:"更新人标识"`
	UpdatedName     string      `json:"updatedName"     orm:"updated_name"     description:"更新人姓名快照"`
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"       description:"更新时间"`
	Version         int         `json:"version"         orm:"version"          description:"当前记录版本"`
	IsDeleted       bool        `json:"isDeleted"       orm:"is_deleted"       description:"逻辑删除标记"`
	TemplateCode    string      `json:"templateCode"    orm:"template_code"    description:"来源模板编号"`
	TemplateName    string      `json:"templateName"    orm:"template_name"    description:"来源模板名称快照"`
	TemplateVersion int         `json:"templateVersion" orm:"template_version" description:"取数时模板版本"`
	Filters         string      `json:"filters"         orm:"filters"          description:"本次取数条件"`
	TakeCount       int         `json:"takeCount"       orm:"take_count"       description:"截取上限"`
	Filled          int         `json:"filled"          orm:"filled"           description:"实际填入记录数"`
	Workbook        string      `json:"workbook"        orm:"workbook"         description:"已保存的工作簿快照"`
}
