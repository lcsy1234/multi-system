package cmd

import (
	"multi-system/yq-tablehandle-system/backend/utility/kafka"
	"multi-system/yq-tablehandle-system/backend/utility/worker"
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/task"
	"multi-system/yq-tablehandle-system/backend/utility/database"
	"multi-system/yq-tablehandle-system/backend/utility/infra"
)

// Worker consumes asynq tasks. It does not expose an HTTP server.
var Worker = gcmd.Command{
	Name:  "worker",
	Usage: "worker",
	Brief: "start the asynq task consumer",
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		manager, err := infra.Init(ctx)
		if err != nil {
			return gerror.Wrap(err, "bootstrap failed")
		}
		defer func() {
			if err := database.Close(ctx); err != nil {
				glog.Warningf(ctx, "close database: %v", err)
			}
		}()
		defer closeProducers(ctx)

		cfg := manager.Current()
		worker.InitProducer(ctx)
		// Kafka consumption runs alongside asynq in the same worker process.
		// The two are independent: asynq failures never stop Kafka and the
		// consumer retries broker errors in the background.
		consumer := task.NewKafkaConsumer(cfg.Kafka)
		if consumer.Enabled() {
			consumer.Start(ctx)
			glog.Infof(ctx,
				"kafka consumer started, brokers=%v topic=%s group=%s",
				cfg.Kafka.Brokers, cfg.Kafka.Consumer.Topic, cfg.Kafka.Consumer.GroupId,
			)
		} else {
			glog.Info(ctx, "kafka consumer disabled by configuration")
		}
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := consumer.Shutdown(shutdownCtx); err != nil {
				glog.Warningf(ctx, "close kafka consumer: %v", err)
			}
		}()

		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			sig := <-stop
			glog.Infof(ctx, "received %s, shutting down asynq worker", sig)
			worker.Shutdown(ctx)
		}()

		glog.Infof(ctx, "asynq worker started")
		worker.StartConsumer(ctx, task.Processors())
		glog.Info(ctx, "asynq worker stopped")
		return nil
	},
}

func closeProducers(ctx context.Context) {
	if err := worker.CloseProducer(ctx); err != nil {
		glog.Warningf(ctx, "close asynq producers: %v", err)
	}
	if err := kafka.CloseProducers(); err != nil {
		glog.Warningf(ctx, "close kafka producers: %v", err)
	}
}
