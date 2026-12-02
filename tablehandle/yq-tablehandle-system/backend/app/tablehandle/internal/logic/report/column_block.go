package report

import (
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/xuri/excelize/v2"
)

type columnBlock struct {
	left, top, right, bottom int
	size                     int
}

type blockCell struct {
	col, row, style int
	text, formula   string
	kind            excelize.CellType
	field           string
	mergedChild     bool
}

func writeColumnRecordBlock(book *excelize.File, sheet string, rule ColumnRule, fields []string, records []map[string]string, width, height int) (ColumnPlan, error) {
	glog.Infof(nil, "生成横向多列明细块")
	block, err := inspectColumnBlock(rule, fields, width, height)
	if err != nil {
		return ColumnPlan{}, err
	}
	plan, err := planColumnBlocks(block, rule.BlockBindings, records, width, height)
	if err != nil {
		return ColumnPlan{}, err
	}
	extra := plan.Width - width
	merges, err := inspectBlockMerges(book, sheet, block, rule.BlockBindings)
	if err != nil {
		return ColumnPlan{}, err
	}
	if err := checkReservedBlockCells(book, sheet, block); err != nil {
		return ColumnPlan{}, err
	}
	if extra > 0 {
		headers, err := blockHeaderMerges(book, sheet, block)
		if err != nil {
			return ColumnPlan{}, err
		}
		insert, _ := excelize.ColumnNumberToName(block.right + 1)
		if err := book.InsertCols(sheet, insert, extra); err != nil {
			return ColumnPlan{}, err
		}
		for _, header := range headers {
			_, row, _ := excelize.CellNameToCoordinates(header.GetEndAxis())
			end, _ := excelize.CoordinatesToCellName(block.right+extra, row)
			if err := book.UnmergeCell(sheet, header.GetStartAxis(), header.GetEndAxis()); err != nil {
				return ColumnPlan{}, err
			}
			if err := book.MergeCell(sheet, header.GetStartAxis(), end); err != nil {
				return ColumnPlan{}, err
			}
		}
	}
	cells, widths, err := readBlockPrototype(book, sheet, block, rule.BlockBindings, merges)
	if err != nil {
		return ColumnPlan{}, err
	}
	for index := range records {
		offset := block.size * index
		if err := copyBlockColumns(book, sheet, block, widths, merges, offset); err != nil {
			return ColumnPlan{}, err
		}
		for _, cell := range cells {
			if err := writeBlockCell(book, sheet, cell, offset, plan.Values); err != nil {
				return ColumnPlan{}, err
			}
		}
	}
	for offset := len(records) * block.size; block.left+offset <= block.right; offset += block.size {
		for _, cell := range cells {
			if cell.field == "" {
				continue
			}
			address, _ := excelize.CoordinatesToCellName(cell.col+offset, cell.row)
			if err := book.SetCellStr(sheet, address, ""); err != nil {
				return ColumnPlan{}, err
			}
		}
	}
	return plan, nil
}

func planColumnBlocks(block columnBlock, bindings map[string]string, records []map[string]string, width, height int) (ColumnPlan, error) {
	if len(records) == 0 || len(records) > 12000/height/block.size {
		return ColumnPlan{}, gerror.NewCode(gcode.CodeInvalidParameter, "横向明细块超出工作表容量")
	}
	packed := len(records) * block.size
	extra := max(0, packed-(block.right-block.left+1))
	if width+extra > 12000/height {
		return ColumnPlan{}, gerror.NewCode(gcode.CodeInvalidParameter, "横向明细块超出工作表容量")
	}
	plan := ColumnPlan{Values: map[string]string{}, Columns: packed, Width: width + extra}
	for address, field := range bindings {
		col, row, _ := excelize.CellNameToCoordinates(address)
		for index, record := range records {
			target, _ := excelize.CoordinatesToCellName(col+index*block.size, row)
			value := record[field]
			plan.Values[target] = value
			if value == "" {
				plan.Empty++
			}
		}
	}
	return plan, nil
}

func blockHeaderMerges(book *excelize.File, sheet string, block columnBlock) ([]excelize.MergeCell, error) {
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return nil, err
	}
	var headers []excelize.MergeCell
	for _, merge := range merges {
		col, row, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
		if col == block.right && row < block.top {
			headers = append(headers, merge)
		}
	}
	return headers, nil
}

func inspectColumnBlock(rule ColumnRule, fields []string, width, height int) (columnBlock, error) {
	label, top, errStart := excelize.CellNameToCoordinates(rule.Start)
	right, bottom, errEnd := excelize.CellNameToCoordinates(rule.End)
	size := rule.BlockWidth
	block := columnBlock{left: label + 1, top: top, right: right, bottom: bottom, size: size}
	if errStart != nil || errEnd != nil || right > width || bottom > height || bottom <= top ||
		size < 2 || right-label < size || (right-label)%size != 0 || len(rule.BlockBindings) == 0 {
		return block, gerror.NewCode(gcode.CodeInvalidParameter, "横向明细选区须包含完整列块和字段绑定")
	}
	allowed := map[string]bool{}
	for _, field := range fields {
		allowed[field] = true
	}
	for address, key := range rule.BlockBindings {
		col, row, err := excelize.CellNameToCoordinates(address)
		canonical, _ := excelize.CoordinatesToCellName(col, row)
		if err != nil || canonical != address || col < block.left || col >= block.left+size || row < top || row > bottom || !allowed[key] {
			return block, gerror.NewCodef(gcode.CodeInvalidParameter, "%s 必须绑定到首个列块中的有效来源字段", address)
		}
	}
	return block, nil
}

func inspectBlockMerges(book *excelize.File, sheet string, block columnBlock, bindings map[string]string) ([]excelize.MergeCell, error) {
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return nil, err
	}
	var prototype []excelize.MergeCell
	for _, merge := range merges {
		left, top, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
		right, bottom, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
		if right < block.left || left > block.right || bottom < block.top || top > block.bottom {
			continue
		}
		if left < block.left || right >= block.left+block.size || top < block.top || bottom > block.bottom {
			return nil, gerror.NewCodef(gcode.CodeInvalidParameter, "合并区域 %s:%s 跨越首个列块边界", merge.GetStartAxis(), merge.GetEndAxis())
		}
		for address := range bindings {
			col, row, _ := excelize.CellNameToCoordinates(address)
			if col >= left && col <= right && row >= top && row <= bottom && address != merge.GetStartAxis() {
				return nil, gerror.NewCodef(gcode.CodeInvalidParameter, "%s 位于合并区域内，请绑定左上格", address)
			}
		}
		prototype = append(prototype, merge)
	}
	return prototype, nil
}

func checkReservedBlockCells(book *excelize.File, sheet string, block columnBlock) error {
	for col := block.left + block.size; col <= block.right; col++ {
		for row := block.top; row <= block.bottom; row++ {
			address, _ := excelize.CoordinatesToCellName(col, row)
			value, err := book.GetCellValue(sheet, address)
			if err != nil {
				return err
			}
			formula, err := book.GetCellFormula(sheet, address)
			if err != nil {
				return err
			}
			if formula != "" || !columnPlaceholder.MatchString(strings.TrimSpace(value)) && strings.TrimSpace(value) != "" {
				return gerror.NewCodef(gcode.CodeInvalidParameter, "%s 是预留列块，请保留空格或变量", address)
			}
		}
	}
	return nil
}

func readBlockPrototype(book *excelize.File, sheet string, block columnBlock, bindings map[string]string, merges []excelize.MergeCell) ([]blockCell, []float64, error) {
	var cells []blockCell
	var widths []float64
	for col := block.left; col < block.left+block.size; col++ {
		name, _ := excelize.ColumnNumberToName(col)
		width, err := book.GetColWidth(sheet, name)
		if err != nil {
			return nil, nil, err
		}
		widths = append(widths, width)
		for row := block.top; row <= block.bottom; row++ {
			address, _ := excelize.CoordinatesToCellName(col, row)
			cell, err := readBlockCell(book, sheet, address)
			if err != nil {
				return nil, nil, err
			}
			cell.col, cell.row, cell.field = col, row, bindings[address]
			for _, merge := range merges {
				left, top, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
				right, bottom, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
				if col >= left && col <= right && row >= top && row <= bottom && address != merge.GetStartAxis() {
					cell.mergedChild = true
					break
				}
			}
			if cell.field != "" && (cell.formula != "" || !detailPlaceholder.MatchString(cell.text) && strings.TrimSpace(cell.text) != "") {
				return nil, nil, gerror.NewCodef(gcode.CodeInvalidParameter, "%s 有固定内容，请绑定空格或变量", address)
			}
			cells = append(cells, cell)
		}
	}
	return cells, widths, nil
}

func readBlockCell(book *excelize.File, sheet, address string) (blockCell, error) {
	var cell blockCell
	var err error
	if cell.text, err = book.GetCellValue(sheet, address, excelize.Options{RawCellValue: true}); err != nil {
		return cell, err
	}
	if cell.kind, err = book.GetCellType(sheet, address); err != nil {
		return cell, err
	}
	if cell.formula, err = book.GetCellFormula(sheet, address); err != nil {
		return cell, err
	}
	cell.style, err = book.GetCellStyle(sheet, address)
	return cell, err
}

func copyBlockColumns(book *excelize.File, sheet string, block columnBlock, widths []float64, merges []excelize.MergeCell, offset int) error {
	if offset == 0 {
		return nil
	}
	for index, width := range widths {
		column, _ := excelize.ColumnNumberToName(block.left + offset + index)
		if err := book.SetColWidth(sheet, column, column, width); err != nil {
			return err
		}
	}
	for _, merge := range merges {
		left, top, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
		right, bottom, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
		from, _ := excelize.CoordinatesToCellName(left+offset, top)
		to, _ := excelize.CoordinatesToCellName(right+offset, bottom)
		if err := book.MergeCell(sheet, from, to); err != nil {
			return err
		}
	}
	return nil
}

func writeBlockCell(book *excelize.File, sheet string, cell blockCell, offset int, values map[string]string) error {
	address, _ := excelize.CoordinatesToCellName(cell.col+offset, cell.row)
	if offset > 0 {
		if err := book.SetCellStyle(sheet, address, address, cell.style); err != nil {
			return err
		}
	}
	if cell.mergedChild {
		return nil
	}
	if cell.field != "" || cell.formula == "" && columnPlaceholder.MatchString(strings.TrimSpace(cell.text)) {
		value := values[address]
		if detailPlaceholder.MatchString(cell.text) && !columnPlaceholder.MatchString(strings.TrimSpace(cell.text)) {
			value = detailPlaceholder.ReplaceAllStringFunc(cell.text, func(string) string { return value })
		}
		return book.SetCellStr(sheet, address, value)
	}
	if offset == 0 {
		return nil
	}
	if cell.formula != "" {
		formula, err := moveBlockFormula(cell.formula, offset)
		if err != nil {
			return err
		}
		return book.SetCellFormula(sheet, address, formula)
	}
	switch cell.kind {
	case excelize.CellTypeBool:
		return book.SetCellBool(sheet, address, cell.text == "1" || cell.text == "TRUE")
	case excelize.CellTypeNumber, excelize.CellTypeUnset:
		if _, err := strconv.ParseFloat(cell.text, 64); err == nil {
			return book.SetCellDefault(sheet, address, cell.text)
		}
	}
	return book.SetCellStr(sheet, address, cell.text)
}
