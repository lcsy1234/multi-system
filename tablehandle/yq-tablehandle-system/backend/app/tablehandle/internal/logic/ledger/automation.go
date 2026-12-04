package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/google/uuid"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
)

type SchedulePublication struct {
	TemplateCode    string
	TemplateVersion int
	ScheduleVersion int
	NextAt          time.Time
	WindowHours     int
	Rules           json.RawMessage
}

type AutomationSchedule struct {
	TemplateCode string
	ReleaseID    string
	Enabled      bool
	NextAt       time.Time
	Version      int
}

type AutomationRelease struct {
	ID              string
	TemplateCode    string
	TemplateVersion int
	TemplateName    string
	Source          string
	Config          json.RawMessage
	Rules           json.RawMessage
	Original        []byte
	WindowHours     int
}

type AutomationJob struct {
	ID         string    `json:"id"`
	ReleaseID  string    `json:"releaseId"`
	ParentID   string    `json:"parentId,omitempty"`
	Generation int       `json:"generation"`
	PlannedAt  time.Time `json:"plannedAt"`
	From       time.Time `json:"from"`
	Until      time.Time `json:"until"`
	State      string    `json:"state"`
	Fence      int64     `json:"-"`
}

func (s Store) PublishSchedule(ctx context.Context, input SchedulePublication) (AutomationSchedule, error) {
	glog.Infof(ctx, "发布自动巡检报表计划")
	if input.TemplateCode == "" || input.TemplateVersion <= 0 || input.ScheduleVersion < 0 || !ValidObject(input.Rules) {
		return AutomationSchedule{}, gerror.NewCode(gcode.CodeInvalidParameter, "预发布模板版本或计划配置无效")
	}
	if _, _, err := report.ScheduledWindow(input.NextAt, input.WindowHours); err != nil {
		return AutomationSchedule{}, err
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return AutomationSchedule{}, err
	}
	schedule := AutomationSchedule{TemplateCode: input.TemplateCode, ReleaseID: id.String(), Enabled: true, NextAt: input.NextAt.UTC(), Version: input.ScheduleVersion + 1}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return AutomationSchedule{}, err
	}
	defer tx.Rollback()
	frozen, err := tx.ExecContext(ctx, `INSERT INTO auto_release
		(code,template_code,template_version,template_name,source,config,rules,original,window_hours)
		SELECT $1,code,version,name,source,config,$2,original,$3 FROM report_template
		WHERE code=$4 AND version=$5 AND is_deleted=false`,
		schedule.ReleaseID, string(input.Rules), input.WindowHours, input.TemplateCode, input.TemplateVersion)
	if err = requireScheduleChange(frozen, err); err != nil {
		return AutomationSchedule{}, err
	}
	var changed sql.Result
	if input.ScheduleVersion == 0 {
		changed, err = tx.ExecContext(ctx, `INSERT INTO auto_schedule(template_code,release_code,enabled,next_at)
			VALUES($1,$2,true,$3) ON CONFLICT(template_code) DO NOTHING`,
			schedule.TemplateCode, schedule.ReleaseID, schedule.NextAt)
	} else {
		changed, err = tx.ExecContext(ctx, `UPDATE auto_schedule SET release_code=$1,enabled=true,next_at=$2,version=version+1,updated_at=CURRENT_TIMESTAMP
			WHERE template_code=$3 AND version=$4 AND is_deleted=false`, schedule.ReleaseID, schedule.NextAt, schedule.TemplateCode, input.ScheduleVersion)
	}
	if err = requireScheduleChange(changed, err); err != nil {
		return AutomationSchedule{}, err
	}
	return schedule, tx.Commit()
}

func requireScheduleChange(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		return Conflict
	}
	return err
}

func (s Store) AutomationRelease(ctx context.Context, id string) (AutomationRelease, error) {
	glog.Infof(ctx, "读取自动巡检报表发布版")
	item := AutomationRelease{ID: id}
	var config, rules string
	err := s.DB.QueryRowContext(ctx, `SELECT template_code,template_version,template_name,source,config,rules,original,window_hours
		FROM auto_release WHERE code=$1 AND is_deleted=false`, id).Scan(&item.TemplateCode, &item.TemplateVersion, &item.TemplateName, &item.Source,
		&config, &rules, &item.Original, &item.WindowHours)
	item.Config = json.RawMessage(config)
	item.Rules = json.RawMessage(rules)
	return item, err
}

func (s Store) AutomationSchedule(ctx context.Context, templateCode string) (AutomationSchedule, error) {
	glog.Infof(ctx, "读取自动巡检报表计划")
	item := AutomationSchedule{TemplateCode: templateCode}
	err := s.DB.QueryRowContext(ctx, `SELECT release_code,enabled,next_at,version FROM auto_schedule
		WHERE template_code=$1 AND is_deleted=false`, templateCode).Scan(&item.ReleaseID, &item.Enabled, &item.NextAt, &item.Version)
	return item, err
}

func (s Store) DisableSchedule(ctx context.Context, templateCode string, version int) error {
	glog.Infof(ctx, "停用自动巡检报表计划")
	return requireScheduleChange(s.DB.ExecContext(ctx, `UPDATE auto_schedule SET enabled=false,version=version+1,updated_at=CURRENT_TIMESTAMP
		WHERE template_code=$1 AND version=$2 AND enabled AND is_deleted=false`, templateCode, version))
}

func (s Store) QueueDueSchedule(ctx context.Context, now time.Time) (*AutomationJob, error) {
	glog.Infof(ctx, "推进到期自动巡检报表计划")
	now = now.UTC()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var schedule AutomationSchedule
	var hours int
	var rawRules []byte
	err = tx.QueryRowContext(ctx, `SELECT s.template_code,s.release_code,s.next_at,s.version,r.window_hours,r.rules
		FROM auto_schedule s JOIN auto_release r ON r.code=s.release_code
		WHERE s.enabled AND s.next_at <= $1 AND s.is_deleted=false AND r.is_deleted=false
		ORDER BY s.next_at,s.template_code LIMIT 1`, now).Scan(&schedule.TemplateCode, &schedule.ReleaseID, &schedule.NextAt, &schedule.Version, &hours, &rawRules)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var timing report.TriggerRules
	if err = json.Unmarshal(rawRules, &timing); err != nil {
		return nil, err
	}
	planned := schedule.NextAt.UTC()
	from, until, err := timing.Window(planned, hours)
	if err != nil {
		return nil, err
	}
	next := planned.Add(timing.Interval())
	changed, err := tx.ExecContext(ctx, `UPDATE auto_schedule SET next_at=$1,updated_at=CURRENT_TIMESTAMP
		WHERE template_code=$2 AND version=$3 AND enabled AND next_at=$4 AND is_deleted=false`, next, schedule.TemplateCode, schedule.Version, planned)
	if err = requireScheduleChange(changed, err); err != nil {
		return nil, err
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	job := &AutomationJob{ID: id.String(), ReleaseID: schedule.ReleaseID, PlannedAt: planned, From: from.UTC(), Until: until.UTC(), State: consts.ReportJobPending}
	_, err = tx.ExecContext(ctx, `INSERT INTO auto_job(code,release_code,scheduled_at,start_at,end_at,generation,state)
		VALUES($1,$2,$3,$4,$5,0,$6)`, job.ID, job.ReleaseID, job.PlannedAt, job.From, job.Until, job.State)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return job, nil
}

func (s Store) ClaimAutomationJob(ctx context.Context, now time.Time, lease time.Duration) (*AutomationJob, error) {
	glog.Infof(ctx, "领取自动巡检报表任务")
	return s.claimAutomationPhase(ctx, now, lease, consts.ReportJobPending, consts.ReportJobReading)
}

func (s Store) ClaimAutomationRender(ctx context.Context, now time.Time, lease time.Duration) (*AutomationJob, error) {
	glog.Infof(ctx, "领取自动巡检渲染任务")
	return s.claimAutomationPhase(ctx, now, lease, consts.ReportJobReady, consts.ReportJobRunning)
}

func (s Store) RetryAutomationJob(ctx context.Context, jobID string) error {
	glog.Infof(ctx, "重试失败的自动巡检任务")
	return requireScheduleChange(s.DB.ExecContext(ctx, `UPDATE auto_job
		SET state=CASE WHEN state=$1 THEN $2 ELSE $3 END, lease_until=NULL, version=version+1,updated_at=CURRENT_TIMESTAMP
		WHERE code=$4 AND state IN ($1,$5,$6) AND is_deleted=false`,
		consts.ReportJobSourceFailed, consts.ReportJobPending, consts.ReportJobReady, jobID, consts.ReportJobPartial, consts.ReportJobFailed))
}

func (s Store) claimAutomationPhase(ctx context.Context, now time.Time, lease time.Duration, waiting, active string) (*AutomationJob, error) {
	if now.IsZero() || lease <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "任务租约无效")
	}
	now = now.UTC()
	var job AutomationJob
	err := s.DB.QueryRowContext(ctx, `UPDATE auto_job SET state=$1,lease_until=$2,fence=fence+1,version=version+1,updated_at=CURRENT_TIMESTAMP
		WHERE code=(SELECT code FROM auto_job WHERE is_deleted=false AND (state=$3 OR (state=$1 AND lease_until <= $4))
			ORDER BY scheduled_at,code LIMIT 1)
		AND is_deleted=false AND (state=$3 OR (state=$1 AND lease_until <= $4))
		RETURNING code,release_code,scheduled_at,start_at,end_at,state,fence`, active, now.Add(lease), waiting, now).
		Scan(&job.ID, &job.ReleaseID, &job.PlannedAt, &job.From, &job.Until, &job.State, &job.Fence)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (s Store) QueueManualInspection(ctx context.Context, input SchedulePublication, key, actor string) (AutomationJob, error) {
	glog.Infof(ctx, "登记手动巡检批次")
	planned := input.NextAt.UTC()
	var timing report.TriggerRules
 if err:=json.Unmarshal(input.Rules,&timing); err!=nil{return AutomationJob{},err}
 from, until, err := timing.Window(planned, input.WindowHours)
	if err != nil {
		return AutomationJob{}, err
	}
	id := "manual-" + key
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return AutomationJob{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO auto_release(code,template_code,template_version,template_name,source,config,rules,original,window_hours,created_name)
 SELECT $1,code,version,name,source,config,$2,original,$3,$4 FROM report_template WHERE code=$5 AND version=$6 AND is_deleted=false ON CONFLICT(code) DO NOTHING`,
		id, string(input.Rules), input.WindowHours, actor, input.TemplateCode, input.TemplateVersion)
	if err != nil {
		return AutomationJob{}, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return AutomationJob{}, err
	}
	if n == 0 {
		var match int
		err := tx.QueryRowContext(ctx, "SELECT 1 FROM auto_release WHERE code=$1 AND template_code=$2 AND template_version=$3 AND created_name=$4", id, input.TemplateCode, input.TemplateVersion, actor).Scan(&match)
		if err != nil {
			return AutomationJob{}, Conflict
		}
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO auto_job(code,release_code,scheduled_at,start_at,end_at,generation,state,created_name) VALUES($1,$1,$2,$3,$4,0,$5,$6)`, id, planned, from, until, consts.ReportJobPending, actor)
		if err != nil {
			return AutomationJob{}, err
		}
	}
	job, err := scanAutomationJob(tx.QueryRowContext(ctx, "SELECT "+jobColumns+jobFrom+" WHERE j.code=$1", id))
	if err != nil {
		return job, err
	}
	return job, tx.Commit()
}
