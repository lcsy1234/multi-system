package cmd

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcmd"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/manifest/migration"
	"multi-system/yq-tablehandle-system/backend/utility/database"
	"multi-system/yq-tablehandle-system/backend/utility/infra"
)

// Migrate runs goose migrations with embedded SQL files.
//
//	template migrate -action=up
//	template migrate -action=status
//	template migrate -action=down-to -version=20240101000000
//	template migrate -action=create -name=add_order_index
var Migrate = gcmd.Command{
	Name:  "migrate",
	Usage: "migrate [-action=up|up-one|down|down-to|status|version|create] [-version=N] [-name=NAME] [-dir=DIR]",
	Brief: "run goose database migrations",
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		manager, err := infra.Init(ctx)
		if err != nil {
			return gerror.Wrap(err, "bootstrap failed")
		}

		return database.Migrate(
			ctx,
			manager.Current().Database.Default,
			migration.FS,
			parser.GetOpt("action", database.MigrationUp).String(),
			parser.GetOpt("version", 0).Int64(),
			parser.GetOpt("name").String(),
			parser.GetOpt("dir", "./manifest/migration").String(),
		)
	},
}
