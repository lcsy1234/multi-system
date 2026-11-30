package task

import (
	"context"
	"github.com/hibiken/asynq"
)

// Asynq task types.
const (
	TaskFeishuNotify = "feishu:notify"
)

func Processors() (handlers map[string]func(context.Context, *asynq.Task) error) {
	handlers = make(map[string]func(context.Context, *asynq.Task) error)
	handlers[TaskFeishuNotify] = HandleNotify
	return
}
