package report

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

var detailQuoted = regexp.MustCompile(`"(?:[^"]|"")*"`)
var detailReference = regexp.MustCompile(`(?i)(\$?[A-Z]{1,3})(\$?)([1-9][0-9]*)`)
var unsafeDetailReference = regexp.MustCompile(`(?i)[!\[\]#]|\b(?:INDIRECT|OFFSET)\s*\(|\$?\d+\s*:\s*\$?\d+`)

func detailFormula(formula string, end, extra, offset int, footer bool) (string, error) {
	var result strings.Builder
	start := 0
	for _, literal := range detailQuoted.FindAllStringIndex(formula, -1) {
		part, err := shiftDetailReferences(formula[start:literal[0]], end, extra, offset, footer)
		if err != nil {
			return "", err
		}
		result.WriteString(part)
		result.WriteString(formula[literal[0]:literal[1]])
		start = literal[1]
	}
	part, err := shiftDetailReferences(formula[start:], end, extra, offset, footer)
	result.WriteString(part)
	return result.String(), err
}

func shiftDetailReferences(part string, end, extra, offset int, footer bool) (string, error) {
	if unsafeDetailReference.MatchString(part) {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "明细展开暂不支持跨表、间接或整行公式引用")
	}
	start := 0
	var result strings.Builder
	for _, match := range detailReference.FindAllStringSubmatchIndex(part, -1) {
		left, right := match[0], match[1]
		if left > 0 && formulaWord(part[left-1]) || right < len(part) && (formulaWord(part[right]) || part[right] == '(') {
			continue
		}
		result.WriteString(part[start:match[6]])
		row, err := strconv.Atoi(part[match[6]:match[7]])
		if err != nil {
			return "", gerror.NewCode(gcode.CodeInvalidParameter, "明细公式引用无效")
		}
		if row > end || footer && row == end && strings.HasSuffix(strings.TrimSpace(part[:left]), ":") {
			row += extra
		}
		if match[4] == match[5] {
			row += offset
		}
		result.WriteString(strconv.Itoa(row))
		start = right
	}
	result.WriteString(part[start:])
	return result.String(), nil
}

func formulaWord(char byte) bool {
	return char >= '0' && char <= '9' || char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' || char == '_' || char == '.'
}
