package report

import (
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestColumnRecordBlockCopiesTwoColumnsAndMovesFixedArea(t *testing.T) {
	const sheet = "Sheet1"
	book := excelize.NewFile()
	defer book.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for cell, value := range map[string]string{"A2": "项目", "B2": "{批次}", "A3": "读数", "B3": "{结果}", "D2": "固定备注"} {
		must(book.SetCellStr(sheet, cell, value))
	}
	must(book.MergeCell(sheet, "B2", "C2"))
	must(book.MergeCell(sheet, "A1", "C1"))
	must(book.SetCellFormula(sheet, "C3", `LEN(B3)+LEN("B3")+$A$1`))
	must(book.SetColWidth(sheet, "B", "B", 17))
	must(book.SetColWidth(sheet, "C", "C", 23))
	style, err := book.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	must(err)
	must(book.SetCellStyle(sheet, "B3", "B3", style))
	rule := ColumnRule{Mode: "block", Start: "A2", End: "C3", BlockWidth: 2, BlockBindings: map[string]string{"B2": "batch", "B3": "value"}}
	records := []map[string]string{{"batch": "T1", "value": "08"}, {"batch": "T2", "value": "10"}}
	plan, err := WriteColumnWorkbook(book, sheet, rule, []string{"batch", "value"}, records, 4, 3)
	must(err)
	if plan.Columns != 4 || plan.Width != 6 {
		t.Fatalf("plan = %+v", plan)
	}
	for address, expected := range map[string]string{"B2": "T1", "D2": "T2", "B3": "08", "D3": "10", "F2": "固定备注"} {
		value, err := book.GetCellValue(sheet, address)
		must(err)
		if value != expected {
			t.Fatalf("%s = %q, want %q", address, value, expected)
		}
	}
	formula, err := book.GetCellFormula(sheet, "E3")
	must(err)
	if formula != `LEN(D3)+LEN("B3")+$A$1` {
		t.Fatalf("cloned formula = %q", formula)
	}
	merges, err := book.GetMergeCells(sheet)
	must(err)
	ranges := map[string]bool{}
	for _, merge := range merges {
		ranges[merge.GetStartAxis()+":"+merge.GetEndAxis()] = true
	}
	if len(merges) != 3 || !ranges["A1:E1"] || !ranges["B2:C2"] || !ranges["D2:E2"] {
		t.Fatalf("merged ranges = %+v", merges)
	}
	widths := map[string]float64{"D": 17, "E": 23}
	for column, want := range widths {
		width, err := book.GetColWidth(sheet, column)
		must(err)
		if width != want {
			t.Fatalf("column %s width = %v", column, width)
		}
	}
	copiedStyle, err := book.GetCellStyle(sheet, "D3")
	must(err)
	if copiedStyle != style {
		t.Fatalf("copied style = %d, want %d", copiedStyle, style)
	}
	must(WriteReportConditions(book, sheet, []ReportCondition{{
		Range: "B3", Mode: "text", Value: "08", Color: "#C6EFCE",
	}}, ConditionShift{CopyColumn: 2, InsertAfter: 3, ExtraColumns: 2, ColumnBlockWidth: 2}, 4, 3))
	rules, err := book.GetConditionalFormats(sheet)
	must(err)
	if len(rules["B3:B3"]) != 1 || len(rules["D3:D3"]) != 1 || len(rules) != 2 {
		t.Fatalf("conditions = %+v", rules)
	}
}

func TestColumnRecordBlockRejectsMergeIntoFixedArea(t *testing.T) {
	const sheet = "Sheet1"
	book := excelize.NewFile()
	defer book.Close()
	if err := book.MergeCell(sheet, "C2", "D2"); err != nil {
		t.Fatal(err)
	}
	rule := ColumnRule{Mode: "block", Start: "A2", End: "C3", BlockWidth: 2, BlockBindings: map[string]string{"B2": "batch"}}
	records := []map[string]string{{"batch": "T1"}, {"batch": "T2"}}
	if _, err := WriteColumnWorkbook(book, sheet, rule, []string{"batch"}, records, 4, 3); err == nil {
		t.Fatal("column block accepted a merge into the fixed region")
	}
}
