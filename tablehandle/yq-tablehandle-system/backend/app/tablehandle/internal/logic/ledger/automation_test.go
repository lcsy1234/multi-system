package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
)

func TestPublishedScheduleFreezesTemplateAndQueuesOnlyOnceAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "automation.sqlite")
	db, err := OpenLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	checkScheduleLifecycle(t, Store{db}, func() Store {
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		db, err = OpenLocal(path)
		if err != nil {
			t.Fatal(err)
		}
		return Store{db}
	})
}

func checkScheduleLifecycle(t *testing.T, store Store, restart func() Store) {
	t.Helper()
	ctx := context.Background()
	template := Template{ID: "inspect", Name: "巡检原版", Filename: "report.xlsx", Source: "巡检", Config: json.RawMessage(`{"revision":1}`)}
	if _, err := store.Save(ctx, template, []byte("original"), "配置人", true); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	publish := SchedulePublication{
		TemplateCode: template.ID, TemplateVersion: 1, NextAt: at, WindowHours: 24,
		Rules: json.RawMessage(`{"factory":"A"}`),
	}
	schedule, err := store.PublishSchedule(ctx, publish)
	if err != nil || schedule.Version != 1 {
		t.Fatalf("publication = %+v, %v", schedule, err)
	}
	if _, err := store.PublishSchedule(ctx, publish); !errors.Is(err, Conflict) {
		t.Fatalf("stale publication = %v", err)
	}
	template.Version = 1
	template.Name = "新草稿"
	template.Config = json.RawMessage(`{"revision":2}`)
	if _, err := store.Save(ctx, template, nil, "配置人", false); err != nil {
		t.Fatal(err)
	}
	store = restart()
	before, err := store.QueueDueSchedule(ctx, at.Add(-time.Second))
	if err != nil || before != nil {
		t.Fatalf("early job = %+v, %v", before, err)
	}
	job, err := store.QueueDueSchedule(ctx, at.Add(10*time.Minute))
	if err != nil || job == nil {
		t.Fatalf("job = %+v, %v", job, err)
	}
	if !job.PlannedAt.Equal(at) || !job.From.Equal(at.Add(-24*time.Hour)) {
		t.Fatalf("window = %+v", job)
	}
	next, err := store.QueueDueSchedule(ctx, at.Add(10*time.Minute))
	if err != nil || next != nil {
		t.Fatalf("duplicate job = %+v, %v", next, err)
	}
	release, err := store.AutomationRelease(ctx, job.ReleaseID)
	var config struct{ Revision int }
	if err != nil || release.TemplateVersion != 1 || release.TemplateName != "巡检原版" ||
		string(release.Original) != "original" || json.Unmarshal(release.Config, &config) != nil || config.Revision != 1 {
		t.Fatalf("release = %+v, %v", release, err)
	}
	claimedAt := at.Add(10 * time.Minute)
	claimed, err := store.ClaimAutomationJob(ctx, claimedAt, time.Minute)
	if err != nil || claimed == nil || claimed.ID != job.ID || claimed.Fence != 1 {
		t.Fatalf("claimed = %+v, %v", claimed, err)
	}
	active, err := store.ClaimAutomationJob(ctx, claimedAt.Add(59*time.Second), time.Minute)
	if err != nil || active != nil {
		t.Fatalf("active lease was reclaimed: %+v, %v", active, err)
	}
	reclaimed, err := store.ClaimAutomationJob(ctx, claimedAt.Add(time.Minute), time.Minute)
	if err != nil || reclaimed == nil || reclaimed.ID != job.ID || reclaimed.Fence != 2 {
		t.Fatalf("expired lease was not reclaimed: %+v, %v", reclaimed, err)
	}
	frozen := FrozenAutomationInput{
		Fields:  []string{"factory", "reading"},
		Records: []map[string]string{{"factory": "A", "reading": "08"}, {"factory": "A", "reading": "15"}},
		Summary: json.RawMessage(`{"matched":2}`),
	}
	freezeAt := claimedAt.Add(time.Minute + time.Second)
	if err := store.FreezeAutomationInput(ctx, *claimed, frozen, freezeAt); !errors.Is(err, Conflict) {
		t.Fatalf("old worker committed: %v", err)
	}
	if _, err := store.AutomationInput(ctx, job.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("stale worker left a partial snapshot: %v", err)
	}
	if err := store.FreezeAutomationInput(ctx, *reclaimed, frozen, freezeAt); err != nil {
		t.Fatal(err)
	}
	store = restart()
	source, err := store.AutomationInput(ctx, job.ID)
	if err != nil || !reflect.DeepEqual(source.Records, frozen.Records) || !reflect.DeepEqual(source.Fields, frozen.Fields) {
		t.Fatalf("frozen source = %+v, %v", source, err)
	}
	if err := store.FreezeAutomationInput(ctx, *reclaimed, frozen, freezeAt); !errors.Is(err, Conflict) {
		t.Fatalf("frozen source was overwritten: %v", err)
	}
	render, err := store.ClaimAutomationRender(ctx, freezeAt, time.Minute)
	if err != nil || render == nil || render.ID != job.ID {
		t.Fatalf("render job = %+v, %v", render, err)
	}
	first := AutomationItem{GroupKey: "a", Factory: "A", Dimensions: []string{"A"}, Workbook: []byte("first"), Tags: []AutomationItemTag{
		{Kind: "line", Value: "L01"}, {Kind: "line", Value: "L02"}, {Kind: "product", Value: "001"},
		{Kind: "rule", Value: "position = 无菌巡检"},
	}}
	if err := store.SaveAutomationItem(ctx, *render, first, freezeAt); err != nil {
		t.Fatal(err)
	}
	resumeAt := freezeAt.Add(time.Minute)
	resume, err := store.ClaimAutomationRender(ctx, resumeAt, time.Minute)
	if err != nil || resume == nil || resume.ID != job.ID || resume.Fence <= render.Fence {
		t.Fatalf("render recovery = %+v, %v", resume, err)
	}
	first.Workbook = []byte("replacement")
	if err := store.SaveAutomationItem(ctx, *render, first, resumeAt); !errors.Is(err, Conflict) {
		t.Fatalf("old renderer wrote workbook: %v", err)
	}
	if err := store.SaveAutomationItem(ctx, *resume, first, resumeAt); err != nil {
		t.Fatal(err)
	}
	saved, err := store.AutomationItem(ctx, job.ID, "a")
	if err != nil || string(saved.Workbook) != "first" {
		t.Fatalf("saved workbook overwritten: %+v, %v", saved, err)
	}
	for _, line := range []string{"L01", "L02"} {
		items, err := store.ListAutomationResults(ctx, []string{"A"}, AutomationResultsQuery{
			Line: line, Product: "001", Rule: "无菌巡检", Page: 1, Size: 20,
		})
		if err != nil || items.Total != 1 || len(items.Items) != 1 || len(items.Items[0].Lines) != 2 {
			t.Fatalf("filtered result for %s = %+v, %v", line, items, err)
		}
	}
	failed := AutomationItem{GroupKey: "b", Factory: "B", Dimensions: []string{"B"}, ErrorMessage: "工作簿失败"}
	if err := store.SaveAutomationItem(ctx, *resume, failed, resumeAt); err != nil {
		t.Fatal(err)
	}
	if err := store.FinishAutomationRender(ctx, *resume, 2, resumeAt); err != nil {
		t.Fatal(err)
	}
	if err := store.RetryAutomationJob(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	retry, err := store.ClaimAutomationRender(ctx, resumeAt, time.Minute)
	if err != nil || retry == nil || retry.ID != job.ID {
		t.Fatalf("partial render retry = %+v, %v", retry, err)
	}
	done, err := store.CompletedAutomationGroups(ctx, job.ID)
	if err != nil || !reflect.DeepEqual(done, map[string]bool{"a": true}) {
		t.Fatalf("successful groups = %+v, %v", done, err)
	}
	failed.ErrorMessage = ""
	failed.Workbook = []byte("second")
	if err := store.SaveAutomationItem(ctx, *retry, failed, resumeAt); err != nil {
		t.Fatal(err)
	}
	if err := store.FinishAutomationRender(ctx, *retry, 2, resumeAt); err != nil {
		t.Fatal(err)
	}
	if err := store.RetryAutomationJob(ctx, job.ID); !errors.Is(err, Conflict) {
		t.Fatalf("successful job was retried: %v", err)
	}
	query := AutomationResultsQuery{Page: 1, Size: 20}
	list, err := store.ListAutomationResults(ctx, []string{"A"}, query)
	if err != nil || list.Total != 1 || len(list.Items) != 1 || list.Items[0].Factory != "A" {
		t.Fatalf("scoped results = %+v, %v", list, err)
	}
	if _, err := store.AuthorizedAutomationWorkbook(ctx, []string{"A"}, job.ID, "b"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unauthorized workbook was returned: %v", err)
	}
	if workbook, err := store.AuthorizedAutomationWorkbook(ctx, []string{"A"}, job.ID, "a"); err != nil || string(workbook) != "first" {
		t.Fatalf("authorized workbook = %q, %v", workbook, err)
	}
	checkAutomationReview(t, store, job.ID, "a")
	recomputed, err := store.RecalculateAutomationJob(ctx, job.ID, "review-window-replay", "配置人")
	if err != nil || recomputed.ID == job.ID || recomputed.Generation != 1 || recomputed.ParentID != job.ID {
		t.Fatalf("late-data job = %+v, %v", recomputed, err)
	}
	if !recomputed.PlannedAt.Equal(job.PlannedAt) || !recomputed.From.Equal(job.From) || recomputed.ReleaseID != job.ReleaseID {
		t.Fatalf("recalculation drifted: %+v", recomputed)
	}
	second, err := store.RecalculateAutomationJob(ctx, job.ID, "review-window-replay", "配置人")
	if err != nil || second.ID != recomputed.ID {
		t.Fatalf("duplicate request created another job: %+v, %v", second, err)
	}
	if _, err := store.AutomationInput(ctx, recomputed.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("recalculation inherited old input: %v", err)
	}
	jobs, err := store.AutomationJobs(ctx, template.ID)
	if err != nil || len(jobs) != 2 || jobs[0].ID != recomputed.ID || jobs[1].ID != job.ID || len(jobs[1].Summary) == 0 {
		t.Fatalf("job history = %+v, %v", jobs, err)
	}
	parent, err := store.AutomationReview(ctx, []string{"A"}, job.ID, "a", 1)
	if err != nil || parent.State != consts.ReportItemConfirmed || string(parent.Workbook) != "manual edit" {
		t.Fatalf("recalculation changed confirmed parent: %+v, %v", parent, err)
	}
	if err := store.DisableSchedule(ctx, template.ID, schedule.Version); err != nil {
		t.Fatal(err)
	}
	disabled, err := store.AutomationSchedule(ctx, template.ID)
	if err != nil || disabled.Enabled || disabled.Version != 2 {
		t.Fatalf("disabled = %+v, %v", disabled, err)
	}
	pastDisabledSlot := at.Add(25 * time.Hour)
	if next, err := store.QueueDueSchedule(ctx, pastDisabledSlot); err != nil || next != nil {
		t.Fatalf("disabled job = %+v, %v", next, err)
	}
	publish.ScheduleVersion = disabled.Version
	publish.TemplateVersion = 2
	publish.NextAt = at.Add(48 * time.Hour)
	if _, err := store.PublishSchedule(ctx, publish); err != nil {
		t.Fatal(err)
	}
	if next, err := store.QueueDueSchedule(ctx, pastDisabledSlot); err != nil || next != nil {
		t.Fatalf("disabled slot was backfilled: %+v, %v", next, err)
	}
}

func TestCrossFactoryWorkbookRequiresEntireBatchScope(t *testing.T) {
	db, err := OpenLocal(filepath.Join(t.TempDir(), "scope.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := Store{db}
	ctx := context.Background()
	_, err = store.Save(ctx, Template{ID: "lines", Name: "按线", Config: json.RawMessage("{}")}, []byte("xlsx"), "test", true)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	batch, err := store.QueueManualInspection(ctx, SchedulePublication{TemplateCode: "lines", TemplateVersion: 1, WindowHours: 1, NextAt: now, Rules: json.RawMessage(`{"splitFields":["line_code"],"factories":["A","B"]}`)}, "same", "test")
	if err != nil {
		t.Fatal(err)
	}
	job, err := store.ClaimAutomationJob(ctx, now, time.Minute)
	if err != nil || job == nil {
		t.Fatal(err)
	}
	if err := store.FreezeAutomationInput(ctx, *job, FrozenAutomationInput{Fields: []string{"line_code"}, Summary: json.RawMessage("{}")}, now); err != nil {
		t.Fatal(err)
	}
	job, err = store.ClaimAutomationRender(ctx, now, time.Minute)
	if err != nil || job == nil {
		t.Fatal(err)
	}
	err = store.SaveAutomationItem(ctx, *job, AutomationItem{GroupKey: "line", Factory: "A", Dimensions: []string{"1"}, Workbook: []byte("xlsx"), Tags: []AutomationItemTag{{"scope", "A"}, {"scope", "B"}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, scope := range [][]string{{"A"}, {"B"}} {
		page, err := store.ListAutomationResults(ctx, scope, AutomationResultsQuery{Page: 1, Size: 20})
		if err != nil || page.Total != 0 {
			t.Fatalf("list %v %v", page, err)
		}
		if _, err := store.AuthorizedAutomationWorkbook(ctx, scope, batch.ID, "line"); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("export", err)
		}
		if _, err := store.AutomationReview(ctx, scope, batch.ID, "line", 0); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("review", err)
		}
		if _, err := store.ChangeAutomationReview(ctx, scope, batch.ID, "line", "test", AutomationReviewChange{Revision: 1, Confirm: true}); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("confirm", err)
		}
	}
	if _, err := store.AuthorizedAutomationWorkbook(ctx, []string{"B", "A"}, batch.ID, "line"); err != nil {
		t.Fatal(err)
	}
}
