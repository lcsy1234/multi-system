package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var (
	statusColumnPattern      = regexp.MustCompile(`(?i)\b(status|type)\s+(smallint|integer|int|bigint|serial|bigserial)`)
	statusCheckPattern       = regexp.MustCompile(`(?i)CHECK\s*\(\s*(status|type)\s*(<>|>|>=)\s*0`)
	statusCreateTablePattern = regexp.MustCompile(`(?is)CREATE TABLE[^(]*\((.*?)\)\s*;`)
)

// TestMigrationStatusColumnsHaveCheck 是列级 CHECK 的真实守卫：
// 迁移里出现 status/type 列时，必须在同一文件里有 CHECK (status <> 0)。
// 模板暂无状态列，先用 fixture 自检，避免守卫空转。
func TestMigrationStatusColumnsHaveCheck(t *testing.T) {
	if !statusColumnWithoutCheck("CREATE TABLE t (status INT NOT NULL DEFAULT 1);") {
		t.Fatal("CHECK 守卫自检失败：未识别缺少 CHECK 的 status 列")
	}
	if statusColumnWithoutCheck("CREATE TABLE t (status INT NOT NULL, CONSTRAINT chk_status CHECK (status <> 0));") {
		t.Fatal("CHECK 守卫自检失败：误报带 CHECK 的 status 列")
	}

	files, err := filepath.Glob(filepath.Join(repoRoot(t), "app", "tablehandle", "manifest", "migration", "*.sql"))
	if err != nil {
		t.Fatalf("扫描迁移目录失败: %v", err)
	}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		if statusColumnWithoutCheck(string(src)) {
			t.Errorf("%s 的 status/type 列缺少 CHECK (status <> 0)", path)
		}
	}
}

// statusColumnWithoutCheck 判断 SQL 中是否有状态列但整个文件都没有 CHECK。
func statusColumnWithoutCheck(sql string) bool {
	hasStatus := false
	for _, match := range statusCreateTablePattern.FindAllStringSubmatch(sql, -1) {
		if statusColumnPattern.MatchString(match[1]) {
			hasStatus = true
			break
		}
	}
	if !hasStatus {
		return false
	}
	return !statusCheckPattern.MatchString(sql)
}
