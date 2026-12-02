# Go + Excelize 动态列迁移记录

状态：动态列迁移与 E2E 已实现；验证范围和版式观察见下文。未提交或部署。

## 已落地代码与验证

- `backend/app/tablehandle/internal/logic/report/column_plan.go`：逐记录/逐批次动态列规划，重复项目拒绝、缺项计数、未配置项目跳过、保留右侧固定列、容量限制。
- `column_workbook.go`：用 Excelize 校验可写范围、拒绝覆盖合并格/公式/固定文字，复制新增列样式与宽度，以文本写入来源值。
- `go test ./app/tablehandle/internal/logic/report -run 'TestColumn' -count=1` 已通过。文件往返测试将生成 XLSX 再打开，验证前导零、公式样文本、保留列、表尾公式、表头合并和新增列样式/宽度。
- 已注册 `POST /api/column-reports`，复用上传接口的模板 ID，接受动态列规则，由 Go 计算并通过 Excelize 返回工作簿。直接字段绑定的本机数据库来源提交 query/take/expectedCount，由后端分页查询；含计算字段或未绑定槽位的标准模板及浏览器文件来源仍提交已读取的记录，由 Go 计算布局。
- `go test ./app/tablehandle/internal/controller/tablehandle ./app/tablehandle/internal/logic/report` 已通过。
- 已连接在线页面，覆盖显式框选动态列和标准动态列模板。纵向明细、按锚点重复及非在线模式保留原实现；在线编辑后导出仍由 ExcelJS 完成。
- `make check`、`make test` 已通过。真实模板八条记录、非标准批次动态列、123 条跨页导出三条 E2E 已通过，测试命令见下节。

## 验收证据与观察

在 frontend 目录执行：`INSPECTION_SAMPLE_DIR=/Users/yqsl/Downloads E2E_ARTIFACT_DIR=/tmp/tablehandle-excelize-e2e node --test --test-concurrency=1 tests/excelize-real-template.mjs tests/online-column-layout.mjs tests/online-record-prefix.mjs`。

真实模板用例直接调用本机 SQLite API，八条记录的生成请求只携带筛选条件，不携带记录；首次 XLSX 与在线导出均逐格断言。为了明确追踪记录，本用例把各数据行都绑定任务编码，是布局验证，不是业务字段配置示范。非标准批次及跨页用例使用合成查询数据、真实 Go 生成接口。

真实模板预留 B:G 六列，右侧 J5 有签字文字。按照用户后续要求，现改为在 G 后插入新列：八条记录连续占 B:I，原签字格 J5 整体右移到 L5。右端与动态区齐平的合并表头同步扩展，新增列复制列宽和边框；Excelize 同步调整受支持的公式、合并区及打印范围。打印验证使用原件的内存副本设置 A1:J9 和横向打印，扩列后为 A1:L9，首次生成与在线导出均断言一致。原件文件未修改。

产物在 `/tmp/tablehandle-excelize-e2e/excelize-eight-records.xlsx` 与同目录 PNG；临时目录文件不提交。多页查询校验总数和页长，不提供数据库事务快照。UI 的部分绑定汇总和缺项提示仍先由前端计算。

## 用户验收目标

把部分表格能力迁到 Go + Excelize，并通过 E2E 观察动态列表单是否合理。附件要求动态布局引擎与 Excel 文件操作分开，前端保留 React/Univer 的配置、预览与编辑；先以真实模板验证兼容性，再逐步迁移。

## 已核对事实

- 当前生成编排在 `frontend/src/component/inspection/TemplateWorkbench.tsx`。`columnLayout.ts` 支持 record/batch 两种显式动态列，`inspectionMatrix.ts` 支持标准标记模板；`dynamicReport.ts` 还有按锚点横向重复的模式。
- 当前首次生成由 `templateSheet.ts` 修改 OOXML，在线导出则由 `workbook-engine/export.mjs` 使用 ExcelJS 重建，两条路径应分别验收。
- GoFrame 已注册 `/api/uploads` 并使用 Excelize 验证模板；`/api/inspections/query` 查询 SQLite，现有查询逻辑在 controller 闭包中。需要核对并提取可复用取数边界，不能仅把前端算好的格子提交给后端就声称迁移了动态布局。
- Vite 代理 `/api` 到 `127.0.0.1:8191`。现有浏览器测试使用 Chrome + Playwright，`online-column-layout.mjs` 已覆盖批次乱序、缺项、保留列、重复项目和逐记录模式，但 mock 了数据查询，不能作为真实后端链路的唯一证据。
- 本机真实原件：`/Users/yqsl/Downloads/杀菌机无菌巡检记录（动态列） .xlsx`。只读使用，不修改原文件。

## 检查结果与交付边界

- 签字栏后续修复：编辑器打开可编辑报表时，将完整匹配“记录人／复核／日期／年月日”的空白签字串拆成独立标签与填写格，避免在相邻格输入后截断全部后续标签。仅在目标格为空、无合并冲突时转换；模板只读预览保持原件。旧快照重开也执行检查。E2E 通过键盘在记录人填写格输入姓名并按 Enter，验证复核、日期仍存在，保存、重开及导出保留姓名和标签。

- 修复签字文字在最右列被在线画布裁切的问题：原件的“记录人、复核、日期”是同一单元格长文本。导入时根据字体和文字宽度扩展可滚动列数，不修改来源文本及打印范围；E2E 验证完整签字文本、保存快照的右侧空间与重开导出。

- 后端 `make check`、`make test`、相关包测试通过；前端 `npm run typecheck` 通过，`git diff --check` 无问题。
- 扩大回归运行 `INSPECTION_SAMPLE_DIR=/Users/yqsl/Downloads node --test --test-concurrency=1 tests/*.mjs`：14 条中 13 条通过、1 条失败。失败是缺少 `杀菌机无菌巡检记录（变量模板） .xlsx` 原件的 ENOENT，不宣称全量回归通过。
- `npm run lint` 因本机缺少 eslint 可执行文件未能执行；未安装额外依赖绕过项目环境。
- 新增日期序列转换测试，核对 Go 与前端对同一序列值的显示一致；任务编码保持文本。来源值以文本写入，不宣称所有数值均为 Excel 数值单元格。
- 后端校验可写区、批次唯一性与容量并执行布局和文件写入；前端仍负责配置、即时预览、绑定表达式计算及在线编辑。二维动态列是本次迁移范围，纵向明细及任意矩形复制没有在本次重写。
- 动态区末尾插列、签字区整体右移；在线保存与重开保留导入时的打印设置，导出恢复打印范围和方向。测试验证工作簿打印元数据，不代表已验证实体打印机输出。长文本仍沿用模板字号和列宽，不自动放大所有行高。
