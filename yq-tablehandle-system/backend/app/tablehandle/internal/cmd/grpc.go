package cmd

import (
	"context"

	"github.com/gogf/gf/contrib/rpc/grpcx/v2"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/glog"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	v1 "multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/controller/demo"
	appgrpcx "multi-system/yq-tablehandle-system/backend/utility/connector/grpcx"
	"multi-system/yq-tablehandle-system/backend/utility/database"
	"multi-system/yq-tablehandle-system/backend/utility/infra"
)

// Grpc serves the application's gRPC API. It is a separate process from the
// HTTP server so each role can be scaled, deployed or restarted independently.
var Grpc = gcmd.Command{
	Name:  "grpc",
	Usage: "grpc",
	Brief: "start the gRPC server",
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		manager, err := infra.Init(ctx)
		if err != nil {
			return gerror.Wrap(err, "bootstrap failed")
		}
		cfg := manager.Current()
		defer func() {
			if err := database.Close(ctx); err != nil {
				glog.Warningf(ctx, "close database: %v", err)
			}
		}()
		defer closeProducers(ctx)

		options, err := appgrpcx.ServerOptions(cfg.GRPC.Server)
		if err != nil {
			return gerror.Wrap(err, "build grpc server options failed")
		}

		serverConfig := grpcx.Server.NewConfig()
		serverConfig.Name = cfg.App.Name
		serverConfig.Address = cfg.GRPC.Server.Address
		serverConfig.Logger = glog.DefaultLogger()
		serverConfig.Options = options

		// grpcx.Server installs tracing, panic recovery, error conversion and
		// access/error logging; business registration only touches Server.
		server := grpcx.Server.New(serverConfig)

		// The standard health service is what grpc_health_probe and Kubernetes
		// gRPC probes call. It reports SERVING until the process stops.
		healthServer := health.NewServer()
		grpc_health_v1.RegisterHealthServer(server.Server, healthServer)
		healthServer.SetServingStatus(
			v1.DemoService_ServiceDesc.ServiceName,
			grpc_health_v1.HealthCheckResponse_SERVING,
		)

		// Register business services here as the project grows.
		demo.Register(server)

		if cfg.GRPC.Server.Reflection {
			reflection.Register(server.Server)
		}

		// Run listens, registers the service and blocks until SIGINT/SIGTERM.
		// grpcx shuts the server down gracefully and deregisters it.
		server.Run()
		return nil
	},
}
