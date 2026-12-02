package report

import "testing"

func TestSavedBindingExpressions(t *testing.T) {
	source := map[string]bool{"reading": true, "code": true, "missing": true}
	record := map[string]string{"reading": "08", "code": "0007", "missing": " "}
	for _, test := range []struct {
		expression string
		want       string
		valid      bool
	}{
		{`"品项 " & [code] & " / " & ([reading] + 2 * 3) & "℃"`, "品项 0007 / 14℃", true},
		{`-([reading] / 2)`, "-4", true},
		{`[reading] / 0 & "℃"`, "", false},
		{`[missing] & "℃"`, "", false},
		{`[code]`, "0007", true},
		{`""`, "", true},
	} {
		t.Run(test.expression, func(t *testing.T) {
			evaluate, err := ParseBindingExpression(test.expression, source)
			if err != nil {
				t.Fatal(err)
			}
			value := evaluate(record)
			if value.text != test.want || value.valid != test.valid {
				t.Fatalf("value=%+v, want %q and valid=%v", value, test.want, test.valid)
			}
		})
	}
	for _, invalid := range []string{`[unknown]`, `[code] [reading]`, `(1 + 2`, `alert([reading])`, `[code] +`} {
		if _, err := ParseBindingExpression(invalid, source); err == nil {
			t.Errorf("accepted invalid expression %q", invalid)
		}
	}
}

func TestBindingExpansionLeavesSourceRowsUnchanged(t *testing.T) {
	rows := []map[string]string{{"count": "02"}, {"count": "invalid"}}
	fields, values, err := ExpandBindingExpressions(map[string]string{"__computed_C5": `[count]*2`}, []string{"count"}, rows)
	if err != nil || len(fields) != 2 || fields[1] != "__computed_C5" {
		t.Fatalf("expand fields %v: %v", fields, err)
	}
	if values[0]["__computed_C5"] != "4" || values[1]["__computed_C5"] != "" || len(rows[0]) != 1 {
		t.Fatalf("source or computed values incorrect: rows=%v values=%v", rows, values)
	}
	if _, _, err := ExpandBindingExpressions(map[string]string{"__computed_C5": "1"}, []string{"__computed_C5"}, rows); err == nil {
		t.Fatal("computed field replaced a source field")
	}
}
