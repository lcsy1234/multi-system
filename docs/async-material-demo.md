# 第一步：领料任务入队与消费

当前只保留下面这条链路：

```text
MES 页面提交领料申请
  → MySQL 保存申请与明细
  → Asynq Client 直接将任务放进 Redis
  → 单独启动 MES worker
  → worker 根据申请 ID 查询 MySQL、打印日志
  → 页面显示“已消费”
```

不调用 SCM，不包含签名、outbox 发布器、故障注入和手动重投接口。SCM、WMS、ERP 保留原来的 GoFrame 骨架。

## 先看排队

需要 MySQL 已启动，以及 Go、Node.js 20.19+、Python 3、make、redis-server。前端源码在 `apps/mes-web/`，使用 React + TypeScript + Ant Design。

```sh
make demo
```

打开 http://127.0.0.1:8004/ ，在“生产管理 → 生产产程”点击领料并提交。此时没有启动 worker，申请应保持“已排队”。

`make demo` 创建 MES 的独立 Demo 库和初始表，构建 React 前端，并启动专用 Redis 6380 和四个 HTTP 服务，**不会自动启动 worker**。

## 再看消费

保持第一个终端运行，另开终端执行：

```sh
make listener
```

终端会打印：

```text
[领料任务消费] applicationId=... number=... process=... items=...
```

点击页面“刷新数据”，状态变为“已消费”；也可以打开“自动刷新（5 秒）”开关。Ctrl+C 可单独停止 worker，再提交一笔申请，就能再次观察排队。

`make listener` 默认使用 Demo Redis 6380。使用已有 Redis 时需要两边指向同一个实例：

```sh
# 例如自有 Redis 6379，HTTP 与消费端都显式配置
REDIS_ADDR=127.0.0.1:6379 make dev
REDIS_ADDR=127.0.0.1:6379 make listener
```

## 按顺序读代码

1. `mes/internal/controller/material/material_v1_create.go`：创建领料申请的 HTTP 入口。
2. `mes/internal/asynctask/asynctask.go`：统一定义事件名 `EventMaterialRequisitionConsume` 和队列名称。
3. `mes/internal/logic/material/service.go` 的 `Create`：保存申请，构造 `model.MaterialRequisitionConsumeInfo`，调用 `Worker.EnqueueTask`。
4. `mes/utility/worker/producer.go` 的 `EnqueueTask`：统一完成 JSON 序列化、`asynq.NewTask`、Redis 入队及重复任务处理；当前设置不自动重试，成功任务保留 24 小时。
5. `mes/internal/cmd/listener.go` 的 `Listener`：通过 `asynctask.Init(service)` 初始化业务依赖，再调用 `worker.StartConsumer(ctx, asynctask.Processors())` 统一注册并启动消费。worker 内部读取 Redis 和 `worker.groups.default` 配置。映射集中维护在 `mes/internal/asynctask/asynctask.go`，同一文件定义任务名和任务对应的 handler 回调函数。独立程序入口在 `mes/boot/listener.go`，服务依赖初始化在 `mes/internal/bootstrap/bootstrap.go`，Asynq 消费封装在 `mes/utility/worker/consumer.go`。
6. `mes/internal/asynctask/material_requisition_consume.go` 的 `MaterialRequisitionConsumeProcessor` 回调函数：反序列化、校验申请 ID，调用业务方法 `service.Consume`。
7. `mes/internal/logic/material/consume.go` 的 `Consume`：查询申请、打印日志、更新消费状态。

生产端的 worker 客户端由 `bootstrap.New` 创建并注入 `Service.Worker`。业务调用示例：

```go
payload := model.MaterialRequisitionConsumeInfo{ApplicationID: application.ID}
err := s.Worker.EnqueueTask(ctx, asynctask.EventMaterialRequisitionConsume, application.ID, payload)
```

第三个参数使用申请 ID 作为任务 ID，重复投递同一申请时按已有任务处理。

任务类型是 `mes:material:consume`，队列是 `mes-material`。任务内容只有：

```json
{"applicationId":"申请 UUID"}
```

申请明细保存在 MySQL，不复制到任务里。当前显式配置 `MaxRetry(0)`，先观察一次消费，不展开失败重试。返回 `nil` 表示任务成功，错误会进入 Asynq 的失败归档。

为观察消费进展保留 MySQL 状态和简短日志；这一步没有跨库、跨系统业务处理。相同请求 ID 用固定 TaskID 去重。

## 配置与验证

- Redis：`REDIS_ADDR`、`REDIS_PASSWORD`，配置默认值在 MES `manifest/config/config.yaml`。
- MySQL：`MES_MYSQL_DSN`，默认 `root@tcp(127.0.0.1:3306)/multi_system_mes_demo`。
- HTTP：MES 默认 8004，可用 `HTTP_ADDR` 单独覆盖。
- `make test`、`make vet`：编译、校验规则测试与静态检查。
- `make integration`：用临时 Redis 和随机 MySQL 测试库，验证不开 worker 时保持排队，启动后消费并打印日志。不会清理现有业务库。

## 本阶段的限制

MySQL 保存和 Redis 入队是两次独立写入；中间进程退出可能出现已保存但未入队。这是为了先看清入队和消费，有意暂不处理的可靠性问题。以后再单独学习 outbox、自动重试与 SCM 调用。

## 最小打印任务 Demo

任务名和映射定义在 `mes/internal/asynctask/asynctask.go`：

```go
const EventDemoConsume = "Demo:Consume"
// Processors() 内：
handlers[EventDemoConsume] = DemoConsumeProcessor
```

回调函数在同目录的 `demo_consume.go`，执行时打印 `异步任务消费成功` 并返回 `nil`。
此任务不创建领料单，也不修改业务数据。

保持 `make demo` 启动的 Redis 6380 运行，在两个终端分别执行：

```sh
make listener   # 终端一：监听消费
make async-demo # 终端二：投递一条 Demo 任务
```

投递端输出任务名与任务 ID，listener 终端输出 `异步任务消费成功`。
可重复执行 `make async-demo`，每次生成新的任务 ID。

## 消费封装和统一中间件

`utility/worker/consumer.go` 集中维护 `Consumer`、`StartConsumer`、`NewConsumer`、`RegisterHandler`、`Start`、`Stop` 和 `middlewareLogger`。

- `StartConsumer(ctx, handlers, groups...)` 默认使用 `default` 组。当前 `worker.groups.default` 配置继续有效；自定义组可配置 `worker.groups.<组名>.redis` 和 `servers` 列表。
- `Consumer.Start` 安装中间件后通过 Asynq 的后台启动方式开始消费，外层等待退出信号并统一停止全部实例。
- `Stop` 调用嵌入对象的 `Server.Stop()` 和 `Server.Shutdown()`，先停止拉取新任务，再等待已有任务结束。
- 中间件记录任务类型、消息内容、开始、结果和耗时。回调返回的业务错误会原样交回 Asynq。
- JSON 消息可以携带 `traceId`，值为 32 位十六进制字符串；未提供或为空时生成新的链路 ID，并注入回调函数的 context。非法 JSON、非字符串或格式错误的 traceId 会返回错误，不执行业务回调。

默认组配置为 `worker.groups.default`，生产端与消费端统一从该配置读取 Redis。
