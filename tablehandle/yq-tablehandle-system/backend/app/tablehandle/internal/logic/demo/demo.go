// Package demo implements the demo service. Controllers depend on the
// interface generated into internal/service and never touch the DAO directly.
package demo

import (
	"multi-system/yq-tablehandle-system/backend/utility/worker"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/dao"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/task"
	"multi-system/yq-tablehandle-system/backend/utility/filter"
	"multi-system/yq-tablehandle-system/backend/utility/kafka"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"

	"github.com/lib/pq"
)

const (
	// DefaultListLimit applies when the caller passes no limit.
	DefaultListLimit = 20
	// MaxListLimit caps the number of rows a single list call may return.
	MaxListLimit = 100

	// 模板尚未接入身份体系；操作人字段显式写 0/空串，
	// 接入登录后替换为请求上下文中的账号与姓名。
	anonymousAccountID int64 = 0
)

type sDemo struct{}

// New returns the demo service implementation. It is registered with
// service.RegisterDemo from internal/logic/logic.go.
func New() *sDemo {
	return &sDemo{}
}

// ListItems 按 id 倒序返回演示数据，并按 in 过滤。
//
// limit <= 0 时使用 DefaultListLimit，超过 MaxListLimit 会被截断；
// in 的空字段会被忽略，零值 filter 表示不加额外条件。
func (s *sDemo) ListItems(ctx context.Context, in model.DemoItemFilter, limit int) (items []model.DemoItemOutput, err error) {
	glog.Infof(ctx, "logic demo: ListItems limit=%d", limit)
	if limit <= 0 {
		limit = DefaultListLimit
	}
	if limit > MaxListLimit {
		limit = MaxListLimit
	}

	// dao.DemoItem.List comes from dao.baseDao, which the custom DAO template
	// embeds in every generated table DAO. filter.By turns the filter-tagged
	// fields of in into WHERE conditions; empty fields are ignored.
	if err = dao.DemoItem.List(ctx, &items,
		filter.By(in),
		&filter.Order{OrderBy: dao.DemoItem.Columns().Id, Desc: true},
		&filter.Limiter{Limit: limit},
	); err != nil {
		return nil, fmt.Errorf("list demo items: %w", err)
	}
	return items, nil
}

// CreateItem 新增一条演示数据并返回 id。
//
// 传入 BizKey 时，重复提交会返回仍有效记录的 id，不会重复插入；名称重复返回
// consts.CodeDemoNameDuplicated，同键被已删除记录占用返回 consts.CodeDemoBizKeyOccupied。写入在事务内完成，提交后才投递 demo:echo；
// 投递失败只记日志，不回滚已提交数据。创建/更新时间和操作人字段都在代码里
// 显式写入（操作人暂为 0/空串）。
func (s *sDemo) CreateItem(ctx context.Context, in model.DemoItemCreateInput) (id int64, err error) {
	glog.Infof(ctx, "logic demo: CreateItem bizKey=%s", in.BizKey)
	if in.BizKey != "" {
		if existing, findErr := s.findByBizKey(ctx, in.BizKey); findErr != nil {
			return 0, findErr
		} else if existing > 0 {
			return existing, nil
		}
	}

	err = dao.DemoItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		duplicated, err := dao.DemoItem.Ctx(ctx).
			Where(dao.DemoItem.Columns().Name, in.Name).
			Where(dao.DemoItem.Columns().IsDeleted, false).
			Count()
		if err != nil {
			return err
		}
		if duplicated > 0 {
			return gerror.NewCodef(consts.CodeDemoNameDuplicated, "名称 %q 已存在", in.Name)
		}

		now := time.Now()
		data := g.Map{
			dao.DemoItem.Columns().Name:        in.Name,
			dao.DemoItem.Columns().Remark:      in.Remark,
			dao.DemoItem.Columns().BizKey:      in.BizKey,
			dao.DemoItem.Columns().CreatedAt:   now,
			dao.DemoItem.Columns().UpdatedAt:   now,
			dao.DemoItem.Columns().CreatedBy:   anonymousAccountID,
			dao.DemoItem.Columns().CreatedName: "",
			dao.DemoItem.Columns().UpdatedBy:   anonymousAccountID,
			dao.DemoItem.Columns().UpdatedName: "",
		}
		id, err = dao.DemoItem.Ctx(ctx).Data(data).InsertAndGetId()
		return err
	})
	if err != nil {
		// 并发下预检查可能漏掉，唯一索引兜底：命中就返回已存在的那条。
		// 若命中且查不到有效记录，说明该键被软删记录占用，不能把已删除 id 返回给调用方。
		if in.BizKey != "" && isUniqueViolation(err) {
			existing, findErr := s.findByBizKey(ctx, in.BizKey)
			if findErr != nil {
				return 0, findErr
			}
			if existing == 0 {
				return 0, gerror.NewCodef(consts.CodeDemoBizKeyOccupied,
					"幂等键 %q 已被已删除的记录占用，请使用新键", in.BizKey)
			}
			return existing, nil
		}
		// 业务码的文案是写给调用方的，不能再包一层前缀。
		if code := gerror.Code(err).Code(); code >= 100000 && code <= 999999 {
			return 0, err
		}
		return 0, fmt.Errorf("create demo item: %w", err)
	}

	return id, nil
}

// UpdateItem 用乐观锁更新名称与备注。
//
// in.Version 必须与库中版本一致；版本过期返回 consts.CodeDemoVersionConflict，
// 记录不存在或已软删返回 consts.CodeDemoItemUnavailable，而不是覆盖别人的并发修改。
func (s *sDemo) UpdateItem(ctx context.Context, in model.DemoItemUpdateInput) error {
	glog.Infof(ctx, "logic demo: UpdateItem id=%d", in.Id)
	data := g.Map{
		dao.DemoItem.Columns().Name:        in.Name,
		dao.DemoItem.Columns().Remark:      in.Remark,
		dao.DemoItem.Columns().UpdatedAt:   time.Now(),
		dao.DemoItem.Columns().UpdatedBy:   anonymousAccountID,
		dao.DemoItem.Columns().UpdatedName: "",
	}
	rows, err := dao.UpdateWithVersion(ctx,
		dao.DemoItem.Ctx(ctx).WherePri(in.Id).Where(dao.DemoItem.Columns().IsDeleted, false),
		in.Version, data)
	if err != nil {
		return fmt.Errorf("update demo item: %w", err)
	}
	if rows == 0 {
		// 0 行有三种原因：不存在、已删除、版本过期。先查一次状态，给出可区分的错误。
		row, findErr := dao.DemoItem.Ctx(ctx).
			WherePri(in.Id).
			Fields(dao.DemoItem.Columns().IsDeleted, dao.DemoItem.Columns().Version).
			One()
		if findErr != nil {
			return fmt.Errorf("load demo item before update: %w", findErr)
		}
		if row.IsEmpty() || row[dao.DemoItem.Columns().IsDeleted].Bool() {
			return gerror.NewCodef(consts.CodeDemoItemUnavailable, "记录 %d 不存在或已删除", in.Id)
		}
		return gerror.NewCodef(consts.CodeDemoVersionConflict, "记录 %d 已被修改，请刷新后重试", in.Id)
	}
	return nil
}

// findByBizKey 按幂等键查仍然有效的记录；没有命中返回 0。
// 软删记录仍占用唯一索引，但不会再被幂等回查到。
func (s *sDemo) findByBizKey(ctx context.Context, key string) (int64, error) {
	one, err := dao.DemoItem.Ctx(ctx).
		Where(dao.DemoItem.Columns().BizKey, key).
		Where(dao.DemoItem.Columns().IsDeleted, false).
		Fields(dao.DemoItem.Columns().Id).
		One()
	if err != nil {
		return 0, fmt.Errorf("find demo item by biz key: %w", err)
	}
	if one.IsEmpty() {
		return 0, nil
	}
	return one[dao.DemoItem.Columns().Id].Int64(), nil
}

// isUniqueViolation 判断 PostgreSQL 唯一约束冲突（SQLSTATE 23505）。
func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}

// Notify 将飞书通知入队，默认队列为 consts.QueueDefault。
//
// 控制器只做参数转交；队列选择、requestId 注入与任务构造都收在 service 内。
func (s *sDemo) Notify(ctx context.Context, in model.DemoNotifyInput) (out model.DemoNotifyOutput, err error) {
	glog.Infof(ctx, "logic demo: Notify queue=%s", in.Queue)
	queue := in.Queue
	if queue == "" {
		queue = consts.QueueDefault
	}
	taskObject := task.FeishuNotifyPayload{
		Bot:       in.Bot,
		Title:     in.Title,
		Content:   in.Text,
		RequestId: requestid.From(ctx),
	}
	if err != nil {
		return out, err
	}
	producer := worker.Client()
	info, err := producer.EnqueueTask(ctx, queue, taskObject)
	if err != nil {
		return out, fmt.Errorf("enqueue feishu notification: %w", err)
	}
	return model.DemoNotifyOutput{TaskId: info.ID, Queue: info.Queue}, nil
}

// PublishEvent 发布一条 Kafka 事件；key 为空时回退到 requestId。
func (s *sDemo) PublishEvent(ctx context.Context, in model.DemoPublishInput) (out model.DemoPublishOutput, err error) {
	glog.Infof(ctx, "logic demo: PublishEvent key=%s", in.Key)
	producer, err := kafka.Producer()
	if err != nil {
		return out, err
	}
	requestId := requestid.From(ctx)
	key := in.Key
	if key == "" {
		key = requestId
	}
	event := task.KafkaEvent{
		Message:     in.Message,
		RequestId:   requestId,
		PublishedAt: time.Now().UTC(),
	}
	if err := producer.PublishJSON(ctx, key, event, map[string]string{
		task.HeaderRequestID: requestId,
	}); err != nil {
		return out, fmt.Errorf("publish kafka event: %w", err)
	}
	return model.DemoPublishOutput{Topic: producer.Topic(), Key: key, RequestId: requestId}, nil
}
