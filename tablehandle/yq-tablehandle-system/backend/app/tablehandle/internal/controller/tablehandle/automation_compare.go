package tablehandle

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

type automationCellDifference struct {
	Sheet   string `json:"sheet"`
	Address string `json:"address"`
	Before  string `json:"before"`
	After   string `json:"after"`
}

type automationComparison struct {
	Kind     string                     `json:"kind"`
	ParentID string                     `json:"parentId"`
	Total    int                        `json:"total"`
	Cells    []automationCellDifference `json:"cells"`
}

func compareAutomationJob(ctx context.Context, store ledger.Store, child, key string, actor automationPrincipal) (automationComparison, error) {
	if !archiveID.MatchString(key) {
		return automationComparison{}, apiError{400, "拆表组合编号无效"}
	}
	job, err := store.AutomationJob(ctx, child)
	if err != nil {
		return automationComparison{}, err
	}
	if job.ParentID == "" {
		return automationComparison{}, sql.ErrNoRows
	}
	older, olderErr := store.AuthorizedAutomationResult(ctx, actor.Factories, job.ParentID, key)
	newer, newerErr := store.AuthorizedAutomationResult(ctx, actor.Factories, child, key)
	if olderErr != nil && !errors.Is(olderErr, sql.ErrNoRows) {
		return automationComparison{}, olderErr
	}
	if newerErr != nil && !errors.Is(newerErr, sql.ErrNoRows) {
		return automationComparison{}, newerErr
	}
	if olderErr != nil && newerErr != nil {
		return automationComparison{}, sql.ErrNoRows
	}
	view := automationComparison{ParentID: job.ParentID, Cells: []automationCellDifference{}}
	switch {
	case job.State != consts.ReportJobDone && job.State != consts.ReportJobPartial && job.State != consts.ReportJobFailed:
		view.Kind = "pending"
	case olderErr != nil && newer.HasWorkbook:
		view.Kind = "added"
	case newerErr != nil && older.HasWorkbook:
		view.Kind = "removed"
	case !older.HasWorkbook || !newer.HasWorkbook:
		view.Kind = "unavailable"
	default:
		before, err := store.AutomationReview(ctx, actor.Factories, older.JobID, older.GroupKey, 0)
		if err != nil {
			return view, err
		}
		after, err := store.AutomationReview(ctx, actor.Factories, newer.JobID, newer.GroupKey, 0)
		if err != nil {
			return view, err
		}
		view.Total, view.Cells, err = diffAutomationWorkbook(before.Workbook, after.Workbook)
		view.Kind = "same"
		if view.Total != 0 {
			view.Kind = "changed"
		}
		return view, err
	}
	return view, nil
}

func diffAutomationWorkbook(beforeBytes, afterBytes []byte) (int, []automationCellDifference, error) {
	before, err := excelize.OpenReader(bytes.NewReader(beforeBytes), openOptions)
	if err != nil {
		return 0, nil, err
	}
	defer before.Close()
	after, err := excelize.OpenReader(bytes.NewReader(afterBytes), openOptions)
	if err != nil {
		return 0, nil, err
	}
	defer after.Close()
	names := append(before.GetSheetList(), after.GetSheetList()...)
	slices.Sort(names)
	changes := []automationCellDifference{}
	total := 0
	for _, name := range slices.Compact(names) {
		oldRows, err := automationWorkbookRows(before, name)
		if err != nil {
			return 0, nil, err
		}
		newRows, err := automationWorkbookRows(after, name)
		if err != nil {
			return 0, nil, err
		}
		for row := range max(len(oldRows), len(newRows)) {
			prev, next := rowAt(oldRows, row), rowAt(newRows, row)
			for col := range max(len(prev), len(next)) {
				old, value := automationRowValue(prev, col), automationRowValue(next, col)
				if old == value {
					continue
				}
				total++
				if len(changes) < 100 {
					address, _ := excelize.CoordinatesToCellName(col+1, row+1)
					changes = append(changes, automationCellDifference{Sheet: name, Address: address, Before: old, After: value})
				}
			}
		}
	}
	return total, changes, nil
}

func automationWorkbookRows(book *excelize.File, name string) ([][]string, error) {
	index, err := book.GetSheetIndex(name)
	if err != nil || index < 0 {
		return nil, err
	}
	return book.GetRows(name, excelize.Options{RawCellValue: true})
}

func rowAt(rows [][]string, index int) []string {
	if index >= len(rows) {
		return nil
	}
	return rows[index]
}

func automationRowValue(row []string, index int) string {
	if index >= len(row) {
		return ""
	}
	return row[index]
}
