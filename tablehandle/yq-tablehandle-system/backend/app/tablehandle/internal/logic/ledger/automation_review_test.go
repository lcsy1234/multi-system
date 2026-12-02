package ledger

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
)

func checkAutomationReview(t *testing.T, store Store, jobID, group string) {
	t.Helper()
	ctx := context.Background()
	read := func(revision int) AutomationReview {
		t.Helper()
		review, err := store.AutomationReview(ctx, []string{"A"}, jobID, group, revision)
		if err != nil {
			t.Fatal(err)
		}
		return review
	}
	change := func(input AutomationReviewChange) AutomationReview {
		t.Helper()
		result, err := store.ChangeAutomationReview(ctx, []string{"A"}, jobID, group, "核对员", input)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	initial := read(0)
	if initial.Revision != 1 || initial.Version != 0 || string(initial.Workbook) != "first" {
		t.Fatalf("initial revision = %+v", initial)
	}
	save := AutomationReviewChange{Revision: 1, Version: 0, Workbook: []byte("manual edit")}
	if _, err := store.ChangeAutomationReview(ctx, []string{"B"}, jobID, group, "外厂", save); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unauthorized review = %v", err)
	}
	edited := change(save)
	if edited.Version != 1 || edited.State != consts.ReportItemReview {
		t.Fatalf("saved = %+v", edited)
	}
	if _, err := store.ChangeAutomationReview(ctx, []string{"A"}, jobID, group, "核对员", save); !errors.Is(err, Conflict) {
		t.Fatalf("stale save = %v", err)
	}
	final := change(AutomationReviewChange{Revision: 1, Version: 1, Confirm: true})
	if final.State != consts.ReportItemConfirmed || final.Actor != "核对员" || final.ConfirmedAt == nil {
		t.Fatalf("confirmed = %+v", final)
	}
	draft := change(AutomationReviewChange{Revision: 1, Version: final.Version, Amendment: "更正签字"})
	if draft.Revision != 2 || draft.State != consts.ReportItemReview || string(draft.Workbook) != "manual edit" {
		t.Fatalf("amendment = %+v", draft)
	}
	change(AutomationReviewChange{Revision: 2, Version: draft.Version, Workbook: []byte("new edit")})
	historical := read(1)
	if historical.State != consts.ReportItemConfirmed || string(historical.Workbook) != "manual edit" || historical.Actor != "核对员" {
		t.Fatalf("confirmed version changed = %+v", historical)
	}
}
