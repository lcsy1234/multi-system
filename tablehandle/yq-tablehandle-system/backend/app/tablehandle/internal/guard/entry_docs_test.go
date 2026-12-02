package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestEntryDocsConsistency 兜住元守卫扫描不到的地方：
// TestMetaDocsReferences 只看反引号里的路径，README 的目录树与纯文本
// （例如「合并入口 main.go」「go build ./app/tablehandle」）会漏过去。
//
// 合并入口 main.go 不存在时，README / AGENTS / rules 不得再描述它。
func TestEntryDocsConsistency(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "app", "tablehandle", "main.go")); err == nil {
		return // 合并入口存在时，文档提到它是合理的
	}

	paths := []string{"README.md", "AGENTS.md"}
	ruleFiles, err := filepath.Glob(filepath.Join(root, "rules", "*.md"))
	if err != nil {
		t.Fatalf("扫描 rules 失败: %v", err)
	}
	for _, path := range ruleFiles {
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			t.Fatalf("计算相对路径失败: %v", relErr)
		}
		paths = append(paths, rel)
	}

	// 「已删除」等历史说明允许保留，避免记录演进时误伤。
	allowHistorical := []string{"已删除", "已移除", "不存在", "曾", "历史"}
	forbidden := []string{"go build ./app/tablehandle", "合并二进制"}
	// boot/<role>/main.go 是合法入口；只有裸 main.go 才算合并入口。
	combinedEntry := regexp.MustCompile(`(^|[^/])main\.go`)

	for _, rel := range paths {
		content, readErr := os.ReadFile(filepath.Join(root, rel))
		if readErr != nil {
			t.Fatalf("读取 %s 失败: %v", rel, readErr)
		}
		for i, line := range strings.Split(string(content), "\n") {
			historical := false
			for _, word := range allowHistorical {
				if strings.Contains(line, word) {
					historical = true
					break
				}
			}
			if historical {
				continue
			}
			for _, token := range forbidden {
				if strings.Contains(line, token) {
					t.Errorf("%s:%d 仍描述已删除的合并入口 %q：%s", rel, i+1, token, strings.TrimSpace(line))
				}
			}
			if combinedEntry.MatchString(line) {
				t.Errorf("%s:%d 仍描述已删除的合并入口 main.go：%s", rel, i+1, strings.TrimSpace(line))
			}
		}
	}
}
