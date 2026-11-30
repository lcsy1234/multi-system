// Command grpc is the independent entry point of the gRPC API. It runs the
// same code as `template grpc`, but ships as its own binary and image so the
// gRPC role can be released without rebuilding the HTTP server or the worker.
package main

import (
	"github.com/gogf/gf/v2/os/gctx"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/cmd"
	_ "multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic"
)

func main() {
	cmd.Grpc.Run(gctx.GetInitCtx())
}
