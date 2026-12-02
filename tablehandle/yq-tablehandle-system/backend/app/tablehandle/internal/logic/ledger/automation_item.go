package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
)

type AutomationItem struct {
	GroupKey     string
	Factory      string
	Dimensions   []string
	State        string
	ErrorMessage string
	Workbook     []byte
	Tags         []AutomationItemTag
}

type AutomationItemTag struct {
	Kind  string
	Value string
}

func (s Store) SaveAutomationItem(ctx context.Context, job AutomationJob, item AutomationItem, now time.Time) error {
	glog.Infof(ctx, "保存自动巡检工作簿结果")
	if item.GroupKey == "" || item.Factory == "" || len(item.Dimensions) == 0 || (len(item.Workbook) == 0) == (item.ErrorMessage == "") {
		return gerror.NewCode(gcode.CodeInvalidParameter, "工作簿结果不完整")
	}
	dimensions, err := json.Marshal(item.Dimensions)
	if err != nil {
		return err
	}
	state := consts.ReportItemReview
	if item.ErrorMessage != "" {
		state = consts.ReportItemFailed
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := guardAutomationRender(ctx, tx, job, now); err != nil {
		return err
	}
	saved, err := tx.ExecContext(ctx, `INSERT INTO auto_item(job_code,group_key,factory,dimensions,state,error_message,workbook)
		VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(job_code,group_key) DO UPDATE
		SET state=excluded.state,error_message=excluded.error_message,workbook=excluded.workbook,
			version=auto_item.version+1,updated_at=CURRENT_TIMESTAMP
		WHERE auto_item.state=$8 AND auto_item.is_deleted=false`,
		job.ID, item.GroupKey, item.Factory, string(dimensions), state, item.ErrorMessage, item.Workbook, consts.ReportItemFailed)
	if err != nil {
		return err
	}
	writes, err := saved.RowsAffected()
	if err != nil {
		return err
	}
	if writes > 0 {
		for _, tag := range item.Tags {
			if _, err := tx.ExecContext(ctx, `INSERT INTO auto_item_tag(job_code,group_key,kind,value)
				VALUES($1,$2,$3,$4) ON CONFLICT(job_code,group_key,kind,value) DO NOTHING`,
				job.ID, item.GroupKey, tag.Kind, tag.Value); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func guardAutomationRender(ctx context.Context, tx *sql.Tx, job AutomationJob, now time.Time) error {
	return requireScheduleChange(tx.ExecContext(ctx, `UPDATE auto_job SET updated_at=CURRENT_TIMESTAMP
		WHERE code=$1 AND fence=$2 AND state=$3 AND lease_until > $4 AND is_deleted=false`,
		job.ID, job.Fence, consts.ReportJobRunning, now.UTC()))
}

func (s Store) AutomationItem(ctx context.Context, jobID, groupKey string) (AutomationItem, error) {
	glog.Infof(ctx, "读取自动巡检工作簿结果")
	item := AutomationItem{GroupKey: groupKey}
	var dimensions []byte
	err := s.DB.QueryRowContext(ctx, `SELECT factory,dimensions,state,error_message,workbook
		FROM auto_item WHERE job_code=$1 AND group_key=$2 AND is_deleted=false`, jobID, groupKey).
		Scan(&item.Factory, &dimensions, &item.State, &item.ErrorMessage, &item.Workbook)
	if err == nil {
		err = json.Unmarshal(dimensions, &item.Dimensions)
	}
	return item, err
}

func (s Store) CompletedAutomationGroups(ctx context.Context, jobID string) (map[string]bool, error) {
	glog.Infof(ctx, "读取已经生成的巡检拆表组合")
	rows, err := s.DB.QueryContext(ctx, `SELECT group_key FROM auto_item
		WHERE job_code=$1 AND state<>$2 AND is_deleted=false`, jobID, consts.ReportItemFailed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := map[string]bool{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		groups[key] = true
	}
	return groups, rows.Err()
}

func (s Store) FinishAutomationRender(ctx context.Context, job AutomationJob, expected int, now time.Time) error {
	glog.Infof(ctx, "结束自动巡检渲染任务")
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := guardAutomationRender(ctx, tx, job, now); err != nil {
		return err
	}
	var count, failed int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(CASE WHEN state=$1 THEN 1 ELSE 0 END),0)
		FROM auto_item WHERE job_code=$2 AND is_deleted=false`, consts.ReportItemFailed, job.ID).Scan(&count, &failed)
	if err != nil {
		return err
	}
	if count != expected {
		return Conflict
	}
	state := consts.ReportJobDone
	if failed > 0 && failed == count {
		state = consts.ReportJobFailed
	} else if failed > 0 {
		state = consts.ReportJobPartial
	}
	_, err = tx.ExecContext(ctx, `UPDATE auto_job SET state=$1,lease_until=NULL,version=version+1,updated_at=CURRENT_TIMESTAMP
		WHERE code=$2`, state, job.ID)
	if err != nil {
		return err
	}
	return tx.Commit()
}
