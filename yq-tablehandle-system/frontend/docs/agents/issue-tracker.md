# Issue tracker：本地 Markdown

本仓库的任务与规格以 Markdown 文件保存在 `docs/tasks/` 中。

## 文件约定

- 每个功能使用一个目录：`docs/tasks/<feature-slug>/`
- 规格文件为 `docs/tasks/<feature-slug>/spec.md`
- 每个实现任务单独保存为 `docs/tasks/<feature-slug>/issues/<NN>-<slug>.md`，从 `01` 开始编号，不要把多个任务合并到一个文件
- 每个任务文件顶部附近用 `Status:` 记录分诊状态；状态值见 `triage-labels.md`
- 评论和讨论历史追加到文件末尾的 `## Comments` 标题下

## 技能要求“发布到 issue tracker”时

在 `docs/tasks/<feature-slug>/` 下新建文件；目录不存在时一并创建。

## 技能要求“读取相关任务”时

读取用户提供路径对应的文件。用户通常会直接给出文件路径或任务编号。

## Wayfinder 文件操作约定

供 `/wayfinder` 使用。每张任务地图（map）对应一个 effort 目录，其中每个子任务各用一个文件记录。

- **任务地图**：`docs/tasks/<effort>/map.md`，正文包含 `Notes`、`Decisions-so-far`、`Fog` 部分
- **子任务**：`docs/tasks/<effort>/issues/NN-<slug>.md`，从 `01` 开始编号，正文写待回答的问题。`Type:` 记录任务类型（`research` / `prototype` / `grilling` / `task`）；`Status:` 初始为 `open`，之后改为 `claimed` 或 `resolved`
- **阻塞关系**：在文件顶部附近用 `Blocked by: NN, NN` 列出依赖任务；依赖文件全部标记为 `resolved` 后，该任务才解除阻塞
- **可执行任务**：扫描 `docs/tasks/<effort>/issues/`，选择状态为 open、未阻塞且未认领的任务；按编号从小到大优先
- **认领任务**：开始工作前，将 `Status:` 更新为 `claimed` 并保存
- **完成任务**：在 `## Answer` 下追加答案，将 `Status:` 更新为 `resolved`，然后把答案摘要和链接追加到 `map.md` 的 `Decisions-so-far` 部分
