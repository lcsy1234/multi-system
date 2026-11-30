# pangu-plugin-template

页面入口与布局见[插件清单](src/manifest.ts)。

报表功能按职责组织：`src/pages/` 组装页面，`src/component/inspection/` 和 `src/component/report/` 存放业务组件及同名 `*.module.less`。交互控件优先使用项目已有的 Ant Design；Excel 原件预览保留专用网格，以还原合并单元格、行高、列宽和单元格样式。

可复用的公式、签名栏、工作簿转换及下载逻辑在 `src/utils/`；与 React 状态相关的逻辑在 `src/hooks/`。数据读写与流式响应在 `src/services/`，导入线程在 `src/workers/`，跨模块报表类型在 `src/types/`。

<!-- pangu-ai-workflow:readme:start -->
## AI 开发入口

- 从 [AGENTS.md](AGENTS.md) 进入[技能手册](docs/agents/skill-playbook.md)。
- 查阅[项目规则](rules/project-rules/README.md)与[通用规则](rules/common-rules/README.md)。
- 查阅[盘古平台术语](rules/project-rules/platform-terms.md)与[业务术语记录约定](docs/agents/domain.md)。
- 运行 `yarn ai:setup` 初始化 AI 开发流程。
- 升级工作流依赖后运行 `yarn ai:update`，加 `--dry-run` 可预览。
- 文档改动运行 `yarn check:docs`。
- 运行 `yarn hooks:install` 启用本地提交检查。
<!-- pangu-ai-workflow:readme:end -->
