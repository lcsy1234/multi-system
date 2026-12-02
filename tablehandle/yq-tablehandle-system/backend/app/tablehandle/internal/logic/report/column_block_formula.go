package report

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/xuri/excelize/v2"
)

func moveBlockFormula(formula string, offset int) (string, error) {
	var result strings.Builder
	start := 0
	for _, literal := range detailQuoted.FindAllStringIndex(formula, -1) {
		part, err := moveRelativeColumns(formula[start:literal[0]], offset)
		if err != nil {
			return "", err
		}
		result.WriteString(part)
		result.WriteString(formula[literal[0]:literal[1]])
		start = literal[1]
	}
	part, err := moveRelativeColumns(formula[start:], offset)
	result.WriteString(part)
	return result.String(), err
}

func moveRelativeColumns(part string, offset int) (string, error) {
	if unsafeDetailReference.MatchString(part) {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "横向明细不支持跨表、间接或整行公式引用")
	}
	start := 0
	var result strings.Builder
	for _, match := range detailReference.FindAllStringSubmatchIndex(part, -1) {
		left, right := match[0], match[1]
		if part[left] == '$' || left > 0 && formulaWord(part[left-1]) ||
			right < len(part) && (formulaWord(part[right]) || part[right] == '(') {
			continue
		}
		col, err := excelize.ColumnNameToNumber(part[match[2]:match[3]])
		if err != nil {
			return "", err
		}
		name, err := excelize.ColumnNumberToName(col + offset)
		if err != nil {
			return "", err
		}
		result.WriteString(part[start:left])
		result.WriteString(name)
		start = match[3]
	}
	result.WriteString(part[start:])
	return result.String(), nil
}
