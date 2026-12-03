package report

import (
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/xuri/excelize/v2"
)

var detailPlaceholder = regexp.MustCompile(`\{[^{}]+\}`)

type DetailRule struct {
	Start    int               `json:"start"`
	End      int               `json:"end"`
	Bindings map[string]string `json:"bindings"`
	Edits    map[string]string `json:"edits,omitempty"`
}

type detailCell struct {
	col, row      int
	text, formula string
	field         string
}

func WriteDetailWorkbook(book *excelize.File, sheet string, rule DetailRule, fields []string, records []map[string]string, width, height int) error {
	glog.Infof(nil, "生成纵向多行明细")
	if rule.Start < 1 || rule.End < rule.Start || rule.End > height || len(records) == 0 || width < 1 {
		return gerror.NewCode(gcode.CodeInvalidParameter, "明细区行号或记录数量无效")
	}
	band := rule.End - rule.Start + 1
	extra := (len(records) - 1) * band
	if height+extra > 12000/width {
		return gerror.NewCode(gcode.CodeInvalidParameter, "明细展开后超过工作表容量")
	}
	cells, err := detailSourceCells(book, sheet, rule, fields, width, height, extra)
	if err != nil {
		return err
	}
	if extra > 0 {
		printAreas := detailPrintAreas(book, sheet)
		if err := expandDetailBand(book, sheet, rule, band, extra); err != nil {
			return err
		}
		if err := restoreDetailPrintAreas(book, printAreas, rule, extra); err != nil {
			return err
		}
	}
	for _, cell := range cells {
		switch {
		case cell.row >= rule.Start && cell.row <= rule.End:
			for index, record := range records {
				if err := writeDetailCell(book, sheet, cell, []map[string]string{record}, rule.End, extra, index*band, index*band); err != nil {
					return err
				}
			}
		default:
			shift := 0
			if cell.row > rule.End {
				shift = extra
			}
			if err := writeDetailCell(book, sheet, cell, records, rule.End, extra, shift, 0); err != nil {
				return err
			}
		}
	}
	return nil
}

func detailSourceCells(book *excelize.File, sheet string, rule DetailRule, fields []string, width, height, extra int) ([]detailCell, error) {
	if err := validateDetailBindings(rule, fields, width, height); err != nil {
		return nil, err
	}
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return nil, err
	}
	covered := map[[2]int]bool{}
	for _, merge := range merges {
		left, top, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
		right, bottom, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
		for row := top; row <= min(bottom, height); row++ {
			for col := left; col <= min(right, width); col++ {
				if row != top || col != left {
					covered[[2]int{col, row}] = true
				}
			}
		}
	}
	var cells []detailCell
	for row := 1; row <= height; row++ {
		for col := 1; col <= width; col++ {
			address, _ := excelize.CoordinatesToCellName(col, row)
			if covered[[2]int{col, row}] {
				continue
			}
			formula, err := book.GetCellFormula(sheet, address)
			if err != nil {
				return nil, err
			}
			edit, hasEdit := rule.Edits[address]
			field := rule.Bindings[address]
			if formula != "" {
				if hasEdit || field != "" {
					return nil, gerror.NewCodef(gcode.CodeInvalidParameter, "%s 公式格不能绑定或修改", address)
				}
				if extra > 0 {
					if _, err := detailFormula(formula, rule.End, extra, 0, row > rule.End); err != nil {
						return nil, err
					}
					cells = append(cells, detailCell{col: col, row: row, formula: formula})
				}
				continue
			}
			text, err := book.GetCellValue(sheet, address)
			if err != nil {
				return nil, err
			}
			if hasEdit {
				text = edit
			}
			if hasEdit || field != "" || detailPlaceholder.MatchString(text) {
				cells = append(cells, detailCell{col: col, row: row, text: text, field: field})
			}
		}
	}
	return cells, nil
}

func validateDetailBindings(rule DetailRule, fields []string, width, height int) error {
	allowed := map[string]bool{}
	for _, field := range fields {
		allowed[field] = true
	}
	for _, values := range []map[string]string{rule.Bindings, rule.Edits} {
		for address := range values {
			col, row, err := excelize.CellNameToCoordinates(address)
			canonical, _ := excelize.CoordinatesToCellName(col, row)
			if err != nil || canonical != address || col > width || row > height {
				return gerror.NewCodef(gcode.CodeInvalidParameter, "%s 明细绑定或调整位置无效", address)
			}
		}
	}
	for _, field := range rule.Bindings {
		if !allowed[field] {
			return gerror.NewCode(gcode.CodeInvalidParameter, "明细绑定的字段不存在")
		}
	}
	return nil
}

func expandDetailBand(book *excelize.File, sheet string, rule DetailRule, band, extra int) error {
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return err
	}
	prototype := make([]excelize.MergeCell, 0)
	for _, merge := range merges {
		_, top, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
		_, bottom, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
		if top < rule.Start && bottom >= rule.Start || top <= rule.End && bottom > rule.End {
			return gerror.NewCodef(gcode.CodeInvalidParameter, "合并区域 %s:%s 跨越明细区边界", merge.GetStartAxis(), merge.GetEndAxis())
		}
		if top >= rule.Start && bottom <= rule.End {
			prototype = append(prototype, merge)
		}
	}
	for _, merge := range prototype {
		if err := book.UnmergeCell(sheet, merge.GetStartAxis(), merge.GetEndAxis()); err != nil {
			return err
		}
	}
	for offset := band; offset <= extra; offset += band {
		for row := rule.Start; row <= rule.End; row++ {
			if err := book.DuplicateRowTo(sheet, row, row+offset); err != nil {
				return err
			}
		}
	}
	for offset := 0; offset <= extra; offset += band {
		for _, merge := range prototype {
			left, top, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
			right, bottom, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
			from, _ := excelize.CoordinatesToCellName(left, top+offset)
			to, _ := excelize.CoordinatesToCellName(right, bottom+offset)
			if err := book.MergeCell(sheet, from, to); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeDetailCell(book *excelize.File, sheet string, cell detailCell, records []map[string]string, end, extra, shift, offset int) error {
	address, _ := excelize.CoordinatesToCellName(cell.col, cell.row+shift)
	if cell.formula != "" {
		formula, err := detailFormula(cell.formula, end, extra, offset, cell.row > end)
		if err != nil {
			return err
		}
		return book.SetCellFormula(sheet, address, formula)
	}
	markers := detailPlaceholder.FindAllString(cell.text, -1)
	if len(markers) > 0 {
		for _, marker := range markers[1:] {
			if marker != markers[0] {
				return gerror.NewCodef(gcode.CodeInvalidParameter, "%s 含不同变量，请拆分后绑定", address)
			}
		}
	}
	if cell.field == "" && len(markers) == 0 {
		return book.SetCellStr(sheet, address, cell.text)
	}
	seen := map[string]bool{}
	values := []string{}
	for _, record := range records {
		if value := record[cell.field]; value != "" && !seen[value] && cell.field != "" {
			seen[value] = true
			values = append(values, value)
		}
	}
	text := strings.Join(values, "、")
	if len(markers) > 0 {
		text = strings.ReplaceAll(cell.text, markers[0], text)
	}
	return book.SetCellStr(sheet, address, text)
}
