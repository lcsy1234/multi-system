// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AutoItemTagDao is the data access object for the table auto_item_tag.
type AutoItemTagDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AutoItemTagColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AutoItemTagColumns defines and stores column names for the table auto_item_tag.
type AutoItemTagColumns struct {
	Id          string // 数据库主键
	JobCode     string // 自动任务编号
	GroupKey    string // 拆表维度摘要
	Kind        string // 产线、产品或筛选规则
	Value       string // 冻结检索值
	CreatedBy   string // 创建人编号
	CreatedName string // 创建人快照
	CreatedAt   string // 创建时间
	UpdatedBy   string // 最近更新人编号
	UpdatedName string // 最近更新人快照
	UpdatedAt   string // 最近更新时间
	IsDeleted   string // 逻辑删除标记
	Version     string // 乐观锁版本号
}

// autoItemTagColumns holds the columns for the table auto_item_tag.
var autoItemTagColumns = AutoItemTagColumns{
	Id:          "id",
	JobCode:     "job_code",
	GroupKey:    "group_key",
	Kind:        "kind",
	Value:       "value",
	CreatedBy:   "created_by",
	CreatedName: "created_name",
	CreatedAt:   "created_at",
	UpdatedBy:   "updated_by",
	UpdatedName: "updated_name",
	UpdatedAt:   "updated_at",
	IsDeleted:   "is_deleted",
	Version:     "version",
}

// NewAutoItemTagDao creates and returns a new DAO object for table data access.
func NewAutoItemTagDao(handlers ...gdb.ModelHandler) *AutoItemTagDao {
	return &AutoItemTagDao{
		group:    "default",
		table:    "auto_item_tag",
		columns:  autoItemTagColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AutoItemTagDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AutoItemTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AutoItemTagDao) Columns() AutoItemTagColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AutoItemTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AutoItemTagDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AutoItemTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
