package tablehandle

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

func TestInspectionSnapshotKeepsValuesStableAcrossPages(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "inspections.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		"PRAGMA journal_mode=WAL",
		"CREATE TABLE fields (key TEXT, label TEXT)",
		"INSERT INTO fields VALUES ('task_code','任务'),('reading','读数')",
		"CREATE TABLE ads_inspection_task_detail (task_code TEXT, reading TEXT)",
		"INSERT INTO ads_inspection_task_detail VALUES ('A','01'),('B','02')",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	source := inspectionSource{db: db}
	read := func(reader inspectionReader, offset int, want string) {
		t.Helper()
		page, err := reader(ctx, &inspectionQuery{Offset: offset, Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		rows := (*page)["rows"].([]map[string]any)
		if len(rows) != 1 || rows[0]["values"].([]string)[1] != want {
			t.Fatalf("page %d = %v, wanted %s", offset, rows, want)
		}
	}
	err = source.snapshot(ctx, func(reader func(string) inspectionReader) error {
		read(reader("query"), 0, "01")
		if _, err := db.ExecContext(ctx, "UPDATE ads_inspection_task_detail SET reading='03' WHERE task_code='B'"); err != nil {
			return err
		}
		read(reader("query"), 1, "02")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	read(source.reader("query"), 1, "03")
}

func TestPrepareInspectionRunGroupsOnlyRowsInWindowAndScope(t *testing.T) {
	ctx := context.Background()
	sourcePath := filepath.Join(t.TempDir(), "inspections.sqlite")
	db, err := sql.Open("sqlite3", sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		"CREATE TABLE fields (key TEXT, label TEXT)",
		"INSERT INTO fields VALUES ('task_code','任务'),('factory','工厂'),('sku','品项'),('first_exec_time','执行时间')",
		"CREATE TABLE ads_inspection_task_detail (task_code TEXT, factory TEXT, sku TEXT, first_exec_time TEXT)",
		"INSERT INTO ads_inspection_task_detail VALUES ('A','F1','001','2026-12-01 08:00:00'),('B','F1','002','2026-12-01 09:00:00'),('C','F1','','2026-12-01 10:00:00'),('D','F1','001','2026-12-02 08:00:00'),('E','F3','001','2026-12-01 12:00:00')",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	planned := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	scope := inspectionRunScope{
		timeField: "first_exec_time", hours: 24, factoryField: "factory",
		factories: []string{"F1", "F2"}, splitFields: []string{"factory", "sku"},
	}
	run, err := prepareInspectionRun(ctx, inspectionSource{db: db}, scope, planned)
	if err != nil {
		t.Fatal(err)
	}
	if len(run.records) != 3 || run.records[0]["task_code"] != "A" || len(run.split.Groups) != 2 {
		t.Fatalf("records or groups = %+v", run)
	}
	coverage := run.split.Coverage["F1"]
	if coverage.Matched != 3 || coverage.Included != 2 || coverage.Invalid != 1 || run.split.Coverage["F2"].Matched != 0 {
		t.Fatalf("coverage = %+v", run.split.Coverage)
	}
	testLedger, err := ledger.OpenLocal(filepath.Join(t.TempDir(), "ledger.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer testLedger.Close()
	store := ledger.Store{DB: testLedger}
	template := ledger.Template{ID: "capture", Name: "巡检", Filename: "capture.xlsx", Config: json.RawMessage(`{}`)}
	excel := excelize.NewFile()
	defer excel.Close()
	for address, value := range map[string]string{"A1": "任务", "A2": "品项", "D2": "签字"} {
		if err := excel.SetCellStr("Sheet1", address, value); err != nil {
			t.Fatal(err)
		}
	}
	original, err := excel.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(ctx, template, original.Bytes(), "配置人", true); err != nil {
		t.Fatal(err)
	}
	rules := json.RawMessage(`{"timeField":"first_exec_time","factoryField":"factory","factories":["F1","F2"],"splitFields":["factory","sku"],
		"sheets":[{"name":"Sheet1","width":4,"height":2,"rule":{"mode":"record","start":"A1","end":"C2","header":"task_code","lines":{"2":"sku"}}}]}`)
	if _, err := store.PublishSchedule(ctx, ledger.SchedulePublication{
		TemplateCode: template.ID, TemplateVersion: 1, NextAt: planned, WindowHours: 24, Rules: rules,
	}); err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return planned.Add(10 * time.Minute) }
	job, err := captureNextInspection(ctx, store, inspectionSource{db: db}, now)
	if err != nil || job == nil {
		t.Fatalf("capture = %+v, %v", job, err)
	}
	if _, err := db.ExecContext(ctx, "UPDATE ads_inspection_task_detail SET sku='999' WHERE task_code='A'"); err != nil {
		t.Fatal(err)
	}
	input, err := store.AutomationInput(ctx, job.ID)
	if err != nil || len(input.Records) != 3 || input.Records[0]["sku"] != "001" {
		t.Fatalf("frozen input = %+v, %v", input, err)
	}
	if next, err := captureNextInspection(ctx, store, inspectionSource{db: db}, now); err != nil || next != nil {
		t.Fatalf("captured same job again: %+v, %v", next, err)
	}
	rendered, err := renderNextInspection(ctx, store, now)
	if err != nil || rendered == nil || rendered.ID != job.ID {
		t.Fatalf("render = %+v, %v", rendered, err)
	}
	key, err := inspectionGroupKey([]string{"F1", "001"})
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.AutomationItem(ctx, job.ID, key)
	if err != nil || item.Factory != "F1" || item.State != consts.ReportItemReview {
		t.Fatalf("saved item = %+v, %v", item, err)
	}
	result, err := excelize.OpenReader(bytes.NewReader(item.Workbook))
	if err != nil {
		t.Fatal(err)
	}
	defer result.Close()
	if value, err := result.GetCellValue("Sheet1", "B2"); err != nil || value != "001" {
		t.Fatalf("result contains changed source data: %q, %v", value, err)
	}
	broken, err := captureNextInspection(ctx, store, inspectionSource{err: sql.ErrConnDone}, func() time.Time {
		return planned.Add(24 * time.Hour)
	})
	if err == nil || broken == nil || broken.State != consts.ReportJobSourceFailed {
		t.Fatalf("broken source = %+v, %v", broken, err)
	}
	if _, err := store.AutomationInput(ctx, broken.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("failed read produced a snapshot: %v", err)
	}
	if retry, err := store.ClaimAutomationJob(ctx, planned.Add(25*time.Hour), time.Minute); err != nil || retry != nil {
		t.Fatalf("already failed task was reclaimed: %+v, %v", retry, err)
	}
	t.Run("background process renders without HTTP requests", func(t *testing.T) {
		t.Setenv("TABLEHANDLE_INSPECTION_DB", sourcePath)
		planned := time.Now().UTC().Truncate(time.Second)
		local := planned.In(time.FixedZone("CST", 8*60*60)).Add(-10 * time.Minute)
		if _, err := db.ExecContext(ctx, "UPDATE ads_inspection_task_detail SET first_exec_time=? WHERE task_code='A'", local.Format(inspectionLocalTime)); err != nil {
			t.Fatal(err)
		}
		if _, err := store.PublishSchedule(ctx, ledger.SchedulePublication{
			TemplateCode: template.ID, TemplateVersion: 1, ScheduleVersion: 1,
			NextAt: planned, WindowHours: 24, Rules: rules,
		}); err != nil {
			t.Fatal(err)
		}
		job, err := store.QueueDueSchedule(ctx, planned)
		if err != nil || job == nil {
			t.Fatalf("queued worker task = %+v, %v", job, err)
		}
		stop := StartInspectionAutomation(ctx, testLedger)
		defer stop()
		key, err := inspectionGroupKey([]string{"F1", "999"})
		if err != nil {
			t.Fatal(err)
		}
		for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
			item, err := store.AutomationItem(ctx, job.ID, key)
			if err == nil && item.State == consts.ReportItemReview && len(item.Workbook) > 0 {
				return
			}
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				t.Fatal(err)
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("background process did not publish a workbook")
	})
}
