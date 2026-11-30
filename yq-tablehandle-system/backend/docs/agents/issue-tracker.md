# Issue 与 Spec：本地 Markdown

本仓库的 issue 与 spec 以 Markdown 文件形式存放在 `docs/issues/`，随代码一起提交到 git，用提交历史回溯每个特性的决策与进度。

## 约定

- 一个特性一个目录：`docs/issues/<feature-slug>/`
- spec 为 `docs/issues/<feature-slug>/spec.md`
- 实现类 issue 一个文件一张，放在 `docs/issues/<feature-slug>/issues/<NN>-<slug>.md`，从 `01` 起编号，禁止合并成一张总票
- 每张 issue 顶部用 `Status:` 行记录 triage 状态（角色串见 `triage-labels.md`）
- 评论与讨论追加到文件末尾的 `## Comments` 标题下

## skill 说「发布到 issue tracker」时

在 `docs/issues/<feature-slug>/` 下新建文件（目录不存在就创建）。

## skill 说「取相关 ticket」时

读取对应路径的文件。用户通常会直接给出路径或 issue 编号。

## Wayfinding 操作（供 `/wayfinder` 使用）

**map** 是一个文件，每张 ticket 是一个 child 文件。

- **Map**：`docs/issues/<effort>/map.md`（Notes / 已定决策 / 迷雾）
- **Child ticket**：`docs/issues/<effort>/issues/NN-<slug>.md`，从 `01` 起，正文写问题；`Type:` 行记录类型（`research`/`prototype`/`grilling`/`task`），`Status:` 行记录 `claimed`/`resolved`
- **阻塞**：顶部 `Blocked by: NN, NN`；所列文件全部 `resolved` 才算解锁
- **Frontier**：扫 `docs/issues/<effort>/issues/`，取「未关闭、未阻塞、未认领」里编号最小的
- **认领**：先写 `Status: claimed` 再动工
- **解决**：在 `## Answer` 下写答案，置 `Status: resolved`，再把要点与链接追加到 `map.md` 的「已定决策」
