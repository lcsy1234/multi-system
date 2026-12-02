package report

import (
	"bytes"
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
	for address, expected := range map[string]string{"C4": "08", "D2": "保留", "E3": "=1+1", "E4": ""} {
		value, err := output.GetCellValue("Sheet1", address)
		check(err)
		if value != expected {
			t.Fatalf("%s got %q want %q", address, value, expected)
		}
	}
	formula, err := output.GetCellFormula("Sheet1", "E3")
	check(err)
	if formula != "" {
		t.Fatal("source text became formula")
	}
	formula, err = output.GetCellFormula("Sheet1", "D5")
	check(err)
	if formula != "SUM(A5:C5)" {
		t.Fatal("footer formula changed")
	}
	actualStyle, err := output.GetCellStyle("Sheet1", "E3")
	check(err)
	if actualStyle != style {
		t.Fatal("appended column lost style")
	}
	width, err := output.GetColWidth("Sheet1", "E")
	check(err)
	if width != 23 {
		t.Fatal("appended column lost width")
	}
	merges, err := output.GetMergeCells("Sheet1")
	check(err)
	if len(merges) != 1 || merges[0].GetEndAxis() != "D1" {
		t.Fatal("header merge changed")
	}
}
