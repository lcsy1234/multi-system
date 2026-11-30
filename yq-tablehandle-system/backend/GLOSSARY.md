# 领域词汇

本仓库是种子模板，只保留 `demo` 域演示分层与生成器；报销、主数据、登录等业务域已移除。
新增业务域时按 [docs/agents/domain.md](docs/agents/domain.md) 的单上下文约定，在这里补「术语 + 定义 + _Avoid_」。

## Demo

**示例条目（Demo Item）**：
`demo_item` 表承载的演示记录，用于验证 api → controller → service → logic → dao 的完整链路。
_Avoid_：测试数据、样例数据

**示例任务（Demo Echo）**：
asynq 示例任务 `demo:echo`，消费后写日志，用于验证队列与 worker 接线。
_Avoid_：demo 任务、echo 任务
