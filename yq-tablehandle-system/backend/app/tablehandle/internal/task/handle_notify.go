package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/hibiken/asynq"

	"multi-system/yq-tablehandle-system/backend/utility/feishu"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

// FeishuNotifyPayload is the body of a feishu:notify task.
type FeishuNotifyPayload struct {
	Bot       string `json:"bot"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	RequestId string `json:"requestId"`
}

// NewFeishuNotifyHandler sends a text or card message through a custom bot.
// An unconfigured webhook is not retried: retrying cannot fix missing config
// and would only fill the queue with doomed tasks.
func HandleNotify(ctx context.Context, task *asynq.Task) error {
	glog.Infof(ctx, "task: FeishuNotify")
	var payload FeishuNotifyPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("decode feishu notify payload: %w", err)
	}
	ctx = requestid.With(ctx, payload.RequestId)

	var err error
	if payload.Title != "" {
		err = feishu.SendCard(ctx, payload.Bot, payload.Title, payload.Content)
	} else {
		err = feishu.SendText(ctx, payload.Bot, payload.Content)
	}
	if errors.Is(err, feishu.ErrNotConfigured) || errors.Is(err, feishu.ErrUnknownBot) {
		glog.Warningf(ctx, "skip feishu notification: %v", err)
		return nil
	}
	return err
}
