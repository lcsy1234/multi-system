package report

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestFactoryReportsSplitEachSKUAndKeepCoverageBySourceRow(t *testing.T) {
	var factories []string
	var rows []map[string]string
	for index := range 8 {
		factory := fmt.Sprintf("F%d", index+1)
		factories = append(factories, factory)
		rows = append(rows, map[string]string{"factory": factory, "sku": "001"})
	}
	rows[0]["sku"] = "001, 002,001"
	rows = append(rows, map[string]string{"factory": factories[0], "sku": "002"})
	byProduct, err := SplitFactoryReportsBySKU("factory", []string{"factory", "sku"}, factories, "sku", rows)
	if err != nil || len(byProduct.Groups) != 9 || byProduct.Coverage["F1"].Included != 2 {
		t.Fatalf("split by product = %+v, %v", byProduct, err)
	}
	if other := byProduct.Groups[1]; !reflect.DeepEqual(other.Dimensions, []string{"F1", "002"}) ||
		!reflect.DeepEqual(other.RowIndexes, []int{0, 8}) {
		t.Fatalf("second product group = %+v", other)
	}
	byFactory, err := SplitFactoryReportsBySKU("factory", []string{"factory"}, factories, "sku", rows)
	if err != nil || len(byFactory.Groups) != 8 {
		t.Fatalf("split by factory = %+v, %v", byFactory, err)
	}
}

func TestScheduledWindowUsesPlannedTime(t *testing.T) {
	planned := time.Date(2026, 12, 2, 8, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	from, until, err := ScheduledWindow(planned, 24)
	if err != nil {
		t.Fatal(err)
	}
	if got := from.Format(time.RFC3339); got != "2026-12-01T08:00:00+08:00" || !until.Equal(planned) {
		t.Fatalf("window = [%s, %s)", from, until)
	}
}

func TestNextDailyScheduleIsStrictlyAfterNow(t *testing.T) {
	at := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	for _, sample := range []struct{ now, want time.Time }{
		{at.Add(-time.Second), at},
		{at, at.Add(24 * time.Hour)},
		{at.Add(time.Hour), at.Add(24 * time.Hour)},
	} {
		got, err := NextDailySchedule(sample.now, "08:00")
		if err != nil || !got.Equal(sample.want) {
			t.Fatalf("next at %s = %s, %v", sample.now, got, err)
		}
	}
	if _, err := NextDailySchedule(at, "24:01"); err == nil {
		t.Fatal("invalid time was accepted")
	}
}

func TestSplitFactoryReportsKeepsCoverageAndInputOrder(t *testing.T) {
	rows := []map[string]string{
		{"factory": "A", "sku": "001"}, {"factory": "B", "sku": "001"},
		{"factory": "A", "sku": "002"}, {"factory": "A", "sku": ""},
		{"factory": "A", "sku": "001"},
	}
	split, err := SplitFactoryReports("factory", []string{"factory", "sku"}, []string{"A", "B", "C"}, rows)
	if err != nil {
		t.Fatal(err)
	}
	var indexes [][]int
	for _, group := range split.Groups {
		indexes = append(indexes, group.RowIndexes)
	}
	if !reflect.DeepEqual(indexes, [][]int{{0, 4}, {1}, {2}}) {
		t.Fatalf("row groups = %v", indexes)
	}
	if split.Coverage["A"] != (FactoryCoverage{Matched: 4, Included: 3, Invalid: 1}) || split.Coverage["C"] != (FactoryCoverage{}) {
		t.Fatalf("coverage = %+v", split.Coverage)
	}
	if !reflect.DeepEqual(split.InvalidRowIndexes, []int{3}) {
		t.Fatalf("invalid rows = %v", split.InvalidRowIndexes)
	}
}
