package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// 静态版「通用列」守卫：解析迁移 SQL 的最终 schema，断言每张业务表都有
// 8 个通用列（rules/03），且每一列都有 COMMENT ON COLUMN。
//
// 它替代了原先需要真实 PostgreSQL 的集成守卫（通用列 / 列注释）
// TestEveryColumnHasComment：只读 SQL，CI 里无需数据库即可跑。

var universalColumns = []string{
	"created_by", "created_name", "created_at",
	"updated_by", "updated_name", "updated_at",
	"version", "is_deleted",
}

var (
	createTablePattern = regexp.MustCompile(`(?is)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-z_][a-z0-9_]*)\s*\(`)
	alterTablePattern  = regexp.MustCompile(`(?is)ALTER\s+TABLE\s+([a-z_][a-z0-9_]*)\s+(.*?);`)
	addColumnPattern   = regexp.MustCompile(`(?is)ADD\s+COLUMN\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-z_][a-z0-9_]*)`)
	commentColPattern  = regexp.MustCompile(`(?is)COMMENT\s+ON\s+COLUMN\s+([a-z_][a-z0-9_]*)\.([a-z_][a-z0-9_]*)\s+IS\s+'([^']*)'`)
)

type tableSchema struct {
	columns  map[string]bool
	comments map[string]bool
}

// stripSQLLineComments 去掉以 -- 开头的整行注释，避免误匹配。
func stripSQLLineComments(sql string) string {
	var b strings.Builder
	for _, line := range strings.Split(sql, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// splitTopLevel 按顶层逗号切分，括号内的逗号（如 NUMERIC(18,2)）保留。
func splitTopLevel(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

// extractParenBody 从 openIdx 指向的 '(' 开始，返回配对的括号体。
func extractParenBody(s string, openIdx int) (string, int) {
	depth := 0
	for i := openIdx; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[openIdx+1 : i], i
			}
		}
	}
	return "", -1
}

func isConstraintClause(item string) bool {
	upper := strings.ToUpper(strings.TrimSpace(item))
	for _, keyword := range []string{"PRIMARY", "UNIQUE", "CONSTRAINT", "CHECK", "FOREIGN", "EXCLUDE"} {
		if strings.HasPrefix(upper, keyword) {
			return true
		}
	}
	return false
}

// parseMigrationSchema 按文件名顺序回放迁移，得到最终表结构。
func parseMigrationSchema(t *testing.T, dir string) map[string]*tableSchema {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		t.Fatalf("扫描迁移目录失败: %v", err)
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatalf("%s 下没有迁移文件", dir)
	}

	schema := map[string]*tableSchema{}
	ensure := func(table string) *tableSchema {
		if s, ok := schema[table]; ok {
			return s
		}
		s := &tableSchema{columns: map[string]bool{}, comments: map[string]bool{}}
		schema[table] = s
		return s
	}

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", file, err)
		}
		sql := stripSQLLineComments(string(content))

		// CREATE TABLE：逐列登记
		for _, loc := range createTablePattern.FindAllStringSubmatchIndex(sql, -1) {
			table := sql[loc[2]:loc[3]]
			body, _ := extractParenBody(sql, loc[1]-1)
			s := ensure(table)
			for _, item := range splitTopLevel(body) {
				item = strings.TrimSpace(item)
				if item == "" || isConstraintClause(item) {
					continue
				}
				fields := strings.Fields(item)
				if len(fields) > 0 {
					s.columns[fields[0]] = true
				}
			}
		}

		// ALTER TABLE ... ADD COLUMN
		for _, m := range alterTablePattern.FindAllStringSubmatch(sql, -1) {
			s := ensure(m[1])
			for _, col := range addColumnPattern.FindAllStringSubmatch(m[2], -1) {
				s.columns[col[1]] = true
			}
		}

		// COMMENT ON COLUMN
		for _, m := range commentColPattern.FindAllStringSubmatch(sql, -1) {
			ensure(m[1]).comments[m[2]] = true
		}
	}
	return schema
}

// TestMigrationUniversalColumns 断言每张业务表都有 8 个通用列且每列有注释。
func TestMigrationUniversalColumns(t *testing.T) {
	root := repoRoot(t)
	schema := parseMigrationSchema(t, filepath.Join(root, "app", "tablehandle", "manifest", "migration"))

	tables := make([]string, 0, len(schema))
	for table := range schema {
		if strings.HasPrefix(table, "goose") {
			continue
		}
		tables = append(tables, table)
	}
	sort.Strings(tables)
	if len(tables) == 0 {
		t.Fatal("没有解析到任何业务表，迁移格式可能变了")
	}

	for _, table := range tables {
		s := schema[table]
		for _, col := range universalColumns {
			if !s.columns[col] {
				t.Errorf("表 %s 缺少通用列 %s（rules/03：created_by/created_name/updated_by/updated_name + is_deleted + version）", table, col)
			}
		}
		cols := make([]string, 0, len(s.columns))
		for col := range s.columns {
			cols = append(cols, col)
		}
		sort.Strings(cols)
		for _, col := range cols {
			if !s.comments[col] {
				t.Errorf("表 %s 的列 %s 缺少 COMMENT ON COLUMN（rules/03）", table, col)
			}
		}
	}
}
