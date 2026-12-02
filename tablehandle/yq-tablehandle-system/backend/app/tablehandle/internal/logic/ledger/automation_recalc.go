package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/google/uuid"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
)

const jobColumns = `j.code,j.release_code,COALESCE(c.parent_code,''),j.generation,j.scheduled_at,j.start_at,j.end_at,j.state,j.fence`
const jobFrom = ` FROM auto_job j LEFT JOIN auto_recalc c ON c.job_code=j.code AND c.is_deleted=false`

func scanAutomationJob(row scanner) (AutomationJob, error) {
	var job AutomationJob
	err := row.Scan(&job.ID, &job.ReleaseID, &job.ParentID, &job.Generation, &job.PlannedAt, &job.From, &job.Until, &job.State, &job.Fence)
	return job, err
}

func (s Store) AutomationJob(ctx context.Context, jobID string) (AutomationJob, error) {
	glog.Infof(ctx, "读取自动巡检任务")
	return scanAutomationJob(s.DB.QueryRowContext(ctx, "SELECT "+jobColumns+jobFrom+" WHERE j.code=$1 AND j.is_deleted=false", jobID))
}

type AutomationJobInfo struct {
	AutomationJob
	Rules   json.RawMessage `json:"-"`
	Summary json.RawMessage `json:"summary,omitempty"`
}

func (s Store) AutomationJobs(ctx context.Context, templateCode string) ([]AutomationJobInfo, error) {
	glog.Infof(ctx, "查询模板的自动巡检任务")
	rows, err := s.DB.QueryContext(ctx, "SELECT "+jobColumns+`,r.rules,i.payload`+jobFrom+`
		JOIN auto_release r ON r.code=j.release_code AND r.is_deleted=false
		LEFT JOIN auto_input i ON i.job_code=j.code AND i.seq=0 AND i.is_deleted=false
		WHERE r.template_code=$1 AND j.is_deleted=false ORDER BY j.scheduled_at DESC,j.generation DESC,j.id DESC LIMIT 100`, templateCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []AutomationJobInfo{}
	for rows.Next() {
		var entry AutomationJobInfo
		var rules, payload []byte
		job := &entry.AutomationJob
		if err := rows.Scan(&job.ID, &job.ReleaseID, &job.ParentID, &job.Generation, &job.PlannedAt, &job.From, &job.Until, &job.State, &job.Fence, &rules, &payload); err != nil {
			return nil, err
		}
		entry.Rules = rules
		if len(payload) > 0 {
			var meta FrozenAutomationInput
			if err := json.Unmarshal(payload, &meta); err != nil {
				return nil, err
			}
			entry.Summary = meta.Summary
		}
		jobs = append(jobs, entry)
	}
	return jobs, rows.Err()
}

func (s Store) RecalculateAutomationJob(ctx context.Context, parentID, requestKey, actor string) (AutomationJob, error) {
	glog.Infof(ctx, "登记迟到数据重算")
	if parentID == "" || requestKey == "" || len(requestKey) > 96 || actor == "" {
		return AutomationJob{}, gerror.NewCode(gcode.CodeInvalidParameter, "重算编号或申请人无效")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return AutomationJob{}, err
	}
	defer tx.Rollback()
	locked, err := tx.ExecContext(ctx, `UPDATE auto_job SET updated_at=updated_at WHERE id=(
		SELECT root.id FROM auto_job root JOIN auto_job original ON original.release_code=root.release_code
			AND original.scheduled_at=root.scheduled_at
		WHERE original.code=$1 AND original.is_deleted=false AND root.generation=0 AND root.is_deleted=false)`, parentID)
	if err = requireScheduleChange(locked, err); err != nil {
		return AutomationJob{}, err
	}
	existing, err := scanAutomationJob(tx.QueryRowContext(ctx, "SELECT "+jobColumns+jobFrom+
		" WHERE c.parent_code=$1 AND c.request_key=$2 AND j.is_deleted=false", parentID, requestKey))
	if !errors.Is(err, sql.ErrNoRows) {
		return existing, err
	}
	parent, err := scanAutomationJob(tx.QueryRowContext(ctx, "SELECT "+jobColumns+jobFrom+" WHERE j.code=$1 AND j.is_deleted=false", parentID))
	if err != nil {
		return AutomationJob{}, err
	}
	if parent.State != consts.ReportJobDone && parent.State != consts.ReportJobPartial && parent.State != consts.ReportJobFailed {
		return AutomationJob{}, Conflict
	}
	job, err := insertRecalculation(ctx, tx, parent, requestKey, actor)
	if err != nil {
		return AutomationJob{}, err
	}
	return job, tx.Commit()
}

func insertRecalculation(ctx context.Context, tx *sql.Tx, parent AutomationJob, requestKey, actor string) (AutomationJob, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return AutomationJob{}, err
	}
	job := parent
	job.ID, job.ParentID, job.State, job.Fence = id.String(), parent.ID, consts.ReportJobPending, 0
	err = tx.QueryRowContext(ctx, `SELECT MAX(generation)+1 FROM auto_job WHERE release_code=$1 AND scheduled_at=$2`,
		parent.ReleaseID, parent.PlannedAt.UTC()).Scan(&job.Generation)
	if err != nil {
		return AutomationJob{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO auto_job(code,release_code,scheduled_at,start_at,end_at,generation,state,created_name,updated_name)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$8)`, job.ID, job.ReleaseID, job.PlannedAt.UTC(), job.From.UTC(), job.Until.UTC(), job.Generation, job.State, actor)
	if err != nil {
		return AutomationJob{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO auto_recalc(job_code,parent_code,request_key,created_name,updated_name)
		VALUES($1,$2,$3,$4,$4)`, job.ID, parent.ID, requestKey, actor)
	return job, err
}
