# 前端规则：React 框架规范

**适用范围：** React Hooks、Effect 和列表 key。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- Hook 只能在函数组件或自定义 Hook 的顶层调用；不得在条件语句、循环或提前 `return` 之后调用。
- `useEffect` 仅用于与外部系统同步（如订阅事件、监听浏览器状态、管理定时器等）；依赖数组必须包含 Effect 中使用的所有响应式值，并在必要时清理订阅、定时器和事件监听。
- 可根据现有 props 或 state 计算得到的数据，应直接在渲染过程中计算，避免使用 `useEffect` 和额外的 state 维护。
- 由用户交互（如点击、表单提交）直接触发的操作，应在对应的事件处理函数中执行，避免通过 useEffect 间接触发。

## 禁止

- 列表渲染必须使用稳定且唯一的 `key`，禁止使用数组下标或随机数。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ Hook 在顶层调用；Effect 订阅外部系统并清理，派生列表在渲染时计算。

```typescript
function OrderPage({ customerId }: { customerId: string }) {
  const [orders, setOrders] = useState<Order[]>([])
  useEffect(() => {
    return subscribeOrders(customerId, setOrders)
  }, [customerId])

  const visibleOrders = orders.filter((order) => !order.isArchived)
  return visibleOrders.map((order) => <OrderRow key={order.id} order={order} />)
}
```

❌ 不要条件调用 Hook，也不要用数组下标作为列表 key。

```typescript
if (orders.length > 0) {
  useEffect(() => loadOrders(), [])
}
return orders.map((order, index) => <OrderRow key={index} order={order} />)
```
