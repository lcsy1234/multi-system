package ledger

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/glog"
)

type Classification struct {
	ParentID      string `json:"parentId"`
	ParentVersion int    `json:"parentVersion"`
	Key           string `json:"key"`
	Value         string `json:"value"`
	Label         string `json:"label"`
}

type ClassificationChoice struct{ Value, Label string }

type classificationFilters struct {
	Fields   []string          `json:"filterFields"`
	Defaults map[string]string `json:"defaults"`
}

func (c Classification) Filters(ctx context.Context, config json.RawMessage) (map[string]string, error) {
	glog.Infof(ctx, "读取分类模板固定筛选")
	var input classificationFilters
	if err := json.Unmarshal(config, &input); err != nil {
		return nil, err
	}
	displayField := ClassificationDisplayField(c.Key)
	value, label := input.Defaults[c.Key], input.Defaults[displayField]
	if (value != "" && value != c.Value) || (displayField != c.Key && label != "" && label != c.Label) {
		return nil, fmt.Errorf("固定筛选与分类条件冲突：%s", c.Label)
	}
	fixed := map[string]string{c.Key: c.Value}
	for _, key := range input.Fields {
		if value := input.Defaults[key]; value != "" && key != displayField {
			fixed[key] = value
		}
	}
	return fixed, nil
}

func (s Store) Derive(ctx context.Context, parentID string, version int, key string, choices []ClassificationChoice, actor string) ([]string, error) {
	glog.Infof(ctx, "派生巡检分类模板")
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	parent, err := templateRow(tx.QueryRowContext(ctx, "SELECT "+s.templateCols()+",config FROM report_template WHERE is_deleted=false AND code=$1", parentID), true)
	if err != nil {
		return nil, err
	}
	if parent.Version != version || parent.Classification != nil {
		return nil, Conflict
	}
	ids := make([]string, 0, len(choices))
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, choice := range choices {
		classification := Classification{parentID, parent.Version, key, choice.Value, choice.Label}
		config, err := classifiedConfig(parent.Config, nil, classification)
		if err != nil {
			return nil, err
		}
		identity, _ := json.Marshal([]string{parentID, key, choice.Value})
		id := fmt.Sprintf("class-%x", sha256.Sum256(identity))
		_, err = tx.ExecContext(ctx, `INSERT INTO report_template(code,name,filename,source,config,summary,original,version,created_name,created_at,updated_name,updated_at)
   SELECT $1,$2,filename,source,$3,'',original,1,$4,$5,$4,$5 FROM report_template WHERE code=$6 AND version=$7 AND is_deleted=false
   ON CONFLICT(code) DO NOTHING`, id, parent.Name+" · "+choice.Label, string(config), actor, now, parentID, version)
		if err != nil {
			return nil, err
		}
		var found string
		if err := tx.QueryRowContext(ctx, "SELECT code FROM report_template WHERE code=$1 AND is_deleted=false", id).Scan(&found); err != nil {
			if err == sql.ErrNoRows {
				return nil, Conflict
			}
			return nil, err
		}
		ids = append(ids, found)
	}
	return ids, tx.Commit()
}

func (s Store) RefreshClassification(ctx context.Context, id string, version int, checkedParent int, actor string) (int, error) {
	glog.Infof(ctx, "更新分类模板引用版本")
	child, err := s.Template(ctx, id)
	if err != nil {
		return 0, err
	}
	if child.Version != version || child.Classification == nil {
		return 0, Conflict
	}
	classification := *child.Classification
	parent, err := s.Template(ctx, classification.ParentID)
	if err != nil {
		return 0, err
	}
	if checkedParent != parent.Version {
		return 0, Conflict
	}
	if parent.Version == classification.ParentVersion {
		return version, nil
	}
	classification.ParentVersion = parent.Version
	config, err := classifiedConfig(parent.Config, child.Config, classification)
	if err != nil {
		return 0, err
	}
	result, err := s.DB.ExecContext(ctx, `UPDATE report_template SET config=$1,original=p.original,filename=p.filename,
  version=report_template.version+1,updated_name=$2,updated_at=$3 FROM report_template p
  WHERE report_template.code=$4 AND report_template.version=$5 AND report_template.is_deleted=false AND p.code=$6 AND p.version=$7 AND p.is_deleted=false`,
		string(config), actor, time.Now().UTC().Format(time.RFC3339Nano), id, version, parent.ID, parent.Version)
	if err != nil {
		return 0, err
	}
	if updated, err := result.RowsAffected(); err != nil {
		return 0, err
	} else if updated != 1 {
		return 0, Conflict
	}
	return version + 1, nil
}

func classifiedConfig(parent, existing json.RawMessage, classification Classification) (json.RawMessage, error) {
	var config map[string]json.RawMessage
	if err := json.Unmarshal(parent, &config); err != nil {
		return nil, err
	}
	var filters classificationFilters
	filterConfig := parent
	if existing != nil {
		filterConfig = existing
	}
	if err := json.Unmarshal(filterConfig, &filters); err != nil {
		return nil, err
	}
	filters.Fields = slices.DeleteFunc(filters.Fields, func(key string) bool {
		return key == classification.Key || key == ClassificationDisplayField(classification.Key)
	})
	delete(filters.Defaults, classification.Key)
	delete(filters.Defaults, ClassificationDisplayField(classification.Key))
	if filters.Fields == nil {
		filters.Fields = []string{}
	}
	config["filterFields"], _ = json.Marshal(filters.Fields)
	config["defaults"], _ = json.Marshal(filters.Defaults)
	config["classification"], _ = json.Marshal(classification)
	return json.Marshal(config)
}

func preserveClassification(ctx context.Context, stored Template, input json.RawMessage) (json.RawMessage, error) {
	if _, err := stored.Classification.Filters(ctx, input); err != nil {
		return nil, err
	}
	return classifiedConfig(stored.Config, input, *stored.Classification)
}

func ClassificationDisplayField(key string) string {
	if strings.HasSuffix(key, "_code") {
		return strings.TrimSuffix(key, "_code") + "_name"
	}
	return key
}
