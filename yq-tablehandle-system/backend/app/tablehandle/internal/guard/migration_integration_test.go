//go:build integration

package guard

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/lib/pq"
)

// TestMigrationConstraintsIntegration 在真实 PostgreSQL 上应用迁移，验证
// 通用列、列注释、biz_key 唯一索引与状态列 CHECK，而不是只解析 SQL 文本。
//
// 运行方式：
//
//	TEST_DATABASE_DSN='postgres://...' go test -tags=integration ./internal/guard
func TestMigrationConstraintsIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN 未设置，跳过迁移集成测试")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("开启事务失败: %v", err)
	}
	defer tx.Rollback()

	files, err := filepath.Glob(filepath.Join(repoRoot(t), "app", "tablehandle", "manifest", "migration", "*.sql"))
	if err != nil {
		t.Fatalf("扫描迁移失败: %v", err)
	}
	for _, path := range files {
		up := migrationUp(t, path)
		if up == "" {
			continue
		}
		if _, err := tx.Exec(up); err != nil {
			t.Fatalf("应用迁移 %s 失败: %v", path, err)
		}
	}

	required := []string{
		"id", "name", "remark", "biz_key",
		"created_at", "updated_at", "created_by", "created_name",
		"updated_by", "updated_name", "is_deleted", "version",
	}
	var missing int
	if err := tx.QueryRow(`
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'demo_item'
		  AND column_name = ANY($1)`, pqArray(required)).Scan(&missing); err != nil {
		t.Fatalf("查询通用列失败: %v", err)
	}
	if missing != len(required) {
		t.Errorf("demo_item 通用列只找到 %d/%d", missing, len(required))
	}

	var noComment int
	if err := tx.QueryRow(`
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'demo_item'
		  AND col_description((quote_ident(table_schema) || '.' || quote_ident(table_name))::regclass, ordinal_position) IS NULL`).Scan(&noComment); err != nil {
		t.Fatalf("查询列注释失败: %v", err)
	}
	if noComment != 0 {
		t.Errorf("demo_item 有 %d 列缺少 COMMENT", noComment)
	}

	var uniqueBizKey int
	if err := tx.QueryRow(`
		SELECT count(*) FROM pg_indexes
		WHERE schemaname = 'public' AND tablename = 'demo_item'
		  AND indexdef ILIKE '%UNIQUE%' AND indexdef ILIKE '%biz_key%'`).Scan(&uniqueBizKey); err != nil {
		t.Fatalf("查询 biz_key 索引失败: %v", err)
	}
	if uniqueBizKey == 0 {
		t.Error("demo_item 缺少 biz_key 唯一索引")
	}

	var statusColumns int
	if err := tx.QueryRow(`
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'demo_item'
		  AND column_name IN ('status', 'type')`).Scan(&statusColumns); err != nil {
		t.Fatalf("查询状态列失败: %v", err)
	}
	if statusColumns > 0 {
		var checks int
		if err := tx.QueryRow(`
			SELECT count(*) FROM pg_constraint
			WHERE conrelid = 'public.demo_item'::regclass AND contype = 'c'
			  AND pg_get_constraintdef(oid) ILIKE '%status%'`).Scan(&checks); err != nil {
			t.Fatalf("查询 CHECK 约束失败: %v", err)
		}
		if checks == 0 {
			t.Error("demo_item 有状态列但没有 CHECK 约束")
		}
	}
}

func migrationUp(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", path, err)
	}
	var lines []string
	inUp := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "-- +goose Up"):
			inUp = true
		case strings.HasPrefix(trimmed, "-- +goose Down"):
			inUp = false
		case inUp && !strings.HasPrefix(trimmed, "-- +goose"):
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func pqArray(items []string) interface{} {
	return pqStringArray(items)
}
