package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/mattn/go-sqlite3"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
	"strings"
	"time"
)

type Store struct{ DB *sql.DB }

var InvalidClassification = errors.New("分类模板配置无效")

var Conflict = errors.New("记录已变更，请刷新后重试")

type SplitField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type Template struct {
	Classification *Classification `json:"classification,omitempty"`
	FilterStatus   string          `json:"filterStatus"`
	SplitFields    []SplitField    `json:"splitFields"`
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Filename       string          `json:"filename"`
	Source         string          `json:"source"`
	Version        int             `json:"version"`
	Config         json.RawMessage `json:"config,omitempty"`
	Summary        string          `json:"summary"`
	Creator        string          `json:"creator"`
	Created        string          `json:"created"`
	Updated        string          `json:"updated"`
	Updater        string          `json:"updater"`
	Imported       string          `json:"imported,omitempty"`
	Importer       string          `json:"importer,omitempty"`
	Legacy         bool            `json:"legacy,omitempty"`
}
type Run struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	TemplateID   string          `json:"templateId"`
	TemplateName string          `json:"templateName"`
	Version      int             `json:"version"`
	Source       string          `json:"source"`
	Filters      json.RawMessage `json:"filters"`
	Take         *int            `json:"take"`
	Filled       int             `json:"filled"`
	Created      string          `json:"created"`
	Saved        bool            `json:"saved"`
}
type Query struct {
	Name, Source, Creator, Template, Start, End, FilterStatus, Parent, Factory, Line, Rule string
	Page, Size                                                                             int
}
type Page struct {
	Items []any `json:"items"`
	Total int   `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"pageSize"`
}

// The same expression drives the list filter, list rows and template details.
func (s Store) filterStatusSQL() string {
	hasDefault := `EXISTS (SELECT 1 FROM jsonb_array_elements_text(config->'filterFields') AS f(key)
 WHERE trim(config->'defaults'->>f.key) <> '')`
	if _, local := s.DB.Driver().(*sqlite3.SQLiteDriver); local {
		hasDefault = `EXISTS (SELECT 1 FROM json_each(config,'$.filterFields') f
 JOIN json_each(config,'$.defaults') d ON d.key=f.value WHERE trim(d.value) <> '')`
	}
	return `CASE WHEN config->'filterFields'->>0 IS NULL THEN 'unconfigured' WHEN ` + hasDefault + ` THEN 'fixed' ELSE 'pending' END`
}

const splitRuleSQL = `(SELECT r.rules->'splitFields' FROM auto_schedule s JOIN auto_release r ON r.code=s.release_code
 WHERE s.template_code=report_template.code AND s.is_deleted=false AND r.is_deleted=false)`

func (s Store) templateCols() string {
	return `code,name,filename,source,version,summary,created_name,created_at,updated_name,updated_at,imported_at,importer,` + s.filterStatusSQL() + ",COALESCE(config->'splitFields'," + splitRuleSQL + "),config->'fieldLabels',config->'classification'"
}

const runCols = `code,name,template_code,template_name,template_version,source,filters,take_count,filled,created_at,workbook IS NOT NULL`

type scanner interface{ Scan(...any) error }

func templateRow(row scanner, detail bool) (Template, error) {
	var item Template
	var created, imported, importer sql.NullString
	var splitKeys, labels, classification sql.NullString
	args := []any{&item.ID, &item.Name, &item.Filename, &item.Source, &item.Version, &item.Summary, &item.Creator, &created, &item.Updater, &item.Updated, &imported, &importer, &item.FilterStatus, &splitKeys, &labels, &classification}
	var config string
	if detail {
		args = append(args, &config)
	}
	if err := row.Scan(args...); err != nil {
		return item, err
	}
	var keys []string
	var names map[string]string
	if splitKeys.Valid {
		if err := json.Unmarshal([]byte(splitKeys.String), &keys); err != nil {
			return item, err
		}
	}
	if labels.Valid && len(keys) > 0 {
		if err := json.Unmarshal([]byte(labels.String), &names); err != nil {
			return item, err
		}
	}
	item.SplitFields = make([]SplitField, 0, len(keys))
	for _, key := range keys {
		label := names[key]
		if label == "" {
			label = key
		}
		item.SplitFields = append(item.SplitFields, SplitField{Key: key, Label: label})
	}
	item.Created = created.String
	item.Imported = imported.String
	item.Importer = importer.String
	item.Config = json.RawMessage(config)
	if classification.Valid && classification.String != "null" {
		if err := json.Unmarshal([]byte(classification.String), &item.Classification); err != nil {
			return item, err
		}
	}
	return item, nil
}
func runRow(row scanner) (Run, error) {
	var item Run
	var filters string
	err := row.Scan(&item.ID, &item.Name, &item.TemplateID, &item.TemplateName, &item.Version, &item.Source, &filters, &item.Take, &item.Filled, &item.Created, &item.Saved)
	item.Filters = json.RawMessage(filters)
	return item, err
}
func (s Store) List(ctx context.Context, runs bool, q Query) (Page, error) {
	glog.Infof(ctx, "report ledger List")
	table, cols, order := "report_template", s.templateCols(), "updated_at"
	if runs {
		table, cols, order = "report_run", runCols, "created_at"
	}
	page := Page{Items: []any{}, Page: q.Page, Size: q.Size}
	where := " WHERE is_deleted=false"
	args := []any{}
	add := func(clause, value string) {
		if value != "" {
			args = append(args, value)
			where += " AND " + fmt.Sprintf(clause, len(args))
		}
	}
	add("LOWER(name) LIKE LOWER('%%' || $%d || '%%')", q.Name)
	if runs {
		add("LOWER(template_name) LIKE LOWER('%%' || $%d || '%%')", q.Template)
		codeMatch := func(tag string) string {
			if _, local := s.DB.Driver().(*sqlite3.SQLiteDriver); local {
				return "EXISTS (SELECT 1 FROM json_each(filters,'$." + tag + "') WHERE value=$%d)"
			}
			return "EXISTS (SELECT 1 FROM jsonb_array_elements_text(filters->'" + tag + "') WHERE value=$%d)"
		}
		add(codeMatch("factories"), q.Factory)
		add(codeMatch("lines"), q.Line)
		if _, local := s.DB.Driver().(*sqlite3.SQLiteDriver); local {
			add("instr(lower(CAST(filters AS TEXT)),lower($%d))>0", q.Rule)
		} else {
			add("strpos(lower(CAST(filters AS TEXT)),lower($%d))>0", q.Rule)
		}
	} else {
		add(s.filterStatusSQL()+" = $%d", q.FilterStatus)
		add("config->'classification'->>'parentId' = $%d", q.Parent)
		add("LOWER(source) LIKE LOWER('%%' || $%d || '%%')", q.Source)
		add("LOWER(created_name) LIKE LOWER('%%' || $%d || '%%')", q.Creator)
	}
	add("created_at >= $%d", q.Start)
	add("created_at < $%d", q.End)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+where, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	if !runs && q.Name != "" {
		args = append(args, q.Name)
		order = fmt.Sprintf("CASE WHEN lower(name)=lower($%d) THEN 0 WHEN config->'classification'->>'parentId' IS NULL THEN 1 ELSE 2 END,", len(args)) + order
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+cols+" FROM "+table+where+" ORDER BY "+order+" DESC,code DESC"+fmt.Sprintf(" LIMIT %d OFFSET %d", q.Size, (q.Page-1)*q.Size), args...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var item any
		if runs {
			item, err = runRow(rows)
		} else {
			item, err = templateRow(rows, false)
		}
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}
func (s Store) Template(ctx context.Context, id string) (Template, error) {
	glog.Infof(ctx, "report ledger Template")
	return templateRow(s.DB.QueryRowContext(ctx, "SELECT "+s.templateCols()+",config FROM report_template WHERE is_deleted=false AND code=$1", id), true)
}
func (s Store) Save(ctx context.Context, item Template, original []byte, actor string, create bool) (int, error) {
	glog.Infof(ctx, "report ledger Save")
	var split struct {
		SplitFields, CascadeFields, SplitParents []string
		ActualOnly                               bool
	}
	if err := json.Unmarshal(item.Config, &split); err != nil {
		return 0, InvalidClassification
	}
	seen := map[string]bool{}
	if split.SplitParents != nil {
		if _, err := report.SplitPaths(split.SplitFields, split.SplitParents); err != nil {
			return 0, InvalidClassification
		}
	} else if split.ActualOnly {
		return 0, InvalidClassification
	}
	for _, key := range split.SplitFields {
		if strings.TrimSpace(key) == "" || seen[key] {
			return 0, InvalidClassification
		}
		seen[key] = true
	}
	for _, key := range split.CascadeFields {
		if !seen[key] {
			return 0, InvalidClassification
		}
		delete(seen, key)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if create {
		var config map[string]json.RawMessage
		if err := json.Unmarshal(item.Config, &config); err != nil || config["classification"] != nil {
			return 0, InvalidClassification
		}
		var created, imported, importer any = now, nil, nil
		creator := actor
		if item.Legacy {
			created = nil
			creator = "历史未知"
			imported = now
			importer = actor
		}
		res, err := s.DB.ExecContext(ctx, `INSERT INTO report_template(code,name,filename,source,config,summary,original,version,created_name,created_at,updated_name,updated_at,imported_at,importer) VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$9,$10,$11,$12,$13) ON CONFLICT(code) DO NOTHING`, item.ID, item.Name, item.Filename, item.Source, string(item.Config), item.Summary, original, creator, created, actor, now, imported, importer)
		if err != nil {
			return 0, err
		}
		count, err := res.RowsAffected()
		if count == 0 && err == nil {
			if item.Legacy {
				existing, e := s.Template(ctx, item.ID)
				if e == nil && existing.Imported != "" {
					return existing.Version, nil
				}
			}
			return 0, Conflict
		}
		return 1, err
	}
	stored, err := s.Template(ctx, item.ID)
	if err != nil {
		return 0, err
	}
	if stored.Version != item.Version {
		return 0, Conflict
	}
	if stored.Classification != nil {
		item.Config, err = preserveClassification(ctx, stored, item.Config)
		if err != nil {
			return 0, fmt.Errorf("%w: %v", InvalidClassification, err)
		}
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE report_template SET name=$1,source=$2,config=$3,summary=$4,updated_name=$5,updated_at=$6,version=version+1 WHERE is_deleted=false AND code=$7 AND version=$8`, item.Name, item.Source, string(item.Config), item.Summary, actor, now, item.ID, item.Version)
	if err != nil {
		return 0, err
	}
	count, err := res.RowsAffected()
	if count == 0 {
		return 0, Conflict
	}
	return item.Version + 1, err
}
func (s Store) Adopt(ctx context.Context, item Run) error {
	glog.Infof(ctx, "report ledger Adopt")
	_, err := s.DB.ExecContext(ctx, `INSERT INTO report_run(code,name,template_code,template_name,template_version,source,filters,take_count,filled,created_at) SELECT $1,$2,code,name,version,$3,$4,$5,$6,$7 FROM report_template WHERE is_deleted=false AND code=$8 AND version=$9 ON CONFLICT(code) DO NOTHING`, item.ID, item.Name, item.Source, string(item.Filters), item.Take, item.Filled, time.Now().UTC().Format(time.RFC3339Nano), item.TemplateID, item.Version)
	if err != nil {
		return err
	}
	record, err := s.Run(ctx, item.ID)
	if errors.Is(err, sql.ErrNoRows) || err == nil && (record.TemplateID != item.TemplateID || record.Version != item.Version) {
		return Conflict
	}
	return err
}
func (s Store) Run(ctx context.Context, id string) (Run, error) {
	glog.Infof(ctx, "report ledger Run")
	return runRow(s.DB.QueryRowContext(ctx, "SELECT "+runCols+" FROM report_run WHERE is_deleted=false AND code=$1", id))
}
func (s Store) Original(ctx context.Context, id string) ([]byte, error) {
	glog.Infof(ctx, "report ledger Original")
	return s.OriginalVersion(ctx, id, 0)
}
func (s Store) Snapshot(ctx context.Context, id string) (json.RawMessage, error) {
	glog.Infof(ctx, "report ledger Snapshot")
	var data string
	err := s.DB.QueryRowContext(ctx, "SELECT workbook FROM report_run WHERE is_deleted=false AND code=$1 AND workbook IS NOT NULL", id).Scan(&data)
	return json.RawMessage(data), err
}
func (s Store) SaveSnapshot(ctx context.Context, id string, data json.RawMessage) error {
	glog.Infof(ctx, "report ledger SaveSnapshot")
	res, err := s.DB.ExecContext(ctx, "UPDATE report_run SET workbook=$1,version=version+1,updated_at=CURRENT_TIMESTAMP WHERE is_deleted=false AND code=$2", string(data), id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if count == 0 {
		return sql.ErrNoRows
	}
	return err
}
func ValidObject(data json.RawMessage) bool {
	return strings.HasPrefix(strings.TrimSpace(string(data)), "{") && json.Valid(data)
}

func (s Store) OriginalVersion(ctx context.Context, id string, version int) ([]byte, error) {
	glog.Infof(ctx, "读取指定版本模板原件")
	var data []byte
	err := s.DB.QueryRowContext(ctx, "SELECT original FROM report_template WHERE is_deleted=false AND code=$1 AND ($2=0 OR version=$2)", id, version).Scan(&data)
	if version != 0 && errors.Is(err, sql.ErrNoRows) {
		return nil, Conflict
	}
	return data, err
}
