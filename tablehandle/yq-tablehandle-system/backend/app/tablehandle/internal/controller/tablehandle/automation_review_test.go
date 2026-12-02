package tablehandle

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestReviewEditsPreservePrintAreaImagesAndFormulas(t *testing.T) {
	const sheet = "Sheet1"
	book := excelize.NewFile()
	defer book.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var picture bytes.Buffer
	must(png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 12, 12))))
	must(book.AddPictureFromBytes(sheet, "D3", &excelize.Picture{Extension: ".png", File: picture.Bytes()}))
	must(book.MergeCell(sheet, "A1", "B1"))
	must(book.SetCellFormula(sheet, "C2", "1+1"))
	must(book.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", Scope: sheet, RefersTo: "Sheet1!$A$1:$F$9"}))
	original, err := book.WriteToBuffer()
	must(err)
	if _, err := applyReviewWorkbookEdits(original.Bytes(), []reviewCellEdit{{Sheet: sheet, Address: "C2", Value: "禁止"}}); err == nil {
		t.Fatal("saved a change to a formula cell")
	}
	if _, err := applyReviewWorkbookEdits(original.Bytes(), []reviewCellEdit{{Sheet: sheet, Address: "B1", Value: "禁止"}}); err == nil {
		t.Fatal("saved a change to a merged child cell")
	}
	updated, err := applyReviewWorkbookEdits(original.Bytes(), []reviewCellEdit{{Sheet: sheet, Address: "B3", Value: "08"}})
	must(err)
	reopened, err := excelize.OpenReader(bytes.NewReader(updated))
	must(err)
	defer reopened.Close()
	value, err := reopened.GetCellValue(sheet, "B3")
	must(err)
	formula, err := reopened.GetCellFormula(sheet, "C2")
	must(err)
	images, err := reopened.GetPictures(sheet, "D3")
	must(err)
	names := reopened.GetDefinedName()
	if value != "08" || formula != "1+1" || len(images) != 1 || !bytes.Equal(images[0].File, picture.Bytes()) || len(names) != 1 || names[0].RefersTo != "Sheet1!$A$1:$F$9" {
		t.Fatalf("saved workbook lost formatting or values: value=%q formula=%q pictures=%d names=%+v", value, formula, len(images), names)
	}
}
