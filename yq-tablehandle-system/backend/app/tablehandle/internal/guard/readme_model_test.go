package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestReadmeModelTypes 兜住 README 示例里的 model.Xxx 与代码不一致：
// 文档抄错类型名时，读者会得到编译失败。
func TestReadmeModelTypes(t *testing.T) {
	root := repoRoot(t)
	content, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("读取 README.md 失败: %v", err)
	}

	files, err := filepath.Glob(filepath.Join(root, "app", "tablehandle", "internal", "model", "*.go"))
	if err != nil {
		t.Fatalf("扫描 model 目录失败: %v", err)
	}
	defined := map[string]bool{}
	typePattern := regexp.MustCompile(`(?m)^type\s+([A-Za-z0-9_]+)\s`)
	for _, path := range files {
		if filepath.Ext(path) == ".go" && regexp.MustCompile(`_test\.go$`).MatchString(path) {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		for _, m := range typePattern.FindAllStringSubmatch(string(src), -1) {
			defined[m[1]] = true
		}
	}

	refs := regexp.MustCompile(`model\.([A-Z][A-Za-z0-9_]*)`).FindAllStringSubmatch(string(content), -1)
	for _, m := range refs {
		if !defined[m[1]] {
			t.Errorf("README 引用 model.%s，但 internal/model 中没有这个类型", m[1])
		}
	}
}
