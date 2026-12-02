package report

import (
	"bytes"
	"strconv"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestColumnWorkbookRoundTrip(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(book.SetCellStr("Sheet1", "D2", "保留"))
	check(book.MergeCell("Sheet1", "A1", "D1"))
	check(book.SetCellFormula("Sheet1", "D5", "SUM(A5:C5)"))
	check(book.SetColWidth("Sheet1", "C", "C", 23))
	check(book.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", Scope: "Sheet1", RefersTo: "Sheet1!$A$1:$D$5"}))
	style, err := book.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFFF00"}}})
	check(err)
	check(book.SetCellStyle("Sheet1", "C2", "C4", style))
	rule := ColumnRule{Mode: "batch", Start: "B2", End: "C4", Header: "batch", Item: "item", Value: "value", Lines: map[int]string{3: "P", 4: "T"}}
	records := []map[string]string{{"batch": "Y", "item": "T", "value": "08"}, {"batch": "X", "item": "P", "value": "=1+1"}, {"batch": "Y", "item": "P", "value": "6"}}
	_, err = WriteColumnWorkbook(book, "Sheet1", rule, []string{"batch", "item", "value"}, records, 4, 5)
	check(err)
	buffer, err := book.WriteToBuffer()
	check(err)
	output, err := excelize.OpenReader(bytes.NewReader(buffer.Bytes()))
	check(err)
	defer output.Close()
	for address, expected := range map[string]string{"C4": "08", "E2": "保留", "D3": "=1+1", "D4": ""} {
		value, err := output.GetCellValue("Sheet1", address)
		check(err)
		if value != expected {
			t.Fatalf("%s got %q want %q", address, value, expected)
		}
	}
	formula, err := output.GetCellFormula("Sheet1", "D3")
	check(err)
	if formula != "" {
		t.Fatal("source text became formula")
	}
	formula, err = output.GetCellFormula("Sheet1", "E5")
	check(err)
	if formula != "SUM(A5:C5)" {
		t.Fatal("footer formula changed")
	}
	actualStyle, err := output.GetCellStyle("Sheet1", "D3")
	check(err)
	if actualStyle != style {
		t.Fatal("appended column lost style")
	}
	width, err := output.GetColWidth("Sheet1", "D")
	check(err)
	if width != 23 {
		t.Fatal("appended column lost width")
	}
	merges, err := output.GetMergeCells("Sheet1")
	check(err)
	if len(merges) != 1 || merges[0].GetEndAxis() != "E1" {
		t.Fatal("header merge changed")
	}
	if names := output.GetDefinedName(); len(names) != 1 || names[0].RefersTo != "Sheet1!$A$1:$E$5" {
		t.Fatalf("print area: %+v", names)
	}
}

func BenchmarkColumnWorkbook(b *testing.B) {
	for _, count := range []int{100, 1000} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			records := make([]map[string]string, count)
			for index := range records {
				records[index] = map[string]string{"batch": strconv.Itoa(index), "value": "08"}
			}
			rule := ColumnRule{Mode: "record", Start: "A1", End: "C3", Header: "batch", Lines: map[int]string{2: "value", 3: "value"}}
			b.ReportAllocs()
			b.ResetTimer()
			for iteration := 0; iteration < b.N; iteration++ {
				book := excelize.NewFile()
				if _, err := WriteColumnWorkbook(book, "Sheet1", rule, []string{"batch", "value"}, records, 3, 3); err != nil {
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
		})
	}
}
