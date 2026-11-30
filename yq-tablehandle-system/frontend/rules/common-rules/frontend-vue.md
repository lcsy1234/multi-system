# 前端规则：Vue 框架规范

**适用范围：** Vue props、响应式派生和列表渲染。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- 子组件将 props 作为只读输入；需要更新时通过项目约定的 emit 或 `v-model` 事件请求父组件更新。
- 同步派生值使用纯 `computed`；`watch`/`watchEffect` 只处理副作用，不保存可直接推导的重复状态。

## 禁止

- `v-for` 列表不得缺少稳定且同级唯一的 key，或使用数组下标/重新生成的值；过滤列表先用 `computed` 生成，不在同一元素上同时使用 `v-if` 和 `v-for`。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ 派生列表用 computed，子组件通过 emit 通知父组件，列表使用稳定 key。

```vue
const props = defineProps<{ orders: Order[] }>()
const emit = defineEmits<{ open: [orderId: string] }>()
const visibleOrders = computed(() =>
  props.orders.filter((order) => !order.isArchived),
)

// template
<li v-for="order in visibleOrders" :key="order.id">
  <button @click="emit('open', order.id)">{{ order.title }}</button>
</li>
```

❌ 不要修改 props、使用下标 key，或在同一元素同时使用 v-if 与 v-for。

```vue
props.orders.reverse()

<li v-for="(order, index) in orders" v-if="order.visible" :key="index">
  {{ order.title }}
</li>
```
