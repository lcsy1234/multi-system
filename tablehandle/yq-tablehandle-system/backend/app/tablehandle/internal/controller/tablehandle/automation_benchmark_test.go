package tablehandle

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
)

func BenchmarkAutomationJob8000(b *testing.B) {
	ctx := context.Background()
	directory := b.TempDir()
	source, err := sql.Open("sqlite3", filepath.Join(directory, "source.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer source.Close()
	_, err = source.Exec(`CREATE TABLE fields(key TEXT,label TEXT);
		INSERT INTO fields VALUES ('task_code','任务'),('factory_code','工厂'),('first_exec_time','执行时间'),
			('line_code','产线'),('sku_codes','SKU');
		CREATE TABLE ads_inspection_task_detail(task_code TEXT,factory_code TEXT,first_exec_time TEXT,line_code TEXT,sku_codes TEXT);
		WITH RECURSIVE n(x) AS (VALUES(0) UNION ALL SELECT x+1 FROM n WHERE x<7999)
		INSERT INTO ads_inspection_task_detail SELECT printf('T%05d',x),printf('F%d',x/1000+1),
			'2026-12-02 06:00:00',printf('L%d',x%2+1),'SKU-001' FROM n;`)
	if err != nil {
		b.Fatal(err)
	}
	db, err := ledger.OpenLocal(filepath.Join(directory, "ledger.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetCellStr("Sheet1", "D2", "固定签字栏"); err != nil {
		b.Fatal(err)
	}
	original, err := book.WriteToBuffer()
	if err != nil {
		b.Fatal(err)
	}
	factories := []string{"F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8"}
	rules, err := json.Marshal(inspectionScheduleRules{
		DailyTime: "08:00", TimeField: "first_exec_time", FactoryField: automationFactoryField, Factories: factories,
		SplitFields: []string{automationFactoryField, automationSKUField}, SKUField: automationSKUField,
		Sheets: []columnReportSheet{{Name: "Sheet1", Width: 4, Height: 3, Rule: report.ColumnRule{
			Mode: "record", Start: "A1", End: "C3", Header: "task_code",
			Lines: map[int]string{2: "line_code", 3: "sku_codes"},
		}}},
	})
	if err != nil {
		b.Fatal(err)
	}
	store := ledger.Store{DB: db}
	planned := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	now := func() time.Time { return planned }
	var captureDuration, renderDuration time.Duration
	var writtenBytes int
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		b.StopTimer()
		template := ledger.Template{ID: fmt.Sprintf("fixture%d", index), Name: "压力样表", Filename: "pressure.xlsx", Config: json.RawMessage("{}")}
		if _, err := store.Save(ctx, template, original.Bytes(), "测试", true); err != nil {
			b.Fatal(err)
		}
		if _, err := store.PublishSchedule(ctx, ledger.SchedulePublication{
			TemplateCode: template.ID, TemplateVersion: 1, NextAt: planned, WindowHours: 24, Rules: rules,
		}); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		start := time.Now()
		job, err := captureNextInspection(ctx, store, inspectionSource{db: source}, now)
		captureDuration += time.Since(start)
		if err != nil || job == nil {
			b.Fatalf("capture = %+v, %v", job, err)
		}
		start = time.Now()
		if _, err := renderNextInspection(ctx, store, now); err != nil {
			b.Fatal(err)
		}
		renderDuration += time.Since(start)
		b.StopTimer()
		var count, size int
		if err := db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(length(workbook)),0)
			FROM auto_item WHERE job_code=? AND state=?`, job.ID, consts.ReportItemReview).Scan(&count, &size); err != nil {
			b.Fatal(err)
		}
		if count != 8 || size == 0 {
			b.Fatalf("generated %d workbook(s), %d bytes", count, size)
		}
		writtenBytes += size
	}
	b.ReportMetric(float64(captureDuration.Microseconds())/float64(b.N)/1000, "capture-ms/op")
	b.ReportMetric(float64(renderDuration.Microseconds())/float64(b.N)/1000, "render-ms/op")
	b.ReportMetric(float64(writtenBytes)/float64(b.N), "xlsx-bytes/op")
}
