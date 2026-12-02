package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestTemplateArchiveAndRunHistory(t *testing.T) {
	db, err := OpenLocal(filepath.Join(t.TempDir(), "ledger.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	checkArchive(t, Store{db})
}

func checkArchive(t *testing.T, store Store) {
	t.Helper()
	ctx := context.Background()
	item := Template{Name: "同名模板", Filename: "old.xlsx", Source: "巡检", Config: json.RawMessage(`{"bindings":{"sheet":{"A1":"field"}}}`), Summary: "工厂：填报时选择"}
	for index := 0; index < 23; index++ {
		item.ID = fmt.Sprintf("archive-%02d", index)
		if _, err := store.Save(ctx, item, []byte(item.ID), "测试人", true); err != nil {
			t.Fatal(err)
		}
	}
	for page, want := range map[int]int{1: 20, 2: 3} {
		result, err := store.List(ctx, false, Query{Name: "同名", Creator: "测试人", Source: "巡检", Page: page, Size: 20})
		if err != nil || result.Total != 23 || len(result.Items) != want {
			t.Fatalf("page %d: %+v %v", page, result, err)
		}
	}
	item, err := store.Template(ctx, "archive-00")
	if err != nil || item.Created == "" || item.Version != 1 {
		t.Fatalf("read: %+v %v", item, err)
	}
	original, err := store.Original(ctx, item.ID)
	if err != nil || string(original) != item.ID {
		t.Fatalf("original %q %v", original, err)
	}
	run := Run{ID: "test-run", Name: "成品", TemplateID: item.ID, Version: 1, Source: item.Source, Filters: json.RawMessage(`{"keyword":"一线"}`), Filled: 3}
	for index := 0; index < 2; index++ {
		if err = store.Adopt(ctx, run); err != nil {
			t.Fatal(err)
		}
	}
	item.Name = "新模板名"
	if _, err = store.Save(ctx, item, nil, "编辑人", false); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Save(ctx, item, nil, "编辑人", false); !errors.Is(err, Conflict) {
		t.Fatalf("expected conflict: %v", err)
	}
	if err = store.SaveSnapshot(ctx, run.ID, json.RawMessage(`{"sheet":"编辑后"}`)); err != nil {
		t.Fatal(err)
	}
	result, err := store.List(ctx, true, Query{Page: 1, Size: 20})
	if err != nil || result.Total != 1 {
		t.Fatalf("runs: %+v %v", result, err)
	}
	saved := result.Items[0].(Run)
	if !saved.Saved || saved.TemplateName != "同名模板" || saved.Version != 1 || saved.Filled != 3 {
		t.Fatalf("history mutated: %+v", saved)
	}
	data, err := store.Snapshot(ctx, run.ID)
	if err != nil || !json.Valid(data) {
		t.Fatalf("snapshot %s %v", data, err)
	}
	item.ID = "legacy"
	item.Legacy = true
	for index := 0; index < 2; index++ {
		if _, err = store.Save(ctx, item, original, "导入人", true); err != nil {
			t.Fatal(err)
		}
	}
	legacy, err := store.Template(ctx, item.ID)
	if err != nil || legacy.Created != "" || legacy.Importer != "导入人" {
		t.Fatalf("legacy: %+v %v", legacy, err)
	}
}

func TestTemplateFilterStatusAndSplitFields(t *testing.T) {
	db, err := OpenLocal(filepath.Join(t.TempDir(), "ledger.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := Store{db}
	ctx := context.Background()
	item := Template{Name: "巡检", Config: json.RawMessage(`{"filterFields":["plant"],"fieldLabels":{"plant":"工厂"}}`)}
	for i := 0; i < 22; i++ {
		item.ID = fmt.Sprintf("filter-%02d", i)
		if i == 21 {
			item.Config = json.RawMessage(`{}`)
		}
		if _, err := store.Save(ctx, item, []byte("file"), "tester", true); err != nil {
			t.Fatal(err)
		}
	}
	_, err = store.PublishSchedule(ctx, SchedulePublication{TemplateCode: "filter-00", NextAt: time.Now().UTC(), TemplateVersion: 1, WindowHours: 24, Rules: json.RawMessage(`{"splitFields":["plant","line"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	for id, config := range map[string]string{
		"fixed":   `{"filterFields":["plant","line"],"defaults":{"line":"A"}}`,
		"cleared": `{"filterFields":["plant"],"defaults":{"plant":" ","removed":"A"}}`,
		"removed": `{"filterFields":[],"defaults":{"old":"A"}}`,
	} {
		_, err := store.Save(ctx, Template{ID: id, Name: "状态边界", Config: json.RawMessage(config)}, []byte("file"), "tester", true)
		if err != nil {
			t.Fatal(err)
		}
	}
	for status, id := range map[string]string{"fixed": "fixed", "pending": "cleared", "unconfigured": "removed"} {
		result, err := store.List(ctx, false, Query{Name: "状态边界", FilterStatus: status, Page: 1, Size: 20})
		if err != nil || result.Total != 1 || result.Items[0].(Template).ID != id {
			t.Fatalf("%s: %+v %v", status, result, err)
		}
		detail, err := store.Template(ctx, id)
		if err != nil || detail.FilterStatus != status {
			t.Fatalf("%s detail: %+v %v", status, detail, err)
		}
	}
	page, err := store.List(ctx, false, Query{FilterStatus: "pending", Name: "巡检", Page: 2, Size: 20})
	if err != nil || page.Total != 21 || len(page.Items) != 1 {
		t.Fatalf("second page: %+v %v", page, err)
	}
	row := page.Items[0].(Template)
	if row.ID != "filter-00" || row.FilterStatus != "pending" || len(row.SplitFields) != 2 || row.SplitFields[0].Label != "工厂" || row.SplitFields[1].Label != "line" {
		t.Fatalf("row: %+v", row)
	}
	detail, err := store.Template(ctx, row.ID)
	if err != nil || len(detail.SplitFields) != 2 || detail.FilterStatus != row.FilterStatus {
		t.Fatalf("detail: %+v %v", detail, err)
	}
	page, err = store.List(ctx, false, Query{Name: "巡检", FilterStatus: "unconfigured", Page: 1, Size: 20})
	if err != nil || page.Total != 1 || page.Items[0].(Template).ID != "filter-21" {
		t.Fatalf("legacy: %+v %v", page, err)
	}
}
