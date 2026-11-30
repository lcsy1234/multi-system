# 前端规则：日志规范

适用于生产日志入口、结构、级别和频率。敏感字段与日志脱敏见 `frontend-security-privacy.md`。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- 通过项目统一封装的Logger模块记录。
- 对高频事件进行采样、去重或限流，防止日志量失控。
- 上报过程不得阻塞正常业务操作。

## 禁止

- 在业务源码中直接使用`console.log`、`console.info`、`console.warn`、`console.error`、`console.debug`。
- 生产环境输出 `debug` 日志。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ 使用统一 Logger，并传入定位问题所需的结构化字段。

```typescript
logger.info('order.submit', { orderId: order.id })
```

❌ 不要在业务代码直接 console 输出完整业务对象。

```typescript
console.log('submit ok', order, user)
```
