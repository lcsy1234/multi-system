# 工厂表单电子化任务索引

[验收 Spec](spec.md) · 01 和 02 无前置，可先做；03 完成后可演示第一次真实填报。

| 任务 | 必须先完成 | 对应验收 |
|---|---|---|
| [01 Excel 原件变成在线模板](issues/01-excel-template.md) | 无 | A1、A2 |
| [02 从巡检数据找到一条记录](issues/02-inspection-source.md) | 无 | A4、A6 |
| [03 一个格子走通配表和填报](issues/03-bind-and-generate.md) | 01、02 | A3、A6 |
| [04 在线修正模板结构](issues/04-correct-layout.md) | 01 | A2 |
| [05 改版不串格，旧报表不变](issues/05-version-isolation.md) | 03、04 | A2、A8 |
| [06 自定义筛选项](issues/06-custom-filters.md) | 03 | A4 |
| [07 公式计算与预览](issues/07-formula-preview.md) | 03 | A3 |
| [08 缺项提醒与人工补填](issues/08-manual-fill.md) | 03 | A6、A7、A8 |
| [09 从同一份报表导出 Excel 和 PDF](issues/09-dual-export.md) | 03 | A9 |
| [10 Word 和旧版 Excel 原件进入同一编辑器](issues/10-office-import.md) | 01 | A1 |
| [11 PDF 原件进入同一编辑器](issues/11-pdf-import.md) | 01 | A1 |
| [12 AI 后台推荐不阻塞手动配表](issues/12-async-ai.md) | 03、07 | A5 |

组合验收：用《计量器具查核表》制造一个缺项，手填后保存重开，再下载 Excel、打印 PDF。两种输出必须与保存结果一致，且不含网页缺项提示。
