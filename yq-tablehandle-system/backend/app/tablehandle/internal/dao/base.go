// Package dao contains GoFrame generated table DAOs plus the shared helpers
// they embed. Table DAOs are produced by `make dao` from the template in
// hack/template/dao_index.tpl; this file is maintained by hand.
package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"multi-system/yq-tablehandle-system/backend/utility/filter"
)

// iDao is implemented by every GoFrame generated internal DAO.
type iDao interface {
	Ctx(ctx context.Context) *gdb.Model
}

// baseDao adds the common read helpers to every table DAO, for example:
//
//	var items []entity.DemoItem
//	err := dao.DemoItem.List(ctx, &items, &filter.Limiter{Limit: 20})
type baseDao struct {
	iDao
}

// active 返回只含未删除记录的 Model。逻辑删除对所有读取统一生效，
// 调用方不需要记得加 is_deleted 条件。
func (dao *baseDao) active(ctx context.Context) *gdb.Model {
	return dao.Ctx(ctx).Where("is_deleted", false)
}

// One scans at most one record into model.
func (dao *baseDao) One(ctx context.Context, model any, builders ...filter.QueryBuilder) error {
	return filter.Build(dao.active(ctx), builders...).Limit(1).Scan(model)
}

// List scans every matched record into model.
func (dao *baseDao) List(ctx context.Context, model any, builders ...filter.QueryBuilder) error {
	return filter.Build(dao.active(ctx), builders...).Scan(model)
}

// Page scans the requested page into model and returns the total number of
// matched records.
func (dao *baseDao) Page(ctx context.Context, model any, builders ...filter.QueryBuilder) (total int64, err error) {
	m := filter.Build(dao.active(ctx), builders...)
	count, err := m.Count()
	if err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, nil
	}
	if err = m.Scan(model); err != nil {
		return 0, err
	}
	return int64(count), nil
}

// UpdateWithVersion 是**唯一允许的更新入口**：条件里带 version，数据里自增。
// 返回受影响行数，0 表示版本冲突或记录不存在，调用方必须当冲突处理。
//
//	rows, err := dao.UpdateWithVersion(ctx, dao.DemoItem.Ctx(ctx).WherePri(id), version, g.Map{...})
func UpdateWithVersion(
	ctx context.Context,
	model *gdb.Model,
	version int,
	data g.Map,
) (int64, error) {
	if data == nil {
		data = g.Map{}
	}
	data["version"] = version + 1
	result, err := model.Ctx(ctx).
		Where("version", version).
		Data(data).
		Update()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
