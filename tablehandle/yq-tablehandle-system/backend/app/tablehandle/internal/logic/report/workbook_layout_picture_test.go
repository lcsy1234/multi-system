package report

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestWorkbookExpansionMovesFixedPictureAndPrintArea(t *testing.T) {
	const sheet = "Sheet1"
	var imageBytes bytes.Buffer
	picture := image.NewRGBA(image.Rect(0, 0, 16, 16))
	picture.Set(3, 5, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&imageBytes, picture); err != nil {
		t.Fatal(err)
	}
	fields := []string{"code"}
	records := []map[string]string{{"code": "007"}, {"code": "008"}, {"code": "009"}}
	for _, scenario := range []struct {
		name, anchor, wantAnchor, wantArea string
		write                              func(*excelize.File) error
	}{
		{"固定右栏", "D2", "F2", "Sheet1!$A$1:$F$5", func(book *excelize.File) error {
			rule := ColumnRule{Mode: "record", Start: "A1", End: "B3", Header: "code", Lines: map[int]string{2: "code", 3: "code"}}
			_, err := WriteColumnWorkbook(book, sheet, rule, fields, records, 4, 5)
			return err
		}},
		{"固定表尾", "A5", "A9", "Sheet1!$A$1:$D$9", func(book *excelize.File) error {
			rule := DetailRule{Start: 2, End: 3, Bindings: map[string]string{"B2": "code", "B3": "code"}}
			return WriteDetailWorkbook(book, sheet, rule, fields, records, 4, 5)
		}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			book := excelize.NewFile()
			defer book.Close()
			check(book.AddPictureFromBytes(sheet, scenario.anchor, &excelize.Picture{
				Extension: ".png", File: imageBytes.Bytes(), Format: &excelize.GraphicOptions{
					Positioning: "twoCell", OffsetX: 3, OffsetY: 4,
				},
			}))
			check(book.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Area", Scope: sheet, RefersTo: "Sheet1!$A$1:$D$5"}))
			landscape := "landscape"
			fit := 1
			check(book.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &landscape, FitToWidth: &fit, FitToHeight: &fit}))
			check(scenario.write(book))
			buffer, err := book.WriteToBuffer()
			check(err)
			output, err := excelize.OpenReader(bytes.NewReader(buffer.Bytes()))
			check(err)
			defer output.Close()
			images, err := output.GetPictures(sheet, scenario.wantAnchor)
			check(err)
			if len(images) != 1 || !bytes.Equal(images[0].File, imageBytes.Bytes()) {
				t.Fatalf("图片未完整位移到 %s", scenario.wantAnchor)
			}
			if names := output.GetDefinedName(); len(names) != 1 || names[0].RefersTo != scenario.wantArea {
				t.Fatalf("打印区域：%v", names)
			}
			layout, err := output.GetPageLayout(sheet)
			check(err)
			if layout.Orientation == nil || *layout.Orientation != landscape || layout.FitToWidth == nil ||
				*layout.FitToWidth != fit || layout.FitToHeight == nil || *layout.FitToHeight != fit {
				t.Fatalf("打印方向或缩放丢失：%+v", layout)
			}
		})
	}
}
