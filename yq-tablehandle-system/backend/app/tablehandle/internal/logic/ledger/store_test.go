package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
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
