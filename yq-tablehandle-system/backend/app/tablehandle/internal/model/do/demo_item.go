// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DemoItem is the golang structure of table demo_item for DAO operations like Where/Data.
type DemoItem struct {
	g.Meta      `orm:"table:demo_item, do:true"`
	Id          any         // 主键
	Name        any         // 名称
	Remark      any         // 备注
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	CreatedBy   any         // 创建人 id
	CreatedName any         // 创建人姓名快照
	UpdatedBy   any         // 最近更新人 id
	UpdatedName any         // 最近更新人姓名快照
	Version     any         // 乐观锁版本号
	IsDeleted   any         // 是否逻辑删除
	BizKey      any         // 幂等键：业务方传入，唯一；空串表示不使用幂等
}
