# 通用前端规则索引

本目录基于团队《前端研发统一执行 Skill》V1.3，按本仓库的任务场景组织。接到前端任务时读取本索引及项目规则索引 `../project-rules/README.md`。编辑前读取命中的规则正文，范围增加时补读。执行检查、Git 或工具配置操作前，读取对应规则和项目适配。

## 源码结构与界面

| 规则 | 触发条件 |
| --- | --- |
| 代码结构与路径（`frontend-files.md`） | 组织目录、移动文件、更新路径或拆分源码 |
| 命名规范（`frontend-naming.md`） | 命名文件、目录或代码标识符 |
| TypeScript（`frontend-typescript.md`） | 类型定义、外部值校验或有限状态 |
| 组件选型与使用（`frontend-component-usage.md`） | 选择交互方式、复用现有封装或接入受控组件 |
| 界面文案（`frontend-ui-text.md`） | 新建或评审界面，调整标题、字段说明、操作提示或反馈文案 |
| 组件实现（`frontend-components.md`） | 新建、改造或评审组件的 Props、渲染职责或复用边界 |
| React（`frontend-react.md`） | React Hook、Effect 或列表渲染 |
| Vue（`frontend-vue.md`） | 引入或修改 Vue 代码 |

## 接口与异步状态

| 规则 | 触发条件 |
| --- | --- |
| API 契约与服务层错误（`frontend-api-errors.md`） | 请求配置、接口契约、响应校验或重试 |
| 异步界面状态（`frontend-async-states.md`） | 调整列表加载、空态、失败或提交反馈 |

## 安全与可观测性

| 规则 | 触发条件 |
| --- | --- |
| 安全与隐私（`frontend-security-privacy.md`） | 密钥、公开配置、个人信息或日志脱敏 |
| 日志（`frontend-logging.md`） | 日志入口、事件结构、级别或频率 |

## 质量与协作

| 规则 | 触发条件 |
| --- | --- |
| 静态检查（`frontend-static-checks.md`） | 排版、import、lint、格式化或其他静态检查 |
| 注释与弃用（`frontend-comments-deprecations.md`） | 注释、TODO、废弃 API 或旧代码清理 |
| Git 工作流（`frontend-git-workflow.md`） | 分支、提交、评审、合并、推送、历史或标签 |
| Lint 配置（`frontend-lint-setup.md`） | 任务包含配置或补齐 lint |

项目验证及发布分别见 `../project-rules/validation.md` 和 `../project-rules/release.md`。更新通用规则时同步复核项目适配。
