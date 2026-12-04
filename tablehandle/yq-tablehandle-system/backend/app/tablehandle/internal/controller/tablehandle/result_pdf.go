package tablehandle

import (
	"bytes"
	"context"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
	"github.com/xuri/excelize/v2"
)

// Long inspection descriptions must remain readable on the printable copy.
func wrapPrintedCells(book *excelize.File, sheet string, columns [][]string) error {
	wrapped := make(map[int]int)
	for index, values := range columns {
		column, err := excelize.ColumnNumberToName(index + 1)
		if err != nil {
			return err
		}
		width, err := book.GetColWidth(sheet, column)
		if err != nil {
			return err
		}
		if width <= 0 {
			continue
		}
		for row, value := range values {
			span := runewidth.StringWidth(value)
			if float64(span) <= width*0.82 {
				continue
			}
			cell, err := excelize.CoordinatesToCellName(index+1, row+1)
			if err != nil {
				return err
			}
			id, err := book.GetCellStyle(sheet, cell)
			if err != nil {
				return err
			}
			printID, ok := wrapped[id]
			if !ok {
				style, err := book.GetStyle(id)
				if err != nil {
					return err
				}
				if style.Alignment == nil {
					style.Alignment = &excelize.Alignment{}
				}
				style.Alignment.WrapText = true
				printID, err = book.NewStyle(style)
				if err != nil {
					return err
				}
				wrapped[id] = printID
			}
			if err := book.SetCellStyle(sheet, cell, cell, printID); err != nil {
				return err
			}
			height, err := book.GetRowHeight(sheet, row+1)
			if err != nil {
				return err
			}
			needed := min(409.0, 18*math.Ceil(float64(span)/(width*0.82))+5)
			if needed > height {
				if err := book.SetRowHeight(sheet, row+1, needed); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func resultPDF(ctx context.Context, workbook []byte, orientation string) ([]byte, error) {
	if orientation != "landscape" && orientation != "portrait" {
		return nil, apiError{400, "请选择横向或纵向"}
	}
	dir, err := os.MkdirTemp("", "inspection-print-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	book, err := excelize.OpenReader(bytes.NewReader(workbook), openOptions)
	if err != nil {
		return nil, err
	}
	defer book.Close()
	a4, tall, fit := 9, 0, true
	for _, sheet := range book.GetSheetList() {
		cols, err := book.GetCols(sheet)
		if err != nil {
			return nil, err
		}
		if err := wrapPrintedCells(book, sheet, cols); err != nil {
			return nil, err
		}
		wide := 1
		if len(cols) > 7 {
			// Keep repeated reading columns large enough to read on paper.
			perPage := 3
			if orientation == "landscape" {
				perPage = 5
			}
			wide = (len(cols) - 1 + perPage - 1) / perPage
			hasTitles := false
			for _, name := range book.GetDefinedName() {
				if name.Name == "_xlnm.Print_Titles" && name.Scope == sheet {
					hasTitles = true
					break
				}
			}
			if !hasTitles {
				reference := "'" + strings.ReplaceAll(sheet, "'", "''") + "'!$A:$A"
				if err = book.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", Scope: sheet, RefersTo: reference}); err != nil {
					return nil, err
				}
			}
		}
		if err := book.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit}); err != nil {
			return nil, err
		}
		if err := book.SetPageLayout(sheet, &excelize.PageLayoutOptions{Size: &a4, Orientation: &orientation, FitToWidth: &wide, FitToHeight: &tall}); err != nil {
			return nil, err
		}
	}
	path := filepath.Join(dir, "report.xlsx")
	if err = book.SaveAs(path); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	profile := url.URL{Scheme: "file", Path: filepath.Join(dir, "profile")}
	cmd := exec.CommandContext(ctx, "soffice", "-env:UserInstallation="+profile.String(), "--headless", "--convert-to", "pdf:calc_pdf_Export", "--outdir", dir, path)
	if runtime.GOOS == "darwin" {
		fonts := filepath.Join(profile.Path, "user", "fonts")
		if err = os.MkdirAll(fonts, 0700); err != nil {
			return nil, err
		}
		for _, font := range []string{"/System/Library/Fonts/PingFang.ttc", "/System/Library/Fonts/Supplemental/Arial Unicode.ttf"} {
			if _, err := os.Stat(font); err == nil {
				if err = os.Symlink(font, filepath.Join(fonts, filepath.Base(font))); err != nil {
					return nil, err
				}
			}
		}
		cmd.Env = append(os.Environ(), "SAL_FONTPATH_PRIVATE="+fonts)
	}
	if err = cmd.Run(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, "report.pdf"))
}
