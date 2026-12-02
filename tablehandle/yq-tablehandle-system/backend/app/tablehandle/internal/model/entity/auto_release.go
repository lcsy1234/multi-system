// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoRelease is the golang structure for table auto_release.
type AutoRelease struct {
	Id              int64       `json:"id"              orm:"id"               description:"数据库主键"`
	Code            string      `json:"code"            orm:"code"             description:"不可变发布版本编号"`
	TemplateCode    string      `json:"templateCode"    orm:"template_code"    description:"模板编号"`
	TemplateVersion int         `json:"templateVersion" orm:"template_version" description:"冻结的模板版本"`
	TemplateName    string      `json:"templateName"    orm:"template_name"    description:"冻结的模板名称"`
	Source          string      `json:"source"          orm:"source"           description:"冻结的来源标识"`
	Config          string      `json:"config"          orm:"config"           description:"冻结的模板绑定与布局"`
	Rules           string      `json:"rules"           orm:"rules"            description:"发布规则"`
	Original        []byte      `json:"original"        orm:"original"         description:"冻结的原始工作簿"`
	WindowHours     int         `json:"windowHours"     orm:"window_hours"     description:"取数窗口小时数"`
	CreatedBy       int64       `json:"createdBy"       orm:"created_by"       description:"创建人编号"`
	CreatedName     string      `json:"createdName"     orm:"created_name"     description:"创建人快照"`
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       description:"创建时间"`
	UpdatedBy       int64       `json:"updatedBy"       orm:"updated_by"       description:"最近更新人编号"`
	UpdatedName     string      `json:"updatedName"     orm:"updated_name"     description:"最近更新人快照"`
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"       description:"最近更新时间"`
	IsDeleted       bool        `json:"isDeleted"       orm:"is_deleted"       description:"逻辑删除标记"`
	Version         int         `json:"version"         orm:"version"          description:"乐观锁版本号"`
}
