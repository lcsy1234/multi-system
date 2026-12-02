package report

import (
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

func detailPrintAreas(book *excelize.File, sheet string) []excelize.DefinedName {
	var areas []excelize.DefinedName
	for _, name := range book.GetDefinedName() {
		if name.Name == "_xlnm.Print_Area" && name.Scope == sheet {
			areas = append(areas, name)
		}
	}
	return areas
}

func restoreDetailPrintAreas(book *excelize.File, areas []excelize.DefinedName, rule DetailRule, extra int) error {
	for _, area := range areas {
		parts := splitPrintAreas(area.RefersTo)
		for index, part := range parts {
			separator := strings.LastIndex(part, "!")
			prefix, rangeRef := part[:separator+1], part[separator+1:]
			start, end, rangeExists := strings.Cut(rangeRef, ":")
			if !rangeExists {
				end = start
			}
			start = shiftPrintReference(start, rule.End+1, extra)
			end = shiftPrintReference(end, rule.Start, extra)
			if start == end && !rangeExists {
				parts[index] = prefix + start
			} else {
				parts[index] = prefix + start + ":" + end
			}
		}
		if err := book.DeleteDefinedName(&area); err != nil {
			return err
		}
		area.RefersTo = strings.Join(parts, ",")
		if err := book.SetDefinedName(&area); err != nil {
			return err
		}
	}
	return nil
}

func splitPrintAreas(value string) []string {
	var result []string
	start, quoted := 0, false
	for index, char := range value {
		if char == '\'' {
			quoted = !quoted
		}
		if char == ',' && !quoted {
			result = append(result, value[start:index])
			start = index + 1
		}
	}
	return append(result, value[start:])
}

func shiftPrintReference(address string, threshold, extra int) string {
	_, row, err := excelize.CellNameToCoordinates(address)
	if err != nil || row < threshold {
		return address
	}
	digits := strconv.Itoa(row)
	return strings.TrimSuffix(address, digits) + strconv.Itoa(row+extra)
}
