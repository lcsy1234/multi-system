# 前端规则：API 契约与服务层错误

适用于 HTTP 请求配置、接口契约、响应校验和服务层错误处理。页面状态见 `frontend-async-states.md`。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- HTTP 请求通过仓库共享 API client 发起，集中管理 `baseURL`、超时、鉴权和错误处理。
- 请求方式、路径、参数及响应结构必须与接口契约一致。DTO 与页面数据结构不一致时分开定义。
- API 响应必须校验关键字段及类型。数据异常时走统一错误处理。
- 请求参数、响应转换和错误处理统一封装在 API/service 层。

## 禁止

- 在组件中创建请求实例、硬编码或拼接请求 URL、复制请求逻辑、直连数据库、猜测接口字段或默认值，或将未经校验的响应直接断言为业务类型。
- 用空 `catch` 等方式静默丢弃请求或解析失败，或对写请求无限、无条件重试。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ 响应按未知值读取，在 API 层校验后交给调用方。

```typescript
export async function fetchOrders(): Promise<Order[]> {
  const { data } = await apiClient.get<unknown>('/orders')
  return OrderListSchema.parse(data)
}
```

❌ 不要在组件内拼接基础地址、重复创建请求逻辑或信任未校验响应。

```typescript
function OrderList() {
  return fetch('https://api.example.com/orders')
    .then((response) => response.json() as Promise<Order[]>)
}
```
