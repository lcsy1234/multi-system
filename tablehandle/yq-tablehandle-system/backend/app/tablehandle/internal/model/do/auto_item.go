// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AutoItem is the golang structure of table auto_item for DAO operations like Where/Data.
type AutoItem struct {
	g.Meta       `orm:"table:auto_item, do:true"`
	Id           any         // 数据库主键
	JobCode      any         // 自动任务编号
	GroupKey     any         // 拆表维度摘要
	Factory      any         // 所属工厂编码
	Dimensions   any         // 按拆表顺序记录的值
	State        any         // PENDING_REVIEW 待核对，FAILED 生成失败
	ErrorMessage any         // 可供配置人员排查的失败提示
	Workbook     []byte      // 成功时保存基准 XLSX
	CreatedBy    any         // 创建人编号
	CreatedName  any         // 创建人快照
	CreatedAt    *gtime.Time // 创建时间
	UpdatedBy    any         // 最近更新人编号
	UpdatedName  any         // 最近更新人快照
	UpdatedAt    *gtime.Time // 最近更新时间
	IsDeleted    any         // 逻辑删除标记
	Version      any         // 乐观锁版本号
}
