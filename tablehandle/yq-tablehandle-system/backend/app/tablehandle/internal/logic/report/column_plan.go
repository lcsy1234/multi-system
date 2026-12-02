package report

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/xuri/excelize/v2"
)

type ColumnRule struct {
	Mode          string            `json:"mode"`
	Start         string            `json:"start"`
	End           string            `json:"end"`
	Header        string            `json:"header"`
	Item          string            `json:"item"`
	Value         string            `json:"value"`
	Lines         map[int]string    `json:"lines"`
	BlockWidth    int               `json:"blockWidth,omitempty"`
	BlockBindings map[string]string `json:"blockBindings,omitempty"`
}

type ColumnPlan struct {
	Values  map[string]string
	Columns int
	Skipped int
	Empty   int
	Width   int
}

func PlanColumns(rule ColumnRule, fields []string, records []map[string]string, width, height int) (ColumnPlan, error) {
	if rule.Mode == "block" {
		block, err := inspectColumnBlock(rule, fields, width, height)
		if err != nil {
			return ColumnPlan{}, err
		}
		return planColumnBlocks(block, rule.BlockBindings, records, width, height)
	}
	plan := ColumnPlan{Values: map[string]string{}, Width: width}
	invalid := func(message string) (ColumnPlan, error) {
		return ColumnPlan{}, gerror.NewCode(gcode.CodeInvalidParameter, message)
	}
	firstCol, firstRow, err := excelize.CellNameToCoordinates(rule.Start)
	if err != nil {
		return invalid("动态列起点无效")
	}
	lastCol, lastRow, err := excelize.CellNameToCoordinates(rule.End)
	if err != nil || firstCol >= lastCol || firstRow >= lastRow || lastCol > width || lastRow > height {
		return invalid("动态列区域必须至少两行两列且位于模板内")
	}
	if rule.Mode != "record" && rule.Mode != "batch" {
		return invalid("动态列模式无效")
	}
	allowed := map[string]bool{}
	for _, field := range fields {
		allowed[field] = true
	}
	if !allowed[rule.Header] {
		return invalid("列头字段不存在")
	}
	batch := rule.Mode == "batch"
	if batch && (!allowed[rule.Item] || !allowed[rule.Value] || rule.Item == rule.Header) {
		return invalid("批次、项目或结果字段配置无效")
	}
	labels := map[string]int{}
	for row := firstRow + 1; row <= lastRow; row++ {
		key := strings.TrimSpace(rule.Lines[row])
		if key == "" || (!batch && !allowed[key]) {
			return invalid("动态列行映射无效")
		}
		if batch && labels[key] != 0 {
			return invalid("模板项目编码重复")
		}
		labels[key] = row
	}
	groups := []map[int]string{}
	positions := map[string]int{}
	for _, record := range records {
		header := record[rule.Header]
		itemRow := 0
		if batch {
			item := strings.TrimSpace(record[rule.Item])
			if item == "" {
				return invalid("记录缺少项目编码")
			}
			itemRow = labels[item]
			if itemRow == 0 {
				plan.Skipped++
				continue
			}
			if strings.TrimSpace(header) == "" {
				return invalid("记录缺少巡检批次")
			}
		}
		index, exists := positions[header]
		if !batch || !exists {
			index = len(groups)
			groups = append(groups, map[int]string{firstRow: header})
			positions[header] = index
		}
		column := groups[index]
		if batch {
			if _, exists := column[itemRow]; exists {
				return invalid("批次 " + header + " 的项目 " + rule.Lines[itemRow] + " 有多条记录，无法唯一填入。")
			}
			column[itemRow] = record[rule.Value]
		} else {
			for row := firstRow + 1; row <= lastRow; row++ {
				column[row] = record[strings.TrimSpace(rule.Lines[row])]
			}
		}
	}
	if len(groups) == 0 {
		return invalid("当前记录没有匹配到所配置的项目")
	}
	plan.Columns = len(groups)
	plan.Width += max(0, len(groups)-(lastCol-firstCol))
	if height <= 0 || plan.Width > 12000/height {
		return invalid("动态列展开超过工作表容量，请减少截取条数")
	}
	for row := firstRow; row <= lastRow; row++ {
		for col := firstCol + 1; col <= lastCol; col++ {
			address, _ := excelize.CoordinatesToCellName(col, row)
			plan.Values[address] = ""
		}
	}
	for index, column := range groups {
		destination := firstCol + 1 + index
		for row := firstRow; row <= lastRow; row++ {
			address, _ := excelize.CoordinatesToCellName(destination, row)
			plan.Values[address] = column[row]
			if column[row] == "" {
				plan.Empty++
			}
		}
	}
	return plan, nil
}
