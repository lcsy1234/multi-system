package report

import "testing"

func TestColumnPlanPreservesRecordsAndReservedColumns(t *testing.T) {
	rule := ColumnRule{Mode: "batch", Start: "B2", End: "C4", Header: "batch", Item: "item", Value: "value", Lines: map[int]string{3: "P", 4: "T"}}
	fields := []string{"batch", "item", "value"}
	records := []map[string]string{{"batch": "Y", "item": "T", "value": "08"}, {"batch": "X", "item": "P", "value": "7"}, {"batch": "Y", "item": "P", "value": "6"}, {"batch": "X", "item": "OTHER", "value": "99"}}
	plan, err := PlanColumns(rule, fields, records, 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	for address, expected := range map[string]string{"C2": "Y", "D2": "X", "C3": "6", "D3": "7", "C4": "08", "D4": ""} {
		if actual := plan.Values[address]; actual != expected {
			t.Fatalf("%s: got %q want %q", address, actual, expected)
		}
	}
	if _, overwritten := plan.Values["E2"]; overwritten {
		t.Fatal("reserved column overwritten")
	}
	if plan.Columns != 2 || plan.Skipped != 1 || plan.Empty != 1 {
		t.Fatalf("unexpected counts: %+v", plan)
	}
	records = append(records, records[0])
	if _, err = PlanColumns(rule, fields, records, 4, 4); err == nil {
		t.Fatal("duplicate batch item accepted")
	}
	rule.Mode = "record"
	rule.Lines = map[int]string{3: "item", 4: "value"}
	plan, err = PlanColumns(rule, fields, records, 4, 4)
	if err != nil || plan.Columns != 5 {
		t.Fatalf("record mode collapsed records: %+v %v", plan, err)
	}
}
