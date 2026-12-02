// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ReportTemplate is the golang structure of table report_template for DAO operations like Where/Data.
type ReportTemplate struct {
	g.Meta      `orm:"table:report_template, do:true"`
	Id          any         // 数据库主键
	Code        any         // 台账编号及幂等键
	Name        any         // 显示名称
	Source      any         // 数据源名称
	CreatedBy   any         // 创建人标识，0 表示未知
	CreatedName any         // 创建人姓名快照
	CreatedAt   *gtime.Time // 创建时间，旧模板可能未知
	UpdatedBy   any         // 更新人标识
	UpdatedName any         // 更新人姓名快照
	UpdatedAt   *gtime.Time // 更新时间
	Version     any         // 当前记录版本
	IsDeleted   any         // 逻辑删除标记
	Filename    any         // 原始文件名
	Config      any         // 字段绑定、排版及规则配置
	Summary     any         // 筛选项与默认值摘要
	Original    []byte      // Excel 原件
	ImportedAt  *gtime.Time // 旧模板导入时间
	Importer    any         // 旧模板导入人
}
