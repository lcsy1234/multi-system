# 前端规则：组件实现

适用于新建、改造和评审组件的 Props、渲染职责及复用边界。选用和接入现有组件见 `frontend-component-usage.md`。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- TypeScript 组件声明 Props 类型；必填属性不得标为可选，可选属性必须有默认值或在读取处处理 `undefined`。
- 展示组件只依赖 Props 和只读派生值；页面/容器通过项目数据层取数。共享组件必须有 **2 个独立业务调用点**或登记在设计系统中。

## 禁止

- 在 render/template 中请求、写存储、改全局状态或注册监听；展示组件不得导入 API client 或全局 store。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ 展示组件只根据 Props 渲染，并通过回调请求外部动作。

```typescript
type OrderSummaryProps = {
  order: OrderViewModel
  onOpen: (orderId: string) => void
}

function OrderSummary({ order, onOpen }: OrderSummaryProps) {
  return <button onClick={() => onOpen(order.id)}>{order.title}</button>
}
```

❌ 不要在展示组件中直接请求接口并管理业务数据。

```typescript
function OrderSummary() {
  const [order, setOrder] = useState(null)
  useEffect(() => {
    fetch('/api/orders/1').then((response) => response.json()).then(setOrder)
  }, [])
  return <div>{order?.title}</div>
}
```
