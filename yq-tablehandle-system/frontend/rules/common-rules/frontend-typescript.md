# 前端规则：TypeScript 与类型安全

修改 TypeScript 类型、读取外部数据或处理固定状态时，按本页规则检查。HTTP 响应的校验见 `frontend-api-errors.md`。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- 导出函数时写明参数和返回值的类型，让调用方从签名看出该传什么、会拿到什么。
- 按数据约定标注字段是否可省略。允许省略的备注写作 `remark?: string`。每次都返回、没有值时返回 null 的备注写作 `remark: string | null`。
- URL、浏览器存储、消息事件和第三方回调提供的值先按 `unknown` 处理。用 `typeof` 等类型守卫确认字段类型，或用 schema 校验完整结构，再用于业务逻辑。
- 固定状态用联合类型列出允许的值。用 `switch` 处理固定状态时覆盖每个值，并用 `never` 检查是否遗漏。

## 禁止

- 用类型断言掩盖类型或数据契约错误。类型断言只改变编译器的判断，运行时仍使用原始值。

## 优先

- 新增对象、联合类型、元组和 `Pick` 等类型时，沿用仓库同类定义的 `interface` 或 `type` 写法。

## 参考示例

### 导出函数

```typescript
export function formatOrderCode(code: string): string {
  return code.trim();
}
```

### 检查外部值

下面的函数检查订单编号是否为非空字符串。通过 `typeof` 检查后，TypeScript 就知道可以调用字符串的方法。

```typescript
function readOrderCode(value: unknown): string | undefined {
  if (typeof value === 'string' && value.trim() !== '') {
    return value;
  }
  return undefined;
}
```

### 处理固定状态

如果以后新增 `'cancelled'` 却漏写对应的 `case`，`never` 赋值会使类型检查报错。

```typescript
type OrderStatus = 'draft' | 'paid';

function canEdit(status: OrderStatus): boolean {
  switch (status) {
    case 'draft':
      return true;
    case 'paid':
      return false;
    default: {
      const unhandledStatus: never = status;
      throw new Error(`未处理的订单状态：${unhandledStatus}`);
    }
  }
}
```
