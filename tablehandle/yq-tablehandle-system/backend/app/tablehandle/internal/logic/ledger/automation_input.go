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

type FrozenAutomationInput struct {
	Groups  json.RawMessage     `json:"groups,omitempty"`
	Fields  []string            `json:"fields"`
	Records []map[string]string `json:"-"`
	Summary json.RawMessage     `json:"summary"`
}

func (s Store) FailAutomationCapture(ctx context.Context, job AutomationJob, now time.Time, reason ...string) error {
	glog.Infof(ctx, "记录自动巡检取数失败")
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = requireScheduleChange(tx.ExecContext(ctx, `UPDATE auto_job SET state=$1,lease_until=NULL,version=version+1,updated_at=CURRENT_TIMESTAMP
		WHERE code=$2 AND fence=$3 AND state=$4 AND lease_until > $5 AND is_deleted=false`,
		consts.ReportJobSourceFailed, job.ID, job.Fence, consts.ReportJobReading, now.UTC()))
	if err != nil {
		return err
	}
	if len(reason) > 0 {
		payload, err := json.Marshal(map[string]any{"summary": map[string]string{"error": reason[0]}})
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO auto_input(job_code,seq,payload) VALUES($1,0,$2) ON CONFLICT(job_code,seq) DO UPDATE SET payload=excluded.payload`, job.ID, string(payload))
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s Store) FreezeAutomationInput(ctx context.Context, job AutomationJob, input FrozenAutomationInput, now time.Time) error {
	glog.Infof(ctx, "冻结自动巡检报表来源")
	return s.FreezeClassifications(ctx, job, now, func(ClassificationResolver) (FrozenAutomationInput, error) { return input, nil })
}
func (s Store) FreezeClassifications(ctx context.Context, job AutomationJob, now time.Time, build func(ClassificationResolver) (FrozenAutomationInput, error)) error {
	glog.Infof(ctx, "冻结分类模板和批次快照")
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE auto_job SET state=$1,lease_until=NULL,version=version+1,updated_at=CURRENT_TIMESTAMP
		WHERE code=$2 AND fence=$3 AND state=$4 AND lease_until > $5 AND is_deleted=false`,
		consts.ReportJobReady, job.ID, job.Fence, consts.ReportJobReading, now.UTC())
	if err = requireScheduleChange(result, err); err != nil {
		return err
	}
	input, err := build(func(ctx context.Context, release AutomationRelease, classes []Classification) ([]map[string]string, int, error) {
		return resolveClassifications(ctx, tx, release, classes, false)
	})
	if err != nil {
		return err
	}
	if len(input.Fields) == 0 || !ValidObject(input.Summary) {
		return gerror.NewCode(gcode.CodeInvalidParameter, "来源快照缺少字段或覆盖摘要")
	}
	meta, err := json.Marshal(input)
	if err != nil {
		return err
	}
	write, err := tx.PrepareContext(ctx, `INSERT INTO auto_input(job_code,seq,payload) VALUES($1,$2,$3) ON CONFLICT(job_code,seq) DO UPDATE SET payload=excluded.payload`)
	if err != nil {
		return err
	}
	defer write.Close()
	if _, err := write.ExecContext(ctx, job.ID, 0, string(meta)); err != nil {
		return err
	}
	for index, record := range input.Records {
		payload, err := json.Marshal(record)
		if err != nil {
			return err
		}
		if _, err := write.ExecContext(ctx, job.ID, index+1, string(payload)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s Store) AutomationInput(ctx context.Context, jobID string) (FrozenAutomationInput, error) {
	glog.Infof(ctx, "读取自动巡检报表冻结来源")
	rows, err := s.DB.QueryContext(ctx, `SELECT seq,payload FROM auto_input WHERE job_code=$1 AND is_deleted=false ORDER BY seq`, jobID)
	if err != nil {
		return FrozenAutomationInput{}, err
	}
	defer rows.Close()
	var input FrozenAutomationInput
	var expected int64
	for rows.Next() {
		var sequence int64
		var payload []byte
		if err := rows.Scan(&sequence, &payload); err != nil {
			return FrozenAutomationInput{}, err
		}
		if sequence != expected {
			return FrozenAutomationInput{}, gerror.NewCode(gcode.CodeInternalError, "来源快照不完整")
		}
		expected++
		if sequence == 0 {
			if err := json.Unmarshal(payload, &input); err != nil {
				return FrozenAutomationInput{}, err
			}
			continue
		}
		var record map[string]string
		if err := json.Unmarshal(payload, &record); err != nil {
			return FrozenAutomationInput{}, err
		}
		input.Records = append(input.Records, record)
	}
	if err := rows.Err(); err != nil {
		return FrozenAutomationInput{}, err
	}
	if expected == 0 || len(input.Fields) == 0 {
		return FrozenAutomationInput{}, sql.ErrNoRows
	}
	return input, nil
}
