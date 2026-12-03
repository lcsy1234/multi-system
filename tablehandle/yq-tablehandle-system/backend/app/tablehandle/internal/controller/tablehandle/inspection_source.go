package tablehandle

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	_ "github.com/mattn/go-sqlite3"
)

const inspectionTable = "ads_inspection_task_detail"

type inspectionField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}
type inspectionQuery struct {
	Filters      []inspectionFilter
	Keyword      string
	Keys         []string
	Limit        int
	Offset       int
	scope        inspectionFactoryScope
	choiceValues []string
}

type inspectionFilter struct{ Key, Value, Start, End string }

type inspectionFactoryScope struct {
	field  string
	values []string
}

type inspectionReader func(context.Context, *inspectionQuery) (*map[string]any, error)

type inspectionSource struct {
	db  *sql.DB
	err error
}

type inspectionQueries interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func bindInspections(group *ghttp.RouterGroup) inspectionSource {
	source := openInspectionSource()
	for _, action := range []string{"meta", "choices", "query"} {
		group.POST("/inspections/"+action, jsonHandler(32<<10, "巡检查询参数无效", source.reader(action)))
	}
	return source
}

func openInspectionSource() inspectionSource {
	path := os.Getenv("TABLEHANDLE_INSPECTION_DB")
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, ".local/share/tablehandle/inspection.sqlite")
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite3", uri.String())
	return inspectionSource{db: db, err: err}
}

func (source inspectionSource) reader(action string) inspectionReader {
	return inspectionReaderFor(source.db, source.err)(action)
}

func (source inspectionSource) snapshot(ctx context.Context, visit func(func(string) inspectionReader) error) error {
	glog.Debug(ctx, "读取巡检来源快照")
	if source.err != nil {
		return source.err
	}
	tx, err := source.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return apiError{503, "巡检来源快照不可用"}
	}
	defer tx.Rollback()
	if err := visit(inspectionReaderFor(tx, nil)); err != nil {
		return err
	}
	return tx.Commit()
}

func inspectionReaderFor(db inspectionQueries, err error) func(string) inspectionReader {
	return func(action string) inspectionReader {
		return func(ctx context.Context, input *inspectionQuery) (*map[string]any, error) {
			if err != nil {
				return nil, err
			}
			fields, err := db.QueryContext(ctx, "SELECT key,label FROM fields ORDER BY rowid")
			if err != nil {
				return nil, apiError{503, "本地巡检表不可用，请检查数据库配置和初始化状态"}
			}
			defer fields.Close()
			schema := []inspectionField{}
			allowed := map[string]bool{}
			for fields.Next() {
				var field inspectionField
				if err := fields.Scan(&field.Key, &field.Label); err != nil {
					return nil, err
				}
				schema = append(schema, field)
				allowed[field.Key] = true
			}
			if err := fields.Err(); err != nil {
				return nil, err
			}
			result := map[string]any{}
			if action == "choices" {
				for _, key := range input.Keys {
					if !allowed[key] {
						return nil, apiError{400, "未知筛选字段"}
					}
					pair := ""
					if strings.HasSuffix(key, "_code") {
						pair = strings.TrimSuffix(key, "_code") + "_name"
					} else if strings.HasSuffix(key, "_name") {
						pair = strings.TrimSuffix(key, "_name") + "_code"
					}
					field := quoteField(key)
					alias := "''"
					if allowed[pair] {
						alias = quoteField(pair)
					}
					query := "SELECT DISTINCT " + field + "," + alias + " FROM " + inspectionTable + " WHERE " + field + " != ''"
					var args []any
					if word := strings.TrimSpace(input.Keyword); word != "" {
						query += " AND (instr(lower(" + field + "),lower(?))>0 OR instr(lower(" + alias + "),lower(?))>0)"
						args = append(args, word, word)
					}
					if len(input.choiceValues) != 0 {
						parameters := make([]string, len(input.choiceValues))
						for index, value := range input.choiceValues {
							parameters[index] = "?"
							args = append(args, value)
						}
						query += " AND " + field + " IN (" + strings.Join(parameters, ",") + ")"
					}
					rows, err := db.QueryContext(ctx, query+" ORDER BY 1,2 LIMIT 200", args...)
					if err != nil {
						return nil, err
					}
					choices := []map[string]string{}
					for rows.Next() {
						var value, label string
						if err := rows.Scan(&value, &label); err != nil {
							rows.Close()
							return nil, err
						}
						name := label
						if label != "" && label != value {
							label = value + "（" + label + "）"
						} else {
							label = value
						}
						choices = append(choices, map[string]string{"value": value, "label": label, "name": name})
					}
					err = rows.Err()
					rows.Close()
					if err != nil {
						return nil, err
					}
					result[key] = choices
				}
				return &result, nil
			}
			conditions := []string{"1=1"}
			args := []any{}
			if input.scope.field != "" {
				if !allowed[input.scope.field] || len(input.scope.values) == 0 {
					return nil, apiError{400, "工厂范围无效"}
				}
				parameters := make([]string, len(input.scope.values))
				for index, value := range input.scope.values {
					parameters[index] = "?"
					args = append(args, value)
				}
				conditions = append(conditions, quoteField(input.scope.field)+" IN ("+strings.Join(parameters, ",")+")")
			}
			for _, filter := range input.Filters {
				if !allowed[filter.Key] {
					return nil, apiError{400, "未知筛选字段"}
				}
				col := quoteField(filter.Key)
				if filter.Start != "" && filter.End != "" {
					conditions = append(conditions, col+" >= ? AND "+col+" < ?")
					args = append(args, filter.Start, filter.End)
				} else if filter.Key == automationSKUField {
					conditions = append(conditions, "EXISTS (WITH RECURSIVE sku(value,rest) AS (SELECT '',"+col+"||',' UNION ALL SELECT trim(substr(rest,1,instr(rest,',')-1)),substr(rest,instr(rest,',')+1) FROM sku WHERE rest<>'') SELECT 1 FROM sku WHERE value=? AND value<>'')")
					args = append(args, filter.Value)
				} else {
					conditions = append(conditions, col+" = ?")
					args = append(args, filter.Value)
				}
			}
			if word := strings.TrimSpace(input.Keyword); word != "" {
				conditions = append(conditions, "(instr(lower(task_code),lower(?))>0 OR instr(lower(task_name),lower(?))>0)")
				args = append(args, word, word)
			}
			from := " FROM " + inspectionTable + " WHERE " + strings.Join(conditions, " AND ")
			var count int
			if err := db.QueryRowContext(ctx, "SELECT count(*)"+from, args...).Scan(&count); err != nil {
				return nil, err
			}
			result["count"] = count
			if action == "meta" {
				result["id"] = inspectionTable
				result["name"] = inspectionTable
				result["fields"] = schema
				return &result, nil
			}
			columns := []string{}
			for _, field := range schema {
				columns = append(columns, "COALESCE("+quoteField(field.Key)+",'')")
			}
			if len(columns) == 0 {
				return nil, errors.New("巡检表缺少字段")
			}
			limit := input.Limit
			if limit == 0 {
				limit = 20
			}
			if limit < 1 || limit > 100 {
				return nil, apiError{400, "每次最多读取 100 条明细"}
			}
			if input.Offset < 0 {
				return nil, apiError{400, "分页起点不能为负数"}
			}
			rows, err := db.QueryContext(ctx, "SELECT "+strings.Join(columns, ",")+from+" ORDER BY task_code, rowid LIMIT ? OFFSET ?", append(args, limit, input.Offset)...)
			if err != nil {
				return nil, err
			}
			defer rows.Close()
			records := []map[string]any{}
			for rows.Next() {
				values := make([]string, len(schema))
				dest := make([]any, len(schema))
				for index := range values {
					dest[index] = &values[index]
				}
				if err := rows.Scan(dest...); err != nil {
					return nil, err
				}
				record := map[string]any{"values": values, "source": inspectionTable}
				for index, field := range schema {
					switch field.Key {
					case "task_code":
						record["code"] = values[index]
					case "first_exec_time":
						record["date"] = strings.Split(values[index], " ")[0]
					}
				}
				records = append(records, record)
			}
			result["rows"] = records
			return &result, rows.Err()
		}
	}
}
func quoteField(key string) string { return `"` + strings.ReplaceAll(key, `"`, `""`) + `"` }
