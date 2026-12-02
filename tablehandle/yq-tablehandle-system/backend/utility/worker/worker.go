package worker

import (
	"multi-system/yq-tablehandle-system/backend/utility/config"
	"context"
	"fmt"
	"github.com/hibiken/asynq"
	"log"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

const (
	GroupDefault = "default"
	TraceIdKey   = "_traceId_"
	QueueDefault = "default"
)

func getConfig(ctx context.Context, group string) (cfg *config.Worker) {
	if err := g.Cfg().MustGet(ctx, fmt.Sprintf("worker.%s", group)).Scan(&cfg); err != nil {
		log.Fatalln("worker配置解析错误", err)
	}
	if cfg == nil || cfg.Redis.Address == "" {
		log.Fatalln("worker配置不完整，请检查")
	}
	return
}

func getVal(defaultVal string, vals ...string) string {
	val := defaultVal
	if len(vals) > 0 && vals[0] != "" {
		val = gconv.String(vals[0])
	}
	return val
}
func redisOpt(node config.RedisNode) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{
		Addr:     node.Address,
		Password: node.Password,
		DB:       node.DB,
	}
}
