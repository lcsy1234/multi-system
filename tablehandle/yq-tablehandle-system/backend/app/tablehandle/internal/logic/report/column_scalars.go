package report

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

type Scalar struct {
	Field string  `json:"field,omitempty"`
	Text  *string `json:"text,omitempty"`
}

func WriteColumnScalars(book *excelize.File, sheet string, rule ColumnRule, scalars map[string]Scalar, fields []string, records []map[string]string, width, height, extra int) error {
	if len(scalars) == 0 {
		return nil
	}
	left, top, _ := excelize.CellNameToCoordinates(rule.Start)
	right, bottom, _ := excelize.CellNameToCoordinates(rule.End)
	allowed := make(map[string]bool, len(fields))
	for _, field := range fields {
		allowed[field] = true
	}
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return err
	}
	for address, scalar := range scalars {
		col, row, err := excelize.CellNameToCoordinates(address)
		canonical, _ := excelize.CoordinatesToCellName(col, row)
		if err != nil || canonical != address || col > width || row > height || col > left && col <= right && row >= top && row <= bottom {
			return fmt.Errorf("%s 静态表头或标签位置无效", address)
		}
		if scalar.Field != "" && !allowed[scalar.Field] {
			return fmt.Errorf("%s 的表头绑定字段不存在", address)
		}
		if col > right {
			col += extra
		}
		dest, _ := excelize.CoordinatesToCellName(col, row)
		for _, merge := range merges {
			x1, y1, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
			x2, y2, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
			if col >= x1 && col <= x2 && row >= y1 && row <= y2 && dest != merge.GetStartAxis() {
				return fmt.Errorf("%s 是合并区域的非首格", address)
			}
		}
		formula, err := book.GetCellFormula(sheet, dest)
		if err != nil {
			return err
		}
		if formula != "" {
			return fmt.Errorf("%s 公式格不能绑定或修改", address)
		}
		value, err := book.GetCellValue(sheet, dest)
		if err != nil {
			return err
		}
		if scalar.Text != nil {
			value = *scalar.Text
		}
		if scalar.Field != "" {
			value = fillColumnScalar(value, scalar.Field, records)
		}
		if err := book.SetCellStr(sheet, dest, value); err != nil {
			return err
		}
	}
	return nil
}

func fillColumnScalar(template, field string, records []map[string]string) string {
	var parts []string
	seen := map[string]bool{}
	for _, record := range records {
		if value := record[field]; trimBindingSpace(value) != "" && !seen[value] {
			seen[value] = true
			parts = append(parts, value)
		}
	}
	value := strings.Join(parts, "、")
	if detailPlaceholder.MatchString(template) {
		return detailPlaceholder.ReplaceAllStringFunc(template, func(string) string { return value })
	}
	return value
}
