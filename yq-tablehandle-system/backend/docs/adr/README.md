# 决策记录（ADR）

本目录保存架构决策记录。**决策被推翻或对应功能删除时，不删除文件**，而是把状态改为
`superseded` 并写明日期与原因；新决策用下一个编号新建。

## 状态

```markdown
**Status**: proposed
**Status**: accepted
**Status**: superseded（YYYY-MM-DD，原因）
```

## 模板

```markdown
# 标题

一句话结论。

**Status**: accepted

**Context**：为什么要做这个决策。

**Considered Options**：

- 选项 A：收益 / 代价。
- 选项 B：收益 / 代价。

**Consequences**：

- 这个决策带来的约束、代价与后续触发条件。
```

## 命名

`NNNN-kebab-case-title.md`，编号四位、递增，不复用。
