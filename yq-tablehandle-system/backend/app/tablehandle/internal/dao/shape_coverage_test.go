package dao

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestAllTableDAOsEmbedBaseDao 兜住「新增表绕过 make dao / 形状脚本漏表」：
// 扫描同目录下每个生成的表 DAO，要求它嵌入 *baseDao。
var baseDaoShape = regexp.MustCompile(`(?s)type\s+\w+\s+struct\s*\{[^}]*\*baseDao`)

func TestAllTableDAOsEmbedBaseDao(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("扫描 dao 目录失败: %v", err)
	}
	tables := 0
	for _, path := range files {
		base := filepath.Base(path)
		if base == "base.go" || strings.HasSuffix(base, "_test.go") || strings.HasPrefix(base, "goose_") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		if !strings.Contains(string(src), "internal.") {
			continue // 非表 DAO（例如手写 helper）
		}
		tables++
		if !baseDaoShape.MatchString(string(src)) {
			t.Errorf("%s 未嵌入 baseDao：重新执行 make dao，或检查 hack/dao_shape.py", path)
		}
	}
	if tables == 0 {
		t.Fatal("没有找到表 DAO")
	}
}
