// Package guard 放「仓库形状」的守卫测试：它们不测业务行为，只断言
// 约定没有被悄悄破坏。任何一条失败都说明有人绕过规则改了代码。
package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// apiDir 相对本测试文件（internal/guard）指向 api 目录。
const apiDir = "../../api"

// TestAPIFieldsAreDocumented 要求所有 Req/Res 的具名字段都带 dc 标签。
// 漏写的后果不是「少个说明」：有些模块按 dc 反射匹配字段，漏了会静默错位。
func TestAPIFieldsAreDocumented(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.Walk(apiDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		if strings.HasSuffix(path, ".pb.go") {
			return nil // 生成物不参与
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			typeSpec, ok := node.(*ast.TypeSpec)
			if !ok {
				return true
			}
			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, field := range structType.Fields.List {
				if len(field.Names) == 0 {
					continue // 嵌入字段（g.Meta、filter.PaginationOutput 等）
				}
				if field.Tag == nil {
					t.Errorf("%s: %s.%s 缺少 json 与 dc 标签", fset.Position(field.Pos()), typeSpec.Name.Name, field.Names[0].Name)
					return true
				}
				if !strings.Contains(field.Tag.Value, `json:"`) {
					t.Errorf("%s: %s.%s 缺少 json 标签", fset.Position(field.Pos()), typeSpec.Name.Name, field.Names[0].Name)
				}
				if !strings.Contains(field.Tag.Value, `dc:"`) {
					t.Errorf("%s: %s.%s 缺少 dc 标签", fset.Position(field.Pos()), typeSpec.Name.Name, field.Names[0].Name)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 api 目录失败: %v", err)
	}
}

// TestModelFieldTags 约束 service 边界结构体的字段标签：
//   - 必须有 json（对外字段名固定，不随 Go 字段改名漂移）
//   - 必须有 dc（缺了会让按 dc 反射取值的模块静默取空）
//   - 不许有 orm（列名映射属于 entity/do）
func TestModelFieldTags(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir("../model")
	if err != nil {
		t.Fatalf("读取 model 目录失败: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join("../model", entry.Name())
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", path, err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			field, ok := node.(*ast.Field)
			if !ok || field.Tag == nil {
				return true
			}
			tag := field.Tag.Value
			position := fset.Position(field.Pos())
			if !strings.Contains(tag, `json:"`) {
				t.Errorf("%s: model 字段缺少 json 标签", position)
			}
			if !strings.Contains(tag, `dc:"`) {
				t.Errorf("%s: model 字段缺少 dc 标签", position)
			}
			if strings.Contains(tag, `orm:"`) {
				t.Errorf("%s: model 字段不许带 orm 标签", position)
			}
			return true
		})
	}
}

// TestModelNaming 要求 internal/model 的每个结构体都以 Input 或 Output 结尾。
// 混着叫 SubmitPlan / SubmitResult / ExportRow 的时候，读代码的人分不清
// 哪些是 service 边界类型、哪些是内部数据结构。
func TestModelNaming(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir("../model")
	if err != nil {
		t.Fatalf("读取 model 目录失败: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join("../model", entry.Name())
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", path, err)
		}
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}
			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				name := typeSpec.Name.Name
				if isBoundaryTypeName(name) {
					continue
				}
				t.Errorf("%s: 结构体 %s 必须以 Input / Output / Filter 结尾", fset.Position(typeSpec.Pos()), name)
			}
		}
	}
}

// TestLogicHasNoRawUpdate 要求 logic 里的更新一律走 dao.UpdateWithVersion：
// 裸 Update 会绕过版本校验，两个并发请求都能写成功。
func TestLogicHasNoRawUpdate(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.Walk("../logic", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if selector.Sel.Name == "Update" || selector.Sel.Name == "UpdateAndGetAffected" {
				t.Errorf("%s: logic 里直接调用了 %s，请改用 dao.UpdateWithVersion", fset.Position(call.Pos()), selector.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 logic 目录失败: %v", err)
	}
}

// TestMigrationNaming 要求迁移是「时间戳_表名.sql」且一个文件只建一张表。
func TestMigrationNaming(t *testing.T) {
	pattern := regexp.MustCompile(`^\d{14}_[a-z0-9_]+\.sql$`)

	entries, err := os.ReadDir("../../manifest/migration")
	if err != nil {
		t.Fatalf("读取迁移目录失败: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		if !pattern.MatchString(entry.Name()) {
			t.Errorf("迁移文件名 %q 不符合 时间戳_表名.sql", entry.Name())
		}
		content, err := os.ReadFile(filepath.Join("../../manifest/migration", entry.Name()))
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", entry.Name(), err)
		}
		if count := strings.Count(strings.ToUpper(string(content)), "CREATE TABLE"); count > 1 {
			t.Errorf("%s 建了 %d 张表，一个文件只做一件事", entry.Name(), count)
		}
	}
}

// TestLogicHasNoRawDB 禁止 logic 直接拼 Model：查询应走 dao，
// 事务内用回调拿到的 tx。
func TestLogicHasNoRawDB(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.Walk("../logic", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "Model" {
				return true
			}
			inner, ok := selector.X.(*ast.CallExpr)
			if !ok {
				return true
			}
			innerSelector, ok := inner.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := innerSelector.X.(*ast.Ident)
			if ok && pkg.Name == "g" && innerSelector.Sel.Name == "DB" {
				t.Errorf("%s: logic 里出现 g.DB().Model，查询请走 dao", fset.Position(call.Pos()))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 logic 目录失败: %v", err)
	}
}

// TestStatusConstantsStartAtOne 要求状态/类型常量必须从 1 开始：
// 0 与 Go 零值重合，跳过 1 又会让「默认零值」和「第一个业务值」之间出现空洞。
func TestStatusConstantsStartAtOne(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir("../consts")
	if err != nil {
		t.Fatalf("读取 consts 目录失败: %v", err)
	}
	statusLike := regexp.MustCompile(`(?i)(status|type)`)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join("../consts", entry.Name())
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", path, err)
		}
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.CONST {
				continue
			}
			var values []int64
			for _, spec := range genDecl.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range valueSpec.Names {
					if i >= len(valueSpec.Values) || !statusLike.MatchString(name.Name) {
						continue
					}
					literal, ok := valueSpec.Values[i].(*ast.BasicLit)
					if !ok || literal.Kind != token.INT {
						continue
					}
					value, err := strconv.ParseInt(literal.Value, 10, 64)
					if err != nil {
						continue
					}
					if value < 1 {
						t.Errorf("%s: 常量 %s = %d，状态/类型必须从 1 开始", fset.Position(name.Pos()), name.Name, value)
					}
					values = append(values, value)
				}
			}
			if len(values) == 0 {
				continue
			}
			minimum := values[0]
			for _, value := range values {
				if value < minimum {
					minimum = value
				}
			}
			if minimum != 1 {
				t.Errorf("%s: 这组状态常量的最小值为 %d，必须从 1 开始", fset.Position(genDecl.Pos()), minimum)
			}
		}
	}
}

// TestAPIImportsNoEntity 要求 api/ 下不引用 model/entity 或 model/do。
// Res 是契约：直接暴露实体等于把库结构当接口，改列名就会破坏调用方。
func TestAPIImportsNoEntity(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.Walk("../../api", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".pb.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			value := strings.Trim(imp.Path.Value, `"`)
			if strings.HasSuffix(value, "/internal/model/entity") || strings.HasSuffix(value, "/internal/model/do") {
				t.Errorf("%s: api 不允许引用 %s，请用 model.XxxOutput", fset.Position(imp.Pos()), value)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 api 目录失败: %v", err)
	}
}

// isBoundaryTypeName 判断结构体名是否属于 service 边界类型。
// Filter 是筛选条件的固定后缀：它本身就是入参的一部分（嵌入 PaginationInput），
// 叫 DemoFilter 比 DemoFilterInput 更贴近调用处。
func isBoundaryTypeName(name string) bool {
	return strings.HasSuffix(name, "Input") ||
		strings.HasSuffix(name, "Output") ||
		strings.HasSuffix(name, "Filter")
}

// TestListQueriesUseFilter 要求列表/分页接口必须用 model 里的 *Filter 作为查询条件。
// 筛选字段定义在 api 包或直接摊在 Req 上，会绕开 filter 标签与列名约定。
//
// 判定「列表接口」看两处：g.Meta 的 path（list/page/items/search/query）或
// Req 名称（List/Page/Search/Query）。只有后者能兜住 /demo/items 这种命名。
func TestListQueriesUseFilter(t *testing.T) {
	fset := token.NewFileSet()
	listPath := regexp.MustCompile(`(?i)path:"[^"]*(list|page|items|search|query)`)
	methodGet := regexp.MustCompile(`(?i)method:"get"`)
	listName := regexp.MustCompile(`(?i)(list|page|search|query)`)

	err := filepath.Walk("../../api", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") ||
			strings.HasSuffix(path, ".pb.go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			typeSpec, ok := node.(*ast.TypeSpec)
			if !ok || !strings.HasSuffix(typeSpec.Name.Name, "Req") {
				return true
			}
			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				return true
			}

			isList := listName.MatchString(typeSpec.Name.Name)
			hasFilter := false
			for _, field := range structType.Fields.List {
				if field.Tag != nil && listPath.MatchString(field.Tag.Value) && methodGet.MatchString(field.Tag.Value) {
					isList = true
				}
				selector, ok := field.Type.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				if pkg, ok := selector.X.(*ast.Ident); ok &&
					pkg.Name == "model" && strings.HasSuffix(selector.Sel.Name, "Filter") {
					hasFilter = true
				}
			}

			if isList && !hasFilter {
				t.Errorf("%s: 列表接口 %s 必须嵌入或包含 model.XxxFilter",
					fset.Position(typeSpec.Pos()), typeSpec.Name.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 api 目录失败: %v", err)
	}
}
