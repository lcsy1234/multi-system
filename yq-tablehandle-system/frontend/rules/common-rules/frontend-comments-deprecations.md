# 前端规则：注释与废弃代码

**适用范围：** 源码注释、TODO 和无用代码。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- 注释只说明代码无法表达的业务原因、兼容条件或副作用，并随代码更新；TODO 必须含负责人或 issue ID，解决后删除。
- 删除无调用点的私有代码和注释掉的旧实现；公开 API 废弃项记录移除版本。

## 禁止

- 新增复述代码或与实现不一致的注释。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ 注释记录兼容原因；TODO 带 issue；公开 API 标注计划移除版本。

```typescript
/** 兼容旧客户端：缺少 status 时按草稿展示；v2 全量上线后移除。 */
const status = response.status ?? 'draft'

// TODO(FE-231): v2 接口全量上线后移除此兼容分支。

/** @deprecated 将在 2.0.0 移除，请使用 fetchOrderSummary。 */
```

❌ 不要复述代码、保留注释掉的旧实现，或留下无负责人的 TODO。

```typescript
// 将 i 加 1
i++

// TODO later
// const status = response.status ?? 'draft'
```
