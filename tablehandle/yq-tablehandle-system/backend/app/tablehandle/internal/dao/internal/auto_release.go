// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AutoReleaseDao is the data access object for the table auto_release.
type AutoReleaseDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AutoReleaseColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AutoReleaseColumns defines and stores column names for the table auto_release.
type AutoReleaseColumns struct {
	Id              string // 数据库主键
	Code            string // 不可变发布版本编号
	TemplateCode    string // 模板编号
	TemplateVersion string // 冻结的模板版本
	TemplateName    string // 冻结的模板名称
	Source          string // 冻结的来源标识
	Config          string // 冻结的模板绑定与布局
	Rules           string // 发布规则
	Original        string // 冻结的原始工作簿
	WindowHours     string // 取数窗口小时数
	CreatedBy       string // 创建人编号
	CreatedName     string // 创建人快照
	CreatedAt       string // 创建时间
	UpdatedBy       string // 最近更新人编号
	UpdatedName     string // 最近更新人快照
	UpdatedAt       string // 最近更新时间
	IsDeleted       string // 逻辑删除标记
	Version         string // 乐观锁版本号
}

// autoReleaseColumns holds the columns for the table auto_release.
var autoReleaseColumns = AutoReleaseColumns{
	Id:              "id",
	Code:            "code",
	TemplateCode:    "template_code",
	TemplateVersion: "template_version",
	TemplateName:    "template_name",
	Source:          "source",
	Config:          "config",
	Rules:           "rules",
	Original:        "original",
	WindowHours:     "window_hours",
	CreatedBy:       "created_by",
	CreatedName:     "created_name",
	CreatedAt:       "created_at",
	UpdatedBy:       "updated_by",
	UpdatedName:     "updated_name",
	UpdatedAt:       "updated_at",
	IsDeleted:       "is_deleted",
	Version:         "version",
}

// NewAutoReleaseDao creates and returns a new DAO object for table data access.
func NewAutoReleaseDao(handlers ...gdb.ModelHandler) *AutoReleaseDao {
	return &AutoReleaseDao{
		group:    "default",
		table:    "auto_release",
		columns:  autoReleaseColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AutoReleaseDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AutoReleaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AutoReleaseDao) Columns() AutoReleaseColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AutoReleaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AutoReleaseDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AutoReleaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
