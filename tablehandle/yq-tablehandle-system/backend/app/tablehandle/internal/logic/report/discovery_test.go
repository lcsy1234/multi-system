package report

import (
	"strconv"
	"strings"
	"testing"
)

func TestDiscoverInspectionCombinations(t *testing.T) {
	rows := []map[string]string{
		{"factory": "A", "line": "1", "sku": "a,b,b"}, {"factory": "A", "line": "2", "sku": "b,c"},
		{"factory": "B", "line": "2", "sku": "a,d"}, {"factory": "B", "line": "3", "sku": "c"},
		{"factory": "B", "sku": "d"}, {"factory": "outside", "line": "4", "sku": "e"},
	}
	split, err := DiscoverInspectionCombinations("factory", []string{"factory", "line", "sku"}, []string{"A", "B"}, "sku", rows)
	if err != nil || len(split.Groups) != 24 {
		t.Fatalf("groups=%d err=%v", len(split.Groups), err)
	}
	filled := 0
	for _, group := range split.Groups {
		if len(group.RowIndexes) > 0 {
			filled++
		}
	}
	if filled != 7 || split.Coverage["B"].Invalid != 1 {
		t.Fatalf("filled=%d coverage=%v", filled, split.Coverage)
	}
}

func TestDiscoveryIncludesValuesFromIncompleteRowsAndStopsBeforeCapacity(t *testing.T) {
	fields := []string{"line", "sku"}
	rows := []map[string]string{{"f": "A", "line": "one"}, {"f": "A", "sku": "001"}}
	split, err := DiscoverInspectionCombinations("f", fields, []string{"A"}, "sku", rows)
	if err != nil || len(split.Groups) != 1 || len(split.Groups[0].RowIndexes) != 0 || len(split.InvalidRowIndexes) != 2 {
		t.Fatalf("incomplete rows: %+v %v", split, err)
	}
	split, err = DiscoverInspectionCombinations("f", fields, []string{"A"}, "sku", nil)
	if err != nil || len(split.Groups) != 0 {
		t.Fatalf("empty range = %+v %v", split, err)
	}
	rows = nil
	for i := range 110 {
		value := strconv.Itoa(i)
		rows = append(rows, map[string]string{"f": "A", "line": value, "sku": value})
	}
	split, err = DiscoverInspectionCombinations("f", fields, []string{"A"}, "sku", rows)
	if err == nil || !strings.Contains(err.Error(), "12100") || !strings.Contains(err.Error(), "line=110") || len(split.Groups) != 0 {
		t.Fatalf("capacity: %d %v", len(split.Groups), err)
	}
}
