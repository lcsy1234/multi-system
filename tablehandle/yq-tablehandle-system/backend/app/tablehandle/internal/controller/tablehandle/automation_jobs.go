package tablehandle

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

func bindAutomationJobs(group *ghttp.RouterGroup, store ledger.Store, access *automationAccess) {
	group.GET("/automation/schedules/:id/jobs", automationHandler(access, true, func(req *ghttp.Request, actor automationPrincipal) (any, error) {
		jobs, err := store.AutomationJobs(req.Context(), req.GetRouter("id").String())
		if err != nil {
			return nil, err
		}
		allowed := make([]ledger.AutomationJobInfo, 0, len(jobs))
		for _, job := range jobs {
			if hasJobScope(job.Rules, actor) {
				allowed = append(allowed, job)
			}
		}
		return map[string]any{"items": allowed}, nil
	}))
	group.POST("/automation/jobs/:id/retry", automationHandler(access, true, func(req *ghttp.Request, actor automationPrincipal) (any, error) {
		job, err := managedAutomationJob(req.Context(), store, req.GetRouter("id").String(), actor)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": job.ID}, store.RetryAutomationJob(req.Context(), job.ID)
	}))
	group.POST("/automation/jobs/:id/recalculate", automationHandler(access, true, func(req *ghttp.Request, actor automationPrincipal) (any, error) {
		job, err := managedAutomationJob(req.Context(), store, req.GetRouter("id").String(), actor)
		if err != nil {
			return nil, err
		}
		var input struct{ RequestKey string }
		decoder := json.NewDecoder(http.MaxBytesReader(req.Response.RawWriter(), req.Body, 4096))
		if decoder.Decode(&input) != nil || !archiveID.MatchString(input.RequestKey) {
			return nil, apiError{400, "重算请求编号无效"}
		}
		return store.RecalculateAutomationJob(req.Context(), job.ID, input.RequestKey, actor.Name)
	}))
	group.GET("/automation/jobs/:id/compare/:group", automationHandler(access, false, func(req *ghttp.Request, actor automationPrincipal) (any, error) {
		return compareAutomationJob(req.Context(), store, req.GetRouter("id").String(), req.GetRouter("group").String(), actor)
	}))
	group.GET("/automation/jobs/:id/compare", automationHandler(access, true, func(req *ghttp.Request, actor automationPrincipal) (any, error) {
		job, err := managedAutomationJob(req.Context(), store, req.GetRouter("id").String(), actor)
		if err != nil {
			return nil, err
		}
		if job.ParentID == "" {
			return nil, sql.ErrNoRows
		}
		page, err := automationPage(req.URL.Query().Get("page"))
		if err != nil {
			return nil, err
		}
		items, total, err := store.AutomationComparisonGroups(req.Context(), actor.Factories, job.ParentID, job.ID, page)
		return map[string]any{"items": items, "total": total}, err
	}))
}

func hasJobScope(encoded json.RawMessage, actor automationPrincipal) bool {
	var rules inspectionScheduleRules
	return json.Unmarshal(encoded, &rules) == nil && actor.covers(rules.Factories)
}

func managedAutomationJob(ctx context.Context, store ledger.Store, id string, actor automationPrincipal) (ledger.AutomationJob, error) {
	job, err := store.AutomationJob(ctx, id)
	if err != nil {
		return job, err
	}
	release, err := store.AutomationRelease(ctx, job.ReleaseID)
	if err != nil {
		return job, err
	}
	if !hasJobScope(release.Rules, actor) {
		return job, apiError{403, "任务范围超出当前工厂权限"}
	}
	return job, nil
}
