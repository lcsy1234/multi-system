// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ReportRunDao is the data access object for the table report_run.
type ReportRunDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ReportRunColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ReportRunColumns defines and stores column names for the table report_run.
type ReportRunColumns struct {
	Id              string // 数据库主键
	Code            string // 台账编号及幂等键
	Name            string // 显示名称
	Source          string // 数据源名称
	CreatedBy       string // 创建人标识，0 表示未知
	CreatedName     string // 创建人姓名快照
	CreatedAt       string // 创建时间，旧模板可能未知
	UpdatedBy       string // 更新人标识
	UpdatedName     string // 更新人姓名快照
	UpdatedAt       string // 更新时间
	Version         string // 当前记录版本
	IsDeleted       string // 逻辑删除标记
	TemplateCode    string // 来源模板编号
	TemplateName    string // 来源模板名称快照
	TemplateVersion string // 取数时模板版本
	Filters         string // 本次取数条件
	TakeCount       string // 截取上限
	Filled          string // 实际填入记录数
	Workbook        string // 已保存的工作簿快照
}

// reportRunColumns holds the columns for the table report_run.
var reportRunColumns = ReportRunColumns{
	Id:              "id",
	Code:            "code",
	Name:            "name",
	Source:          "source",
	CreatedBy:       "created_by",
	CreatedName:     "created_name",
	CreatedAt:       "created_at",
	UpdatedBy:       "updated_by",
	UpdatedName:     "updated_name",
	UpdatedAt:       "updated_at",
	Version:         "version",
	IsDeleted:       "is_deleted",
	TemplateCode:    "template_code",
	TemplateName:    "template_name",
	TemplateVersion: "template_version",
	Filters:         "filters",
	TakeCount:       "take_count",
	Filled:          "filled",
	Workbook:        "workbook",
}

// NewReportRunDao creates and returns a new DAO object for table data access.
func NewReportRunDao(handlers ...gdb.ModelHandler) *ReportRunDao {
	return &ReportRunDao{
		group:    "default",
		table:    "report_run",
		columns:  reportRunColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ReportRunDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ReportRunDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ReportRunDao) Columns() ReportRunColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ReportRunDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ReportRunDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ReportRunDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
