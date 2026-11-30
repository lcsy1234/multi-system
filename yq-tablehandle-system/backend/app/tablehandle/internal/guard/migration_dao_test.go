package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// daoTablePattern 匹配 gf gen dao 生成物里的 table 字段。
var daoTablePattern = regexp.MustCompile(`(?m)table:\s*"([a-z0-9_]+)"`)

// TestMigrationTablesMatchDAO 断言迁移建的表与 dao/internal 里的 DAO 一一对应：
// 迁移建了表却没生成 DAO，或 DAO 指向已删除的表，都会在这里失败。
func TestMigrationTablesMatchDAO(t *testing.T) {
	root := repoRoot(t)
	schema := parseMigrationSchema(t, filepath.Join(root, "app", "tablehandle", "manifest", "migration"))

	migrationTables := map[string]bool{}
	for table := range schema {
		if strings.HasPrefix(table, "goose") {
			continue
		}
		migrationTables[table] = true
	}

	daoFiles, err := filepath.Glob(filepath.Join(root, "app", "tablehandle", "internal", "dao", "internal", "*.go"))
	if err != nil {
		t.Fatalf("扫描 dao 目录失败: %v", err)
	}
	daoTables := map[string]bool{}
	for _, path := range daoFiles {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		for _, m := range daoTablePattern.FindAllStringSubmatch(string(content), -1) {
			daoTables[m[1]] = true
		}
	}

	var missingDAO, missingMigration []string
	for table := range migrationTables {
		if !daoTables[table] {
			missingDAO = append(missingDAO, table)
		}
	}
	for table := range daoTables {
		if !migrationTables[table] {
			missingMigration = append(missingMigration, table)
		}
	}
	sort.Strings(missingDAO)
	sort.Strings(missingMigration)

	if len(missingDAO) > 0 {
		t.Errorf("迁移里建了表但缺少 DAO（先 make migrate-up 再 make dao）：%s", strings.Join(missingDAO, ", "))
	}
	if len(missingMigration) > 0 {
		t.Errorf("DAO 指向的表在迁移里不存在：%s", strings.Join(missingMigration, ", "))
	}
}
