package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	adrFilePattern   = regexp.MustCompile(`^\d{4}-.+\.md$`)
	adrStatusPattern = regexp.MustCompile(`\*\*Status\*\*:\s*([A-Za-z]+)(?:（(\d{4}-\d{2}-\d{2})，(.*?)）)?`)
	glossaryTerm     = regexp.MustCompile(`^\*\*(.+?)\*\*：`)
	glossaryAvoid    = regexp.MustCompile(`_Avoid_[：:]\s*(.*)$`)
	specStatus       = regexp.MustCompile(`(?m)^Status:\s*\S+`)
)

// TestDocsLifecycleADR 断言 docs/adr 下的决策记录符合生命周期约定：
// 编号文件名、合法 Status；superseded 必须带日期与原因。
func TestDocsLifecycleADR(t *testing.T) {
	root := repoRoot(t)
	files, err := filepath.Glob(filepath.Join(root, "docs", "adr", "*.md"))
	if err != nil {
		t.Fatalf("扫描 docs/adr 失败: %v", err)
	}
	// 没有 ADR 也合法（新仓库可以只有 README），只校验已存在的记录。
	for _, path := range files {
		base := filepath.Base(path)
		if base == "README.md" {
			continue
		}
		rel, _ := filepath.Rel(root, path)
		if !adrFilePattern.MatchString(base) {
			t.Errorf("%s 文件名应为 NNNN-kebab-case-title.md", rel)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", rel, err)
		}
		m := adrStatusPattern.FindStringSubmatch(string(content))
		if m == nil {
			t.Errorf("%s 缺少 **Status**: proposed|accepted|superseded 行", rel)
			continue
		}
		switch status := strings.ToLower(m[1]); status {
		case "proposed", "accepted":
		case "superseded":
			if m[2] == "" || strings.TrimSpace(m[3]) == "" {
				t.Errorf("%s 的 superseded 必须写成 **Status**: superseded（YYYY-MM-DD，原因）", rel)
			}
		default:
			t.Errorf("%s 的 Status %q 不合法（proposed / accepted / superseded）", rel, m[1])
		}
	}
}

// TestDocsLifecycleGlossary 断言每个术语块都带非空的 _Avoid_。
func TestDocsLifecycleGlossary(t *testing.T) {
	root := repoRoot(t)
	content, err := os.ReadFile(filepath.Join(root, "GLOSSARY.md"))
	if err != nil {
		t.Fatalf("读取 GLOSSARY.md 失败: %v", err)
	}
	lines := strings.Split(string(content), "\n")

	terms := 0
	var block []string
	flush := func() {
		if len(block) == 0 {
			return
		}
		terms++
		found := false
		for _, line := range block {
			if m := glossaryAvoid.FindStringSubmatch(line); m != nil && strings.TrimSpace(m[1]) != "" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("GLOSSARY.md 的术语 %q 缺少非空 _Avoid_", strings.TrimSpace(block[0]))
		}
		block = nil
	}
	for _, line := range lines {
		if glossaryTerm.MatchString(line) {
			flush()
		}
		if len(block) > 0 || glossaryTerm.MatchString(line) {
			block = append(block, line)
		}
	}
	flush()
	if terms == 0 {
		t.Fatal("GLOSSARY.md 没有找到术语块")
	}
}

// TestDocsLifecycleIssues 断言 spec 归档约定。
func TestDocsLifecycleIssues(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "docs", "issues", "README.md")); err != nil {
		t.Fatalf("缺少 docs/issues/README.md：%v", err)
	}
	dirs, err := filepath.Glob(filepath.Join(root, "docs", "issues", "*"))
	if err != nil {
		t.Fatalf("扫描 docs/issues 失败: %v", err)
	}
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		rel, _ := filepath.Rel(root, dir)
		content, err := os.ReadFile(filepath.Join(dir, "spec.md"))
		if err != nil {
			t.Errorf("%s 缺少 spec.md（关闭/终止的 feature 也保留目录）", rel)
			continue
		}
		if !specStatus.MatchString(string(content)) {
			t.Errorf("%s/spec.md 缺少 `Status: open|closed（日期）|abandoned（日期，原因）`", rel)
		}
	}
}
