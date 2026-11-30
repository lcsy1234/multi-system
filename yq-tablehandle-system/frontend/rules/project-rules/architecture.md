# 插件架构与依赖边界

适用范围：共享依赖、文件归属、代码分层、共享状态和跨插件通信。

## 必须

### 宿主共享

- React、Ant Design、Router、hox、moment、ProTable 等共享依赖必须与宿主的 Module Federation 合同一致；当前版本以 `package.json` 和构建时的 `@pangu/plugin-shared-contract` 为准。
- 通过 `@pangu/plugin-webpack-preset` 维护构建配置，升级使用包版本；保持 TypeScript 严格模式。React 与 Router 的自动导入范围以 `webpack.auto-import.js` 为准。
- 引入图表库等大体积依赖前，先与平台维护者确认。

### 代码分层

- 页面组装放 `src/pages/`，可复用业务 UI 放 `src/component/{业务}/`，跨业务组件放 `src/component/common/`，业务 Hook 放 `src/hooks/`。
- `src/config.ts` 保存插件级配置，`src/constants/` 和 `src/types/` 按业务保存常量与类型。外部访问放 `src/services/`，服务禁止反向依赖页面、组件或 model。纯计算与转换放 `src/utils/`。具体目录及依赖方向沿用项目已有结构。

### 状态与通信

- 页内状态用 React，插件内跨页共享状态用 hox。hox 的 `createModel` 运行在独立 renderer 中，路由 Hook 必须在页面或布局树中调用，再把路由信息传给普通 Hook 或 model 的方法。
- 与宿主或其他插件交换数据统一使用 SDK 的 `getBus().on/emit`，事件名采用 `{插件名}:{动作}`。

## 禁止

- 复制预设源码或宿主的通用实现到插件。

## 优先

- 列表等界面组件的选型见 `component-usage.md`。
- 通用组件、Hook 和工具优先复用 `@pangu/plugin-sdk`；插件私有实现按业务归属。

## 完成标准

- [ ] 新增/调整的共享依赖与宿主 MF 合同版本一致（以 package.json / shared-contract 为准）
- [ ] 未复制预设源码或宿主通用实现
- [ ] 新代码落在对应职责目录，服务未反向依赖页面/组件/model
- [ ] 跨插件通信使用 getBus 且事件名含插件名前缀
