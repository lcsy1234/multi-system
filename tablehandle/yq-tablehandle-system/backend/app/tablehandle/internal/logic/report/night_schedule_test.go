package report

import (
	"testing"
	"time"
)

// A slot is strictly later than now, including exactly-on-boundary publication.
func TestNightCadencesAndWindow(t *testing.T) {
	zone := time.FixedZone("Asia/Shanghai", 8*60*60)
	now := time.Date(2026, 12, 3, 2, 30, 0, 0, zone)
	for _, v := range []struct {
		rule TriggerRules
		want time.Time
	}{
		{TriggerRules{Frequency: "daily"}, now.AddDate(0, 0, 1)},
		{TriggerRules{Frequency: "halfDay"}, now.Add(12 * time.Hour)},
		{TriggerRules{Frequency: "weekly", Weekday: int(time.Thursday)}, now.AddDate(0, 0, 7)},
	} {
		result, err := v.rule.Next(now, "02:30")
		if err != nil || !result.Equal(v.want) {
			t.Fatalf("%s: %s %v", v.rule.Frequency, result, err)
		}
		from, to, err := v.rule.Window(result, 12)
		if err != nil || !to.Equal(result) || to.Sub(from) != 12*time.Hour {
			t.Fatal("rolling window", from, to, err)
		}
	}
	month := TriggerRules{ReplayMonth: "2025-11"}
	from, to, err := month.Window(now, 24)
	if err != nil || from.Format(time.RFC3339) != "2025-11-01T00:00:00+08:00" || to.Format(time.RFC3339) != "2025-12-01T00:00:00+08:00" {
		t.Fatal("replay window", from, to, err)
	}
	if _, _, err = (TriggerRules{ReplayMonth: "2025-13"}).Window(now, 24); err == nil {
		t.Fatal("invalid month accepted")
	}
}
func TestNightTwoFactoriesThreeSKUs(t *testing.T) {
	factories := []string{"factory-A", "factory-B"}
	rows := []map[string]string{{"factory": "factory-A", "sku": "01,02,03"}, {"factory": "factory-B", "sku": "01,02,03"}}
	split, err := SplitFactoryReportsBySKU("factory", []string{"factory", "sku"}, factories, "sku", rows)
	if err != nil || len(split.Groups) != 6 {
		t.Fatalf("groups=%v err=%v", split, err)
	}
	seen := map[[2]string]bool{}
	for _, group := range split.Groups {
		seen[[2]string{group.Dimensions[0], group.Dimensions[1]}] = true
	}
	for _, f := range factories {
		for _, sku := range []string{"01", "02", "03"} {
			if !seen[[2]string{f, sku}] {
				t.Fatal("missing", f, sku)
			}
		}
	}
}
