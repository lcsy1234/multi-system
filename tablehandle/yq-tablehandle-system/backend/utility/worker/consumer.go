package worker

import (
	"multi-system/yq-tablehandle-system/backend/utility/config"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/hibiken/asynq"
	"time"
)

var consumers []*Consumer

type Consumer struct {
	*asynq.Server
	mux *asynq.ServeMux
}

func StartConsumer(ctx context.Context, handlers map[string]func(context.Context, *asynq.Task) error, groups ...string) {
	cfg := getConfig(ctx, getVal(GroupDefault, groups...))
	for _, s := range cfg.Servers {
		srv := NewConsumer(cfg.Redis, s.Queues, s.Concurrency)
		for pattern, handler := range handlers {
			srv.RegisterHandler(pattern, handler)
		}
		consumers = append(consumers, srv)
		go func() {
			err := srv.Start()
			if err != nil {
				glog.Info(ctx, "start consumer error:", s.Queues, err)
			}
		}()
	}
	select {}
}
func Shutdown(ctx context.Context) {
	for _, s := range consumers {
		s.Stop()
	}
	glog.Info(ctx, "消费队列关闭")
}
func NewConsumer(redis config.RedisNode, queues map[string]int, concurrency int) *Consumer {
	// 创建服务器
	redisCfg := redisOpt(redis)
	srv := asynq.NewServer(
		redisCfg,
		asynq.Config{
			// 配置并发数
			Concurrency: concurrency,
			// 指定队列及其优先级
			Queues: queues,
		},
	)

	return &Consumer{srv, asynq.NewServeMux()}
}

func (c *Consumer) RegisterHandler(pattern string, handler func(context.Context, *asynq.Task) error) {
	c.mux.HandleFunc(pattern, handler)
}

func (c *Consumer) Start() error {
	// 中间件
	c.mux.Use(middlewareLogger)

	// 运行
	return c.Run(c.mux)
}

func (c *Consumer) Stop() {
	c.Server.Stop()
	c.Shutdown()
}

func middlewareLogger(next asynq.Handler) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
		var body g.Map
		taskType := task.Type()
		payload := string(task.Payload())
		err := json.Unmarshal(task.Payload(), &body)
		if err != nil {
			glog.Error(ctx, "解析消息失败", taskType, payload)
			return err
		}
		traceId := newTraceID()
		if val, has := body[TraceIdKey]; has {
			ct := val.(string)
			if ct != "" {
				traceId = ct
			}
		}
		ctx, err = gtrace.WithTraceID(ctx, traceId)
		if err != nil {
			glog.Error(ctx, "注入traceId失败", taskType, payload)
			return err
		}
		glog.Info(ctx, "开始处理任务", taskType, payload)
		start := time.Now()
		err = next.ProcessTask(ctx, task)
		duration := time.Since(start)
		if err != nil {
			glog.Errorf(ctx, "%s, 任务执行失败, 耗时: %v,  错误: %v", taskType, duration, err)
		} else {
			glog.Infof(ctx, "%s, 任务执行成功, 耗时: %v", taskType, duration)
		}
		return err
	})
}
func newTraceID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b) // 32 位小写 hex 字符串
}
