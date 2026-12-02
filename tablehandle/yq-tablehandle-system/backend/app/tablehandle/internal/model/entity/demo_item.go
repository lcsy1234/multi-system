// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DemoItem is the golang structure for table demo_item.
type DemoItem struct {
	Id          int64       `json:"id"          orm:"id"           description:"主键"`
	Name        string      `json:"name"        orm:"name"         description:"名称"`
	Remark      string      `json:"remark"      orm:"remark"       description:"备注"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`
	CreatedBy   int64       `json:"createdBy"   orm:"created_by"   description:"创建人 id"`
	CreatedName string      `json:"createdName" orm:"created_name" description:"创建人姓名快照"`
	UpdatedBy   int64       `json:"updatedBy"   orm:"updated_by"   description:"最近更新人 id"`
	UpdatedName string      `json:"updatedName" orm:"updated_name" description:"最近更新人姓名快照"`
	Version     int         `json:"version"     orm:"version"      description:"乐观锁版本号"`
	IsDeleted   bool        `json:"isDeleted"   orm:"is_deleted"   description:"是否逻辑删除"`
	BizKey      string      `json:"bizKey"      orm:"biz_key"      description:"幂等键：业务方传入，唯一；空串表示不使用幂等"`
}
