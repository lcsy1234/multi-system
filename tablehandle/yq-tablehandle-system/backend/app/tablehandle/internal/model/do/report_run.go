// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ReportRun is the golang structure of table report_run for DAO operations like Where/Data.
type ReportRun struct {
	g.Meta          `orm:"table:report_run, do:true"`
	Id              any         // 数据库主键
	Code            any         // 台账编号及幂等键
	Name            any         // 显示名称
	Source          any         // 数据源名称
	CreatedBy       any         // 创建人标识，0 表示未知
	CreatedName     any         // 创建人姓名快照
	CreatedAt       *gtime.Time // 创建时间，旧模板可能未知
	UpdatedBy       any         // 更新人标识
	UpdatedName     any         // 更新人姓名快照
	UpdatedAt       *gtime.Time // 更新时间
	Version         any         // 当前记录版本
	IsDeleted       any         // 逻辑删除标记
	TemplateCode    any         // 来源模板编号
	TemplateName    any         // 来源模板名称快照
	TemplateVersion any         // 取数时模板版本
	Filters         any         // 本次取数条件
	TakeCount       any         // 截取上限
	Filled          any         // 实际填入记录数
	Workbook        any         // 已保存的工作簿快照
}
