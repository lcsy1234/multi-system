package report

import (
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/xuri/excelize/v2"
)

var columnPlaceholder = regexp.MustCompile(`^\{[^{}]+\}$`)

func WriteColumnWorkbook(book *excelize.File, sheet string, rule ColumnRule, fields []string, records []map[string]string, width, height int) (ColumnPlan, error) {
	if rule.Mode == "block" {
		return writeColumnRecordBlock(book, sheet, rule, fields, records, width, height)
	}
	plan, err := PlanColumns(rule, fields, records, width, height)
	if err != nil {
		return ColumnPlan{}, err
	}
	firstCol, firstRow, err := excelize.CellNameToCoordinates(rule.Start)
	if err != nil {
		return ColumnPlan{}, err
	}
	lastCol, lastRow, err := excelize.CellNameToCoordinates(rule.End)
	if err != nil {
		return ColumnPlan{}, err
	}
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return ColumnPlan{}, err
	}
	for _, merge := range merges {
		left, top, err := excelize.CellNameToCoordinates(merge.GetStartAxis())
		if err != nil {
			return ColumnPlan{}, err
		}
		right, bottom, err := excelize.CellNameToCoordinates(merge.GetEndAxis())
		if err != nil {
			return ColumnPlan{}, err
		}
		if right > firstCol && left <= lastCol && bottom >= firstRow && top <= lastRow {
			return ColumnPlan{}, gerror.NewCode(gcode.CodeInvalidParameter, "动态列可写区域含合并单元格，请重新框选")
		}
	}
	for row := firstRow; row <= lastRow; row++ {
		for col := firstCol + 1; col <= lastCol; col++ {
			address, err := excelize.CoordinatesToCellName(col, row)
			if err != nil {
				return ColumnPlan{}, err
			}
			formula, err := book.GetCellFormula(sheet, address)
			if err != nil {
				return ColumnPlan{}, err
			}
			value, err := book.GetCellValue(sheet, address)
			if err != nil {
				return ColumnPlan{}, err
			}
			if formula != "" || (strings.TrimSpace(value) != "" && !columnPlaceholder.MatchString(strings.TrimSpace(value))) {
				return ColumnPlan{}, gerror.NewCodef(gcode.CodeInvalidParameter, "%s 含固定内容或公式，请重新框选可写区域", address)
			}
		}
	}
	sourceColumn, err := excelize.ColumnNumberToName(firstCol + 1)
	if err != nil {
		return ColumnPlan{}, err
	}
	columnWidth, err := book.GetColWidth(sheet, sourceColumn)
	if err != nil {
		return ColumnPlan{}, err
	}
	extra := plan.Width - width
	if extra > 0 {
		insertAt, err := excelize.ColumnNumberToName(lastCol + 1)
		if err != nil {
			return ColumnPlan{}, err
		}
		if err = book.InsertCols(sheet, insertAt, extra); err != nil {
			return ColumnPlan{}, err
		}
		for _, merge := range merges {
			left, top, err := excelize.CellNameToCoordinates(merge.GetStartAxis())
			if err != nil {
				return ColumnPlan{}, err
			}
			right, bottom, err := excelize.CellNameToCoordinates(merge.GetEndAxis())
			if err != nil {
				return ColumnPlan{}, err
			}
			if bottom < firstRow && right == lastCol {
				start, _ := excelize.CoordinatesToCellName(left, top)
				end, _ := excelize.CoordinatesToCellName(right+extra, bottom)
				if err = book.UnmergeCell(sheet, merge.GetStartAxis(), merge.GetEndAxis()); err != nil {
					return ColumnPlan{}, err
				}
				if err = book.MergeCell(sheet, start, end); err != nil {
					return ColumnPlan{}, err
				}
			}
		}
	}
	for column := lastCol + 1; column <= lastCol+extra; column++ {
		name, err := excelize.ColumnNumberToName(column)
		if err != nil {
			return ColumnPlan{}, err
		}
		if err = book.SetColWidth(sheet, name, name, columnWidth); err != nil {
			return ColumnPlan{}, err
		}
	}
	for row := 1; extra > 0 && row <= lastRow; row++ {
		source, err := excelize.CoordinatesToCellName(firstCol+1, row)
		if err != nil {
			return ColumnPlan{}, err
		}
		from, err := excelize.CoordinatesToCellName(lastCol+1, row)
		if err != nil {
			return ColumnPlan{}, err
		}
		to, err := excelize.CoordinatesToCellName(lastCol+extra, row)
		if err != nil {
			return ColumnPlan{}, err
		}
		style, err := book.GetCellStyle(sheet, source)
		if err != nil {
			return ColumnPlan{}, err
		}
		if err = book.SetCellStyle(sheet, from, to, style); err != nil {
			return ColumnPlan{}, err
		}
	}
	for address, value := range plan.Values {
		if err = book.SetCellStr(sheet, address, value); err != nil {
			return ColumnPlan{}, err
		}
	}
	return plan, nil
}
