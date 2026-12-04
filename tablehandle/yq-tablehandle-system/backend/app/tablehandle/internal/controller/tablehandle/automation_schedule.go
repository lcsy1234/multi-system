package tablehandle

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

const automationFactoryField = "factory_code"

type automationScheduleInput struct {
	RequestKey      string                  `json:"requestKey"`
	TemplateCode    string                  `json:"templateCode"`
	TemplateVersion int                     `json:"templateVersion"`
	ScheduleVersion int                     `json:"scheduleVersion"`
	DailyTime       string                  `json:"dailyTime"`
	WindowHours     int                     `json:"windowHours"`
	Enabled         bool                    `json:"enabled"`
	Rules           inspectionScheduleRules `json:"rules"`
}

type automationScheduleView struct {
	TemplateVersion int                     `json:"templateVersion"`
	ScheduleVersion int                     `json:"scheduleVersion"`
	Enabled         bool                    `json:"enabled"`
	NextAt          time.Time               `json:"nextAt"`
	DailyTime       string                  `json:"dailyTime"`
	WindowHours     int                     `json:"windowHours"`
	Rules           inspectionScheduleRules `json:"rules"`
}

type automationPreviewGroup struct {
	Dimensions []string `json:"dimensions"`
	Count      int      `json:"count"`
}

func bindAutomationSchedules(group *ghttp.RouterGroup, store ledger.Store, access *automationAccess) {
	group.POST("/automation/session", access.signIn)
	group.GET("/automation/access", automationHandler(access, false, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		return principal, nil
	}))
	group.GET("/automation/schedules/:id", automationHandler(access, true, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		view, err := automationScheduleFor(req.Context(), store, req.GetRouter("id").String(), principal)
		return map[string]any{"schedule": view}, err
	}))
	group.POST("/automation/trigger", automationHandler(access, true, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		input, err := readAutomationInput(req)
		if err != nil {
			return nil, err
		}
		if !archiveID.MatchString(input.RequestKey) || len(input.RequestKey) > 64 {
			return nil, apiError{400, "手动触发批次编号无效"}
		}
		if _, err = configureInspectionRun(req.Context(), store, principal, &input); err != nil {
			return nil, err
		}
		data, err := json.Marshal(input.Rules)
		if err != nil {
			return nil, err
		}
		return store.QueueManualInspection(req.Context(), ledger.SchedulePublication{TemplateCode: input.TemplateCode, TemplateVersion: input.TemplateVersion, NextAt: time.Now(), WindowHours: input.WindowHours, Rules: data}, input.RequestKey, principal.Name)
	}))
	group.POST("/automation/preview", automationHandler(access, true, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		input, err := readAutomationInput(req)
		if err != nil {
			return nil, err
		}
		preview, _, err := previewAutomationSchedule(req.Context(), store, principal, &input, time.Now())
		return preview, err
	}))
	group.PUT("/automation/schedules/:id", automationHandler(access, true, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		input, err := readAutomationInput(req)
		if err != nil {
			return nil, err
		}
		input.TemplateCode = req.GetRouter("id").String()
		if _, err := automationScheduleFor(req.Context(), store, input.TemplateCode, principal); err != nil {
			return nil, err
		}
		if !input.Enabled {
			err := store.DisableSchedule(req.Context(), input.TemplateCode, input.ScheduleVersion)
			return map[string]bool{"enabled": false}, err
		}
		_, planned, err := previewAutomationSchedule(req.Context(), store, principal, &input, time.Now())
		if err != nil {
			return nil, err
		}
		input.Rules.DailyTime = input.DailyTime
		data, err := json.Marshal(input.Rules)
		if err != nil {
			return nil, err
		}
		schedule, err := store.PublishSchedule(req.Context(), ledger.SchedulePublication{
			TemplateCode: input.TemplateCode, TemplateVersion: input.TemplateVersion,
			ScheduleVersion: input.ScheduleVersion, NextAt: planned,
			WindowHours: input.WindowHours, Rules: data,
		})
		return map[string]any{"enabled": true, "scheduleVersion": schedule.Version, "nextAt": schedule.NextAt}, err
	}))
}

func automationHandler(access *automationAccess, manage bool, handle func(*ghttp.Request, automationPrincipal) (any, error)) ghttp.HandlerFunc {
	return func(req *ghttp.Request) {
		req.Response.Header().Set("Cache-Control", "no-store")
		principal, ok := access.principal(req)
		if !ok {
			writeJSON(req, 401, map[string]string{"error": "请登录自动巡检报表"})
			return
		}
		if manage && !principal.Manage {
			writeJSON(req, 403, map[string]string{"error": "当前身份不能配置自动巡检计划"})
			return
		}
		if id := req.GetRouter("id").String(); id != "" && !archiveID.MatchString(id) {
			writeJSON(req, 400, map[string]string{"error": "编号无效"})
			return
		}
		value, err := handle(req, principal)
		if err == nil {
			writeJSON(req, 200, value)
			return
		}
		var invalid apiError
		switch {
		case errors.As(err, &invalid):
			writeJSON(req, invalid.status, map[string]string{"error": invalid.message})
		case errors.Is(err, ledger.Conflict):
			writeJSON(req, 409, map[string]string{"error": "配置已变化，请刷新版本"})
		case errors.Is(err, sql.ErrNoRows):
			writeJSON(req, 404, map[string]string{"error": "记录不存在"})
		default:
			glog.Warning(req.Context(), "自动巡检报表请求失败")
			writeJSON(req, 500, map[string]string{"error": "自动巡检报表服务不可用"})
		}
	}
}

func readAutomationInput(req *ghttp.Request) (automationScheduleInput, error) {
	var input automationScheduleInput
	req.Body = http.MaxBytesReader(req.Response.RawWriter(), req.Body, 96<<10)
	if json.NewDecoder(req.Body).Decode(&input) != nil {
		return input, apiError{400, "自动巡检计划配置无效"}
	}
	input.Rules.FactoryField = automationFactoryField
	input.Rules.SKUField = ""
	if slices.Contains(input.Rules.SplitFields, "sku_names") {
		return input, apiError{400, "按产品品项拆表请选择产品 SKU 编码"}
	}
	if slices.Contains(input.Rules.SplitFields, automationSKUField) {
		input.Rules.SKUField = automationSKUField
	}
	return input, nil
}

func automationScheduleFor(ctx context.Context, store ledger.Store, code string, principal automationPrincipal) (*automationScheduleView, error) {
	schedule, err := store.AutomationSchedule(ctx, code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	release, err := store.AutomationRelease(ctx, schedule.ReleaseID)
	if err != nil {
		return nil, err
	}
	var rules inspectionScheduleRules
	if err := json.Unmarshal(release.Rules, &rules); err != nil {
		return nil, err
	}
	if !principal.covers(rules.Factories) {
		return nil, apiError{403, "现有计划超出当前工厂权限"}
	}
	return &automationScheduleView{release.TemplateVersion, schedule.Version, schedule.Enabled, schedule.NextAt, rules.DailyTime, release.WindowHours, rules}, nil
}

func previewAutomationSchedule(ctx context.Context, store ledger.Store, principal automationPrincipal, input *automationScheduleInput, now time.Time) (any, time.Time, error) {
	template, err := configureInspectionRun(ctx, store, principal, input)
	if err != nil {
		return nil, time.Time{}, err
	}
	if input.Rules.Take < 0 || input.Rules.Take > 20 {
		return nil, time.Time{}, apiError{400, "截取条数应为 1 至 20"}
	}
	planned, err := input.Rules.Next(now, input.DailyTime)
	if err != nil {
		return nil, time.Time{}, apiError{400, err.Error()}
	}
	original, err := store.OriginalVersion(ctx, input.TemplateCode, input.TemplateVersion)
	if err != nil {
		return nil, time.Time{}, err
	}
	source := openInspectionSource()
	if source.db != nil {
		defer source.db.Close()
	}
	rules := input.Rules
	run, err := prepareInspectionRun(ctx, source, inspectionRunScope{
		timing: rules.TriggerRules, discover: rules.Discover, timeField: rules.TimeField, hours: input.WindowHours, factoryField: rules.FactoryField,
		factories: rules.Factories, splitFields: rules.SplitFields, cascadeFields: rules.CascadeFields, splitParents: rules.SplitParents, actualOnly: rules.ActualOnly, skuField: rules.SKUField, filters: rules.Filters, keyword: rules.Keyword,
	}, planned)
	if err != nil {
		return nil, time.Time{}, err
	}
	batch, err := prepareDiscoveredBatch(ctx, store.PreviewClassifications, ledger.AutomationRelease{TemplateCode: template.ID, TemplateVersion: template.Version, Config: template.Config}, rules, run)
	if err != nil {
		return nil, time.Time{}, err
	}
	groups := make([]automationPreviewGroup, 0, len(run.split.Groups))
	var sample []byte
	for i, group := range run.split.Groups {
		if batch != nil {
			group.RowIndexes = batch.Groups[i].Rows
			run.split.Groups[i] = group
		}
		groups = append(groups, automationPreviewGroup{Dimensions: group.Dimensions, Count: len(group.RowIndexes)})
	}
	if len(run.split.Groups) != 0 {
		records := run.groupRecords(run.split.Groups[0])
		var part *discoveredGroup
		if batch != nil {
			part = &batch.Groups[0]
		}
		layout := rules.Sheets
		if part != nil && part.Class.ReleaseID != "" {
			original, layout, err = inspectionReleaseLayout(ctx, store, part.Class.ReleaseID)
			if err != nil {
				return nil, time.Time{}, err
			}
		}
		workbook, err := renderDiscoveredWorkbook(original, layout, run.fields, records, part)
		if err != nil {
			return nil, time.Time{}, err
		}
		sample = workbook.Workbook
	} else if err := validateEmptyAutomationLayout(original, rules.Sheets, run.fields); err != nil {
		return nil, time.Time{}, err
	}
	return map[string]any{"discovery": batch.stats(), "from": run.from, "until": run.until, "matched": len(run.records), "groups": groups, "coverage": run.split.Coverage, "sample": sample}, planned, nil
}

func validateEmptyAutomationLayout(original []byte, sheets []columnReportSheet, fields []string) error {
	if len(sheets) > 32 {
		return apiError{400, "工作表数量超出容量"}
	}
	seen := map[string]bool{}
	for _, sheet := range sheets {
		if seen[sheet.Name] {
			return apiError{400, "工作表配置重复"}
		}
		seen[sheet.Name] = true
		record := map[string]string{sheet.Rule.Header: "预览"}
		if sheet.Detail != nil {
			for _, field := range sheet.Detail.Bindings {
				record[field] = "预览"
			}
		}
		if sheet.Rule.Mode == "block" {
			for _, field := range sheet.Rule.BlockBindings {
				record[field] = "预览"
			}
		}
		if sheet.Rule.Mode == "batch" {
			for _, item := range sheet.Rule.Lines {
				record[sheet.Rule.Item] = item
				break
			}
			record[sheet.Rule.Value] = "0"
		}
		if _, err := writeColumnReport(bytes.NewReader(original), &columnReportRequest{
			Sheets: []columnReportSheet{sheet}, Fields: fields, Records: []map[string]string{record},
		}); err != nil {
			return err
		}
	}
	return nil
}

func configureInspectionRun(ctx context.Context, store ledger.Store, principal automationPrincipal, input *automationScheduleInput) (ledger.Template, error) {
	if !principal.covers(input.Rules.Factories) {
		return ledger.Template{}, apiError{403, "所选工厂超出当前权限"}
	}
	if !archiveID.MatchString(input.TemplateCode) || input.WindowHours < 1 || len(input.Rules.Sheets) == 0 {
		return ledger.Template{}, apiError{400, "请选择有效模板、取数范围与动态列配置"}
	}
	template, err := store.Template(ctx, input.TemplateCode)
	if err != nil {
		return ledger.Template{}, err
	}
	if template.Version != input.TemplateVersion {
		return ledger.Template{}, ledger.Conflict
	}
	var config struct {
		SplitFields   []string
		CascadeFields []string
		SplitParents  []string
		ActualOnly    bool
		FilterFields  []string
		Defaults      map[string]string
	}
	if err := json.Unmarshal(template.Config, &config); err != nil {
		return ledger.Template{}, err
	}
	input.Rules.Discover = template.Classification == nil && len(config.SplitFields) > 0
	if input.Rules.Discover {
		input.Rules.SplitFields = config.SplitFields
		input.Rules.CascadeFields = config.CascadeFields
		input.Rules.SplitParents = config.SplitParents
		input.Rules.ActualOnly = config.ActualOnly
		input.Rules.SKUField = ""
		if slices.Contains(config.SplitFields, automationSKUField) {
			input.Rules.SKUField = automationSKUField
		}
		input.Rules.Filters = nil
		for _, key := range config.FilterFields {
			if v := config.Defaults[key]; v != "" {
				input.Rules.Filters = append(input.Rules.Filters, inspectionFilter{Key: key, Value: v})
			}
		}
	}
	if template.Classification != nil {
		filters, err := template.Classification.Filters(ctx, template.Config)
		if err != nil {
			return ledger.Template{}, apiError{400, err.Error()}
		}
		if template.FilterStatus != "fixed" {
			return ledger.Template{}, apiError{400, "请先保存分类模板的固定筛选"}
		}
		for _, filter := range input.Rules.Filters {
			if filter.Key == template.Classification.Key && (filter.Value != template.Classification.Value || filter.Start != "" || filter.End != "") {
				return ledger.Template{}, apiError{400, "固定筛选与模板分类条件冲突"}
			}
		}
		input.Rules.Filters = nil
		keys := make([]string, 0, len(filters))
		for key := range filters {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			input.Rules.Filters = append(input.Rules.Filters, inspectionFilter{Key: key, Value: filters[key]})
		}
	}
	return template, nil
}
