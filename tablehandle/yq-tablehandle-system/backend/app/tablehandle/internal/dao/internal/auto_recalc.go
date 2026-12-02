// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AutoRecalcDao is the data access object for the table auto_recalc.
type AutoRecalcDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AutoRecalcColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AutoRecalcColumns defines and stores column names for the table auto_recalc.
type AutoRecalcColumns struct {
	Id          string // 数据库主键
	JobCode     string // 重算产生的子任务编号
	ParentCode  string // 对照的原任务编号
	RequestKey  string // 重算操作的幂等键
	CreatedBy   string // 创建人编号
	CreatedName string // 创建人快照
	CreatedAt   string // 创建时间
	UpdatedBy   string // 最近更新人编号
	UpdatedName string // 最近更新人快照
	UpdatedAt   string // 最近更新时间
	IsDeleted   string // 逻辑删除标记
	Version     string // 乐观锁版本号
}

// autoRecalcColumns holds the columns for the table auto_recalc.
var autoRecalcColumns = AutoRecalcColumns{
	Id:          "id",
	JobCode:     "job_code",
	ParentCode:  "parent_code",
	RequestKey:  "request_key",
	CreatedBy:   "created_by",
	CreatedName: "created_name",
	CreatedAt:   "created_at",
	UpdatedBy:   "updated_by",
	UpdatedName: "updated_name",
	UpdatedAt:   "updated_at",
	IsDeleted:   "is_deleted",
	Version:     "version",
}

// NewAutoRecalcDao creates and returns a new DAO object for table data access.
func NewAutoRecalcDao(handlers ...gdb.ModelHandler) *AutoRecalcDao {
	return &AutoRecalcDao{
		group:    "default",
		table:    "auto_recalc",
		columns:  autoRecalcColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AutoRecalcDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AutoRecalcDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AutoRecalcDao) Columns() AutoRecalcColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AutoRecalcDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AutoRecalcDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AutoRecalcDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
