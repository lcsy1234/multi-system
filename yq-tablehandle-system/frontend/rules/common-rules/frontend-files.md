# 前端规则：代码结构与路径

适用于组织目录和模块、移动文件、更新路径及拆分源码。文件和目录命名见 `frontend-naming.md`。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- import、路由和构建配置中的路径大小写必须与实际文件名一致。移动文件或调整大小写时，同步更新所有引用。
- 单个函数至多 **80 行非空代码**、控制流嵌套至多 **4 层**、生产源码文件至多 **800 行非空代码**。超限必须拆分，确需保留时在 PR 中记录文件、当前数值、原因和负责人。

## 禁止

- 创建空目录，或仅为一个临时文件创建多层目录。

## 参考示例

_以下示例仅用于解释上述规则，不新增标准要求。_

目录职责与依赖方向见[插件架构](../project-rules/architecture.md)。

✅ 业务模块集中放置相关实现、测试、样式与类型。

```text
src/features/order-list/
├── OrderList.tsx
├── use-order-list.ts
├── order-list.test.ts
├── order-list.module.css
└── order-list.types.ts
```

❌ 为一个临时文件创建多层目录。

```text
src/misc/temp/NewFile.tsx
```
