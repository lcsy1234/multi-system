// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AutoReviewDao is the data access object for the table auto_review.
type AutoReviewDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AutoReviewColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AutoReviewColumns defines and stores column names for the table auto_review.
type AutoReviewColumns struct {
	Id            string // 数据库主键
	JobCode       string // 自动任务编号
	GroupKey      string // 拆表组合编号
	Revision      string // 核对及人工订正版本，从一开始
	State         string // PENDING_REVIEW 待核对，CONFIRMED 已确认
	Workbook      string // 当前版本的真实 XLSX
	Reason        string // 该版本的人工订正说明
	ConfirmedName string // 确认人名称快照
	ConfirmedAt   string // 确认时间，待核对时为空
	CreatedBy     string // 创建人编号
	CreatedName   string // 创建人快照
	CreatedAt     string // 创建时间
	UpdatedBy     string // 最近更新人编号
	UpdatedName   string // 最近更新人快照
	UpdatedAt     string // 最近更新时间
	IsDeleted     string // 逻辑删除标记
	Version       string // 版本内乐观锁
}

// autoReviewColumns holds the columns for the table auto_review.
var autoReviewColumns = AutoReviewColumns{
	Id:            "id",
	JobCode:       "job_code",
	GroupKey:      "group_key",
	Revision:      "revision",
	State:         "state",
	Workbook:      "workbook",
	Reason:        "reason",
	ConfirmedName: "confirmed_name",
	ConfirmedAt:   "confirmed_at",
	CreatedBy:     "created_by",
	CreatedName:   "created_name",
	CreatedAt:     "created_at",
	UpdatedBy:     "updated_by",
	UpdatedName:   "updated_name",
	UpdatedAt:     "updated_at",
	IsDeleted:     "is_deleted",
	Version:       "version",
}

// NewAutoReviewDao creates and returns a new DAO object for table data access.
func NewAutoReviewDao(handlers ...gdb.ModelHandler) *AutoReviewDao {
	return &AutoReviewDao{
		group:    "default",
		table:    "auto_review",
		columns:  autoReviewColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AutoReviewDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AutoReviewDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AutoReviewDao) Columns() AutoReviewColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AutoReviewDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AutoReviewDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AutoReviewDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
