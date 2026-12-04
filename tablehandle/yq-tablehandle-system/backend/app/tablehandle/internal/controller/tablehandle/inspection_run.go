package tablehandle

import (
	"bytes"
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
)

const inspectionBatchCapacity = 12000
const inspectionLocalTime = "2006-01-02 15:04:05"
const automationSKUField = "sku_codes"

type inspectionRunScope struct {
	timing report.TriggerRules
	discover      bool
	timeField     string
	hours         int
	factoryField  string
	factories     []string
	cascadeFields []string
	splitParents  []string
	actualOnly    bool
	splitFields   []string
	skuField      string
	filters       []inspectionFilter
	keyword       string
}

type preparedInspectionRun struct {
	from, until time.Time
	fields      []string
	records     []map[string]string
	split       report.FactoryReportSplit
	skuField    string
	splitFields []string
}

func prepareInspectionRun(ctx context.Context, source inspectionSource, scope inspectionRunScope, planned time.Time) (preparedInspectionRun, error) {
	glog.Debug(ctx, "准备自动巡检报表来源")
	if scope.timeField == "" || scope.factoryField == "" || len(scope.factories) > 500 {
		return preparedInspectionRun{}, apiError{400, "需要有效的取数时间字段和工厂范围"}
	}
	if scope.timeField == "stat_date" || !strings.Contains(inspectionDateFields, "|"+scope.timeField+"|") {
		return preparedInspectionRun{}, apiError{400, "来源时间字段未配置北京时间格式"}
	}
	split := func(rows []map[string]string) (report.FactoryReportSplit, error) {
		if scope.discover {
			if scope.splitParents != nil {
				return report.DiscoverPaths(scope.factoryField, scope.splitFields, scope.factories, scope.skuField, rows, scope.splitParents, scope.actualOnly)
			}
			return report.DiscoverInspectionCombinations(scope.factoryField, scope.splitFields, scope.factories, scope.skuField, rows, scope.cascadeFields)
		}
		return report.SplitFactoryReportsBySKU(scope.factoryField, scope.splitFields, scope.factories, scope.skuField, rows)
	}
	if _, err := split(nil); err != nil {
		return preparedInspectionRun{}, apiError{400, err.Error()}
	}
	from, until, err := scope.timing.Window(planned, scope.hours)
	if err != nil {
		return preparedInspectionRun{}, apiError{400, err.Error()}
	}
	filters := scheduledInspectionFilters(scope.filters, until)
	filters = append(filters, inspectionFilter{Key: scope.timeField, Start: from.Format(inspectionLocalTime), End: until.Format(inspectionLocalTime)})
	query := &inspectionQuery{Filters: filters, Keyword: scope.keyword, scope: inspectionFactoryScope{field: scope.factoryField, values: scope.factories}}
	run := preparedInspectionRun{from: from, until: until, skuField: scope.skuField, splitFields: scope.splitFields}
	err = source.snapshot(ctx, func(reader func(string) inspectionReader) error {
		meta, err := reader("meta")(ctx, query)
		if err != nil {
			return err
		}
		count := (*meta)["count"].(int)
		take := count
		if scope.timing.Take > 0 {
			take = min(take, scope.timing.Take)
		}
		if take > inspectionBatchCapacity {
			return apiError{422, "自动巡检报表来源超过批次容量"}
		}
		allowed := map[string]bool{}
		fields := (*meta)["fields"].([]inspectionField)
		for _, field := range fields {
			run.fields = append(run.fields, field.Key)
			allowed[field.Key] = true
		}
		for _, field := range scope.splitFields {
			if !allowed[field] {
				return apiError{400, "拆表字段不存在"}
			}
		}
		if count == 0 {
			return nil
		}
		input := columnReportRequest{Query: query, Take: take, ExpectedCount: count}
		if err := readColumnRecords(ctx, &input, reader("query"), fields); err != nil {
			return err
		}
		run.records = input.Records
		return nil
	})
	if err != nil {
		return preparedInspectionRun{}, err
	}
	run.split, err = split(run.records)
	if err != nil {
		return preparedInspectionRun{}, apiError{422, err.Error()}
	}
	return run, nil
}

func (run preparedInspectionRun) groupRecords(group report.FactoryReportGroup) []map[string]string {
	records := make([]map[string]string, 0, len(group.RowIndexes))
	skuPosition := slices.Index(run.splitFields, run.skuField)
	for _, index := range group.RowIndexes {
		record := run.records[index]
		if skuPosition >= 0 && record[run.skuField] != group.Dimensions[skuPosition] {
			record = projectSKU(record, run.skuField, group.Dimensions[skuPosition])
		}
		records = append(records, record)
	}
	return records
}

func projectSKU(record map[string]string, field, value string) map[string]string {
	record = maps.Clone(record)
	codes, names := strings.Split(record[field], ","), strings.Split(record["sku_names"], ",")
	if len(codes) == len(names) {
		for i, code := range codes {
			if strings.TrimSpace(code) == value {
				record["sku_names"] = strings.TrimSpace(names[i])
				break
			}
		}
	} else {
		record["sku_names"] = ""
	}
	record[field] = value
	return record
}

type inspectionColumnResult struct {
	dimensions []string
	records    []map[string]string
	workbook   []byte
	err        error
}

func renderInspectionColumns(ctx context.Context, original []byte, sheets []columnReportSheet, run preparedInspectionRun, accept func(inspectionColumnResult) error) error {
	glog.Debug(ctx, "按拆表组合生成巡检工作簿")
	for _, group := range run.split.Groups {
		if err := ctx.Err(); err != nil {
			return err
		}
		records := run.groupRecords(group)
		response, err := writeColumnReport(bytes.NewReader(original), &columnReportRequest{
			Sheets: sheets, Fields: run.fields, Records: records,
		})
		result := inspectionColumnResult{dimensions: group.Dimensions, records: records, err: err}
		if err == nil {
			result.workbook = response.Workbook
		}
		if err := accept(result); err != nil {
			return err
		}
	}
	return nil
}

// Relative fixed filters use the planned Beijing cutoff, including during replay.
func scheduledInspectionFilters(filters []inspectionFilter, until time.Time) []inspectionFilter {
	result := make([]inspectionFilter, 0, len(filters)+1)
	for _, filter := range filters {
		if strings.Contains(inspectionDateFields, "|"+filter.Key+"|") && filter.Start == "" && filter.End == "" {
			day := time.Date(until.Year(), until.Month(), until.Day(), 0, 0, 0, 0, until.Location())
			var start, end time.Time
			switch filter.Value {
			case "不限":
				continue
			case "当天":
				start = day
				end = day.AddDate(0, 0, 1)
			case "本周":
				start = day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
				end = start.AddDate(0, 0, 7)
			case "本月":
				start = day.AddDate(0, 0, 1-day.Day())
				end = start.AddDate(0, 1, 0)
			case "本年":
				start = time.Date(day.Year(), time.January, 1, 0, 0, 0, 0, until.Location())
				end = start.AddDate(1, 0, 0)
			}
			if !start.IsZero() {
				filter.Start, filter.End, filter.Value = start.Format(time.DateOnly), end.Format(time.DateOnly), ""
			}
		}
		result = append(result, filter)
	}
	return result
}
