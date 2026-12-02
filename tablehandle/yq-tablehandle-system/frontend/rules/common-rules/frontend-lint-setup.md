# 前端规则：Lint 配置

## 用途与触发条件

在前端仓库新增、补齐或修复 lint 配置时使用。仅在以下情况触发：仓库没有 ESLint 配置、没有可运行的 `lint` 命令，或现有配置没有扫描本次涉及的 `.js`、`.jsx`、`.ts`、`.tsx`、`.vue` 文件。仓库现有配置已经覆盖目标文件且命令可用时，沿用现状，不重建配置。

日常代码风格及检查结果的要求见 `frontend-static-checks.md`。项目规则已登记的例外优先。

## 配置流程

1. **读取仓库现状。** 检查 `package.json`、锁文件、Node.js 版本、框架及主版本、TypeScript 配置、ESLint/Prettier 配置、lint scripts 和 CI。确认仓库使用的包管理器及 ESLint 主版本后再改配置。
2. **兼容现有版本。** 沿用当前 ESLint 主版本和配置体系。现代版本可用 flat config 时，优先在根目录使用 `eslint.config.js` 或 `eslint.config.mjs`；不得为迁移配置格式而强行升级 ESLint、框架或全套依赖。安装的插件版本须与 ESLint、TypeScript、React/Vue 主版本及 Node.js 版本兼容。
3. **只安装当前技术栈需要的依赖。** JavaScript 使用 ESLint 官方推荐规则；TypeScript 加入 `typescript-eslint` 推荐配置；React 加入 `eslint-plugin-react-hooks` 推荐配置；Vue 加入与 Vue 主版本匹配的 `eslint-plugin-vue` 推荐配置。不得安装仓库不使用的框架插件。
4. **配置最小规则集。** JavaScript 启用推荐规则，并将 `no-debugger`、`no-unreachable`、`no-constant-condition`、`no-unused-vars` 设为错误。TypeScript 将 `@typescript-eslint/no-unused-vars` 设为错误，关闭重复的核心 `no-unused-vars`。React 至少检查 Hook 调用位置和依赖数组。Vue 推荐配置须覆盖 `.vue` 单文件组件。
5. **配置文件范围与排除项。** lint script 覆盖仓库实际源码扩展名，包括所用的 `.js`、`.jsx`、`.ts`、`.tsx`、`.vue`。只排除 `node_modules`、构建产物、coverage 和生成代码；不得忽略整个业务源码目录。现有 Prettier 负责排版时，使用兼容配置避免 ESLint 重复执行冲突的格式规则。
6. **接入脚本和 CI。** 按仓库包管理器添加 `lint` script，并把 lint 接入现有 CI。仅当仓库已有安全的自动修复流程时添加 `lint:fix`；不得默认在 CI 中自动改写文件。
7. **运行并处理基线。** 用新配置扫描本次修改文件及每种目标扩展名的代表文件，再按仓库成本运行全量 lint。配置错误和本次改动造成的告警必须修复。发现旧代码存量问题时，记录数量、规则名和文件范围；不批量改写无关文件，不通过关闭整套规则或忽略业务目录掩盖基线。

## 完成标准

- `lint` script 使用仓库锁定依赖可重复运行，退出码为 **0**，或明确报告旧代码的基线问题及其范围。
- 改动文件的 lint 结果符合 `frontend-static-checks.md` 和项目规则。
- 配置声明的源文件扩展名实际被扫描；React 项目 Hook 规则有效，Vue 项目 `.vue` 文件规则有效。
- 交付说明列出配置文件、依赖变化、script、扫描范围、CI 变化、执行命令和结果，以及遗留基线问题。

## 官方配置依据

- ESLint Getting Started（`https://eslint.org/docs/latest/use/getting-started`）
- typescript-eslint Getting Started（`https://typescript-eslint.io/getting-started/`）
- React Hooks ESLint Plugin（`https://react.dev/reference/eslint-plugin-react-hooks`）
- eslint-plugin-vue User Guide（`https://eslint.vuejs.org/user-guide/`）
