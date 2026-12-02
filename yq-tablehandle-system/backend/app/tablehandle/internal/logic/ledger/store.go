package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"strings"
	"time"
)

type Store struct{ DB *sql.DB }

var Conflict = errors.New("记录已变更，请刷新后重试")

type Template struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Filename string          `json:"filename"`
	Source   string          `json:"source"`
	Version  int             `json:"version"`
	Config   json.RawMessage `json:"config,omitempty"`
	Summary  string          `json:"summary"`
	Creator  string          `json:"creator"`
	Created  string          `json:"created"`
	Updated  string          `json:"updated"`
	Updater  string          `json:"updater"`
	Imported string          `json:"imported,omitempty"`
	Importer string          `json:"importer,omitempty"`
	Legacy   bool            `json:"legacy,omitempty"`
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
	Name, Source, Creator, Template, Start, End string
	Page, Size                                  int
}
type Page struct {
	Items []any `json:"items"`
	Total int   `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"pageSize"`
}

const templateCols = `code,name,filename,source,version,summary,created_name,created_at,updated_name,updated_at,imported_at,importer`
const runCols = `code,name,template_code,template_name,template_version,source,filters,take_count,filled,created_at,workbook IS NOT NULL`

type scanner interface{ Scan(...any) error }

func templateRow(row scanner, detail bool) (Template, error) {
	var item Template
	var created, imported, importer sql.NullString
	args := []any{&item.ID, &item.Name, &item.Filename, &item.Source, &item.Version, &item.Summary, &item.Creator, &created, &item.Updater, &item.Updated, &imported, &importer}
	var config string
	if detail {
		args = append(args, &config)
	}
	err := row.Scan(args...)
	item.Created = created.String
	item.Imported = imported.String
	item.Importer = importer.String
	item.Config = json.RawMessage(config)
	return item, err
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
	table, cols, order := "report_template", templateCols, "updated_at"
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
	} else {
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
	return templateRow(s.DB.QueryRowContext(ctx, "SELECT "+templateCols+",config FROM report_template WHERE is_deleted=false AND code=$1", id), true)
}
func (s Store) Save(ctx context.Context, item Template, original []byte, actor string, create bool) (int, error) {
	glog.Infof(ctx, "report ledger Save")
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if create {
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
	var data []byte
	err := s.DB.QueryRowContext(ctx, "SELECT original FROM report_template WHERE is_deleted=false AND code=$1", id).Scan(&data)
	return data, err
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
