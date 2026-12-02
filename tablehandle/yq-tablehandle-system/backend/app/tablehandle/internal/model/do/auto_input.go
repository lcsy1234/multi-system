// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoInput is the golang structure of table auto_input for DAO operations like Where/Data.
type AutoInput struct {
	g.Meta      `orm:"table:auto_input, do:true"`
	Id          any         // 数据库主键
	JobCode     any         // 任务编号
	Seq         any         // 零为元数据，其余为从一开始的来源记录顺序
	Payload     any         // 来源冻结数据，零号记录含字段及覆盖摘要
	CreatedBy   any         // 创建人编号
	CreatedName any         // 创建人快照
	CreatedAt   *gtime.Time // 创建时间
	UpdatedBy   any         // 最近更新人编号
	UpdatedName any         // 最近更新人快照
	UpdatedAt   *gtime.Time // 最近更新时间
	IsDeleted   any         // 逻辑删除标记
	Version     any         // 乐观锁版本号
}
