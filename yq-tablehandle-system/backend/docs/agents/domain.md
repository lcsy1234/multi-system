# 领域文档

探索代码库时，工程 skill 应当如何读取本仓库的领域文档。

## 动手前先读

- 仓库根 `GLOSSARY.md`；若存在 `GLOSSARY-MAP.md`，则按它找到各上下文的 `GLOSSARY.md`，读与本次主题相关的那几份
- `docs/adr/`：读与本次改动区域相关的 ADR

文件不存在就**静默跳过**：不要提示缺失，也不要建议先建。`/domain-modeling`（经 `/grill-with-docs`、`/improve-codebase-architecture` 触发）会在术语或决策真正定下来时按需创建。

## 布局

本仓库是**单上下文**：

```
/
├── GLOSSARY.md
└── docs/adr/
    ├── 0001-xxx.md
    └── 0002-xxx.md
```

## 用术语表里的词

输出里提到领域概念时（issue 标题、重构方案、假设、测试名），使用 `GLOSSARY.md` 定义的词，不要漂移到它明确列为 _Avoid_ 的同义词。

概念不在表里说明两种可能：你在发明项目不用的语言（回头看一眼），或确有缺口（记下来交给 `/domain-modeling`）。

## 与 ADR 冲突要显式提出

输出与既有 ADR 矛盾时明确说出来，不要悄悄覆盖：

> _与 ADR-0007 冲突，但值得重开，因为……_
