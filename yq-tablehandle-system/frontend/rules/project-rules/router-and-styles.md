# 页面、路由与样式

适用范围：页面入口、宿主菜单、按钮权限、导航和样式隔离。

新增页面或调整界面文字时，按 `../common-rules/frontend-ui-text.md` 核对默认可见的说明和提示。

## 必须

### 页面注册

新增查询或分页列表时，按[组件选型](component-usage.md)复用项目的查询、分页和权限封装。

1. 页面入口放在 `src/pages/` 下并默认导出，沿用项目已有的目录和命名方式。
2. 在 `src/manifest.ts` 登记页面。`component` 与页面文件相对于 `src/pages/` 的路径去掉 `.tsx` 后一致，构建预设自动暴露对应模块。每条路由使用 `src/config.ts` 的 `TYPE_LAYOUT` 声明 `layout`，自定义布局对应 `src/pages/layout.<key>.tsx`。
3. 配置 `componentMobile` 时必须设置 `layoutMobile`；移动端布局缺省时沿用 `layout`。需要宿主提前校验 URL 参数时使用 `urlRules`。
4. 核对宿主菜单资源名 `plugin://{插件名}/{component}` 和非空链接。隐藏的编辑或详情页使用 `visit=0`。菜单与按钮权限由宿主维护，页面使用 SDK 的 `PermissionAction` 及已登记的权限编码。

### 导航

- 插件内跳转优先复用已有导航封装，或使用 SDK 的 `go` 由宿主菜单解析 URL。解析失败时留在当前页并给出适当反馈。
- 跨插件使用 SDK 的 `go('{插件名}/{component}')`，分层 component 使用带插件名的完整标识。宿主原生路由用 `getRouter().push(path)`。当前页面只更新查询参数时，用 `history.replace` 并保留 pathname。

### 样式

- 组件和页面专属样式使用就近的 `*.module.less`。全局样式限定在插件根类 `.pangu-plugin-{插件名}` 内。Ant Design 样式直接复用宿主加载的样式。
- 全局样式及字体必须由 `src/manifest.ts` 引入 `src/assets/style/global.less` 加载，因为宿主加载插件时从 manifest 进入。

## 完成标准

- [ ] 新页面在 manifest 登记，component 与文件名一致
- [ ] 新增可查询或分页列表已核对请求、权限按钮和局部样式
- [ ] 菜单资源文件名与非空链接已登记，隐藏页 visit=0
- [ ] 布局/移动端布局声明完整（含 componentMobile 时 layoutMobile 已配）
- [ ] 全局样式经 manifest 引入，专属样式使用 module.less 且作用域受根类限制
