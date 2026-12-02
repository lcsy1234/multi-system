package report

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/xuri/excelize/v2"
)

type ReportCondition struct {
	Range string `json:"range"`
	Mode  string `json:"mode"`
	Value string `json:"value"`
	Color string `json:"color"`
}

type ConditionShift struct {
	BandFrom, BandUntil, ExtraRows        int
	CopyColumn, InsertAfter, ExtraColumns int
	ColumnBlockWidth                      int
}

type conditionRect struct{ left, right, top, bottom int }

func WriteReportConditions(book *excelize.File, sheet string, rules []ReportCondition, shift ConditionShift, width, height int) error {
	glog.Infof(nil, "写入巡检报表条件格式")
	invalid := gerror.NewCode(gcode.CodeInvalidParameter, "报表条件格式无效")
	if len(rules) > 100 ||
		shift.ExtraRows > 0 && (shift.BandFrom < 1 || shift.BandUntil < shift.BandFrom || shift.BandUntil > height) ||
		shift.ExtraColumns > 0 && (shift.CopyColumn < 1 || shift.InsertAfter < shift.CopyColumn || shift.InsertAfter > width) {
		return invalid
	}
	formats := map[string]int{}
	for _, rule := range rules {
		value := strings.TrimSpace(rule.Value)
		if value == "" || len([]rune(rule.Value)) > 200 {
			return invalid
		}
		area, err := conditionRange(rule.Range, width, height)
		if err != nil {
			return err
		}
		style, exists := formats[rule.Color]
		if !exists {
			switch rule.Color {
			case "#FFC7CE", "#FFEB9C", "#C6EFCE":
				style, err = book.NewConditionalStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{rule.Color[1:]}}})
				if err != nil {
					return err
				}
				formats[rule.Color] = style
			default:
				return invalid
			}
		}
		for _, rect := range shift.conditionRects(area) {
			start, _ := excelize.CoordinatesToCellName(rect.left, rect.top)
			end, _ := excelize.CoordinatesToCellName(rect.right, rect.bottom)
			formula, err := conditionFormula(rule, start)
			if err != nil {
				return err
			}
			if err := book.SetConditionalFormat(sheet, start+":"+end, []excelize.ConditionalFormatOptions{
				{Type: "formula", Criteria: formula, Format: &style, StopIfTrue: true},
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func conditionRange(ref string, width, height int) (conditionRect, error) {
	start, end, pair := strings.Cut(ref, ":")
	if !pair {
		end = start
	}
	left, top, errStart := excelize.CellNameToCoordinates(start)
	right, bottom, errEnd := excelize.CellNameToCoordinates(end)
	if errStart != nil || errEnd != nil || left > right || top > bottom || right > width || bottom > height {
		return conditionRect{}, gerror.NewCode(gcode.CodeInvalidParameter, "条件格式应用区域超出模板")
	}
	return conditionRect{left, right, top, bottom}, nil
}

func conditionFormula(rule ReportCondition, address string) (string, error) {
	if rule.Mode == "text" {
		return fmt.Sprintf(`IFERROR(EXACT(%s,"%s"),FALSE)`, address, strings.ReplaceAll(rule.Value, `"`, `""`)), nil
	}
	number, err := strconv.ParseFloat(strings.TrimSpace(rule.Value), 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || (rule.Mode != "greater" && rule.Mode != "less") {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "条件格式数值阈值无效")
	}
	operator := "<"
	if rule.Mode == "greater" {
		operator = ">"
	}
	return fmt.Sprintf(`IFERROR(AND(TRIM(%s&"")<>"",1*%s%s%s),FALSE)`, address, address, operator, strconv.FormatFloat(number, 'g', -1, 64)), nil
}

func (shift ConditionShift) conditionRects(rect conditionRect) []conditionRect {
	if shift.ExtraRows > 0 {
		var regions []conditionRect
		add := func(top, bottom int) {
			if top > bottom {
				return
			}
			if len(regions) > 0 && regions[len(regions)-1].bottom+1 == top {
				regions[len(regions)-1].bottom = bottom
				return
			}
			regions = append(regions, conditionRect{rect.left, rect.right, top, bottom})
		}
		add(rect.top, min(rect.bottom, shift.BandFrom-1))
		size := shift.BandUntil - shift.BandFrom + 1
		for offset := 0; offset <= shift.ExtraRows; offset += size {
			add(max(rect.top, shift.BandFrom)+offset, min(rect.bottom, shift.BandUntil)+offset)
		}
		add(max(rect.top, shift.BandUntil+1)+shift.ExtraRows, rect.bottom+shift.ExtraRows)
		return regions
	}
	if shift.ColumnBlockWidth > 1 {
		return shift.blockConditionRects(rect)
	}
	if shift.ExtraColumns > 0 {
		switch {
		case rect.left > shift.InsertAfter:
			rect.left += shift.ExtraColumns
			rect.right += shift.ExtraColumns
		case rect.right >= shift.InsertAfter:
			rect.right += shift.ExtraColumns
		case rect.left <= shift.CopyColumn && shift.CopyColumn <= rect.right:
			return []conditionRect{rect, {shift.InsertAfter + 1, shift.InsertAfter + shift.ExtraColumns, rect.top, rect.bottom}}
		}
	}
	return []conditionRect{rect}
}

func (shift ConditionShift) blockConditionRects(rect conditionRect) []conditionRect {
	if rect.left > shift.InsertAfter {
		rect.left += shift.ExtraColumns
		rect.right += shift.ExtraColumns
		return []conditionRect{rect}
	}
	if rect.right >= shift.InsertAfter {
		rect.right += shift.ExtraColumns
		return []conditionRect{rect}
	}
	regions := []conditionRect{rect}
	from := max(rect.left, shift.CopyColumn)
	to := min(rect.right, shift.CopyColumn+shift.ColumnBlockWidth-1)
	if from > to {
		return regions
	}
	for offset := shift.ColumnBlockWidth; to+offset <= shift.InsertAfter+shift.ExtraColumns; offset += shift.ColumnBlockWidth {
		left := max(from+offset, rect.right+1)
		if left <= to+offset {
			regions = append(regions, conditionRect{left, to + offset, rect.top, rect.bottom})
		}
	}
	return regions
}
