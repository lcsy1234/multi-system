# 前端规则：代码风格与静态检查

适用于日常代码排版、import 和静态检查。新增或修复 Lint 配置见 `frontend-lint-setup.md`。

仅应用与当前改动相关的规则；项目已登记的约定优先。

## 必须

- 使用仓库的格式化和 lint 命令。改动文件的格式检查无差异，lint 错误为 **0**，新增告警为 **0**。
- import 按框架/运行环境、第三方、项目绝对路径、相对路径、样式资源分组，组间空一行；仓库排序工具的结果为准。

## 禁止

- 禁止提交未使用的 import 或与当前需求无关的大范围格式化改动。
- 禁止通过动态拼接模块路径规避 import 检查。
- 禁止使用 `import * as` 导入整个模块，除非依赖库官方明确要求。

## 参考示例

*以下示例仅用于解释上述规则，不新增标准要求。*

✅ 按框架、第三方、项目绝对路径、相对路径和样式分组，组间留空行。

```typescript
import { useState } from 'react'

import dayjs from 'dayjs'

import { fetchOrders } from '@/api/order'

import { formatAmount } from './format-amount'

import styles from './OrderPage.module.css'
```

❌ 避免整模块命名空间导入和运行时拼接模块路径。

```typescript
import * as orderApi from '@/api/order'
const api = await import(`@/api/${moduleName}`)
```
