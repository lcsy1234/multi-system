package demo

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
)

func TestToProtoDemoItem(t *testing.T) {
	created := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	item := model.DemoItemOutput{
		Id:        7,
		Name:      "demo",
		Remark:    "hello",
		CreatedAt: gtime.NewFromTime(created),
		UpdatedAt: gtime.NewFromTime(updated),
	}

	got := toProtoDemoItem(item)
	if got.GetId() != 7 || got.GetName() != "demo" || got.GetRemark() != "hello" {
		t.Fatalf("scalar fields not converted: %+v", got)
	}
	if got.GetCreatedAt().AsTime() != created || got.GetUpdatedAt().AsTime() != updated {
		t.Fatalf("timestamps not converted: %v / %v", got.GetCreatedAt(), got.GetUpdatedAt())
	}
}

func TestToProtoDemoItemKeepsNilTimestamps(t *testing.T) {
	got := toProtoDemoItem(model.DemoItemOutput{Id: 1, Name: "x"})
	if got.GetCreatedAt() != nil || got.GetUpdatedAt() != nil {
		t.Fatalf("nil timestamps should stay nil: %v / %v", got.GetCreatedAt(), got.GetUpdatedAt())
	}
}

func TestToProtoDemoItems(t *testing.T) {
	got := toProtoDemoItems([]model.DemoItemOutput{{Id: 1}, {Id: 2}})
	if len(got) != 2 || got[0].GetId() != 1 || got[1].GetId() != 2 {
		t.Fatalf("list conversion mismatch: %+v", got)
	}
}
