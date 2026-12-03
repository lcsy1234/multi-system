package report

import (
	"strconv"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestDetailWorkbookCopiesTwoRowRecordAndMovesFooter(t *testing.T) {
	const sheet = "Sheet1"
	book := excelize.NewFile()
	defer book.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for address, value := range map[string]string{"A1": "线别：{线别}", "A3": "设备", "B3": "{项目}", "B4": "{测量}", "A5": "签字"} {
		must(book.SetCellStr(sheet, address, value))
	}
	must(book.MergeCell(sheet, "A1", "C1"))
	must(book.MergeCell(sheet, "A3", "A4"))
	must(book.SetRowHeight(sheet, 4, 36))
	style, err := book.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	must(err)
	must(book.SetCellStyle(sheet, "B4", "B4", style))
	must(book.SetCellFormula(sheet, "C3", `LEN(B3)+LEN("B3")+$D$1`))
	must(book.SetCellFormula(sheet, "C5", "SUM(C3:C4)"))
	must(book.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", Scope: sheet, RefersTo: "Sheet1!$A$1:$D$5"}))
	rule := DetailRule{Start: 3, End: 4, Bindings: map[string]string{"B3": "name", "B4": "value"}, Edits: map[string]string{"A1": "线别：四川一线"}}
	records := []map[string]string{{"name": "甲", "value": "12"}, {"name": "乙", "value": "08"}}
	must(WriteDetailWorkbook(book, sheet, rule, []string{"name", "value"}, records, 4, 5))
	for address, want := range map[string]string{"A1": "线别：四川一线", "B3": "甲", "B4": "12", "B5": "乙", "B6": "08", "A7": "签字"} {
		got, err := book.GetCellValue(sheet, address)
		must(err)
		if got != want {
			t.Fatalf("%s = %q, want %q", address, got, want)
		}
	}
	for address, want := range map[string]string{"C5": `LEN(B5)+LEN("B3")+$D$1`, "C7": "SUM(C3:C6)"} {
		got, err := book.GetCellFormula(sheet, address)
		must(err)
		if got != want {
			t.Fatalf("%s formula = %q, want %q", address, got, want)
		}
	}
	merges, err := book.GetMergeCells(sheet)
	must(err)
	if len(merges) != 3 || merges[2].GetStartAxis() != "A5" || merges[2].GetEndAxis() != "A6" {
		t.Fatalf("merges = %+v", merges)
	}
	height, err := book.GetRowHeight(sheet, 6)
	must(err)
	copiedStyle, err := book.GetCellStyle(sheet, "B6")
	must(err)
	if height != 36 || copiedStyle != style {
		t.Fatalf("row formatting = %v, style = %v", height, copiedStyle)
	}
	if names := book.GetDefinedName(); len(names) != 1 || names[0].RefersTo != "Sheet1!$A$1:$D$7" {
		t.Fatalf("print area = %+v", names)
	}
}

func BenchmarkDetailWorkbook1000(b *testing.B) {
	rows := make([]map[string]string, 1000)
	for index := range rows {
		rows[index] = map[string]string{"task": strconv.Itoa(index + 1), "measurement": "08"}
	}
	rule := DetailRule{Start: 3, End: 4, Bindings: map[string]string{"B3": "task", "B4": "measurement"}}
	b.ReportAllocs()
	for iteration := 0; iteration < b.N; iteration++ {
		book := excelize.NewFile()
		for address, value := range map[string]string{"A1": "模板", "A3": "设备", "B3": "{任务}", "B4": "{测量}", "A5": "签字"} {
			if err := book.SetCellStr("Sheet1", address, value); err != nil {
				book.Close()
				b.Fatal(err)
			}
		}
		err := WriteDetailWorkbook(book, "Sheet1", rule, []string{"task", "measurement"}, rows, 4, 5)
		if err != nil {
			book.Close()
			b.Fatal(err)
		}
		buffer, err := book.WriteToBuffer()
		book.Close()
		if err != nil {
			b.Fatal(err)
		}
		b.ReportMetric(float64(buffer.Len()), "xlsx-bytes")
	}
}

func TestDetailWorkbookRejectsMergeAcrossBand(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.MergeCell("Sheet1", "A4", "A5"); err != nil {
		t.Fatal(err)
	}
	rows := []map[string]string{{"name": "甲"}, {"name": "乙"}}
	rule := DetailRule{Start: 3, End: 4, Bindings: map[string]string{"B3": "name"}}
	if err := WriteDetailWorkbook(book, "Sheet1", rule, []string{"name"}, rows, 3, 5); err == nil {
		t.Fatal("accepted a merge that crosses the detail band")
	}
}
