// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AutoJobDao is the data access object for the table auto_job.
type AutoJobDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AutoJobColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AutoJobColumns defines and stores column names for the table auto_job.
type AutoJobColumns struct {
	Id          string // 数据库主键
	Code        string // 任务编号
	ReleaseCode string // 使用的发布版本编号
	ScheduledAt string // 决定取数窗口的计划时点
	StartAt     string // 取数起点，包含
	EndAt       string // 取数终点，不包含
	Generation  string // 初始任务为零，重算逐次递增
	State       string // PENDING 待执行，READING 读取中，READY 快照已冻结
	LeaseUntil  string // 读取租约截止，待执行时为空
	Fence       string // 任务领取凭证，单调递增
	CreatedBy   string // 创建人编号
	CreatedName string // 创建人快照
	CreatedAt   string // 创建时间
	UpdatedBy   string // 最近更新人编号
	UpdatedName string // 最近更新人快照
	UpdatedAt   string // 最近更新时间
	IsDeleted   string // 逻辑删除标记
	Version     string // 乐观锁版本号
}

// autoJobColumns holds the columns for the table auto_job.
var autoJobColumns = AutoJobColumns{
	Id:          "id",
	Code:        "code",
	ReleaseCode: "release_code",
	ScheduledAt: "scheduled_at",
	StartAt:     "start_at",
	EndAt:       "end_at",
	Generation:  "generation",
	State:       "state",
	LeaseUntil:  "lease_until",
	Fence:       "fence",
	CreatedBy:   "created_by",
	CreatedName: "created_name",
	CreatedAt:   "created_at",
	UpdatedBy:   "updated_by",
	UpdatedName: "updated_name",
	UpdatedAt:   "updated_at",
	IsDeleted:   "is_deleted",
	Version:     "version",
}

// NewAutoJobDao creates and returns a new DAO object for table data access.
func NewAutoJobDao(handlers ...gdb.ModelHandler) *AutoJobDao {
	return &AutoJobDao{
		group:    "default",
		table:    "auto_job",
		columns:  autoJobColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AutoJobDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AutoJobDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AutoJobDao) Columns() AutoJobColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AutoJobDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AutoJobDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AutoJobDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
