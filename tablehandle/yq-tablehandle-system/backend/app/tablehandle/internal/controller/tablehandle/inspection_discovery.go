package tablehandle

import (
	"bytes"
	"context"
	"github.com/xuri/excelize/v2"
	"maps"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
	"regexp"
	"strings"
	"time"
)

type discoveredGroup struct {
	Class   ledger.Classification `json:"classification"`
	Rows    []int                 `json:"rows"`
	Filters []inspectionFilter    `json:"filters"`
}
type discoveryStats struct {
	Counts  map[string]int `json:"counts"`
	Total   int            `json:"total"`
	Created int            `json:"created"`
	Reused  int            `json:"reused"`
	Filled  int            `json:"filled"`
	Empty   int            `json:"empty"`
	Invalid int            `json:"invalid"`
}
type discoveredBatch struct {
	discoveryStats
	Groups []discoveredGroup `json:"groups"`
}

func (b *discoveredBatch) stats() *discoveryStats {
	if b == nil {
		return nil
	}
	return &b.discoveryStats
}
func prepareDiscoveredBatch(ctx context.Context, resolve ledger.ClassificationResolver, release ledger.AutomationRelease, rules inspectionScheduleRules, run preparedInspectionRun) (*discoveredBatch, error) {
	if !rules.Discover {
		return nil, nil
	}
	labels := map[string]map[string]string{}
	batch := &discoveredBatch{discoveryStats: discoveryStats{Counts: map[string]int{}, Total: len(run.split.Groups), Invalid: len(run.split.InvalidRowIndexes)}}
	for _, key := range rules.SplitFields {
		names := map[string]string{}
		for _, row := range run.records {
			code, display := row[key], row[ledger.ClassificationDisplayField(key)]
			codes, values := []string{code}, []string{display}
			if key == automationSKUField {
				codes = strings.Split(code, ",")
				values = strings.Split(display, ",")
			}
			for i, value := range codes {
				if key == automationSKUField {
					value = strings.TrimSpace(value)
				}
				if strings.TrimSpace(value) == "" {
					continue
				}
				label := ""
				if len(codes) == len(values) {
					label = strings.TrimSpace(values[i])
				}
				if old := names[value]; old != "" && label != "" && old != label {
					return nil, apiError{400, "同一分类编码对应多个名称：" + value}
				}
				if label != "" || names[value] == "" {
					names[value] = label
				}
			}
		}
		labels[key] = names
		batch.Counts[key] = len(names)
	}
	classes := make([]ledger.Classification, len(run.split.Groups))
	for i, g := range run.split.Groups {
		c := ledger.Classification{ParentID: release.TemplateCode, ParentVersion: release.TemplateVersion}
		var names []string
		for j, key := range rules.SplitFields {
			value := g.Dimensions[j]
			label := labels[key][value]
			if label == "" {
				label = value
			}
			c.Conditions = append(c.Conditions, ledger.Condition{Key: key, Value: value, Label: label})
			names = append(names, label)
		}
		c.Key = c.Conditions[0].Key
		c.Value = c.Conditions[0].Value
		c.Label = strings.Join(names, " / ")
		classes[i] = c
	}
	fixed, created, err := resolve(ctx, release, classes)
	if err != nil {
		return nil, err
	}
	batch.Created = created
	batch.Reused = batch.Total - created
	for i, g := range run.split.Groups {
		part := discoveredGroup{Class: classes[i]}
		for key, value := range fixed[i] {
			part.Filters = append(part.Filters, inspectionFilter{Key: key, Value: value})
		}
		part.Filters = scheduledInspectionFilters(part.Filters, run.until.In(time.FixedZone("CST", 8*3600)))
		for _, idx := range g.RowIndexes {
			match := true
			for _, f := range part.Filters {
				v := run.records[idx][f.Key]
				if f.Start != "" {
					match = v >= f.Start && v < f.End
				} else {
					match = resultDimensionMatches(f.Key, v, f.Value, automationSKUField)
				}
				if !match {
					break
				}
			}
			if match {
				part.Rows = append(part.Rows, idx)
			}
		}
		if len(part.Rows) > 0 {
			batch.Filled++
		} else {
			batch.Empty++
		}
		batch.Groups = append(batch.Groups, part)
	}
	return batch, nil
}

var headerMarker = regexp.MustCompile(`\{[^{}]+\}|\$[^\s$：:]+\.[A-Za-z_][A-Za-z_0-9]*`)

func renderDiscoveredWorkbook(original []byte, sheets []columnReportSheet, fields []string, records []map[string]string, group *discoveredGroup) (*columnReportResponse, error) {
	return writeGroupedColumnReport(bytes.NewReader(original), &columnReportRequest{Sheets: sheets, Fields: fields, Records: records}, group)
}

func bindGroupHeaders(book *excelize.File, sheet *columnReportSheet, group *discoveredGroup) error {
	sheet.Scalars = maps.Clone(sheet.Scalars)
	if sheet.Detail != nil {
		detail := *sheet.Detail
		detail.Edits = maps.Clone(detail.Edits)
		detail.Bindings = maps.Clone(detail.Bindings)
		sheet.Detail = &detail
	}
	headers := map[string]string{}
	for _, c := range group.Class.Parts() {
		headers[c.Key] = c.Label
		headers[ledger.ClassificationDisplayField(c.Key)] = c.Label
	}
	set := func(address, field string, old *string) (string, bool, error) {
		label, ok := headers[field]
		if !ok {
			return "", false, nil
		}
		value, err := book.GetCellValue(sheet.Name, address)
		if err != nil {
			return "", false, err
		}
		if old != nil {
			value = *old
		}
		if headerMarker.MatchString(value) {
			label = headerMarker.ReplaceAllStringFunc(value, func(string) string { return label })
		}
		return label, true, nil
	}
	if d := sheet.Detail; d != nil {
		if d.Edits == nil {
			d.Edits = map[string]string{}
		}
		for addr, field := range d.Bindings {
			_, r, err := excelize.CellNameToCoordinates(addr)
			if err != nil {
				return err
			}
			if r >= d.Start {
				continue
			}
			var old *string
			if v, ok := d.Edits[addr]; ok {
				old = &v
			}
			value, ok, err := set(addr, field, old)
			if err != nil {
				return err
			}
			if ok {
				d.Edits[addr] = value
				delete(d.Bindings, addr)
			}
		}
	}
	for addr, scalar := range sheet.Scalars {
		v, ok, err := set(addr, scalar.Field, scalar.Text)
		if err != nil {
			return err
		}
		if ok {
			sheet.Scalars[addr] = report.Scalar{Text: &v}
		}
	}
	return nil
}

func clearEmptyGroup(book *excelize.File, sheet columnReportSheet) error {
	write := func(addr, value string) error { return book.SetCellStr(sheet.Name, addr, value) }
	if d := sheet.Detail; d != nil {
		if d.Start < 1 || d.End < d.Start || d.End > sheet.Height {
			return apiError{400, "明细区范围无效"}
		}
		for addr, value := range d.Edits {
			if err := write(addr, value); err != nil {
				return err
			}
		}
		for addr := range d.Bindings {
			if err := write(addr, ""); err != nil {
				return err
			}
		}
		for row := d.Start; row <= d.End; row++ {
			for col := 1; col <= sheet.Width; col++ {
				addr, err := excelize.CoordinatesToCellName(col, row)
				if err != nil {
					return err
				}
				if err = book.SetCellValue(sheet.Name, addr, nil); err != nil {
					return err
				}
			}
		}
	} else {
		left, top, err := excelize.CellNameToCoordinates(sheet.Rule.Start)
		if err != nil {
			return err
		}
		right, bottom, err := excelize.CellNameToCoordinates(sheet.Rule.End)
		if err != nil {
			return err
		}
		if right > sheet.Width || bottom > sheet.Height || left >= right || top > bottom {
			return apiError{400, "动态列范围无效"}
		}
		for col := left + 1; col <= right; col++ {
			for row := top; row <= bottom; row++ {
				addr, _ := excelize.CoordinatesToCellName(col, row)
				if err := book.SetCellValue(sheet.Name, addr, nil); err != nil {
					return err
				}
			}
		}
		for addr, v := range sheet.Scalars {
			text := ""
			if v.Text != nil && v.Field == "" {
				text = *v.Text
			}
			if err := write(addr, text); err != nil {
				return err
			}
		}
	}
	return report.WriteReportConditions(book, sheet.Name, sheet.Conditions, report.ConditionShift{}, sheet.Width, sheet.Height)
}
