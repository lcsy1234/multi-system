package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// minAutoCoverage 是硬性要求里「有自动检查」的最低占比。低于它就说明
// 规则正在退化成只能靠人读的文档。
const (
	minAutoCoverage = 0.8
	minBehaviorRows = 3
)

// 元守卫：规则与守卫互相登记，防止「规则引用已删测试」或「新守卫没人登记」。
//
// 判据：
//   - 规则里出现的 TestXxx 必须真实存在；引用已移除的测试时，同一行必须带
//     「待重建 / 已移除 / 随业务域移除 / 已删 / 未落地」之一的说明。
//   - internal/guard 下的 TestXxx 必须至少在一处规则里登记；TestMeta* 自身除外。

var (
	testRefPattern  = regexp.MustCompile(`\bTest[A-Za-z0-9_]+\b`)
	testFuncPattern = regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\s*\(`)
	exemptMarkers   = []string{"待重建", "已移除", "随业务域移除", "已删", "未落地"}
)

// repoRoot 从本测试文件位置推导仓库根：app/tablehandle/internal/guard → ../../../..
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("获取工作目录失败: %v", err)
	}
	root, err := filepath.Abs(filepath.Join(dir, "..", "..", "..", ".."))
	if err != nil {
		t.Fatalf("解析仓库根失败: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("仓库根 %s 下没有 go.mod: %v", root, err)
	}
	return root
}

// definedTests 收集全仓 _test.go 里的 TestXxx 名称。
func definedTests(t *testing.T, root string) map[string]string {
	t.Helper()
	defined := map[string]string{}
	for _, base := range []string{"app", "utility"} {
		err := filepath.Walk(filepath.Join(root, base), func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, "_test.go") {
				return err
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range testFuncPattern.FindAllStringSubmatch(string(content), -1) {
				defined[m[1]] = path
			}
			return nil
		})
		if err != nil {
			t.Fatalf("遍历 %s 失败: %v", base, err)
		}
	}
	return defined
}

func ruleFiles(t *testing.T, root string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, "rules", "*.md"))
	if err != nil {
		t.Fatalf("读取 rules 目录失败: %v", err)
	}
	agents := filepath.Join(root, "AGENTS.md")
	if _, err := os.Stat(agents); err == nil {
		files = append(files, agents)
	}
	sort.Strings(files)
	return files
}

func hasExemptMarker(line string) bool {
	for _, marker := range exemptMarkers {
		if strings.Contains(line, marker) {
			return true
		}
	}
	return false
}

// TestMetaRuleGuardsExist 校验「规则 → 测试」方向：规则里点名的 TestXxx 必须存在，
// 已移除的测试必须在同一行写明豁免原因。
func TestMetaRuleGuardsExist(t *testing.T) {
	root := repoRoot(t)
	defined := definedTests(t, root)
	missing := map[string][]string{}

	for _, path := range ruleFiles(t, root) {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		rel, _ := filepath.Rel(root, path)
		for i, line := range strings.Split(string(content), "\n") {
			for _, loc := range testRefPattern.FindAllStringIndex(line, -1) {
				name := line[loc[0]:loc[1]]
				// TestXxx/subtest 是用例名示例，不是测试函数引用。
				if loc[1] < len(line) && line[loc[1]] == '/' {
					continue
				}
				if _, ok := defined[name]; ok {
					continue
				}
				if hasExemptMarker(line) {
					continue
				}
				missing[name] = append(missing[name], rel+":"+strconv.Itoa(i+1))
			}
		}
	}

	if len(missing) > 0 {
		names := make([]string, 0, len(missing))
		for name := range missing {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			t.Errorf("规则引用不存在的测试 %s（%s）；测试已移除时请在该行标注「待重建」或「已移除」",
				name, strings.Join(missing[name], ", "))
		}
	}
}

// TestMetaGuardRegistered 校验「测试 → 规则」方向：internal/guard 下的守卫必须
// 至少在一处规则里登记，避免新增守卫无人知晓。TestMeta* 是元守卫，豁免。
func TestMetaGuardRegistered(t *testing.T) {
	root := repoRoot(t)
	referenced := map[string]bool{}
	for _, path := range ruleFiles(t, root) {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		for _, name := range testRefPattern.FindAllString(string(content), -1) {
			referenced[name] = true
		}
	}

	guardFiles, err := filepath.Glob(filepath.Join(root, "app", "tablehandle", "internal", "guard", "*_test.go"))
	if err != nil {
		t.Fatalf("读取 guard 目录失败: %v", err)
	}
	for _, path := range guardFiles {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		for _, m := range testFuncPattern.FindAllStringSubmatch(string(content), -1) {
			name := m[1]
			if strings.HasPrefix(name, "TestMeta") || referenced[name] {
				continue
			}
			rel, _ := filepath.Rel(root, path)
			t.Errorf("守卫 %s（%s）未在 rules/ 或 AGENTS.md 中登记", name, rel)
		}
	}
}

// speedRow 是 rules/README.md「硬性要求速查」表的一行。
type speedRow struct {
	num   string
	check string
	level string
}

// speedTableRows 解析速查表：只取「硬性要求速查」小节里 # 为数字的行。
func speedTableRows(t *testing.T, root string) []speedRow {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, "rules", "README.md"))
	if err != nil {
		t.Fatalf("读取 rules/README.md 失败: %v", err)
	}
	var rows []speedRow
	inSection := false
	for _, line := range strings.Split(string(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			inSection = strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")) == "硬性要求速查"
			continue
		}
		if !inSection || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(trimmed, "|"), "|")
		if len(cells) < 3 {
			continue
		}
		num := strings.TrimSpace(cells[0])
		if _, err := strconv.Atoi(num); err != nil {
			continue // 表头与分隔行
		}
		level := ""
		if len(cells) > 3 {
			level = strings.TrimSpace(cells[3])
		}
		rows = append(rows, speedRow{num: num, check: strings.TrimSpace(cells[2]), level: level})
	}
	return rows
}

// hasAutoCheck 判断该行是否指向一个真实存在的自动检查。
func hasAutoCheck(check string, defined map[string]string) bool {
	if strings.Contains(check, "shape_test.go") {
		return true
	}
	for _, name := range testRefPattern.FindAllString(check, -1) {
		if _, ok := defined[name]; ok {
			return true
		}
	}
	return false
}

// hasManualCheck 判断该行是否显式声明「靠人判断 / 尚未重建」。
func hasManualCheck(check string) bool {
	for _, marker := range []string{"待重建", "手动", "集成", "待补"} {
		if strings.Contains(check, marker) {
			return true
		}
	}
	return false
}

// TestMetaRuleCoverage 把「规则有多少条能被自动拦住」变成数字：
// 速查表每一行必须要么指向存在的自动检查，要么显式标注手动；
// 自动覆盖率低于 minAutoCoverage 时失败。
func TestMetaRuleCoverage(t *testing.T) {
	root := repoRoot(t)
	defined := definedTests(t, root)
	rows := speedTableRows(t, root)
	if len(rows) < 5 {
		t.Fatalf("速查表只解析到 %d 行，疑似格式变了", len(rows))
	}

	static, behavior, manual := 0, 0, 0
	for _, row := range rows {
		// 显式标注「待重建/手动」的行一律计手动，即使行内还引用了一个存在的 Test*。
		if hasManualCheck(row.check) {
			manual++
			continue
		}
		if !hasAutoCheck(row.check, defined) {
			t.Errorf("速查表第 %s 条没有任何检查（%q）：补一个守卫，或标注「待重建/手动」", row.num, row.check)
			continue
		}
		static++
		if strings.Contains(row.level, "集成") || strings.Contains(row.level, "行为") {
			if !strings.Contains(row.check, "Integration") {
				t.Errorf("速查表第 %s 条标注行为级，但检查列没有 *Integration 测试", row.num)
				continue
			}
			behavior++
		}
	}

	staticCoverage := float64(static) / float64(len(rows))
	behaviorCoverage := float64(behavior) / float64(len(rows))
	t.Logf("rule coverage: static %d/%d（%.0f%%）, behavior %d/%d（%.0f%%）, manual %d",
		static, len(rows), staticCoverage*100, behavior, len(rows), behaviorCoverage*100, manual)
	if staticCoverage < minAutoCoverage {
		t.Errorf("静态覆盖率 %.0f%% 低于阈值 %.0f%%：新增规则必须配守卫（rules/README 维护约定）",
			staticCoverage*100, minAutoCoverage*100)
	}
	if behavior < minBehaviorRows {
		t.Errorf("行为级守卫只有 %d 条，低于阈值 %d：规则不能只靠静态形状检查", behavior, minBehaviorRows)
	}
}

// guardTestFuncs 只收集 internal/guard 里的测试函数名。
func guardTestFuncs(t *testing.T, root string) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, "app", "tablehandle", "internal", "guard", "*_test.go"))
	if err != nil {
		t.Fatalf("扫描 guard 目录失败: %v", err)
	}
	defined := map[string]bool{}
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		for _, m := range testFuncPattern.FindAllStringSubmatch(string(content), -1) {
			defined[m[1]] = true
		}
	}
	return defined
}

// TestMetaSpeedTableGuardsExist 解析速查表的「检查」列：点名的 Test* 必须
// 真的定义在 internal/guard 里，而不只是全仓某处同名。
func TestMetaSpeedTableGuardsExist(t *testing.T) {
	root := repoRoot(t)
	defined := guardTestFuncs(t, root)
	for _, row := range speedTableRows(t, root) {
		for _, name := range testRefPattern.FindAllString(row.check, -1) {
			if !defined[name] {
				t.Errorf("速查表第 %s 条的检查 %s 在 internal/guard 里找不到", row.num, name)
			}
		}
	}
}
