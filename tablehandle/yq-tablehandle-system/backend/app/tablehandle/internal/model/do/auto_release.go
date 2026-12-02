// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoRelease is the golang structure of table auto_release for DAO operations like Where/Data.
type AutoRelease struct {
	g.Meta          `orm:"table:auto_release, do:true"`
	Id              any         // 数据库主键
	Code            any         // 不可变发布版本编号
	TemplateCode    any         // 模板编号
	TemplateVersion any         // 冻结的模板版本
	TemplateName    any         // 冻结的模板名称
	Source          any         // 冻结的来源标识
	Config          any         // 冻结的模板绑定与布局
	Rules           any         // 发布规则
	Original        []byte      // 冻结的原始工作簿
	WindowHours     any         // 取数窗口小时数
	CreatedBy       any         // 创建人编号
	CreatedName     any         // 创建人快照
	CreatedAt       *gtime.Time // 创建时间
	UpdatedBy       any         // 最近更新人编号
	UpdatedName     any         // 最近更新人快照
	UpdatedAt       *gtime.Time // 最近更新时间
	IsDeleted       any         // 逻辑删除标记
	Version         any         // 乐观锁版本号
}
