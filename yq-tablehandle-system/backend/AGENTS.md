# AGENTS.md

本服务的起点是 `codeup.aliyun.com/yuanqisenlin/template-gf.git` 的 `ai.hy` 分支。新建同类后端时先使用完整种子仓库，再改服务名、模块路径并添加业务；不要仅仿照目录重建或按需摘抄模板。本仓业务位于 `app/tablehandle/`。

template-gf：GoFrame v2 + PostgreSQL + Redis + Asynq + Kafka 的种子服务。四个角色各自一个入口：`boot/http/main.go`(`:8080`) / `boot/grpc/main.go`(`:9090`) / `boot/worker/main.go` / `boot/migrate/main.go`，装配共用 `internal/cmd`。跨进程能力在 `utility/`，生成器配置在 `hack/`。

本文件只规定**改代码前读什么、代码放哪**；具体条款在 [`rules/`](rules/README.md)。

## 改代码前

改代码、表结构、配置或规则时：

1. [`rules/README.md`](rules/README.md)：路由表，先读 `00-core.md`、`09-code-structure.md`、`07-testing-review.md`，再按表补读命中项。
2. [`rules/project.md`](rules/project.md)：本仓库相对通用规则的差异（PostgreSQL、四角色入口、时间戳迁移、生成器、同包测试），写明的差异优先；未写明的冲突先确认。
3. 接口契约细则：[`rules/02-api-validation.md`](rules/02-api-validation.md)；gRPC 契约：[`rules/11-grpc-protobuf.md`](rules/11-grpc-protobuf.md)。

只回答问题、不改仓库时不读。

## 代码放哪

四层调用链（api → controller → service → logic → dao）、目录归属、生成器顺序与进程表见 [`rules/10-goframe-layering.md`](rules/10-goframe-layering.md)。

## 命令（在仓库根执行）

```bash
make run          # HTTP 服务（:8080）
make grpc         # gRPC 服务（:9090）
make worker       # asynq worker
make proto        # 由 manifest/protobuf 生成 pb 与 gRPC 骨架
make ctrl         # 由 api/ 生成 controller 骨架
make service      # 由 logic/ 生成 service 接口
make dao          # 由库表生成 dao/do/entity（需 app/tablehandle/hack/config.yaml）
make build        # go build 四个角色到 bin/tablehandle-<role>（无需 gf CLI）
make test         # go test（自动排除 boot/ 目录入口）
make vet          # go vet（自动排除 boot/）
make fmt          # gofmt -w .
make migrate-up   # 应用迁移
make migrate-create name=add_xxx
```

## 硬约束

- 生成物不手改：`dao/internal`、`model/entity`、`model/do`、`service`、`api/<模块>/<模块>.go`、`*.pb.go`。
- 改表先迁移，再在 `app/tablehandle/hack/config.yaml` 登记（由 `config.example` 复制），最后 `make dao`；迁移只增不改。
- 事务内不做副作用；Asynq / Kafka 在提交后投递。
- 错误用 `gerror` + `gcode`；日志只用 `glog`（`glog.SetDefaultLogger(g.Log())` 由 `infra.Init` 完成，装配处才直接用 `g.Log()`）。
- 所有手写业务方法入口打一条日志（controller / logic / task / utility，见 rules/08）。
- 状态、队列名、任务类型、编码前缀进 `internal/consts`，不写裸数字与裸字符串。
- 测试文件与被测包同目录；需要真实 PG/Redis/Kafka 的用例加 `//go:build integration`。
- 金额禁用 `float64`；时间用 `TIMESTAMPTZ` + `*gtime.Time`；外键默认不建。

## 有什么，没什么

| 有，直接用                                                                                                                                                                                      | 没有，别当它有 |
|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---|
| GoFrame v2（HTTP+gRPC）、gdb/PostgreSQL、goose 迁移、Asynq+监控页、Kafka 封装、`utility/lock`、`utility/filter`、飞书自定义机器人、HTTP/gRPC 命名客户端、Nacos 配置适配器、`gerror`/`gcode`、`glog`、`gf gen dao/ctrl/service/pb` | 登录与身份体系、接口级 RBAC、i18n、幂等键中间件、Outbox、OSS 客户端、CI 流水线 |

- 防重 = 业务键 + 唯一约束 + 条件更新，不假设调用方只来一次。
- 投递失败要写补偿窗口，不宣称消息必达。
- 未落地项清单见 [`rules/project.md` 未落地项](rules/project.md#未落地项tbd禁止臆造)；不编造接口、表结构、配置项。
- 集成现状见 [`rules/project.md` 外部集成现状](rules/project.md#外部集成现状)。

## 验证

- `make check`（四个角色构建 + 包级 build/vet + 仓库守卫）、`make test`；`boot/` 是四个目录入口，`go build ./...` 可直接通过。`gofmt -l` 对改动文件为空。
- `make dao/ctrl/service/proto` 依赖 gf CLI 与 protoc 插件；`make build` 用 `go build`，不需要 gf CLI。跑不了就写明用的是哪条替代命令。
- 工具链受限时按 [`rules/project.md` 验证命令](rules/project.md#验证命令)把缓存指到仓库内。
- 改规则或删除业务域后，先 grep 全仓引用（`rules/`、`README.md`、`AGENTS.md`、`docs/`、`GLOSSARY.md`、迁移、`internal/consts`），再跑 `make check`；`TestMetaDocsReferences` / `TestMetaRuleGuardsExist` 必须通过，不要只删代码。
- 只报告实际执行的验证；失败、跳过、环境阻塞如实写明，没跑的不写成通过。测试口径与交付报告见 [`rules/07-testing-review.md`](rules/07-testing-review.md)。

## Agent skills

### Issue tracker

issue 与 spec 以 Markdown 存放在 `docs/issues/<feature>/`，随代码提交到 git 以便回溯。见 `docs/agents/issue-tracker.md`。

### Triage labels

五个标准 triage 角色，标签字符串与角色名一致。见 `docs/agents/triage-labels.md`。

### Domain docs

单上下文：根 `GLOSSARY.md` + `docs/adr/`。见 `docs/agents/domain.md`。
