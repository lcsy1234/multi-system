package cmd

import (
	"context"
	"database/sql"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/controller/tablehandle"
	"multi-system/yq-tablehandle-system/backend/utility/worker"
	"os"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/controller/demo"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/manifest/migration"
	"multi-system/yq-tablehandle-system/backend/utility/connector/grpcx"
	"multi-system/yq-tablehandle-system/backend/utility/connector/httpx"
	"multi-system/yq-tablehandle-system/backend/utility/database"
	"multi-system/yq-tablehandle-system/backend/utility/infra"
	"multi-system/yq-tablehandle-system/backend/utility/middleware"
)

// Http serves the HTTP API and mounts the asynq monitoring UI.
var Http = gcmd.Command{
	Name:  "http",
	Usage: "http",
	Brief: "start the HTTP API server and the asynq monitor",
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		loadBusinessEnv()
		if os.Getenv("TABLEHANDLE_SEED_HTTP") != "1" {
			return localHTTP(ctx, parser)
		}
		manager, err := infra.Init(ctx)
		if err != nil {
			return gerror.Wrap(err, "初始化配置失败")
		}
		cfg := manager.Current()
		defer func() {
			if err := database.Close(ctx); err != nil {
				glog.Warningf(ctx, "关闭数据库失败: %v", err)
			}
		}()
		err = database.Up(ctx, manager, migration.FS)
		if err != nil {
			return gerror.Wrap(err, "数据库迁移失败")
		}

		// Registries are created eagerly so misconfiguration fails at startup
		// instead of on the first request.
		grpcRegistry := grpcx.NewRegistry(cfg.GRPC)
		defer func() {
			if err := grpcRegistry.Close(); err != nil {
				glog.Warningf(ctx, "关闭GRPC客户端失败: %v", err)
			}
		}()
		httpRegistry := httpx.NewRegistry(cfg.HTTP)
		_ = httpRegistry // injected into business controllers as projects grow
		// Producers are global named instances resolved lazily by handlers.
		// Close the ones created during this process lifetime on shutdown.
		defer closeProducers(ctx)

		s := g.Server("api")
		s.SetAddr(cfg.Server.Address)
		s.SetReadTimeout(cfg.Server.ReadTimeout)
		s.SetWriteTimeout(cfg.Server.WriteTimeout)
		s.Use(middleware.RequestID, middleware.HandlerResponse)

		s.BindHandler("GET:/healthz", func(r *ghttp.Request) {
			r.Response.WriteJson(g.Map{"status": "ok", "service": cfg.App.Name, "env": cfg.App.Env})
		})
		s.BindHandler("GET:/readyz", func(r *ghttp.Request) {
			checkCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			if err := database.Ping(checkCtx); err != nil {
				r.Response.WriteStatusExit(503, g.Map{"status": "not_ready", "dependency": "postgresql", "error": err.Error()})
				return
			}
			if err := database.PingRedis(checkCtx); err != nil {
				r.Response.WriteStatusExit(503, g.Map{"status": "not_ready", "dependency": "redis", "error": err.Error()})
				return
			}
			r.Response.WriteJson(g.Map{"status": "ready"})
		})

		dir, err := os.MkdirTemp("", "factory-reports-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		s.SetClientMaxBodySize(9 << 20)
		tablehandle.Bind(s, dir)
		archive, err := sql.Open("postgres", cfg.Database.Default.DSN())
		if err != nil {
			return err
		}
		defer archive.Close()
		tablehandle.BindLedger(s, archive)
		stopAutomation := tablehandle.StartInspectionAutomation(ctx, archive)
		defer stopAutomation()
		s.Group("/v1", func(group *ghttp.RouterGroup) {
			group.Bind(demo.New(manager))
		})
		// 配置异步队列监控看板
		worker.Client().ServeMonitor(ctx, s, &cfg.Infra)

		glog.Infof(ctx, "%s listening on %s", cfg.App.Name, cfg.Server.Address)
		s.Run()
		return nil
	},
}
