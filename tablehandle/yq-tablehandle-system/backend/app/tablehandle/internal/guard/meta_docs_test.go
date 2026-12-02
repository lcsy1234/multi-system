package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 元守卫：文档里的引用必须真实存在，防止 README / 规则教人敲不存在的命令。
//
// 校验四类：
//  1. 相对 Markdown 链接指向的文件；
//  2. `make <target>` 里的目标在 Makefile（含 include 的 hack/*.mk）中有定义；
//  3. `go run ./x` 的路径存在（按 app/tablehandle 解析）；
//  4. 反引号里的仓库路径存在（按仓库根与 app/tablehandle 两个基准解析）。
//
// 允许清单只放「文档里明确要求读者自行创建、仓库不提交」的文件。

var (
	mdLinkPattern   = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	makePattern     = regexp.MustCompile(`\bmake ([a-z][a-z0-9._-]*)`)
	goRunPattern    = regexp.MustCompile(`go run (\.{0,2}/[^\s` + "`" + `]+)`)
	makeTargetDef   = regexp.MustCompile(`(?m)^([a-z][a-z0-9._-]*):`)
	backtickPattern = regexp.MustCompile("`([^`]+)`")
	docPathPrefixes = []string{"app/", "utility/", "rules/", "docs/", "hack/", "manifest/", "internal/", "bin/"}
	docPathSuffixes = []string{".go", ".sql", ".yaml", ".yml", ".md", ".tpl", ".sh", ".json", ".conf", ".example"}
	// 文档要求读者本地创建、仓库不提交的文件。
	docPathAllow = map[string]bool{
		"app/tablehandle/manifest/config/config.yaml": true,
		"app/tablehandle/hack/config.yaml":            true,
	}
)

func docFiles(t *testing.T, root string) []string {
	t.Helper()
	files := []string{filepath.Join(root, "README.md"), filepath.Join(root, "AGENTS.md")}
	matched, err := filepath.Glob(filepath.Join(root, "rules", "*.md"))
	if err != nil {
		t.Fatalf("扫描 rules 目录失败: %v", err)
	}
	files = append(files, matched...)
	err = filepath.Walk(filepath.Join(root, "docs"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatalf("扫描 docs 目录失败: %v", err)
	}
	out := files[:0]
	for _, path := range files {
		if _, err := os.Stat(path); err == nil {
			out = append(out, path)
		}
	}
	return out
}

// makeTargets 收集根 Makefile、app Makefile 与 hack/*.mk 里定义的目标。
func makeTargets(t *testing.T, root string) map[string]bool {
	t.Helper()
	targets := map[string]bool{}
	files := []string{
		filepath.Join(root, "Makefile"),
		filepath.Join(root, "app", "tablehandle", "Makefile"),
	}
	extra, err := filepath.Glob(filepath.Join(root, "hack", "*.mk"))
	if err != nil {
		t.Fatalf("扫描 hack/*.mk 失败: %v", err)
	}
	files = append(files, extra...)
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, m := range makeTargetDef.FindAllStringSubmatch(string(content), -1) {
			targets[m[1]] = true
		}
	}
	return targets
}

func existsUnder(root string, bases []string, rel string) bool {
	rel = strings.TrimPrefix(rel, "./")
	for _, base := range bases {
		if _, err := os.Stat(filepath.Join(base, rel)); err == nil {
			return true
		}
	}
	return false
}

func isExternalLink(link string) bool {
	for _, prefix := range []string{"http://", "https://", "mailto:", "#", "//"} {
		if strings.HasPrefix(link, prefix) {
			return true
		}
	}
	return false
}

func isPlausibleDocPath(token string) bool {
	if strings.ContainsAny(token, "<>*{}#… ") || strings.Contains(token, "...") {
		return false
	}
	if !strings.Contains(token, "/") {
		return false
	}
	hasPrefix := false
	for _, prefix := range docPathPrefixes {
		if strings.HasPrefix(token, prefix) {
			hasPrefix = true
			break
		}
	}
	if !hasPrefix {
		return false
	}
	last := token[strings.LastIndex(token, "/")+1:]
	if strings.Contains(last, ".") {
		for _, suffix := range docPathSuffixes {
			if strings.HasSuffix(last, suffix) {
				return true
			}
		}
		return false // 形如 utility/middleware.RequestID 的符号引用
	}
	return true // 目录引用
}

// TestMetaDocsReferences 校验 README / 规则 / 领域文档里的链接、命令与路径。
func TestMetaDocsReferences(t *testing.T) {
	root := repoRoot(t)
	targets := makeTargets(t, root)
	bases := []string{root, filepath.Join(root, "app", "tablehandle")}

	for _, path := range docFiles(t, root) {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", path, err)
		}
		rel, _ := filepath.Rel(root, path)
		dir := filepath.Dir(path)

		for i, line := range strings.Split(string(content), "\n") {
			lineNo := strconv.Itoa(i + 1)

			// 1. 相对链接
			for _, m := range mdLinkPattern.FindAllStringSubmatch(line, -1) {
				link := strings.SplitN(m[1], "#", 2)[0]
				if link == "" || isExternalLink(m[1]) || strings.ContainsAny(link, "<>{*}") {
					continue
				}
				if _, err := os.Stat(filepath.Join(dir, link)); err != nil {
					if _, err := os.Stat(filepath.Join(root, link)); err != nil {
						t.Errorf("%s:%s 链接不存在: %s", rel, lineNo, m[1])
					}
				}
			}

			// 2. make 目标
			for _, m := range makePattern.FindAllStringSubmatch(line, -1) {
				// `make migrate-*` 这类通配写法只匹配到前缀，跳过。
				if strings.HasSuffix(m[1], "-") {
					continue
				}
				if !targets[m[1]] {
					t.Errorf("%s:%s make 目标不存在: %s", rel, lineNo, m[1])
				}
			}

			// 3. go run 路径（文档默认在 app/tablehandle 下执行）
			for _, m := range goRunPattern.FindAllStringSubmatch(line, -1) {
				relPath := strings.TrimPrefix(m[1], "./")
				if relPath == "" {
					continue
				}
				if !existsUnder(root, bases, relPath) {
					t.Errorf("%s:%s go run 路径不存在: %s", rel, lineNo, m[1])
				}
			}

			// 4. 反引号里的仓库路径
			for _, m := range backtickPattern.FindAllStringSubmatch(line, -1) {
				token := strings.TrimSpace(m[1])
				if !isPlausibleDocPath(token) || docPathAllow[token] {
					continue
				}
				if !existsUnder(root, bases, token) {
					t.Errorf("%s:%s 文档引用的路径不存在: %s", rel, lineNo, token)
				}
			}
		}
	}
}
