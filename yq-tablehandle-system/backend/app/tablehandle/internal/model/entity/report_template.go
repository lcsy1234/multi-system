// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ReportTemplate is the golang structure for table report_template.
type ReportTemplate struct {
	Id          int64       `json:"id"          orm:"id"           description:"数据库主键"`
	Code        string      `json:"code"        orm:"code"         description:"台账编号及幂等键"`
	Name        string      `json:"name"        orm:"name"         description:"显示名称"`
	Source      string      `json:"source"      orm:"source"       description:"数据源名称"`
	CreatedBy   int64       `json:"createdBy"   orm:"created_by"   description:"创建人标识，0 表示未知"`
	CreatedName string      `json:"createdName" orm:"created_name" description:"创建人姓名快照"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间，旧模板可能未知"`
	UpdatedBy   int64       `json:"updatedBy"   orm:"updated_by"   description:"更新人标识"`
	UpdatedName string      `json:"updatedName" orm:"updated_name" description:"更新人姓名快照"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`
	Version     int         `json:"version"     orm:"version"      description:"当前记录版本"`
	IsDeleted   bool        `json:"isDeleted"   orm:"is_deleted"   description:"逻辑删除标记"`
	Filename    string      `json:"filename"    orm:"filename"     description:"原始文件名"`
	Config      string      `json:"config"      orm:"config"       description:"字段绑定、排版及规则配置"`
	Summary     string      `json:"summary"     orm:"summary"      description:"筛选项与默认值摘要"`
	Original    []byte      `json:"original"    orm:"original"     description:"Excel 原件"`
	ImportedAt  *gtime.Time `json:"importedAt"  orm:"imported_at"  description:"旧模板导入时间"`
	Importer    string      `json:"importer"    orm:"importer"     description:"旧模板导入人"`
}
