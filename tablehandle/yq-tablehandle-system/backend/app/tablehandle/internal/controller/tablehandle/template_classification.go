package tablehandle

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

type deriveTemplatesInput struct {
	Version int      `json:"version"`
	Key     string   `json:"key"`
	Values  []string `json:"values"`
}

func bindClassifications(group *ghttp.RouterGroup, store ledger.Store) {
	group.POST("/report-templates/:id/classifications", ledgerHandler(func(req *ghttp.Request, id string) (any, error) {
		var input deriveTemplatesInput
		if json.NewDecoder(req.Body).Decode(&input) != nil || input.Version < 1 || input.Key == "" || len(input.Values) == 0 || len(input.Values) > 100 {
			return nil, badLedger
		}
		parent, err := store.Template(req.Context(), id)
		if err != nil {
			return nil, err
		}
		if parent.Version != input.Version || parent.Classification != nil {
			return nil, ledger.Conflict
		}
		if err := checkClassificationBinding(parent.Config, input.Key); err != nil {
			return nil, err
		}
		choices, err := resolveClassificationChoices(req.Context(), input.Key, input.Values)
		if err != nil {
			return nil, err
		}
		ids, err := store.Derive(req.Context(), id, input.Version, input.Key, choices, "未识别")
		return map[string]any{"ids": ids}, err
	}))
	group.PUT("/report-templates/:id/classification", ledgerHandler(func(req *ghttp.Request, id string) (any, error) {
		var input struct {
			Version       int `json:"version"`
			ParentVersion int `json:"parentVersion"`
		}
		if json.NewDecoder(req.Body).Decode(&input) != nil || input.Version < 1 {
			return nil, badLedger
		}
		child, err := store.Template(req.Context(), id)
		if err != nil {
			return nil, err
		}
		if child.Classification == nil {
			return nil, badLedger
		}
		parent, err := store.Template(req.Context(), child.Classification.ParentID)
		if err != nil {
			return nil, err
		}
		if err := checkClassificationBinding(parent.Config, child.Classification.Key); len(child.Classification.Conditions) == 0 && err != nil {
			return nil, err
		}
		version, err := store.RefreshClassification(req.Context(), id, input.Version, input.ParentVersion, "未识别")
		return map[string]int{"version": version}, err
	}))
}

func checkClassificationBinding(config json.RawMessage, key string) error {
	var definition struct {
		Bindings map[string]map[string]json.RawMessage
	}
	if json.Unmarshal(config, &definition) != nil {
		return badLedger
	}
	for _, bindings := range definition.Bindings {
		for _, raw := range bindings {
			var field string
			if json.Unmarshal(raw, &field) == nil && (field == key || field == ledger.ClassificationDisplayField(key)) {
				return nil
			}
		}
	}
	return apiError{400, "通用模板缺少与拆表字段对应的绑定，请先绑定表头变量"}
}

func resolveClassificationChoices(ctx context.Context, key string, values []string) ([]ledger.ClassificationChoice, error) {
	glog.Info(ctx, "核对分类模板的 ADS 字段值")
	if strings.Contains(inspectionDateFields, "|"+key+"|") || key == "sku_codes" || key == "sku_names" {
		return nil, apiError{400, "请选择单值分类字段"}
	}
	source := openInspectionSource()
	if source.db != nil {
		defer source.db.Close()
	}
	result, err := source.reader("choices")(ctx, &inspectionQuery{Keys: []string{key}, choiceValues: values})
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, row := range (*result)[key].([]map[string]string) {
		name := row["value"]
		if strings.HasSuffix(key, "_code") && strings.TrimSpace(row["name"]) != "" {
			name = row["name"]
		}
		if old := names[row["value"]]; old != "" && old != name && old != row["value"] && name != row["value"] {
			return nil, apiError{400, "分类编码对应多个名称，请核对 ADS 数据"}
		}
		if names[row["value"]] == "" || name != row["value"] {
			names[row["value"]] = name
		}
	}
	seen := []string{}
	choices := make([]ledger.ClassificationChoice, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) == "" || names[value] == "" {
			return nil, apiError{400, "分类值已失效，请重新选择"}
		}
		if !slices.Contains(seen, value) {
			choices = append(choices, ledger.ClassificationChoice{Value: value, Label: names[value]})
			seen = append(seen, value)
		}
	}
	return choices, nil
}
