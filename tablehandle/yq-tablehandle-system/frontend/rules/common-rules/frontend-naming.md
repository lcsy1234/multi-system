# 前端规则：命名规范

适用于为文件、目录或代码标识符命名。目录组织和路径更新见 `frontend-files.md`。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

### 文件与目录

- 沿用仓库的命名约定。同类文件使用统一格式，目录名应体现业务或职责。
- 无项目约定时，新目录和普通模块文件使用 `kebab-case`，组件文件使用组件名 `PascalCase`，Hook 与 Composable 文件以 `use` 开头。
- 测试文件沿用 `.test` 或仓库统一的 `.spec`。样式和类型文件名包含模块名。

### 代码标识符

- 类型、类、枚举、组件和 Props 类型使用 `PascalCase`。
- 变量、函数、参数和属性使用 `camelCase`。
- 函数名使用动词加操作对象，布尔名以 `is`、`has`、`can` 或 `should` 开头。
- React 事件处理函数以 `handle` 开头，回调属性以 `on` 开头，Hook 与 Composable 以 `use` 开头。
- API 输入、输出、页面模型和表单类型分别使用 `Request`、`ResponseDto`、`ViewModel`、`FormValues` 后缀。

## 禁止

- 使用 `misc`、`new`、`temp` 等无业务含义的目录名。
- 使用 `I`/`T` 类型前缀、`Enum` 后缀，或以 `do`、`process`、`manager`、`util` 等泛称作为完整名称。
- 导出业务数据不得使用 `data`、`info`、`temp`、`obj` 等无业务含义的名称。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ 目录和文件名表达业务与角色，例如订单列表目录下的组件、测试和样式。

```text
order-list/
├── OrderList.tsx
├── order-list.test.ts
└── order-list.module.css
```

✅ 类型名描述领域对象，函数和布尔变量说明行为或状态。

```typescript
type OrderRequest = { orderId: string }
type OrderResponseDto = { id: string; status: 'draft' | 'paid' }
type OrderViewModel = { id: string; isPaid: boolean }

function submitOrder(request: OrderRequest) { /* ... */ }
function handleSubmit() { /* ... */ }
const props = { onSubmit: handleSubmit }
```

❌ 避免前缀、泛称和无业务含义的导出名称。

```typescript
interface IOrder { id: string }
enum OrderEnum { Draft }
const data = {}
function process() {}
```
