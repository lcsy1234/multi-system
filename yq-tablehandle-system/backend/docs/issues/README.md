# Issues 与 Specs

每个 feature 一个目录：`docs/issues/<feature>/`，至少包含 `spec.md`；issue 按需添加。

## 生命周期

- **打开**：`spec.md` 顶部写 `Status: open`，issue 写 `Status: open`。
- **关闭**：保留目录与文件，`spec.md` 改为 `Status: closed（YYYY-MM-DD，结论）`；不删除，作为回溯依据。
- **终止**：feature 整体废弃时，`spec.md` 改为 `Status: abandoned（YYYY-MM-DD，原因）`，目录保留。

## 结构

```text
docs/issues/<feature>/
  spec.md         需求与验收标准
  issue-*.md      单个问题的背景、结论、关联提交
```

`TestDocsLifecycleIssues` 会检查 `spec.md` 是否有 `Status:` 行；关闭/终止的目录不要删除。
