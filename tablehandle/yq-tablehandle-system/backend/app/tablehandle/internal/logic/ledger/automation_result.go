package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
)

type AutomationResult struct {
	Factories       []string  `json:"factories,omitempty"`
	Combination     string    `json:"combination,omitempty"`
	Match           string    `json:"match,omitempty"`
	JobID           string    `json:"jobId"`
	ParentJobID     string    `json:"parentJobId,omitempty"`
	GroupKey        string    `json:"groupKey"`
	Factory         string    `json:"factory"`
	Lines           []string  `json:"lines"`
	Products        []string  `json:"products"`
	Rules           []string  `json:"rules"`
	Dimensions      []string  `json:"dimensions"`
	SplitFields     []string  `json:"splitFields"`
	SKUField        string    `json:"skuField,omitempty"`
	State           string    `json:"state"`
	ErrorMessage    string    `json:"errorMessage,omitempty"`
	HasWorkbook     bool      `json:"hasWorkbook"`
	TemplateName    string    `json:"templateName"`
	TemplateVersion int       `json:"templateVersion"`
	PlannedAt       time.Time `json:"plannedAt"`
	GeneratedAt     time.Time `json:"generatedAt"`
	From            time.Time `json:"from"`
	Until           time.Time `json:"until"`
}

type AutomationResultsQuery struct {
	Factory      string
	Line         string
	Product      string
	Rule         string
	DayFrom      time.Time
	GeneratedDay time.Time
	State        string
	Page         int
	Size         int
}

type AutomationResultsPage struct {
	Items []AutomationResult `json:"items"`
	Total int                `json:"total"`
}

const automationResultColumns = `i.job_code,COALESCE(c.parent_code,''),i.group_key,i.factory,i.dimensions,i.state,i.error_message,
	i.workbook IS NOT NULL,r.template_name,r.template_version,j.scheduled_at,i.created_at,j.start_at,j.end_at,r.rules`
const automationResultFrom = ` FROM auto_item i JOIN auto_job j ON j.code=i.job_code
	JOIN auto_release r ON r.code=j.release_code
	LEFT JOIN auto_recalc c ON c.job_code=j.code AND c.is_deleted=false
	WHERE i.is_deleted=false AND j.is_deleted=false AND r.is_deleted=false`

func automationResultRow(row scanner) (AutomationResult, error) {
	var item AutomationResult
	var dims, rules []byte
	err := row.Scan(&item.JobID, &item.ParentJobID, &item.GroupKey, &item.Factory, &dims, &item.State, &item.ErrorMessage,
		&item.HasWorkbook, &item.TemplateName, &item.TemplateVersion, &item.PlannedAt, &item.GeneratedAt, &item.From, &item.Until, &rules)
	if err != nil {
		return item, err
	}
	if err := json.Unmarshal(dims, &item.Dimensions); err != nil {
		return item, err
	}
	var split struct {
		SplitFields []string
		SKUField    string
	}
	if err := json.Unmarshal(rules, &split); err != nil {
		return item, err
	}
	item.SplitFields = split.SplitFields
	item.SKUField = split.SKUField
	return item, nil
}

func automationResultScope(factories []string) (string, []any) {
	args := make([]any, 0, len(factories))
	fields := make([]string, 0, len(factories))
	for _, value := range factories {
		args = append(args, value)
		fields = append(fields, fmt.Sprintf("$%d", len(args)))
	}
	allowed := strings.Join(fields, ",")
	return " AND i.factory IN (" + allowed + ") AND NOT EXISTS (SELECT 1 FROM auto_item_tag t WHERE " + automationTagMatches + " AND t.kind='scope' AND t.value NOT IN (" + allowed + "))", args
}

func (s Store) DeleteAutomationResult(ctx context.Context, factories []string, jobID, groupKey, actor string) error {
	if len(factories) == 0 {
		return sql.ErrNoRows
	}
	scope, args := automationResultScope(factories)
	args = append(args, jobID, groupKey, actor)
	query := fmt.Sprintf("WITH target AS (SELECT i.id FROM auto_item i WHERE i.is_deleted=false"+scope+" AND i.job_code=$%d AND i.group_key=$%d) UPDATE auto_item SET is_deleted=true, updated_at=CURRENT_TIMESTAMP, updated_name=$%d, version=version+1 WHERE is_deleted=false AND id IN (SELECT id FROM target)", len(args)-2, len(args)-1, len(args))
	result, err := s.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s Store) ListAutomationResults(ctx context.Context, factories []string, query AutomationResultsQuery) (AutomationResultsPage, error) {
	glog.Infof(ctx, "查询授权工厂的自动报表")
	result := AutomationResultsPage{Items: []AutomationResult{}}
	if len(factories) == 0 {
		return result, nil
	}
	if query.Page < 1 || query.Page > 1000000 || query.Size < 1 || query.Size > 100 {
		return result, gerror.NewCode(gcode.CodeInvalidParameter, "分页范围无效")
	}
	where, args := automationResultScope(factories)
	if query.Factory != "" {
		args = append(args, query.Factory)
		where += fmt.Sprintf(" AND (i.factory=$%d OR EXISTS (SELECT 1 FROM auto_item_tag t WHERE "+automationTagMatches+" AND t.kind='scope' AND t.value=$%d))", len(args), len(args))
	}
	if query.State != "" {
		args = append(args, query.State)
		where += fmt.Sprintf(" AND i.state=$%d", len(args))
	}
	for _, filter := range []AutomationItemTag{{Kind: "line", Value: query.Line}, {Kind: "product", Value: query.Product}} {
		if filter.Value == "" {
			continue
		}
		args = append(args, filter.Kind, filter.Value)
		where += fmt.Sprintf(" AND EXISTS (SELECT 1 FROM auto_item_tag t WHERE "+automationTagMatches+" AND t.kind=$%d AND t.value=$%d)", len(args)-1, len(args))
	}
	if query.Rule != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(strings.ToLower(query.Rule)) + "%"
		args = append(args, pattern)
		parameter := fmt.Sprintf("$%d", len(args))
		where += " AND (LOWER(r.template_name) LIKE " + parameter + " ESCAPE '!' OR EXISTS (SELECT 1 FROM auto_item_tag t WHERE " +
			automationTagMatches + " AND t.kind='rule' AND LOWER(t.value) LIKE " + parameter + " ESCAPE '!'))"
	}
	if !query.DayFrom.IsZero() {
		args = append(args, query.DayFrom.UTC(), query.DayFrom.AddDate(0, 0, 1).UTC())
		where += fmt.Sprintf(" AND j.scheduled_at >= $%d AND j.scheduled_at < $%d", len(args)-1, len(args))
	}
	if day := query.GeneratedDay; !day.IsZero() {
		args = append(args, day.UTC().Format(time.DateTime), day.AddDate(0, 0, 1).UTC().Format(time.DateTime))
		where += fmt.Sprintf(" AND i.created_at >= $%d AND i.created_at < $%d", len(args)-1, len(args))
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*)"+automationResultFrom+where, args...).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+automationResultColumns+automationResultFrom+where+
		fmt.Sprintf(" ORDER BY j.scheduled_at DESC,i.id DESC LIMIT %d OFFSET %d", query.Size, (query.Page-1)*query.Size), args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		item, err := automationResultRow(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, item)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	if err := rows.Close(); err != nil {
		return result, err
	}
	return result, loadAutomationResultTags(ctx, tx, result.Items)
}

func (s Store) AuthorizedAutomationResult(ctx context.Context, factories []string, jobID, groupKey string) (AutomationResult, error) {
	glog.Infof(ctx, "读取授权工厂的自动报表详情")
	if len(factories) == 0 {
		return AutomationResult{}, sql.ErrNoRows
	}
	scope, args := automationResultScope(factories)
	where, args := automationResultKey(scope, args, jobID, groupKey)
	results := make([]AutomationResult, 1)
	item, err := automationResultRow(s.DB.QueryRowContext(ctx, "SELECT "+automationResultColumns+automationResultFrom+where, args...))
	if err != nil {
		return item, err
	}
	results[0] = item
	err = loadAutomationResultTags(ctx, s.DB, results)
	return results[0], err
}

const automationTagMatches = "t.job_code=i.job_code AND t.group_key=i.group_key AND t.is_deleted=false"

func loadAutomationResultTags(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, results []AutomationResult) error {
	type itemKey struct{ job, group string }
	if len(results) == 0 {
		return nil
	}
	items := make(map[itemKey]*AutomationResult, len(results))
	conditions := make([]string, 0, len(results))
	args := make([]any, 0, len(results)*2)
	for index := range results {
		item := &results[index]
		items[itemKey{item.JobID, item.GroupKey}] = item
		args = append(args, item.JobID, item.GroupKey)
		conditions = append(conditions, fmt.Sprintf("(job_code=$%d AND group_key=$%d)", len(args)-1, len(args)))
	}
	rows, err := db.QueryContext(ctx, `SELECT job_code,group_key,kind,value FROM auto_item_tag
		WHERE is_deleted=false AND (`+strings.Join(conditions, " OR ")+") ORDER BY kind,value", args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var key itemKey
		var tag AutomationItemTag
		if err := rows.Scan(&key.job, &key.group, &tag.Kind, &tag.Value); err != nil {
			return err
		}
		item := items[key]
		switch tag.Kind {
		case "scope":
			item.Factories = append(item.Factories, tag.Value)
		case "parent_version":
			version, err := strconv.Atoi(tag.Value)
			if err != nil {
				return err
			}
			item.TemplateVersion = version
		case "combination":
			item.Combination = tag.Value
		case "match":
			item.Match = tag.Value
		case "line":
			item.Lines = append(item.Lines, tag.Value)
		case "product":
			item.Products = append(item.Products, tag.Value)
		case "rule":
			item.Rules = append(item.Rules, tag.Value)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	return loadHistoricalCombinations(ctx, db, results)
}

// Older results only stored dimension values. Resolve their labels from the job's
// frozen input so later factory or product renames do not change historical reports.
func loadHistoricalCombinations(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, results []AutomationResult) error {
	type source struct{ job, factory, key, display string }
	type position struct{ item, dimension int }
	lookups := map[source]map[string][]position{}
	labels := make([][]string, len(results))
	for i, item := range results {
		if item.Combination != "" || len(item.SplitFields) != len(item.Dimensions) {
			continue
		}
		labels[i] = append([]string(nil), item.Dimensions...)
		for j, key := range item.SplitFields {
			display := ClassificationDisplayField(key)
			if display == key {
				continue
			}
			src := source{item.JobID, item.Factory, key, display}
			if lookups[src] == nil {
				lookups[src] = map[string][]position{}
			}
			value := item.Dimensions[j]
			lookups[src][value] = append(lookups[src][value], position{i, j})
			labels[i][j] = "名称未记录"
		}
	}
	for src, wanted := range lookups {
		rows, err := db.QueryContext(ctx, `SELECT DISTINCT payload->>CAST($1 AS TEXT), payload->>CAST($2 AS TEXT)
   FROM auto_input WHERE job_code=$3 AND seq>0 AND is_deleted=false AND payload->>'factory_code'=$4 ORDER BY 1,2`,
			src.key, src.display, src.job, src.factory)
		if err != nil {
			return err
		}
		resolved := map[string][]string{}
		for rows.Next() {
			var raw, name sql.NullString
			if err := rows.Scan(&raw, &name); err != nil {
				rows.Close()
				return err
			}
			codes, names := []string{raw.String}, []string{name.String}
			if src.key == "sku_codes" {
				codes, names = strings.Split(raw.String, ","), strings.Split(name.String, ",")
			}
			if len(codes) != len(names) {
				continue
			}
			for n, code := range codes {
				label := strings.TrimSpace(names[n])
				if label == "" {
					continue
				}
				code = strings.TrimSpace(code)
				if _, ok := wanted[code]; ok && !slices.Contains(resolved[code], label) {
					resolved[code] = append(resolved[code], label)
				}
			}
		}
		for code, names := range resolved {
			for _, pos := range wanted[code] {
				labels[pos.item][pos.dimension] = strings.Join(names, "、")
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}
	for i, parts := range labels {
		if len(parts) > 0 {
			results[i].Combination = strings.Join(parts, " / ")
		}
	}
	return nil
}

func (s Store) AuthorizedAutomationWorkbook(ctx context.Context, factories []string, jobID, groupKey string) ([]byte, error) {
	glog.Infof(ctx, "读取授权工厂的自动工作簿")
	if len(factories) == 0 {
		return nil, sql.ErrNoRows
	}
	scope, args := automationResultScope(factories)
	where, args := automationResultKey(scope, args, jobID, groupKey)
	var workbook []byte
	err := s.DB.QueryRowContext(ctx, "SELECT i.workbook"+automationResultFrom+where+" AND i.workbook IS NOT NULL", args...).Scan(&workbook)
	return workbook, err
}

func automationResultKey(scope string, args []any, jobID, groupKey string) (string, []any) {
	where := scope + fmt.Sprintf(" AND i.job_code=$%d AND i.group_key=$%d", len(args)+1, len(args)+2)
	return where, append(args, jobID, groupKey)
}

type AutomationComparisonGroup struct {
	GroupKey   string   `json:"groupKey"`
	Factory    string   `json:"factory"`
	Dimensions []string `json:"dimensions"`
}

func (s Store) AutomationComparisonGroups(ctx context.Context, factories []string, parentID, childID string, page int) ([]AutomationComparisonGroup, int, error) {
	glog.Infof(ctx, "读取授权工厂的重算对照组")
	result := []AutomationComparisonGroup{}
	if len(factories) == 0 {
		return result, 0, nil
	}
	where, args := automationResultScope(factories)
	where += fmt.Sprintf(" AND i.job_code IN ($%d,$%d)", len(args)+1, len(args)+2)
	args = append(args, parentID, childID)
	from := " FROM auto_item i WHERE i.is_deleted=false" + where
	var total int
	if err := s.DB.QueryRowContext(ctx, "SELECT COUNT(DISTINCT i.group_key)"+from, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.DB.QueryContext(ctx, "SELECT i.group_key,i.factory,MAX(CAST(i.dimensions AS TEXT))"+from+
		fmt.Sprintf(" GROUP BY i.group_key,i.factory ORDER BY i.factory,i.group_key LIMIT 20 OFFSET %d", (page-1)*20), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var item AutomationComparisonGroup
		var dimensions []byte
		if err := rows.Scan(&item.GroupKey, &item.Factory, &dimensions); err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal(dimensions, &item.Dimensions); err != nil {
			return nil, 0, err
		}
		result = append(result, item)
	}
	return result, total, rows.Err()
}
