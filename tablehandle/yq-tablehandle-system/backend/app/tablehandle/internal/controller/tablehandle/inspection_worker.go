package tablehandle

import (
	"context"
	"database/sql"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

const inspectionWorkerInterval = 15 * time.Second

func StartInspectionAutomation(ctx context.Context, db *sql.DB) func() {
	glog.Infof(ctx, "启动自动巡检报表执行器")
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		source := openInspectionSource()
		if source.db != nil {
			defer source.db.Close()
		}
		store := ledger.Store{DB: db}
		ticker := time.NewTicker(inspectionWorkerInterval)
		defer ticker.Stop()
		for ctx.Err() == nil {
			if _, err := captureNextInspection(ctx, store, source, time.Now); err != nil && ctx.Err() == nil {
				glog.Warning(ctx, "自动巡检取数未完成")
			}
			if _, err := renderNextInspection(ctx, store, time.Now); err != nil && ctx.Err() == nil {
				glog.Warning(ctx, "自动巡检渲染未完成")
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}
