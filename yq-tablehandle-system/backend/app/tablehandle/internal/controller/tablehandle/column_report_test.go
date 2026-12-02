package tablehandle

import "testing"

func TestColumnSourceDatePresentation(t *testing.T) {
	for _, sample := range []struct{ key, value, want string }{
		{"first_exec_time", "46000.5", "2025-12-09 12:00:00"},
		{"stat_date", "46000.5", "2025-12-09"},
		{"task_code", "0008", "0008"},
		{"first_exec_time", "2025-12-09 12:00:00", "2025-12-09 12:00:00"},
	} {
		if got := columnSourceValue(sample.key, sample.value); got != sample.want {
			t.Fatalf("%s: %q != %q", sample.key, got, sample.want)
		}
	}
}
