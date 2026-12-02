package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// controller 方法上限（rules/02 §6）：只做参数转交与结果组装。
const maxControllerLines = 20

// TestControllerMethodLength 静态检查 controller 方法长度。
func TestControllerMethodLength(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "app", "tablehandle", "internal", "controller")
	fset := token.NewFileSet()

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil {
				continue
			}
			start := fset.Position(fn.Pos()).Line
			end := fset.Position(fn.End()).Line
			if lines := end - start + 1; lines > maxControllerLines {
				t.Errorf("%s:%d %s 有 %d 行，超过 controller 方法上限 %d（rules/02 §6）",
					rel, start, fn.Name.Name, lines, maxControllerLines)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 controller 目录失败: %v", err)
	}
}
