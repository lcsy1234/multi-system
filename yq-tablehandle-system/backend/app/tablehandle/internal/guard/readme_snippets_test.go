package guard

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var goSnippetPattern = regexp.MustCompile("(?s)```go\n(.*?)```")

// TestReadmeGoSnippetsParse 把 README 的 Go 片段纳入测试：
// 每个片段必须能作为文件或函数体解析，防止示例出现语法错误。
func TestReadmeGoSnippetsParse(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(repoRoot(t), "README.md"))
	if err != nil {
		t.Fatalf("读取 README.md 失败: %v", err)
	}
	blocks := goSnippetPattern.FindAllStringSubmatch(string(content), -1)
	if len(blocks) == 0 {
		t.Fatal("README 中没有 Go 代码块")
	}
	for i, block := range blocks {
		if err := parseGoSnippet(strings.TrimSpace(block[1])); err != nil {
			t.Errorf("README 第 %d 个 Go 代码块语法错误: %v\n%s", i+1, err, block[1])
		}
	}
}

func parseGoSnippet(code string) error {
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "snippet.go", "package snippet\n\n"+code, 0); err == nil {
		return nil
	}
	_, err := parser.ParseFile(fset, "snippet.go", "package snippet\n\nfunc _() {\n"+code+"\n}", 0)
	return err
}
