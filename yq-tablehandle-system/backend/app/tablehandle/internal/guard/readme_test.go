package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReadmeEntryPaths 断言 README 里写的入口方案与仓库实际一致：
// 只允许出现一种方案（boot/<role>/main.go 或 cmd/<role>/main.go），且四种角色都齐全。
func TestReadmeEntryPaths(t *testing.T) {
	root := repoRoot(t)
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("读取 README.md 失败: %v", err)
	}
	text := string(readme)

	roles := []string{"http", "grpc", "worker", "migrate"}
	schemes := map[string]bool{}
	for _, scheme := range []string{"boot", "cmd"} {
		if strings.Contains(text, "app/tablehandle/"+scheme+"/") {
			schemes[scheme] = true
		}
	}
	switch {
	case len(schemes) == 0:
		t.Fatal("README 没有写明角色入口路径（app/tablehandle/boot/ 或 app/tablehandle/cmd/）")
	case len(schemes) > 1:
		t.Errorf("README 同时提到 boot 与 cmd 两种入口方案，容易误导读者")
	}

	if schemes["boot"] {
		for _, role := range roles {
			dirPath := filepath.Join(root, "app", "tablehandle", "boot", role, "main.go")
			filePath := filepath.Join(root, "app", "tablehandle", "boot", role+".go")
			if _, err := os.Stat(dirPath); err == nil {
				continue
			}
			if _, err := os.Stat(filePath); err == nil {
				continue
			}
			t.Errorf("README 写 boot 入口，但缺少 app/tablehandle/boot/%s/main.go 或 boot/%s.go", role, role)
		}
		return
	}
	for _, role := range roles {
		path := filepath.Join(root, "app", "tablehandle", "cmd", role, "main.go")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("README 写 cmd 入口，但缺少 app/tablehandle/cmd/%s/main.go", role)
		}
	}
}
