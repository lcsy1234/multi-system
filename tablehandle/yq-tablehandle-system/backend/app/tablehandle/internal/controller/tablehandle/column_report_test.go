package tablehandle

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
)

func TestColumnSourceDatePresentation(t *testing.T) {
	for _, sample := range []struct{ key, value, want string }{
		{"first_exec_time", "46000.5", "2025-12-09 12:00:00"},
		{"stat_date", "46000.5", "2025-12-09"},
		{"task_code", "0008", "0008"},
		{"first_exec_time", "2025-12-09 12:00:00", "2025-12-09 12:00:00"},
	} {
		if got := columnSourceValue(sample.key, sample.value); got != sample.want {
			t.Fatalf("%s: %q != %q", sample.key, got, sample.want)
		}
	}
}

func TestAutomaticAndManualColumnReportsAgreeForSameInput(t *testing.T) {
	const sheet = "Sheet1"
	book := excelize.NewFile()
	defer book.Close()
	for address, value := range map[string]string{"A2": "项目", "A3": "读数", "D2": "签字"} {
		if err := book.SetCellStr(sheet, address, value); err != nil {
			t.Fatal(err)
		}
	}
	original, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	rows := []map[string]string{
		{"factory": "A", "batch": "001", "reading": "08"},
		{"factory": "B", "batch": "001", "reading": "99"},
		{"factory": "A", "batch": "002", "reading": "15"},
		{"factory": "A", "batch": "003", "reading": "20"},
	}
	fields := []string{"factory", "batch", "reading"}
	split, err := report.SplitFactoryReports("factory", []string{"factory"}, []string{"A", "B"}, rows)
	if err != nil {
		t.Fatal(err)
	}
	sheets := []columnReportSheet{{Name: sheet, Width: 4, Height: 3, Rule: report.ColumnRule{
		Mode: "record", Start: "A2", End: "C3", Header: "batch", Lines: map[int]string{3: "reading"},
	}}}
	var auto []inspectionColumnResult
	err = renderInspectionColumns(context.Background(), original.Bytes(), sheets, preparedInspectionRun{fields: fields, records: rows, split: split}, func(result inspectionColumnResult) error {
		auto = append(auto, result)
		return nil
	})
	if err != nil || len(auto) != 2 || auto[0].err != nil || auto[1].err != nil {
		t.Fatalf("automatic workbook generation failed: %v", err)
	}
	directory := t.TempDir()
	const id = "00000000000000000000000000000000"
	if err := os.WriteFile(filepath.Join(directory, "up-"+id+".xlsx"), original.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	manual, err := generateColumnReport(directory, &columnReportRequest{ID: id, Sheets: sheets, Fields: fields, Records: []map[string]string{rows[0], rows[2], rows[3]}})
	if err != nil {
		t.Fatal(err)
	}
	readRows := func(workbook []byte) [][]string {
		t.Helper()
		reopened, err := excelize.OpenReader(bytes.NewReader(workbook))
		if err != nil {
			t.Fatal(err)
		}
		defer reopened.Close()
		rows, err := reopened.GetRows(sheet)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	want := [][]string{nil, {"项目", "001", "002", "003", "签字"}, {"读数", "08", "15", "20"}}
	if got := readRows(auto[0].workbook); !reflect.DeepEqual(got, readRows(manual.Workbook)) || !reflect.DeepEqual(got, want) {
		t.Fatalf("factory A rows = %#v", got)
	}
	if got := readRows(auto[1].workbook); len(got) != 3 || !reflect.DeepEqual(got[2], []string{"读数", "99"}) {
		t.Fatalf("factory B rows = %#v", got)
	}
}
