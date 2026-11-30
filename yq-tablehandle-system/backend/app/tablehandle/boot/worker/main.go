// Command worker is the independent entry point of the asynq/Kafka consumer.
// It runs the same code as `template worker`, but ships as its own binary and
// image so the worker role can be released without rebuilding the API servers.
package main

import (
	"github.com/gogf/gf/v2/os/gctx"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/cmd"
	_ "multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic"
)

func main() {
	cmd.Worker.Run(gctx.GetInitCtx())
}
