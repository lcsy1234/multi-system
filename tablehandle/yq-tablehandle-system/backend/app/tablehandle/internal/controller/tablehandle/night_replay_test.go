package tablehandle

import (
	"context"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Run against a backup of the isolated rehearsal ledger; the running scheduler keeps its real clock.
func TestNightReplay(t *testing.T) {
	path := os.Getenv("INSPECTION_REPLAY_DB")
	if path == "" {
		t.Skip("requires a local rehearsal backup")
	}
	if filepath.Base(path) != "simulation.sqlite" {
		t.Fatal("expected simulation copy")
	}
	db, err := ledger.OpenLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := ledger.Store{DB: db}
	source := openInspectionSource()
	defer source.db.Close()
	var scheduled time.Time
	if err = db.QueryRow("SELECT next_at FROM auto_schedule WHERE enabled LIMIT 1").Scan(&scheduled); err != nil {
		t.Fatal(err)
	}
	fixed := func() time.Time { return scheduled }
	ctx := context.Background()
	early, err := store.QueueDueSchedule(ctx, scheduled.Add(-time.Second))
	if err != nil || early != nil {
		t.Fatal("early trigger", err)
	}
	for i := 0; i < 5; i++ {
		captured, err := captureNextInspection(ctx, store, source, fixed)
		if err != nil || captured == nil {
			t.Fatalf("capture %d: %v", i, err)
		}
		rendered, err := renderNextInspection(ctx, store, fixed)
		if err != nil || rendered == nil {
			t.Fatalf("render %d: %v", i, err)
		}
	}
	duplicate, err := store.QueueDueSchedule(ctx, scheduled)
	if err != nil || duplicate != nil {
		t.Fatal("duplicate trigger", err)
	}
	var count int
	if err = db.QueryRow("SELECT COUNT(*) FROM auto_item WHERE workbook IS NOT NULL").Scan(&count); err != nil || count != 10 {
		t.Fatalf("expected 10 generated workbooks: %d %v", count, err)
	}
}
