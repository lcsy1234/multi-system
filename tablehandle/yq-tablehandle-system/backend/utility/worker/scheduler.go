package worker

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/hibiken/asynq"
	"time"
)

// InitScheduler 根据配置文件初始化调度器
func InitScheduler(ctx context.Context, groups ...string) (scheduler *asynq.Scheduler, err error) {
	group := getVal(GroupDefault, groups...)
	cfg := getConfig(ctx, group)
	if len(cfg.Cron) <= 0 {
		glog.Warning(ctx, "【Scheduler】未配置定时任务，忽略")
		return
	}
	scheduler = asynq.NewScheduler(
		redisOpt(cfg.Redis),
		&asynq.SchedulerOpts{Location: time.Local},
	)
	for _, job := range cfg.Cron {
		payload, _ := json.Marshal(job.Payload)
		task := asynq.NewTask(job.Type, payload,
			asynq.MaxRetry(cfg.MaxRetry),
			asynq.Retention(cfg.Retention),
			asynq.Timeout(cfg.TaskTimeout),
		)
		if _, err = scheduler.Register(job.Spec, task); err != nil {
			g.Log().Errorf(ctx, "【Scheduler】注册定时任务失败: %v", err)
		} else {
			g.Log().Infof(ctx, "【Scheduler】注册定时任务 %s (%s)", job.Type, job.Spec)
		}
	}
	go func() {
		if err = scheduler.Run(); err != nil {
			g.Log().Fatalf(ctx, "【Scheduler】启动失败: %v", err)
		}
	}()
	return
}
