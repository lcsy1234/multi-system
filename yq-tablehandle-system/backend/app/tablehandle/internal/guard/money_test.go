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

// TestMoneyUsesDecimal 扫描 model / entity / do，拒绝 float64 金额字段；
// 同时确认生成器配置仍把 decimal/numeric 映射为 decimal.Decimal。
//
// 模板本身没有金额字段，所以先用一段 fixture 自检扫描器，避免守卫空转。
func TestMoneyUsesDecimal(t *testing.T) {
	if !containsFloat64([]byte("package model\ntype T struct { Amount float64 }")) {
		t.Fatal("金额守卫自检失败：未识别 float64")
	}
	if containsFloat64([]byte("package model\ntype T struct { Amount decimal.Decimal }")) {
		t.Fatal("金额守卫自检失败：误报 decimal.Decimal")
	}

	root := repoRoot(t)
	dirs := []string{
		filepath.Join(root, "app", "tablehandle", "internal", "model"),
		filepath.Join(root, "app", "tablehandle", "internal", "model", "entity"),
		filepath.Join(root, "app", "tablehandle", "internal", "model", "do"),
	}
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatalf("扫描 %s 失败: %v", dir, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("读取 %s 失败: %v", path, err)
			}
			if containsFloat64(src) {
				t.Errorf("%s 使用 float64：金额字段必须 decimal.Decimal（rules/01）", path)
			}
		}
	}

	cfg, err := os.ReadFile(filepath.Join(root, "app", "tablehandle", "hack", "config.example"))
	if err != nil {
		t.Fatalf("读取 hack/config.example 失败: %v", err)
	}
	if !strings.Contains(string(cfg), "typeMapping") || !strings.Contains(string(cfg), "decimal.Decimal") {
		t.Error("hack/config.example 缺少 decimal/numeric → decimal.Decimal 的 typeMapping")
	}
}

func containsFloat64(src []byte) bool {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		return false
	}
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && id.Name == "float64" {
			found = true
			return false
		}
		return true
	})
	return found
}
