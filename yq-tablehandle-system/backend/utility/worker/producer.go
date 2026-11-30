package worker

import (
	"multi-system/yq-tablehandle-system/backend/utility/config"
	"context"
	"encoding/json"
	"time"

	"codeup.aliyun.com/yuanqisenlin/asynqmon"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/hibiken/asynq"
)

type Producer struct {
	*asynq.Client
	cfg *config.Worker
}

var Producers = make(map[string]*Producer)

func InitProducer(ctx context.Context, groups ...string) {
	group := getVal(GroupDefault, groups...)
	Producers[group] = NewProducer(ctx, group)
}

func CloseProducer(ctx context.Context) (err error) {
	for group, producer := range Producers {
		err = producer.Close()
		if err != nil {
			glog.Info(ctx, "stop producer error:", group)
		}
	}
	return
}

func Client(groups ...string) *Producer {
	group := getVal(GroupDefault, groups...)
	return Producers[group]
}

func NewProducer(ctx context.Context, group string) *Producer {
	cfg := getConfig(ctx, group)
	return &Producer{asynq.NewClient(redisOpt(cfg.Redis)), cfg}
}

// ServeMonitor 挂在 Goframe http服务器下的监控
func (p *Producer) ServeMonitor(ctx context.Context, s *ghttp.Server, infra *config.Infra) {
	monitor := p.cfg.Monitor
	if monitor.Path == "" {
		return
	}

	var authOptions *asynqmon.AuthOptions
	if monitor.AuthEnabled {
		env := g.Cfg().MustGet(ctx, "env", "test").String()
		if env == "dev" {
			env = "test"
		}
		authOptions = &asynqmon.AuthOptions{
			Gateway:     infra.Gateway,
			AppKey:      infra.AppKey,
			Secret:      infra.Secret,
			AppCode:     infra.AppCode,
			ServiceCode: infra.ServiceCode,
			Env:         env,
		}
	}

	mon := asynqmon.New(asynqmon.Options{
		RootPath:     "/" + monitor.Path, // 通过浏览器访问的根路径
		RedisConnOpt: redisOpt(p.cfg.Redis),
		Auth:         authOptions,
	})

	s.Group(monitor.Path, func(group *ghttp.RouterGroup) {
		group.ALL("/*any", func(r *ghttp.Request) {
			mon.ServeHTTP(r.Response.Writer, r.Request)
			r.ExitAll()
		})
	})

	glog.Info(ctx, "开启任务队列监控")
}

// EnqueueTask 发送立即执行的任务
func (p *Producer) EnqueueTask(ctx context.Context, typename string, message any, queues ...string) (taskInfo *asynq.TaskInfo, err error) {
	queue := getVal(QueueDefault, queues...)

	body := gconv.Map(message)
	body[TraceIdKey] = gctx.CtxId(ctx)

	var payload []byte
	if payload, err = json.Marshal(body); err != nil {
		glog.Error(ctx, "序列化消息失败", queue, typename, err)
		return
	}

	task := asynq.NewTask(typename, payload)

	taskInfo, err = p.Enqueue(
		task,
		asynq.Queue(queue),
		asynq.MaxRetry(p.cfg.MaxRetry),
		asynq.Retention(p.cfg.Retention),
		asynq.Timeout(p.cfg.TaskTimeout))
	if err != nil {
		glog.Error(ctx, "发送任务失败", queue, typename, err)
		return
	}
	glog.Info(ctx, "发送任务成功", taskInfo.ID, queue, typename, message)
	return
}

// EnqueueTaskDelay 发送延迟执行的任务
func (p *Producer) EnqueueTaskDelay(ctx context.Context, typename string, message any, duration time.Duration, queues ...string) (err error) {
	queue := getVal(QueueDefault, queues...)

	body := gconv.Map(message)
	body[TraceIdKey] = gctx.CtxId(ctx)

	var payload []byte
	if payload, err = json.Marshal(body); err != nil {
		glog.Error(ctx, "序列化延迟消息失败", queue, typename, err)
		return
	}

	task := asynq.NewTask(typename, payload)
	var taskInfo *asynq.TaskInfo
	taskInfo, err = p.Enqueue(
		task,
		asynq.Queue(queue),
		asynq.MaxRetry(p.cfg.MaxRetry),
		asynq.Retention(p.cfg.Retention),
		asynq.Timeout(p.cfg.TaskTimeout),
		asynq.ProcessIn(duration),
	)
	if err != nil {
		glog.Error(ctx, "发送延迟任务失败", queue, typename, err)
		return
	}
	glog.Info(ctx, "发送延迟任务成功", taskInfo.ID, queue, typename, message)
	return
}
