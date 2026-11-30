// Command migrate is the independent entry point of the goose migration
// runner. It runs the same code as `template migrate`, but ships as its own
// binary so a migration job never pulls the API servers' image.
//
//	template-migrate -action=up
//	template-migrate -action=status
//	template-migrate -action=down-to -version=20240101000000
package main

import (
	"github.com/gogf/gf/v2/os/gctx"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/cmd"
	_ "multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic"
)

func main() {
	cmd.Migrate.Run(gctx.GetInitCtx())
}
