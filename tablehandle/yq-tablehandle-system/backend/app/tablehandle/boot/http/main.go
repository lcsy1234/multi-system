// Command http is the independent entry point of the HTTP API. It runs the
// same code as `template http`, but ships as its own binary and image so the
// HTTP role can be released without rebuilding the gRPC server or the worker.
package main

import (
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/cmd"
	_ "multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic"
	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	ctx := gctx.GetInitCtx()
	cmd.Http.Run(ctx)
}
