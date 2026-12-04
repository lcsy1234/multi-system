package report

import "testing"

func TestSharedAndIndependentPaths(t *testing.T) {
	fields := []string{"factory", "line", "post", "sku", "dept", "job"}
	parents := []string{"", "factory", "line", "factory", "", "dept"}
	data := [][]string{{"A", "1", "P", "X,X", "D1", "J1"}, {"A", "1", "P", "X", "D1", "J1"}, {"A", "2", "P", "Y", "D1", "J2"}, {"B", "1", "P", "Z", "D2", "J1"}, {"outside", "3", "P", "Q", "D3", "J3"}}
	var rows []map[string]string
	for _, values := range data {
		row := map[string]string{}
		for index, key := range fields {
			row[key] = values[index]
		}
		rows = append(rows, row)
	}
	for _, actual := range []bool{false, true} {
		split, err := DiscoverPaths("factory", fields, []string{"A", "B"}, "sku", rows, parents, actual)
		if err != nil {
			t.Fatal(err)
		}
		want := 15
		if actual {
			want = 3
		}
		if len(split.Groups) != want {
			t.Fatalf("groups=%d want=%d", len(split.Groups), want)
		}
		filled, members := 0, 0
		for _, group := range split.Groups {
			values := group.Dimensions
			if (values[0] == "B") != (values[3] == "Z") || (values[4] == "D2" && values[5] == "J2") {
				t.Fatal(values)
			}
			if len(group.RowIndexes) > 0 {
				filled++
				members += len(group.RowIndexes)
			}
		}
		if filled != 3 || members != 4 {
			t.Fatalf("filled=%d members=%d", filled, members)
		}
	}
	if _, err := SplitPaths(fields, []string{"line", "factory", "line", "factory", "", "dept"}); err == nil {
		t.Fatal("cycle accepted")
	}
}
