package cmd

import (
	"context"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/joho/godotenv"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/controller/tablehandle"
)

func loadBusinessEnv() {
	for _, path := range []string{"../.env", "../../../.env"} {
		if godotenv.Load(path) == nil {
			break
		}
	}
}

func localHTTP(ctx context.Context, parser *gcmd.Parser) error {
	dir, err := os.MkdirTemp("", "factory-reports-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	server := g.Server("tablehandle")
	address := os.Getenv("TABLEHANDLE_HTTP_ADDR")
	if address == "" {
		address = "127.0.0.1:8191"
	}
	server.SetAddr(address)
	server.SetClientMaxBodySize(9 << 20)
	tablehandle.Bind(server, dir)
	archive, err := ledger.OpenLocal(os.Getenv("TABLEHANDLE_LEDGER_DB"))
	if err != nil {
		return err
	}
	defer archive.Close()
	tablehandle.BindLedger(server, archive)
	stopAutomation := tablehandle.StartInspectionAutomation(ctx, archive)
	defer stopAutomation()
	server.Run()
	return nil
}
