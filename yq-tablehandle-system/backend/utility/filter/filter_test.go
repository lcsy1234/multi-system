package filter

import (
	"reflect"
	"testing"
)

type testFilter struct {
	Name   string  `filter:"like"`
	Remark string  `filter:"eq"`
	IdFrom int64   `filter:"gte,id"`
	Ids    []int   `filter:"in,id"`
	Nick   *string `filter:"eq,nickname"`
	Skip   string  `filter:"-"`
	NoTag  string
}

func TestBuildConditionMapsTagsToConditions(t *testing.T) {
	nick := "neo"
	condition := buildCondition(&testFilter{
		Name:   `50%_off`,
		Remark: "hello",
		IdFrom: 10,
		Ids:    []int{1, 2},
		Nick:   &nick,
		Skip:   "ignored",
		NoTag:  "ignored",
	})

	want := map[string]any{
		"name LIKE ?":  `%50\%\_off%`,
		"remark = ?":   "hello",
		"id >= ?":      int64(10),
		"id IN (?)":    []int{1, 2},
		"nickname = ?": "neo",
	}
	if !reflect.DeepEqual(condition, want) {
		t.Fatalf("condition = %#v, want %#v", condition, want)
	}
}

func TestBuildConditionIgnoresEmptyInput(t *testing.T) {
	if got := buildCondition(nil); got != nil {
		t.Fatalf("nil input = %#v", got)
	}
	if got := buildCondition((*testFilter)(nil)); got != nil {
		t.Fatalf("nil pointer input = %#v", got)
	}
	if got := buildCondition("not a struct"); got != nil {
		t.Fatalf("non-struct input = %#v", got)
	}
	if got := buildCondition(testFilter{}); got != nil {
		t.Fatalf("empty struct = %#v", got)
	}
}

func TestBuildConditionSkipsUnsupportedValues(t *testing.T) {
	type unsupported struct {
		NotEmpty []int  `filter:"in"`
		Unknown  string `filter:"between"`
		Empty    string `filter:"eq"`
	}
	condition := buildCondition(unsupported{
		NotEmpty: []int{1},
		Unknown:  "x",
	})
	want := map[string]any{"not_empty IN (?)": []int{1}}
	if !reflect.DeepEqual(condition, want) {
		t.Fatalf("condition = %#v, want %#v", condition, want)
	}
}

func TestParseTag(t *testing.T) {
	tests := []struct {
		tag        string
		field      string
		wantOp     string
		wantColumn string
		wantOK     bool
	}{
		{"like", "UserName", opLike, "user_name", true},
		{"gte,id", "IdFrom", opGte, "id", true},
		{",created_at", "CreatedFrom", opEq, "created_at", true},
		{"-", "Internal", "", "", false},
	}
	for _, tt := range tests {
		op, column, ok := parseTag(tt.tag, tt.field)
		if op != tt.wantOp || column != tt.wantColumn || ok != tt.wantOK {
			t.Fatalf("parseTag(%q, %q) = (%q, %q, %v), want (%q, %q, %v)",
				tt.tag, tt.field, op, column, ok, tt.wantOp, tt.wantColumn, tt.wantOK)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	if got, want := escapeLike(`a%b_c\d`), `a\%b\_c\\d`; got != want {
		t.Fatalf("escapeLike() = %q, want %q", got, want)
	}
}

func TestByReturnsBuilder(t *testing.T) {
	builder := By(testFilter{Remark: "hello"})
	if builder == nil {
		t.Fatal("By() returned nil")
	}
	if _, ok := builder.(QueryBuilderFunc); !ok {
		t.Fatalf("By() type = %T", builder)
	}
}
