// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AutoInputDao is the data access object for the table auto_input.
type AutoInputDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AutoInputColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AutoInputColumns defines and stores column names for the table auto_input.
type AutoInputColumns struct {
	Id          string // 数据库主键
	JobCode     string // 任务编号
	Seq         string // 零为元数据，其余为从一开始的来源记录顺序
	Payload     string // 来源冻结数据，零号记录含字段及覆盖摘要
	CreatedBy   string // 创建人编号
	CreatedName string // 创建人快照
	CreatedAt   string // 创建时间
	UpdatedBy   string // 最近更新人编号
	UpdatedName string // 最近更新人快照
	UpdatedAt   string // 最近更新时间
	IsDeleted   string // 逻辑删除标记
	Version     string // 乐观锁版本号
}

// autoInputColumns holds the columns for the table auto_input.
var autoInputColumns = AutoInputColumns{
	Id:          "id",
	JobCode:     "job_code",
	Seq:         "seq",
	Payload:     "payload",
	CreatedBy:   "created_by",
	CreatedName: "created_name",
	CreatedAt:   "created_at",
	UpdatedBy:   "updated_by",
	UpdatedName: "updated_name",
	UpdatedAt:   "updated_at",
	IsDeleted:   "is_deleted",
	Version:     "version",
}

// NewAutoInputDao creates and returns a new DAO object for table data access.
func NewAutoInputDao(handlers ...gdb.ModelHandler) *AutoInputDao {
	return &AutoInputDao{
		group:    "default",
		table:    "auto_input",
		columns:  autoInputColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AutoInputDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AutoInputDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AutoInputDao) Columns() AutoInputColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AutoInputDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AutoInputDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AutoInputDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
