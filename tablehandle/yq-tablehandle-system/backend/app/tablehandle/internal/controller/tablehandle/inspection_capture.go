package tablehandle

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
)

const inspectionCaptureLease = 2 * time.Minute

type inspectionScheduleRules struct {
	DailyTime    string              `json:"dailyTime"`
	TimeField    string              `json:"timeField"`
	FactoryField string              `json:"factoryField"`
	Factories    []string            `json:"factories"`
	SplitFields  []string            `json:"splitFields"`
	SKUField     string              `json:"skuField,omitempty"`
	Filters      []inspectionFilter  `json:"filters"`
	Keyword      string              `json:"keyword"`
	Sheets       []columnReportSheet `json:"sheets"`
}

func captureNextInspection(ctx context.Context, store ledger.Store, source inspectionSource, now func() time.Time) (*ledger.AutomationJob, error) {
	glog.Infof(ctx, "执行自动巡检取数")
	if _, err := store.QueueDueSchedule(ctx, now()); err != nil && !errors.Is(err, ledger.Conflict) {
		return nil, err
	}
	job, err := store.ClaimAutomationJob(ctx, now(), inspectionCaptureLease)
	if err != nil || job == nil {
		return job, err
	}
	input, err := readInspectionJob(ctx, store, source, *job)
	if err != nil {
		if ctx.Err() == nil {
			if failure := store.FailAutomationCapture(ctx, *job, now()); failure != nil {
				return job, errors.Join(err, failure)
			}
			job.State = consts.ReportJobSourceFailed
		}
		return job, err
	}
	if err := store.FreezeAutomationInput(ctx, *job, input, now()); err != nil {
		return job, err
	}
	job.State = consts.ReportJobReady
	return job, nil
}

func readInspectionJob(ctx context.Context, store ledger.Store, source inspectionSource, job ledger.AutomationJob) (ledger.FrozenAutomationInput, error) {
	glog.Infof(ctx, "按发布版本读取自动巡检来源")
	release, err := store.AutomationRelease(ctx, job.ReleaseID)
	if err != nil {
		return ledger.FrozenAutomationInput{}, err
	}
	var rules inspectionScheduleRules
	if err := json.Unmarshal(release.Rules, &rules); err != nil {
		return ledger.FrozenAutomationInput{}, err
	}
	scope := inspectionRunScope{
		timeField: rules.TimeField, hours: release.WindowHours, factoryField: rules.FactoryField,
		factories: rules.Factories, splitFields: rules.SplitFields, skuField: rules.SKUField, filters: rules.Filters, keyword: rules.Keyword,
	}
	run, err := prepareInspectionRun(ctx, source, scope, job.PlannedAt)
	if err != nil {
		return ledger.FrozenAutomationInput{}, err
	}
	if !run.from.Equal(job.From) || !run.until.Equal(job.Until) {
		return ledger.FrozenAutomationInput{}, errors.New("巡检任务的取数时间窗口与发布版本不一致")
	}
	summary, err := json.Marshal(struct {
		Coverage          map[string]report.FactoryCoverage `json:"coverage"`
		InvalidRowIndexes []int                             `json:"invalidRowIndexes"`
	}{run.split.Coverage, run.split.InvalidRowIndexes})
	if err != nil {
		return ledger.FrozenAutomationInput{}, err
	}
	return ledger.FrozenAutomationInput{
		Fields: run.fields, Records: run.records, Summary: summary,
	}, nil
}
