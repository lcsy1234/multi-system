# Triage 标签

工程 skill 用五个标准角色说话。本文件把角色映射到本仓库实际使用的标签字符串。

| 标准角色 | 本仓库标签 | 含义 |
|---|---|---|
| `needs-triage` | `needs-triage` | 待维护者评估 |
| `needs-info` | `needs-info` | 等待报告方补充信息 |
| `ready-for-agent` | `ready-for-agent` | 规格完整，可交给 agent 离线执行 |
| `ready-for-human` | `ready-for-human` | 需要人来实现 |
| `wontfix` | `wontfix` | 不予处理 |

skill 提到某个角色时（如「打上 AFK-ready 标签」），使用上表对应的字符串。

本地 Markdown tracker 里，这些字符串写在 issue 文件的 `Status:` 行；没有远端标签需要创建。
要换词汇只改第二列。
