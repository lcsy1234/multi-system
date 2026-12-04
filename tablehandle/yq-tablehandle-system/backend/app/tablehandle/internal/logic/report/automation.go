package report

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

func ScheduledWindow(planned time.Time, hours int) (time.Time, time.Time, error) {
	glog.Debug(nil, "计算巡检报表取数窗口")
	if planned.IsZero() || hours < 1 || int64(hours) > math.MaxInt64/int64(time.Hour) {
		return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "计划时点和取数小时数无效")
	}
	return planned.Add(-time.Duration(hours) * time.Hour), planned, nil
}

func NextDailySchedule(now time.Time, dailyTime string) (time.Time, error) {
	glog.Infof(nil, "计算下一次自动巡检报表计划时点")
	clock, err := time.Parse("15:04", dailyTime)
	if err != nil || clock.Format("15:04") != dailyTime || now.IsZero() {
		return time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "触发时间必须为北京时间 HH:mm")
	}
	local := now.In(time.FixedZone("CST", 8*60*60))
	next := time.Date(local.Year(), local.Month(), local.Day(), clock.Hour(), clock.Minute(), 0, 0, local.Location())
	if !next.After(local) {
		next = next.AddDate(0, 0, 1)
	}
	return next.UTC(), nil
}

type TriggerRules struct {
	Frequency   string `json:"frequency,omitempty"`
	Weekday     int    `json:"weekday,omitempty"`
	ReplayMonth string `json:"replayMonth,omitempty"`
	Take        int    `json:"take,omitempty"`
}

func (r TriggerRules) Next(now time.Time, clock string) (time.Time, error) {
	glog.Infof(nil, "计算巡检计划的下次触发时间")
	next, err := NextDailySchedule(now, clock)
	if err != nil {
		return next, err
	}
	switch r.Frequency {
	case "", "daily":
	case "halfDay":
		if other := next.Add(-12 * time.Hour); other.After(now) {
			next = other
		}
	case "weekly":
		if r.Weekday < 0 || r.Weekday > 6 {
			return time.Time{}, gerror.New("星期无效")
		}
		for int(next.In(time.FixedZone("CST", 28800)).Weekday()) != r.Weekday {
			next = next.AddDate(0, 0, 1)
		}
	default:
		return time.Time{}, gerror.New("频率无效")
	}
	return next, nil
}
func (r TriggerRules) Interval() time.Duration {
	glog.Infof(nil, "计算巡检计划的触发间隔")
	if r.Frequency == "weekly" {
		return 7 * 24 * time.Hour
	}
	if r.Frequency == "halfDay" {
		return 12 * time.Hour
	}
	return 24 * time.Hour
}
func (r TriggerRules) Window(at time.Time, hours int) (time.Time, time.Time, error) {
	glog.Infof(nil, "计算巡检记录的查询时间范围")
	zone := time.FixedZone("CST", 28800)
	if r.ReplayMonth == "" {
		return ScheduledWindow(at.In(zone), hours)
	}
	start, err := time.ParseInLocation("2006-01", r.ReplayMonth, zone)
	if err != nil {
		return time.Time{}, time.Time{}, gerror.New("回放月份无效")
	}
	return start, start.AddDate(0, 1, 0), nil
}

type FactoryCoverage struct {
	Matched  int
	Included int
	Invalid  int
}

type FactoryReportGroup struct {
	Dimensions []string
	RowIndexes []int
}

type FactoryReportSplit struct {
	Groups            []FactoryReportGroup
	Coverage          map[string]FactoryCoverage
	InvalidRowIndexes []int
}

const maxReportGroups = 12000
const maxReportGroupMemberships = 120000

func SplitFactoryReports(factoryField string, fields, factories []string, rows []map[string]string) (FactoryReportSplit, error) {
	return splitFactoryReports(factoryField, fields, factories, "", rows, false, nil)
}

func SplitFactoryReportsBySKU(factoryField string, fields, factories []string, skuField string, rows []map[string]string) (FactoryReportSplit, error) {
	return splitFactoryReports(factoryField, fields, factories, skuField, rows, false, nil)
}

func DiscoverInspectionCombinations(factoryField string, fields, factories []string, skuField string, rows []map[string]string, cascadeFields []string) (FactoryReportSplit, error) {
	return splitFactoryReports(factoryField, fields, factories, skuField, rows, true, cascadeFields)
}

func splitFactoryReports(factoryField string, fields, factories []string, skuField string, rows []map[string]string, discover bool, cascadeFields []string) (FactoryReportSplit, error) {
	return splitWithPaths(factoryField, fields, factories, skuField, rows, discover, cascadeFields, nil, false)
}

func DiscoverPaths(factoryField string, fields, factories []string, skuField string, rows []map[string]string, parents []string, actualOnly bool) (FactoryReportSplit, error) {
	return splitWithPaths(factoryField, fields, factories, skuField, rows, true, nil, parents, actualOnly)
}

func splitWithPaths(factoryField string, fields, factories []string, skuField string, rows []map[string]string, discover bool, cascadeFields, parents []string, actualOnly bool) (FactoryReportSplit, error) {
	glog.Debug(nil, "按工厂拆分巡检报表")
	seenFields := make(map[string]bool, len(fields))
	for _, field := range fields {
		if strings.TrimSpace(field) == "" || seenFields[field] {
			return FactoryReportSplit{}, gerror.NewCode(gcode.CodeInvalidParameter, "拆表字段为空或重复")
		}
		seenFields[field] = true
	}
	if len(fields) == 0 || (!discover && !seenFields[factoryField]) || len(factories) == 0 {
		return FactoryReportSplit{}, gerror.NewCode(gcode.CodeInvalidParameter, "工厂核对需要工厂拆表字段及工厂范围")
	}
	result := FactoryReportSplit{Coverage: make(map[string]FactoryCoverage, len(factories))}
	for _, factory := range factories {
		if strings.TrimSpace(factory) == "" {
			return FactoryReportSplit{}, gerror.NewCode(gcode.CodeInvalidParameter, "工厂范围包含空值")
		}
		result.Coverage[factory] = FactoryCoverage{}
	}
	groups := make(map[string]int)
	if parents != nil {
		paths, err := SplitPaths(fields, parents)
		if err != nil {
			return FactoryReportSplit{}, err
		}
		if !actualOnly {
			candidates, err := pathCandidates(paths, fields, skuField, rows, factoryField, result.Coverage)
			if err != nil {
				return FactoryReportSplit{}, err
			}
			for _, values := range candidates {
				encoded, _ := json.Marshal(values)
				groups[string(encoded)] = len(result.Groups)
				result.Groups = append(result.Groups, FactoryReportGroup{Dimensions: values})
			}
		}
	} else if discover {
		axes := inspectionSplitAxes(fields, cascadeFields)
		values := make([][][]string, len(axes))
		counts := make([]string, len(axes))
		total := big.NewInt(1)
		for i, axis := range axes {
			keys := make([]string, len(axis))
			for j, position := range axis {
				keys[j] = fields[position]
			}
			seen := map[string]bool{}
			for _, row := range rows {
				if _, ok := result.Coverage[row[factoryField]]; !ok {
					continue
				}
				for _, part := range groupDimensions(keys, skuField, row) {
					encoded, _ := json.Marshal(part)
					if !seen[string(encoded)] {
						seen[string(encoded)] = true
						values[i] = append(values[i], part)
					}
				}
			}
			slices.SortFunc(values[i], slices.Compare[[]string])
			total.Mul(total, big.NewInt(int64(len(values[i]))))
			counts[i] = fmt.Sprintf("%s=%d", strings.Join(keys, "/"), len(values[i]))
		}
		if total.Cmp(big.NewInt(maxReportGroups)) > 0 {
			return FactoryReportSplit{}, gerror.NewCodef(gcode.CodeInvalidParameter, "拆表字段 %s，预计 %s 个组合，单批上限 %d", strings.Join(counts, "、"), total.String(), maxReportGroups)
		}
		if total.Sign() > 0 {
			for n := 0; n < int(total.Int64()); n++ {
				valuesAt := make([]string, len(fields))
				offset := n
				for i := len(axes) - 1; i >= 0; i-- {
					path := values[i][offset%len(values[i])]
					for j, position := range axes[i] {
						valuesAt[position] = path[j]
					}
					offset /= len(values[i])
				}
				encoded, _ := json.Marshal(valuesAt)
				groups[string(encoded)] = n
				result.Groups = append(result.Groups, FactoryReportGroup{Dimensions: valuesAt})
			}
		}
	}
	memberships := 0
	for index, row := range rows {
		factory := row[factoryField]
		coverage, inScope := result.Coverage[factory]
		if !inScope {
			result.InvalidRowIndexes = append(result.InvalidRowIndexes, index)
			continue
		}
		coverage.Matched++
		combinations := groupDimensions(fields, skuField, row)
		memberships += len(combinations)
		if len(combinations) > maxReportGroups || memberships > maxReportGroupMemberships {
			return FactoryReportSplit{}, gerror.NewCode(gcode.CodeInvalidParameter, "拆表组合数量超出单批容量")
		}
		if len(combinations) == 0 {
			coverage.Invalid++
			result.Coverage[factory] = coverage
			result.InvalidRowIndexes = append(result.InvalidRowIndexes, index)
			continue
		}
		for _, values := range combinations {
			encoded, _ := json.Marshal(values)
			key := string(encoded)
			position, exists := groups[key]
			if !exists {
				if len(result.Groups) == maxReportGroups {
					return FactoryReportSplit{}, gerror.NewCode(gcode.CodeInvalidParameter, "拆表组合数量超出单批容量")
				}
				position = len(result.Groups)
				groups[key] = position
				result.Groups = append(result.Groups, FactoryReportGroup{Dimensions: values})
			}
			result.Groups[position].RowIndexes = append(result.Groups[position].RowIndexes, index)
		}
		coverage.Included++
		result.Coverage[factory] = coverage
	}
	return result, nil
}

func inspectionSplitAxes(fields, cascadeFields []string) [][]int {
	glog.Debug(nil, "区分级联路径和独立拆表项")
	var axes [][]int
	cascade := -1
	if cascadeFields == nil {
		cascadeFields = []string{"factory_name", "factory_code", "line_name", "line_code", "position_name", "position_code"}
	}
	for index, field := range fields {
		if slices.Contains(cascadeFields, field) {
			if cascade == -1 {
				cascade = len(axes)
				axes = append(axes, nil)
			}
			axes[cascade] = append(axes[cascade], index)
		} else {
			axes = append(axes, []int{index})
		}
	}
	return axes
}

func groupDimensions(fields []string, skuField string, row map[string]string) [][]string {
	values := make([]string, len(fields))
	skuIndex := -1
	for index, field := range fields {
		if strings.TrimSpace(row[field]) == "" {
			return nil
		}
		values[index] = row[field]
		if field == skuField {
			skuIndex = index
		}
	}
	if skuIndex < 0 {
		return [][]string{values}
	}
	var combinations [][]string
	seen := map[string]bool{}
	for part := range strings.SplitSeq(values[skuIndex], ",") {
		code := strings.TrimSpace(part)
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		dimensions := append([]string(nil), values...)
		dimensions[skuIndex] = code
		combinations = append(combinations, dimensions)

	}
	return combinations
}
