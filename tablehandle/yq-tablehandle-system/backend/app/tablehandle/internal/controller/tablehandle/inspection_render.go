package tablehandle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
)

const inspectionRenderLease = 2 * time.Minute

func inspectionGroupKey(dimensions []string) (string, error) {
	encoded, err := json.Marshal(dimensions)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(encoded)
	return hex.EncodeToString(hash[:]), nil
}

func renderNextInspection(ctx context.Context, store ledger.Store, now func() time.Time) (*ledger.AutomationJob, error) {
	glog.Infof(ctx, "执行自动巡检工作簿渲染")
	job, err := store.ClaimAutomationRender(ctx, now(), inspectionRenderLease)
	if err != nil || job == nil {
		return job, err
	}
	return job, renderInspectionJob(ctx, store, *job, now)
}

func renderInspectionJob(ctx context.Context, store ledger.Store, job ledger.AutomationJob, now func() time.Time) error {
	release, err := store.AutomationRelease(ctx, job.ReleaseID)
	if err != nil {
		return err
	}
	var rules inspectionScheduleRules
	if err := json.Unmarshal(release.Rules, &rules); err != nil {
		return err
	}
	input, err := store.AutomationInput(ctx, job.ID)
	if err != nil {
		return err
	}
	split, err := report.SplitFactoryReportsBySKU(rules.FactoryField, rules.SplitFields, rules.Factories, rules.SKUField, input.Records)
	if err != nil {
		return err
	}
	done, err := store.CompletedAutomationGroups(ctx, job.ID)
	if err != nil {
		return err
	}
	total := len(split.Groups)
	split.Groups = slices.DeleteFunc(split.Groups, func(group report.FactoryReportGroup) bool {
		key, _ := inspectionGroupKey(group.Dimensions)
		return done[key]
	})
	factoryIndex := slices.Index(rules.SplitFields, rules.FactoryField)
	run := preparedInspectionRun{fields: input.Fields, records: input.Records, split: split, skuField: rules.SKUField, splitFields: rules.SplitFields}
	err = renderInspectionColumns(ctx, release.Original, rules.Sheets, run, func(result inspectionColumnResult) error {
		key, err := inspectionGroupKey(result.dimensions)
		if err != nil {
			return err
		}
		item := ledger.AutomationItem{GroupKey: key, Dimensions: result.dimensions, Factory: result.dimensions[factoryIndex], Workbook: result.workbook}
		item.Tags = inspectionResultTags(result.records, rules.Filters, rules.Keyword)
		if result.err != nil {
			item.ErrorMessage = "工作簿生成失败，请检查模板和映射"
			var validation apiError
			if errors.As(result.err, &validation) && validation.status == 400 {
				item.ErrorMessage = validation.message
			}
		}
		return store.SaveAutomationItem(ctx, job, item, now())
	})
	if err != nil {
		return err
	}
	return store.FinishAutomationRender(ctx, job, total, now())
}

func inspectionResultTags(records []map[string]string, filters []inspectionFilter, keyword string) []ledger.AutomationItemTag {
	var tags []ledger.AutomationItemTag
	seen := map[ledger.AutomationItemTag]bool{}
	add := func(kind, value string) {
		value = strings.TrimSpace(value)
		tag := ledger.AutomationItemTag{Kind: kind, Value: value}
		if value != "" && !seen[tag] {
			seen[tag] = true
			tags = append(tags, tag)
		}
	}
	for _, row := range records {
		add("line", row["line_code"])
		for sku := range strings.SplitSeq(row[automationSKUField], ",") {
			add("product", sku)
		}
	}
	for _, filter := range filters {
		if filter.Value != "" {
			add("rule", filter.Key+" = "+filter.Value)
		} else if filter.Start != "" || filter.End != "" {
			add("rule", filter.Key+" "+filter.Start+" 至 "+filter.End)
		}
	}
	add("rule", keyword)
	return tags
}
