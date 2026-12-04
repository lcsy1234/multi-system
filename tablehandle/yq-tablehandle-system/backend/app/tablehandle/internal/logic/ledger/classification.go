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

type Condition struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Label string `json:"label"`
}
type Classification struct {
	ReleaseID     string      `json:"releaseId,omitempty"`
	Conditions    []Condition `json:"conditions,omitempty"`
	ParentID      string      `json:"parentId"`
	ParentVersion int         `json:"parentVersion"`
	Key           string      `json:"key"`
	Value         string      `json:"value"`
	Label         string      `json:"label"`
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
	fixed := map[string]string{}
	for _, key := range input.Fields {
		if v := input.Defaults[key]; v != "" {
			fixed[key] = v
		}
	}
	for _, part := range c.Parts() {
		name := ClassificationDisplayField(part.Key)
		if v := input.Defaults[part.Key]; v != "" && v != part.Value {
			return nil, fmt.Errorf("固定筛选与分类条件冲突：%s", part.Label)
		}
		if name != part.Key && input.Defaults[name] != "" && input.Defaults[name] != part.Label {
			return nil, fmt.Errorf("固定筛选与分类条件冲突：%s", part.Label)
		}
		delete(fixed, name)
		fixed[part.Key] = part.Value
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
		classification := Classification{ParentID: parentID, ParentVersion: parent.Version, Key: key, Value: choice.Value, Label: choice.Label}
		config, err := classifiedConfig(parent.Config, nil, classification)
		if err != nil {
			return nil, err
		}
		id := classification.ID()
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
	classification.ReleaseID = ""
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
	delete(config, "splitFields")
	delete(config, "cascadeFields")
	delete(config, "splitParents")
	delete(config, "actualOnly")
	for _, part := range classification.Parts() {
		name := ClassificationDisplayField(part.Key)
		filters.Fields = slices.DeleteFunc(filters.Fields, func(key string) bool { return key == part.Key || key == name })
		delete(filters.Defaults, part.Key)
		delete(filters.Defaults, name)
	}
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
	if key == "sku_codes" {
		return "sku_names"
	}
	if strings.HasSuffix(key, "_code") {
		return strings.TrimSuffix(key, "_code") + "_name"
	}
	return key
}

func (c Classification) Parts() []Condition {
	glog.Infof(nil, "读取分类组合条件")
	if len(c.Conditions) > 0 {
		return c.Conditions
	}
	return []Condition{{c.Key, c.Value, c.Label}}
}

func (c Classification) ID() string {
	glog.Infof(nil, "计算分类模板编号")
	parts := slices.Clone(c.Parts())
	slices.SortFunc(parts, func(a, b Condition) int { return strings.Compare(a.Key, b.Key) })
	identity := []string{c.ParentID}
	for _, part := range parts {
		identity = append(identity, part.Key, part.Value)
	}
	encoded, _ := json.Marshal(identity)
	return fmt.Sprintf("class-%x", sha256.Sum256(encoded))
}

// Resolve the complete batch in one transaction. Preview only reads existing copies.
func (s Store) PreviewClassifications(ctx context.Context, release AutomationRelease, classes []Classification) ([]map[string]string, int, error) {
	glog.Infof(ctx, "解析批次分类模板")
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	return resolveClassifications(ctx, tx, release, classes, true)
}

type ClassificationResolver func(context.Context, AutomationRelease, []Classification) ([]map[string]string, int, error)

func resolveClassifications(ctx context.Context, tx *sql.Tx, release AutomationRelease, classes []Classification, preview bool) ([]map[string]string, int, error) {
	fixed := make([]map[string]string, len(classes))
	created := 0
	now := time.Now().UTC()
	for i, c := range classes {
		id := c.ID()
		c.ReleaseID = release.ID
		config, err := classifiedConfig(release.Config, nil, c)
		if err != nil {
			return nil, 0, err
		}
		if !preview {
			result, err := tx.ExecContext(ctx, `INSERT INTO report_template(code,name,filename,source,config,summary,original,version,created_name,created_at,updated_name,updated_at)
    SELECT $1,$2,p.filename,r.source,$3,'',r.original,1,'自动巡检',$4,'自动巡检',$4 FROM auto_release r JOIN report_template p ON p.code=r.template_code WHERE r.code=$5
    ON CONFLICT(code) DO NOTHING`, id, release.TemplateName+" · "+c.Label, string(config), now, release.ID)
			if err != nil {
				return nil, 0, err
			}
			count, err := result.RowsAffected()
			if err != nil {
				return nil, 0, err
			}
			created += int(count)
		}
		var stored []byte
		err = tx.QueryRowContext(ctx, "SELECT config FROM report_template WHERE code=$1 AND is_deleted=false", id).Scan(&stored)
		if preview && err == sql.ErrNoRows {
			created++
		} else if err != nil {
			return nil, 0, err
		} else {
			config = stored
		}
		var saved struct{ Classification Classification }
		if err := json.Unmarshal(config, &saved); err != nil {
			return nil, 0, err
		}
		classes[i].ReleaseID = saved.Classification.ReleaseID
		classes[i].ParentVersion = saved.Classification.ParentVersion
		fixed[i], err = c.Filters(ctx, config)
		if err != nil {
			return nil, 0, err
		}
	}
	return fixed, created, nil
}
