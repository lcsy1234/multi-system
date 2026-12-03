package ledger

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestDeriveTemplatesKeepsIndependentPinnedCopies(t *testing.T) {
	db, err := OpenLocal(filepath.Join(t.TempDir(), "ledger.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	store := Store{db}
	parent := Template{ID: "general", Name: "巡检表", Filename: "form.xlsx", Config: json.RawMessage(`{"filterFields":["position_code"],"defaults":{},"edits":{}}`)}
	if _, err = store.Save(ctx, parent, []byte("workbook"), "test", true); err != nil {
		t.Fatal(err)
	}
	derive := func() []string {
		ids, err := store.Derive(ctx, parent.ID, 1, "line_code", []ClassificationChoice{{"L1", "四川一线"}, {"L2", "四川二线"}}, "test")
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != 2 || ids[0] == ids[1] {
			t.Fatalf("children: %v", ids)
		}
		return ids
	}
	ids := derive()
	child, err := store.Template(ctx, ids[0])
	if err != nil || child.Classification == nil || child.Classification.ParentVersion != 1 || child.Classification.Value != "L1" {
		t.Fatalf("child: %+v %v", child, err)
	}
	child.Config = json.RawMessage(`{"filterFields":["position_code"],"defaults":{"position_code":"QA"}}`)
	if _, err = store.Save(ctx, child, nil, "test", false); err != nil {
		t.Fatal(err)
	}
	if again := derive(); again[0] != ids[0] || again[1] != ids[1] {
		t.Fatal(again)
	}
	child, err = store.Template(ctx, ids[0])
	if err != nil || child.FilterStatus != "fixed" || child.Classification == nil {
		t.Fatalf("child: %+v %v", child, err)
	}
	parent.Version = 1
	if _, err = store.Save(ctx, parent, nil, "test", false); err != nil {
		t.Fatal(err)
	}
	child, err = store.Template(ctx, ids[0])
	if err != nil || child.Classification.ParentVersion != 1 {
		t.Fatalf("pin changed: %+v %v", child, err)
	}
	if _, err = store.RefreshClassification(ctx, child.ID, child.Version, 2, "test"); err != nil {
		t.Fatal(err)
	}
	child, err = store.Template(ctx, ids[0])
	if err != nil || child.Classification.ParentVersion != 2 || child.FilterStatus != "fixed" {
		t.Fatalf("refresh: %+v %v", child, err)
	}
}
