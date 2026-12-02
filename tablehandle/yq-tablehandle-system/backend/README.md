# Tablehandle 后端

本项目从 `template-gf` 的 `ai.hy` 分支（`4d4617c3`）完整派生。业务服务为 `app/tablehandle`，保留种子四角色、生成器和守卫。默认 HTTP 运行本地报表模式（不依赖 PG 或 Redis）；配置种子基础设施后设置 `TABLEHANDLE_SEED_HTTP=1`，同一 HTTP 入口同时提供报表接口和种子服务。业务使用说明见 [tablehandle](app/tablehandle/README.md)。

自动巡检计划的访问授权由服务端环境变量 `TABLEHANDLE_AUTOMATION_ACCESS` 提供。该变量接受 JSON 数组，每项包括 `name`、随机生成的 `token`（至少 32 字符）、`manage` 和 `factories`（工厂编码数组）。访问密钥由部署环境注入。浏览器登录后使用单进程、八小时的 HttpOnly 会话。同源 HTTPS 部署设 `TABLEHANDLE_AUTOMATION_SECURE_COOKIE=1`。切换或重启服务实例后重新登录。正式宿主身份与工厂关系仍需接入部署方的可信映射。


基于 **GoFrame V2 + PostgreSQL** 的**大仓模式（mono-repo）**种子项目，用于快速创建新服务。开箱包含：

- **GoFrame V2 大仓结构**：`app/<服务>` 放各服务，`utility/` 放跨服务基础组件
- **Nacos 配置中心**（仅配置，不做服务发现；支持 Watch 热更新）
- **PostgreSQL**（gdb ORM + 连接池配置）
- **goose 数据库迁移**（SQL 内嵌进二进制）
- **asynq 异步任务**（Producer / Worker / 监控面板）
- **Kafka 生产/消费示例**（消费者组、手动提交 offset、请求 ID 透传）
- **飞书自定义机器人**（Webhook + 签名，文本与卡片）
- **外部 HTTP / gRPC 连接器**（配置驱动、命名客户端）
- **gRPC 服务端**（基于官方 `grpcx.Server`：health / reflection / tracing / 请求 ID / 可选 TLS）
- 四角色独立入口：`boot/http/main.go`、`boot/grpc/main.go`、`boot/worker/main.go`、`boot/migrate/main.go`，各出二进制
- 统一响应、请求 ID、`/healthz` 与 `/readyz`

模块名占位为 `multi-system/yq-tablehandle-system/backend`，新建项目后请按[修改模块名](#修改模块名)替换。

## 目录

- [目录结构](#目录结构)
- [快速开始](#快速开始)
- [接口参考（Demo）](#接口参考demo)
- [配置](#配置)
- [gRPC 服务端](#grpc-服务端)
- [数据库迁移（goose）](#数据库迁移goose)
- [DAO 生成（make dao）](#dao-生成make-dao)
- [查询筛选器（utility/filter）](#查询筛选器utilityfilter)
- [服务层（logic / service）](#服务层logic--service)
- [分布式锁（utility/lock）](#分布式锁utilitylock)
- [新增异步任务](#新增异步任务)
- [Kafka](#kafka)
- [飞书自定义机器人](#飞书自定义机器人)
- [外部服务连接器](#外部服务连接器)
- [修改模块名](#修改模块名)
- [已知限制](#已知限制)
- [生产注意事项](#生产注意事项)

## 目录结构

```
app/tablehandle/                    当前服务（新增服务时在 app/ 下并列添加）
  api/demo/v1/                   HTTP 请求/响应（g.Meta 定义路由）+ pb.go 生成存根
  api/demo/demo.go               gf gen ctrl 生成的控制器接口（勿手改）
  boot/                          独立入口（按角色构建与发版）
  internal/
    cmd/                        gcmd 子命令实现：http / grpc / worker / migrate
    consts/                      队列名、任务类型等
    controller/demo/             demo_new.go + demo_v1_*.go（HTTP）、demo.go（gRPC）
    dao/                         gf gen dao 表 DAO（base.go 提供 One/List/Page）
    logic/demo/                  业务实现（sDemo：封装 DAO + filter 查询）
    logic/logic.go               把实现注册到 service（init）
    service/                     gf gen service 生成的服务接口与访问器
    model/{do,entity}/           gf gen dao 生成的写入模型与实体
    model/demo.go                服务层输入结构（filter 标签写在这里）
    task/                        asynq 生产者、消费者、示例任务（含 Kafka handler）
  manifest/
    protobuf/demo/v1/            gRPC proto 源文件（gf gen pb 输入）
    config/                      本地配置与 Nacos 完整配置示例
    migration/                   goose SQL（go:embed）
  resource/                      静态资源 / 模板（gf 约定目录）

utility/                         跨服务基础组件
  infra/                         启动编排：配置适配器 → 日志 → DB/Redis
  config/                        强类型配置 + 环境变量覆盖 + 校验
  connector/grpcx/               命名 gRPC 客户端注册表 + 服务端请求 ID / TLS 选项
  connector/httpx/               命名 HTTP 客户端注册表（gclient，重试 / 认证 / 链路透传）
  database/                      gdb 配置、探活、goose 封装
  feishu/                        自定义机器人
  filter/                        查询筛选器（filter 标签）+ 排序/分页构造器
  kafka/                         Kafka 生产者 / 消费者组封装
  lock/                          基于 Redis 的分布式锁（SET NX PX + token 校验 Lua）
  middleware/                    请求 ID、统一响应、panic 恢复
  errcode/                       内置响应码（0/200/401/403/404/422/-1）与文案
  requestid/                     跨 HTTP / gRPC / asynq / Kafka 的请求 ID

hack/                            Makefile 公共片段（cli 安装、build/gen 等）
  hack-cli.mk / hack.mk          cli 安装、build / ctrl / service 目标
  dao_shape.py                   生成后把 DAO 补成嵌入 baseDao 的形状
```

大仓模式下每个服务只暴露自己的 `api/`，业务实现放在各自 `internal/` 下；
跨服务复用的基础能力放在 `utility/`。新增服务：

```bash
cd /path/to/repo
gf init app/order -a          # 在 app/order 生成一个新的 GoFrame 子服务
```

## 快速开始

要求 Go 1.23+（`go.mod` 要求 1.23.0），git clone 优先使用 ssh。
- 设置代理
```bash
export GOPROXY=https://goproxy.cn
export GOPRIVATE=codeup.aliyun.com
```
- 安装 gf 工具
```bash
go install github.com/gogf/gf/cmd/gf/v2@latest
```

- 初始化项目代码
```bash
gf init -r multi-system/yq-tablehandle-system/backend your-new-project -g "yqsl.xyz/your-org/your-new-project"
```
```bash
cp app/tablehandle/manifest/config/config.example.yaml app/tablehandle/manifest/config/config.yaml
cp app/tablehandle/hack/config.example app/tablehandle/hack/config.yaml   # make dao 需要；已被 .gitignore 忽略
make migrate-up               # 建表
make run                      # 启动 HTTP API（:8080）
make grpc                     # 启动 gRPC API（:9090）
make worker                   # 另开终端启动 worker
```

`make run` / `make grpc` / `make worker` / `make migrate-*` 都会先进入 `app/tablehandle` 再运行，
这样 GoFrame 能按约定找到 `app/tablehandle/manifest/config/config.yaml`。
也可以手动执行：

```bash
cd app/tablehandle
go run ./boot/migrate -action=up
go run ./boot/http             # 4 个角色各一个目录入口：http / grpc / worker / migrate
```

验证：

```bash
curl -s localhost:8080/healthz
curl -s localhost:8080/readyz

curl -s -X POST localhost:8080/v1/demo/items \
  -H 'Content-Type: application/json' -d '{"name":"first","remark":"hello"}'
curl -s -X POST localhost:8080/v1/demo/items/list \
  -H 'Content-Type: application/json' -d '{"limit":10}'
curl -s -X POST localhost:8080/v1/demo/items/list \
  -H 'Content-Type: application/json' -d '{"name":"first","idFrom":1}'

# 幂等：同一 bizKey 重复提交返回同一条记录
curl -s -X POST localhost:8080/v1/demo/items \
  -H 'Content-Type: application/json' -d '{"name":"idem","bizKey":"demo-idem-1"}'

# 乐观锁：version 不匹配返回业务码 900020；名称重复返回 900010
curl -s -X POST localhost:8080/v1/demo/items/update \
  -H 'Content-Type: application/json' -d '{"id":1,"name":"first-updated","version":0}'

# 入队一条飞书通知（未配置 webhook 时 worker 记录 warn 并跳过）
curl -s -X POST localhost:8080/v1/demo/notify \
  -H 'Content-Type: application/json' \
  -d '{"title":"部署完成","text":"gf-template 已启动","queue":"default"}'

# 发布一条 Kafka 事件（worker 会在日志中打印消费结果）
curl -s -X POST localhost:8080/v1/demo/kafka/publish \
  -H 'Content-Type: application/json' \
  -d '{"key":"order-1","message":"hello kafka"}'
```

Demo 同时示范了四种边界：事务 + 提交后投递、乐观锁（`version`）、幂等（`bizKey`）、
业务错误码（`900010` 名称重复 / `900020` 版本冲突 / `900030` 幂等键被软删记录占用 /
`900040` 记录不存在或已删除，见 `internal/consts/error_code.go`）。

gRPC（需要 [grpcurl](https://github.com/fullstorydev/grpcurl)；默认开启 reflection）：

```bash
grpcurl -plaintext localhost:9090 list
grpcurl -plaintext localhost:9090 grpc.health.v1.Health/Check

grpcurl -plaintext -d '{"name":"first","remark":"hello"}' \
  localhost:9090 template.v1.DemoService/CreateDemoItem
grpcurl -plaintext -d '{"limit":10}' \
  localhost:9090 template.v1.DemoService/ListDemoItems
```

统一响应格式：

```json
{"code":0,"message":"ok","data":{...},"requestId":"..."}
```

`code` 为 0 表示成功。GoFrame 内置码会映射为对外契约码：字段校验/参数/缺参 51/53/54 → 422，未授权 61 → 401，未命中 65 → 404（命中时沿用原 message）；六位业务码（100000–999999）原样透传。panic 与裸 error 兜底为 `-1` + `系统错误，请稍后重试！`，其它未收录的内部错误返回 `内部错误，请联系管理员`，细节只进日志。监控面板：<http://localhost:8080/admin/asynq>。

### 构建与发布

```bash
make build                     # 构建四个角色：bin/tablehandle-{http,grpc,worker,migrate}
./bin/tablehandle-http            # 每个角色一个独立入口，可单独发版
./bin/tablehandle-grpc
./bin/tablehandle-worker
./bin/tablehandle-migrate -action=up

make build.role ROLE=grpc      # 只构建一个角色

cd app/tablehandle
```

四个入口位于 `app/tablehandle/boot/<role>/main.go`，共用 `internal/cmd` 的同一份装配。
发布时按角色分别构建二进制，各角色的发版节奏互不影响。

> `boot/` 下每个角色一个目录，`go build ./...` / `go vet ./...` / `go test ./...`
> 可直接运行；`make check` 仍会按角色单独构建四个二进制。

`app/tablehandle/hack/config.yaml`（由 `config.example` 复制）中的 `build.arch` / `build.system`
控制交叉编译目标，不交叉编译时可删掉这两项。


## 接口参考（Demo）

HTTP 前缀 `/v1`（`internal/cmd/http.go` 的 `s.Group("/v1", ...)`）；响应统一为
`{code, message, data, requestId}`，成功 `code=0`。

Demo 的 HTTP 接口统一用 **POST**，参数走 JSON body。

| 方法 | 路径 | 请求体 | 成功响应 | 失败示例 |
|---|---|---|---|---|
| POST | `/v1/demo/items` | `{name, remark, bizKey?}` | `{id}` | `900010` 名称已存在 / `900030` 幂等键被软删记录占用 |
| POST | `/v1/demo/items/list` | `{name?, remark?, idFrom?, limit?}`（limit 1–100） | `{items:[...]}` | — |
| POST | `/v1/demo/items/update` | `{id, name, remark, version}` | `{id, version}` | `900020` 版本冲突 / `900040` 记录不存在或已删除 |
| POST | `/v1/demo/notify` | `{text, title?, bot?, queue?}` | `{taskId, queue}` | — |
| POST | `/v1/demo/kafka/publish` | `{key?, message}` | `{topic, key, requestId}` | — |

gRPC（`manifest/protobuf/demo/v1/demo.proto`）与 HTTP 一一对应：
`template.v1.DemoService/ListDemoItems`、`CreateDemoItem`、`UpdateDemoItem`；
同样的 `bizKey`、`version` 与 `limit` 语义。参数问题返回 `codes.InvalidArgument`，
业务规则失败（900010 / 900020 / 900030 / 900040）返回 `codes.FailedPrecondition` 且消息与 HTTP 一致，
内部错误只回 `internal error`，细节进日志。

## 配置

优先顺序（`g.Cfg().MustGetEffective`）：

```
命令行 > 环境变量 > 配置中心/文件 > 默认值
```

- 默认读取 `app/tablehandle/manifest/config/config.yaml`（按运行目录查找）；
- `CONFIG_FILE=/etc/gf-template/config.yaml` 可指定其他文件；
- 环境变量名为配置路径的大写、点转下划线形式，例如
  `database.default.pass` → `DATABASE_DEFAULT_PASS`；
- `make run` / `make grpc` / `make worker` 会自动加载仓库根目录的 `.env`。

### 命名生产者（参考 `g.Redis("order")`）

asynq 与 Kafka 的 producer 都是**全局命名实例**：首次调用时按配置创建并缓存，
业务代码不再通过构造函数接收 producer。

```go
taskProducer, err := worker.Client()          // asynq.producers.default
taskProducer, err = worker.Client("order")    // asynq.producers.order
kafkaProducer, err := kafka.Producer("order") // kafka.producers.order
```

- 配置中未声明 `producers` 时自动创建 `default`；
- `asynq.producers.<name>` 省略字段时继承顶层 `asynq.redis` / `retry` /
  `taskTimeout` / `retention`；
- 实例由进程缓存，`http` / `grpc` / `worker` 退出时统一 `Close`；修改连接配置后
  需重启生效（与 `g.Redis` / `g.DB` 一致，Nacos 热更新不会重建连接）。

### Nacos（仅配置中心）

1. 启动 Nacos
2. 将 `app/tablehandle/manifest/config/config.example.yaml` 的**完整内容**发布到配置中心：
    - Data ID：`gf-template.yaml`
    - Group：`DEFAULT_GROUP`
3. 设置 `NACOS_ENABLED=true`（或环境变量），启动服务。

注意：Nacos 适配器会**整体替换**本地文件适配器，因此远端文档必须包含所有配置块，不能只放差异项。`nacos.watch: true` 时远端变更会更新 `config.Manager` 快照；连接类组件（数据库、队列、机器人 webhook）不会自动重建，需重启进程生效。

## gRPC 服务端

`boot/grpc/main.go`（构建产物 `./bin/tablehandle-grpc`）启动独立进程，监听 `grpc.server.address`（默认 `:9090`），与 HTTP 进程分开部署、伸缩和重启。

服务端直接使用 GoFrame 官方的 `github.com/gogf/gf/contrib/rpc/grpcx/v2` 中的 `grpcx.Server`，
由它负责监听、服务注册、OpenTelemetry tracing、panic 恢复、GoFrame 错误码转换、
访问/错误日志和 `SIGINT`/`SIGTERM` 优雅退出，模板不再自行实现这些逻辑。

- 注册标准健康检查 `grpc.health.v1.Health`，并为 `template.v1.DemoService` 设置 SERVING；
- `grpc.server.reflection: true` 时可用 grpcurl 免 proto 调试，生产环境可关闭；
- 通过 `grpcx.ServerConfig.Options` 追加 `x-request-id` 透传/回写、消息大小限制和可选 TLS；
- 未配置注册中心时，`grpcx` 默认使用本机 file registry（`$TMPDIR/gsvc`），多实例部署请接入 etcd/nacos 等 registry；
- `grpc.server.tls.enabled` 时加载 `certFile` / `keyFile`。

### 修改或新增接口

HTTP 接口遵循 `gf gen ctrl` 约定：

1. 在 `app/tablehandle/api/demo/v1/demo.go` 定义 `XxxReq` / `XxxRes`，用 `g.Meta` 声明
   `path`、`method`、`tags`、`summary`；
2. 在 `app/tablehandle` 下执行 `gf gen ctrl`（或仓库根目录 `make ctrl`），生成 `api/demo/demo.go`
   控制器接口、`internal/controller/demo/demo_new.go` 构造器和 `demo_v1_xxx.go` 方法存根；
3. 在生成的方法中实现业务；再次执行生成器不会覆盖已有方法。

gRPC 接口遵循 `gf gen pb` 约定：

1. 编辑 `app/tablehandle/manifest/protobuf/demo/v1/demo.proto`（proto package `template.v1`）；
2. 执行 `make proto`（等价于 `gf gen pb -p manifest/protobuf -a api -c internal/controller`），
   生成 `api/demo/v1/demo.pb.go`、`demo_grpc.pb.go` 和
   `internal/controller/demo/demo.go` 中的 `Controller` / `Register`；
3. 在 `internal/controller/demo/demo.go` 实现方法（生成器检测到同名方法后不会重复追加）；
4. `app/tablehandle/internal/cmd/grpc.go` 通过 `demo.Register(server)` 注册服务，并把服务名加入健康检查状态。

同一模块同时使用两个生成器时，`internal/controller/<module>/<module>.go` 由
`gf gen pb` 创建并持有 `Controller` / `Register`；不要删除该文件，否则
`gf gen ctrl` 会生成一个空的同名模块文件，导致 gRPC 控制器缺失。

生成文件会提交到仓库，未安装 protoc / gf CLI 也能构建；修改契约前需安装
`protoc`、`gf`，插件可用 `make -C app/tablehandle proto.deps` 安装。

业务错误用 `status.Error(codes.InvalidArgument, ...)` 等标准码返回；内部错误只回
`internal error`，细节写日志，避免泄漏数据库信息。

### 服务间调用

配置 `grpc.clients.<name>` 后通过 `grpcx.Registry.Get(name)` 获取 `*grpc.ClientConn`，
交给生成的 client 构造函数。客户端拦截器会把 ctx 中的请求 ID 写入 `x-request-id`
metadata，服务端读取后继续传递，跨服务日志可以按 requestId 串联。

## 数据库迁移（goose）

```bash
make migrate-up                       # 应用全部
make migrate-up-one                   # 应用一条
make migrate-down                     # 回滚一条
make migrate-status                   # 查看状态
make migrate-version                  # 当前版本
make migrate-create name=add_order_idx
```

迁移 SQL 位于 `app/tablehandle/manifest/migration/`，通过 `go:embed` 编入二进制，
部署时无需携带 SQL 文件。`create` 会写入磁盘目录，供随后编辑。新增迁移后重新编译即可。

`utility/database.Migrate` 接收一个 `fs.FS`，由各服务自己的 migration 包提供，
因此大仓中不同服务可以各自维护迁移文件。

## DAO 生成（make dao）

`make dao` 在 `app/tablehandle` 下执行 `gf gen dao`，随后用 `hack/dao_shape.py` 把生成物补成
「嵌入 `baseDao`」的形状，所以每张表的 DAO 直接拥有 `One` / `List` / `Page`。
脚本扫描 `internal/dao/internal` 下实际生成的表（跳过 `goose_*`），不维护硬编码表清单；
新增表只要走 `make dao` 就会自动补齐。

> gf v2.10.3 不支持自定义 DAO 模板；因此**不要绕过 `make dao`** 直接跑 `gf gen dao`，
> 否则形状锁 `internal/dao/shape_test.go` 会编译失败。

- 配置：`app/tablehandle/hack/config.yaml`（由 `config.example` 复制；`gf` 只从工作目录的
  `hack/` 读取配置，所以生成在 `app/tablehandle` 内执行，`make dao` 已切好目录）。
- `link` 默认指向本地开发库，按环境修改；`tables` 限定要生成的表，去掉则生成库中所有表。

```bash
make migrate-up           # 建表
make dao                  # 生成 DAO/DO/Entity 并补齐 baseDao 形状
```

生成结果：

```
app/tablehandle/internal/dao/demo_item.go           表 DAO（嵌入 baseDao，可手写扩展方法）
app/tablehandle/internal/dao/internal/demo_item.go  内部实现（重新生成会覆盖）
app/tablehandle/internal/model/do/demo_item.go      写入模型
app/tablehandle/internal/model/entity/demo_item.go  实体
```

## 查询筛选器（utility/filter）

`utility/filter` 提供三部分能力：

- `BuildFilter` / `By`：把结构体的 `filter` 标签转换成 WHERE 条件；
- `Order` / `Pager` / `Limiter`：排序、分页、限量，均可与 DAO 的
  `One` / `List` / `Page` 组合；
- 泛型 `ListInput/ListOutput`、`PaginationInput/PaginationOutput`：列表与分页
  接口的请求/响应骨架。

标签格式 `filter:"<op>"` 或 `filter:"<op>,<column>"`：

- 列名默认取字段名的 snake_case，第二段可显式指定列名；
- `filter:"-"` 跳过字段；没有 `filter` 标签的字段不参与查询（请求结构里的其他
  字段不会被意外拼进 WHERE）；
- 零值字段自动忽略，空字符串对 `eq` / `not` / `like` 也视为未传。

支持的操作符：`eq`（默认）、`not`、`lt`、`lte`、`gt`、`gte`、`in`、`like`。
`like` 会自动转义 `%`、`_`、`\` 并前后补 `%`，用户输入按字面匹配；`in` 只接受
非空切片；未知操作符忽略而不是报错。

示例（`app/tablehandle/internal/model/demo.go`）：

```go
type DemoItemFilter struct {
	Name   string `json:"name"   filter:"like"`   // name LIKE '%...%'
	Remark string `json:"remark" filter:"like"`   // remark LIKE '%...%'
	IdFrom int64  `json:"idFrom" filter:"gte,id"` // id >= idFrom
}
```

控制器中不做查询拼接：请求字段原样转成 `model.DemoItemFilter`，`limit` 作为独立参数
传给服务层；`service.Demo().ListItems` 再用 `filter.By` 接入 DAO 助手：

```go
items, err := service.Demo().ListItems(ctx, model.DemoItemFilter{
	Name:   req.Name,
	Remark: req.Remark,
	IdFrom: req.IdFrom,
}, limit)
```

服务层内部（`app/tablehandle/internal/logic/demo/demo.go`）：

```go
err := dao.DemoItem.List(ctx, &items,
filter.By(in),
&filter.Order{OrderBy: dao.DemoItem.Columns().Id, Desc: true},
&filter.Limiter{Limit: limit},
)
```

等价 SQL：`WHERE name LIKE '%first%' AND id >= 1 ORDER BY id DESC LIMIT 20`
（零值条件不会拼入）。分页同时返回总数：

```go
total, err := dao.DemoItem.Page(ctx, &items,
filter.By(in),
&filter.Pager{Page: 1, PageSize: 20},
)
```

也可以直接 `filter.BuildFilter(f, dao.DemoItem.Ctx(ctx))`，在任意 `*gdb.Model`
上追加条件。

## 服务层（logic / service）

控制器只做 API 请求与服务输入之间的转换，不 import `internal/dao`，也不直接操作
`utility/filter`；数据库访问封装在 `internal/logic`，再经 `gf gen service` 生成
接口供控制器调用。

约定：

- 在 `internal/logic/<pkg>/` 定义 `sXxx` 结构体（`gf gen service` 默认按
  `^s([A-Z]\w+)$` 收集，接口名 `IXxx`，访问器 `Xxx()`），并提供 `New() *sXxx`；
- 在 `internal/logic/logic.go` 的 `init()` 中注册：
  `service.RegisterDemo(demo.New())`；
- 服务层输入结构放在 `internal/model/`（如 `model.DemoItemFilter`），`filter`
  标签写在输入结构上，API 的请求结构只负责绑定与校验；
- `make service`（在 `app/tablehandle` 下执行 `gf gen service`）生成
  `internal/service/<pkg>.go`；该文件由工具维护，勿手改。

调用链：`controller/demo` → `service.Demo()` → `logic/demo.sDemo` → `dao.DemoItem`
→ `utility/filter`。

## 分布式锁（utility/lock）

`utility/lock` 用 Redis 实现分布式锁，一把锁对应一个 Redis key：

- 获取：`SET key <token> NX PX <ttl>` 单条命令完成，同一时刻只有一个持有者；
  持有者崩溃后锁会按 TTL 自动过期，不会永久占用；
- 释放 / 续期：Lua 脚本先比对持有者的随机 token，只操作自己持有的锁；锁过期
  后被别人抢到，旧持有者不会误删或误续期；
- `Lock` 等待超时返回 `lock.ErrNotAcquired`；`Unlock` / `Refresh` 在已失去锁
  （未获取、已释放或已过期被接管）时返回 `lock.ErrNotHeld`。

```go
l := lock.New("order:create:" + orderId) // redis.default，同 g.Redis()
// l := lock.NewWithRedis("order", key) // redis.order 配置组

if err := l.Lock(ctx); err != nil { // 默认最多等待 5s
return err
}
defer l.Unlock(ctx)

// 临界区可能超过 TTL 时主动续期；false 表示锁已丢失，应立即停止业务
if ok, err := l.Refresh(ctx); err != nil || !ok {
return err
}
```

更简洁的写法（自动加锁 / 释放，回调 panic 时也会释放）：

```go
err := lock.WithLock(ctx, "order:create:"+orderId, func(ctx context.Context) error {
return createOrder(ctx, orderId)
}, lock.WithTTL(30*time.Second))
```

选项：`WithTTL`（默认 10s）、`WithWaitTimeout`（默认 5s，0 表示等到 context
结束）、`WithRetryInterval`（默认 100ms）、`WithToken`（跨进程或重启后释放
同一把锁时显式指定）。TTL 应大于临界区耗时，耗时不确定时用 `Refresh` 续期。
锁不可重入，一个 `Lock` 对象同一时间只应持有一把锁。测试会连接本地 Redis
（`REDIS_ADDR`，默认 `127.0.0.1:6379`），不可用时自动跳过。

## 新增异步任务

1. 在 `app/tablehandle/internal/consts/consts.go` 增加任务类型与队列名；
2. 在 `app/tablehandle/internal/task/` 增加 payload 与构造函数（参考 `NewFeishuNotifyTask`）；
3. 编写 handler 并在 `app/tablehandle/internal/task/worker.go` 的 `Processors` 中注册；
4. 在业务代码中通过 `producer, err := task.Producer()` 获取生产者，再调用
   `producer.Enqueue(ctx, task, queue)`，请求 ID 会随 payload 传递。

worker 会按 `asynq.queues` 的权重消费；队列名必须在配置中存在。失败任务按
`asynq.retry` 重试，超时由 `asynq.taskTimeout` 控制。

## Kafka

模板内置一条最小可运行的发布/消费链路，演示 `utility/kafka` 的用法：

- `POST /v1/demo/kafka/publish` 通过 `kafka.Producer()` 写入 `kafka.producers.default.topic`；
- worker 角色（`boot/worker/main.go`）以 `kafka.consumer.groupId` 消费同一 topic，打印事件后提交 offset。

配置见 `config.example.yaml` 的 `kafka` 块；`KAFKA_BROKERS`、
`KAFKA_CONSUMER_ENABLED`、`KAFKA_CONSUMER_TOPIC` 等环境变量可覆盖。

### 本地运行

- 宿主机（`make run` / `make worker`）使用 `127.0.0.1:9092`；
- compose 内的 api / worker 通过 `KAFKA_BROKERS=kafka:9092` 访问；
- 默认自动创建 topic（`KAFKA_AUTO_CREATE_TOPICS_ENABLE=true`）。

```bash
make run        # 终端 1
make worker     # 终端 2

curl -s -X POST localhost:8080/v1/demo/kafka/publish \
  -H 'Content-Type: application/json' \
  -d '{"key":"order-1","message":"hello kafka"}'
```

worker 日志会输出 `kafka event received topic=demo.events ...`，requestId 与 HTTP
响应中的一致。用 Kafka 自带脚本查看 topic 中的消息：


### 代码中使用

```go
// 等价于 g.Redis("order")：按名称从 kafka.producers.<name> 懒加载并缓存。
producer, err := kafka.Producer() // 或 kafka.Producer("order") -> kafka.producers.order
err = producer.PublishJSON(ctx, "order-1", event, map[string]string{
"x-request-id": requestid.From(ctx),
})

// 消费：handler 返回 nil 才提交 offset
consumer := kafka.NewConsumer(cfg.Kafka, func(ctx context.Context, msg kafka.Message) error {
return handle(ctx, msg.Value)
})
consumer.Start(ctx)
defer consumer.Shutdown(shutdownCtx)
```

- 生产者同步写入（`RequiredAcks=all`），失败可直接映射为 HTTP 错误；
- 同一 key 按 hash 分区，保证同 key 事件顺序；
- 消费者组手动提交 offset；handler 失败按 `maxRetries` / `retryBackoff` 重试，
  用尽后记录错误并提交，避免毒消息阻塞分区（at-least-once，业务需幂等）；
- 生产端把 `x-request-id` 写入 record header，worker 日志沿用同一 RequestId；
- `kafka.consumer.enabled: false` 时 worker 只运行 asynq；
- 示例 handler 位于 `app/tablehandle/internal/task/kafka.go`，替换为真实业务即可。

## 飞书自定义机器人

在 `feishu.bots.<name>` 配置 webhook 与可选 secret：

```yaml
feishu:
  bots:
    default:
      webhook: "https://open.feishu.cn/open-apis/bot/v2/hook/xxxx"
      secret: "xxxx"
```

- `SendText(ctx, bot, text)` / `SendCard(ctx, bot, title, content)`；
- 配置 secret 时自动附加 `timestamp` 与 HMAC-SHA256 签名；
- webhook 为空时调用返回 `ErrNotConfigured`，示例任务将其视为“跳过”而不重试；
- 真实密钥请走环境变量 `FEISHU_BOTS_DEFAULT_WEBHOOK` / `FEISHU_BOTS_DEFAULT_SECRET` 或 Nacos，不要提交。

## 外部服务连接器

### HTTP

在 `http.services.<name>` 声明后：

```go
client, err := httpRegistry.New("demo")
type Item struct{ ID int `json:"id"` }
item, err := httpx.GetJSON[Item](ctx, client, "/items/1")
resp, err := httpx.PostJSON[Item](ctx, client, "/items", payload)
```

支持 `baseURL`、`timeout`、默认 `headers`、`auth`（bearer/basic）、`retry`（网络错误、5xx、429）。非 2xx 返回 `*httpx.HTTPError`。

客户端基于 GoFrame 的 `gclient` 构建，调用时自动完成全链路透传：

- `traceparent`：从 `ctx` 提取 OpenTelemetry 上下文并注入请求头，服务端的
  `ghttp` 默认中间件会自动提取，因此一次请求的 TraceID 会贯穿所有下游 HTTP
  调用；接入真实 OTel Provider（如 OTLP exporter）后还可上报 client span；
- `x-request-id`：把 `requestid.From(ctx)` 写入请求头，与 gRPC 的
  `x-request-id` metadata 一致，HTTP / gRPC / 异步消费的日志可按同一个 ID 串联；
- 需要表单上传、dump、服务发现等本包未封装的能力时，用 `client.Raw()` 取到底层
  `*gclient.Client`；每次调用自定义请求头请走 `client.Do(..., headers)`。

### gRPC

```yaml
grpc:
  clients:
    demo:
      target: 127.0.0.1:9090
      timeout: 3s
      tls: { enabled: false }
```

```go
conn, err := grpcRegistry.Get("demo")
client := v1.NewDemoServiceClient(conn)
resp, err := client.ListDemoItems(ctx, &v1.ListDemoItemsRequest{Limit: 10})
```

连接懒创建并缓存；`timeout` 会作为默认截止时间；ctx 中的请求 ID 会自动写入
`x-request-id` metadata；`grpcRegistry.Ping(ctx, "demo")` 使用标准健康检查。

## 修改模块名

```bash
# macOS
grep -rl 'multi-system/yq-tablehandle-system/backend' . --exclude-dir=.git --exclude-dir=.idea \
  | xargs sed -i '' 's#multi-system/yq-tablehandle-system/backend#yqsl.xyz/scm/new-project#g'
# Linux
grep -rl 'multi-system/yq-tablehandle-system/backend' . --exclude-dir=.git --exclude-dir=.idea \
  | xargs sed -i 's#multi-system/yq-tablehandle-system/backend#yqsl.xyz/scm/new-project#g'

go mod edit -module=yqsl.xyz/scm/new-project
go mod tidy
```

如需重命名服务目录，把 `app/tablehandle` 改成 `app/<服务名>`，并同步修改
`app/tablehandle/Makefile`
中的路径。

## 已知限制

- `boot/` 下每个角色一个目录，`go build ./...` / `go vet ./...` / `go test ./...`
  可直接运行；`make check` 仍会按角色单独构建四个二进制。
  `./boot`，提交前跑它们即可。
- 仓库暂无 CI 流水线；提交前在本地跑 `make check` / `make test`。
- 真实库验证目前是手工完成的（本地 PostgreSQL 16）；CI 里还没有起 PG service 的集成任务。
- 集成测试（`//go:build integration`）随业务域移除，目前没有端到端用例。
- `asynq.monitor` 与 gRPC `reflection` 默认开启，生产环境按下一节收敛。

## 生产注意事项

- `.env`、真实 webhook/密码/TLS 私钥不要提交；使用环境变量或 Nacos 加密配置；
- `/admin/asynq` 没有内置鉴权，生产环境应放在网关/内网后面，或设置 `asynq.monitor.readOnly: true`；
- gRPC 的 `reflection` 生产环境建议关闭，或只在内网开放；对外暴露时启用 `grpc.server.tls`；
- gRPC 健康检查用 `grpc.health.v1.Health`（`grpc_health_probe` 或 K8s gRPC probe），HTTP 用 `/readyz`（同时检查 PostgreSQL 与 Redis）作为 readinessProbe；
- Kafka topic 建议预先创建并规划分区，worker 副本数不要超过分区数；同一 consumer group 内一条消息只会被一个副本消费；
- 当前 Kafka 示例未暴露 SASL/TLS，接入云 Kafka 时在 `utility/kafka` 的 `Transport` / `Dialer` 上补充认证配置；
- 进程对 `SIGTERM` 做优雅退出（worker 会等待在途任务）；
- Nacos 不可用时启动直接失败，避免带半套配置运行。
