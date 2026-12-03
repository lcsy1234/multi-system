package tablehandle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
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
	if rules.Discover {
		var groups []discoveredGroup
		if err = json.Unmarshal(input.Groups, &groups); err != nil {
			return err
		}
		return renderDiscoveredBatch(ctx, store, job, release, rules, input, groups, now)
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

func renderDiscoveredBatch(ctx context.Context, store ledger.Store, job ledger.AutomationJob, release ledger.AutomationRelease, rules inspectionScheduleRules, input ledger.FrozenAutomationInput, groups []discoveredGroup, now func() time.Time) error {
	done, err := store.CompletedAutomationGroups(ctx, job.ID)
	if err != nil {
		return err
	}
	run := preparedInspectionRun{records: input.Records, skuField: rules.SKUField, splitFields: rules.SplitFields}
	layoutID := release.ID
	original, sheets := release.Original, rules.Sheets
	for _, group := range groups {
		key := group.Class.ID()
		if done[key] {
			continue
		}
		var dims []string
		for _, p := range group.Class.Parts() {
			dims = append(dims, p.Value)
		}
		records := run.groupRecords(report.FactoryReportGroup{Dimensions: dims, RowIndexes: group.Rows})
		item := ledger.AutomationItem{GroupKey: key, Dimensions: dims}
		factories := rules.Factories
		if index := slices.Index(rules.SplitFields, rules.FactoryField); index >= 0 {
			factories = []string{dims[index]}
		}
		item.Factory = factories[0]
		for _, factory := range factories {
			item.Tags = append(item.Tags, ledger.AutomationItemTag{Kind: "scope", Value: factory})
		}
		item.Tags = append(item.Tags, inspectionResultTags(records, append(slices.Clone(rules.Filters), group.Filters...), rules.Keyword)...)
		item.Tags = append(item.Tags, ledger.AutomationItemTag{Kind: "combination", Value: group.Class.Label}, ledger.AutomationItemTag{Kind: "parent_version", Value: strconv.Itoa(group.Class.ParentVersion)})
		if len(records) == 0 {
			item.Tags = append(item.Tags, ledger.AutomationItemTag{Kind: "match", Value: "无匹配数据"})
		}
		wanted := group.Class.ReleaseID
		if wanted == "" {
			wanted = release.ID
		}
		if layoutID != wanted {
			original, sheets, err = inspectionReleaseLayout(ctx, store, wanted)
			if err != nil {
				return err
			}
			layoutID = wanted
		}
		result, err := renderDiscoveredWorkbook(original, sheets, input.Fields, records, &group)
		if err != nil {
			item.ErrorMessage = err.Error()
		} else {
			item.Workbook = result.Workbook
		}
		if err := store.SaveAutomationItem(ctx, job, item, now()); err != nil {
			return err
		}
	}
	return store.FinishAutomationRender(ctx, job, len(groups), now())
}

func inspectionReleaseLayout(ctx context.Context, store ledger.Store, id string) ([]byte, []columnReportSheet, error) {
	release, err := store.AutomationRelease(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	var rules inspectionScheduleRules
	if err := json.Unmarshal(release.Rules, &rules); err != nil {
		return nil, nil, err
	}
	return release.Original, rules.Sheets, nil
}
