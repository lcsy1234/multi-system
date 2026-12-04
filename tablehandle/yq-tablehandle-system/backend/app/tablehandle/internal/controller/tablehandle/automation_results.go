package tablehandle

import (
	"database/sql"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

func bindAutomationResults(group *ghttp.RouterGroup, store ledger.Store, access *automationAccess) {
	group.GET("/automation/results", automationHandler(access, false, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		params := req.URL.Query()
		factory, state := params.Get("factory"), params.Get("state")
		if factory != "" && !principal.covers([]string{factory}) {
			return nil, apiError{403, "该工厂超出当前权限"}
		}
		if state != "" && state != consts.ReportItemReview && state != consts.ReportItemConfirmed && state != consts.ReportItemFailed {
			return nil, apiError{400, "结果状态无效"}
		}
		page, err := automationPage(params.Get("page"))
		if err != nil {
			return nil, err
		}
		query := ledger.AutomationResultsQuery{
			Factory: factory, State: state, Page: page, Size: 20,
			Line: strings.TrimSpace(params.Get("line")), Product: strings.TrimSpace(params.Get("product")), Rule: strings.TrimSpace(params.Get("rule")),
		}
		if len(query.Line) > 256 || len(query.Product) > 256 || len(query.Rule) > 256 {
			return nil, apiError{400, "筛选值过长"}
		}
		if date := params.Get("date"); date != "" {
			query.DayFrom, err = time.ParseInLocation(time.DateOnly, date, time.FixedZone("CST", 8*60*60))
			if err != nil {
				return nil, apiError{400, "日期应为 YYYY-MM-DD"}
			}
		}
		if date := params.Get("generatedDate"); date != "" {
			query.GeneratedDay, err = time.ParseInLocation(time.DateOnly, date, time.FixedZone("CST", 8*60*60))
			if err != nil {
				return nil, apiError{400, "生成日期应为 YYYY-MM-DD"}
			}
		}
		return store.ListAutomationResults(req.Context(), principal.Factories, query)
	}))
	const result = "/automation/results/:id/:group"
	group.GET(result, automationHandler(access, false, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		return authorizedResult(req, store, principal)
	}))
	group.POST(result+"/delete", automationHandler(access, true, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		key := req.GetRouter("group").String()
		if !archiveID.MatchString(key) {
			return nil, apiError{400, "拆表组合编号无效"}
		}
		err := store.DeleteAutomationResult(req.Context(), principal.Factories, req.GetRouter("id").String(), key, principal.Name)
		return map[string]bool{"deleted": err == nil}, err
	}))
	group.GET(result+"/workbook", automationHandler(access, false, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		id, key := req.GetRouter("id").String(), req.GetRouter("group").String()
		if !archiveID.MatchString(key) {
			return nil, apiError{400, "拆表组合编号无效"}
		}
		book, err := store.AuthorizedAutomationWorkbook(req.Context(), principal.Factories, id, key)
		return map[string]any{"workbook": book}, err
	}))
	group.GET(result+"/pdf", automationHandler(access, false, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		book, err := store.AuthorizedAutomationWorkbook(req.Context(), principal.Factories, req.GetRouter("id").String(), req.GetRouter("group").String())
		if err != nil {
			return nil, err
		}
		pdf, err := resultPDF(req.Context(), book, req.URL.Query().Get("orientation"))
		return map[string]any{"pdf": pdf}, err
	}))
	group.GET(result+"/rows", automationHandler(access, false, func(req *ghttp.Request, principal automationPrincipal) (any, error) {
		return automationResultRows(req, store, principal)
	}))
}

func authorizedResult(req *ghttp.Request, store ledger.Store, principal automationPrincipal) (ledger.AutomationResult, error) {
	id, key := req.GetRouter("id").String(), req.GetRouter("group").String()
	if !archiveID.MatchString(key) {
		return ledger.AutomationResult{}, apiError{400, "拆表组合编号无效"}
	}
	return store.AuthorizedAutomationResult(req.Context(), principal.Factories, id, key)
}

func automationPage(raw string) (int, error) {
	if raw == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 || page > 1000000 {
		return 0, apiError{400, "页码无效"}
	}
	return page, nil
}

func automationResultRows(req *ghttp.Request, store ledger.Store, principal automationPrincipal) (any, error) {
	item, err := authorizedResult(req, store, principal)
	if err != nil {
		return nil, err
	}
	factoryIndex := slices.Index(item.SplitFields, automationFactoryField)
	if !strings.HasPrefix(item.GroupKey, "class-") && (factoryIndex < 0 || len(item.SplitFields) != len(item.Dimensions) || item.Dimensions[factoryIndex] != item.Factory) {
		return nil, sql.ErrNoRows
	}
	page, err := automationPage(req.URL.Query().Get("page"))
	if err != nil {
		return nil, err
	}
	input, err := store.AutomationInput(req.Context(), item.JobID)
	if err != nil {
		return nil, err
	}
	const size = 20
	skip := (page - 1) * size
	total := 0
	rows := make([]map[string]string, 0, size)
	if strings.HasPrefix(item.GroupKey, "class-") {
		var groups []discoveredGroup
		if err := json.Unmarshal(input.Groups, &groups); err != nil {
			return nil, err
		}
		for _, g := range groups {
			if g.Class.ID() == item.GroupKey {
				for _, idx := range g.Rows[min(skip, len(g.Rows)):min(skip+size, len(g.Rows))] {
					rows = append(rows, input.Records[idx])
				}
				return map[string]any{"fields": input.Fields, "rows": rows, "total": len(g.Rows)}, nil
			}
		}
		return nil, sql.ErrNoRows
	}
	for _, record := range input.Records {
		match := true
		for index, field := range item.SplitFields {
			if !resultDimensionMatches(field, record[field], item.Dimensions[index], item.SKUField) {
				match = false
				break
			}
		}
		if match {
			if total >= skip && len(rows) < size {
				rows = append(rows, record)
			}
			total++
		}
	}
	return map[string]any{"fields": input.Fields, "rows": rows, "total": total}, nil
}

func resultDimensionMatches(field, source, dimension, skuField string) bool {
	if field != skuField {
		return source == dimension
	}
	for code := range strings.SplitSeq(source, ",") {
		if strings.TrimSpace(code) == dimension {
			return true
		}
	}
	return false
}
