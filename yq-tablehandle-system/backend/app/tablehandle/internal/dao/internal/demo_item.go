// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DemoItemDao is the data access object for the table demo_item.
type DemoItemDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DemoItemColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DemoItemColumns defines and stores column names for the table demo_item.
type DemoItemColumns struct {
	Id          string // 主键
	Name        string // 名称
	Remark      string // 备注
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	CreatedBy   string // 创建人 id
	CreatedName string // 创建人姓名快照
	UpdatedBy   string // 最近更新人 id
	UpdatedName string // 最近更新人姓名快照
	Version     string // 乐观锁版本号
	IsDeleted   string // 是否逻辑删除
	BizKey      string // 幂等键：业务方传入，唯一；空串表示不使用幂等
}

// demoItemColumns holds the columns for the table demo_item.
var demoItemColumns = DemoItemColumns{
	Id:          "id",
	Name:        "name",
	Remark:      "remark",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	CreatedBy:   "created_by",
	CreatedName: "created_name",
	UpdatedBy:   "updated_by",
	UpdatedName: "updated_name",
	Version:     "version",
	IsDeleted:   "is_deleted",
	BizKey:      "biz_key",
}

// NewDemoItemDao creates and returns a new DAO object for table data access.
func NewDemoItemDao(handlers ...gdb.ModelHandler) *DemoItemDao {
	return &DemoItemDao{
		group:    "default",
		table:    "demo_item",
		columns:  demoItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DemoItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DemoItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DemoItemDao) Columns() DemoItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DemoItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DemoItemDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *DemoItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
