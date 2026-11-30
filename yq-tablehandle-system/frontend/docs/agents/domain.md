# 领域文档

说明工程技能在探索本仓库时如何读取领域文档。

## 开始探索前阅读

查阅平台概念时使用[盘古平台术语](../../rules/project-rules/platform-terms.md)。

- 根目录的 `GLOSSARY.md`；如果根目录存在 `GLOSSARY-MAP.md`，则按其中的指引读取与当前主题相关的各上下文 `GLOSSARY.md`
- `docs/adr/` 中与当前工作相关的架构决策记录。多上下文仓库还需检查 `src/<context>/docs/adr/` 中该上下文的决策记录

如果这些文件不存在，静默继续；不要把它们的缺失当成问题，也不要提前建议创建。`/domain-modeling`（也可由 `/grill-with-docs` 和 `/improve-codebase-architecture` 调用）会在术语或决策确实确定时再创建这些文档。

## 目录结构

单上下文仓库（适用于大多数仓库）：

```
/
├── GLOSSARY.md
├── docs/adr/
│   ├── 0001-event-sourced-orders.md
│   └── 0002-postgres-for-write-model.md
└── src/
```

多上下文仓库（根目录存在 `GLOSSARY-MAP.md`）：

```
/
├── GLOSSARY-MAP.md
├── docs/adr/                          ← 全局架构决策
└── src/
    ├── ordering/
    │   ├── GLOSSARY.md
    │   └── docs/adr/                  ← 上下文专属决策
    └── billing/
        ├── GLOSSARY.md
        └── docs/adr/
```

## 遵循领域词汇

在任务标题、重构提案、假设或测试名称中提到领域概念时，使用 `GLOSSARY.md` 中定义的术语。不要改用词汇表明确避免的同义词。

如果词汇表中没有所需概念，应先判断这是项目未使用的术语，还是领域文档确有缺口；有实际缺口时记录下来，交由 `/domain-modeling` 处理。

## 业务术语条目格式

术语确认后，按以下格式登记到项目词汇表。

```markdown
## 业务领域

**业务术语**

定义及适用范围。

_Avoid_：容易混淆的说法（如有）。
```

## 标明与 ADR 的冲突

如果输出与现有 ADR 冲突，应明确指出，不要默默覆盖。例如：

> _这与 ADR-0007（订单采用事件溯源）冲突，但有理由重新评估……_
