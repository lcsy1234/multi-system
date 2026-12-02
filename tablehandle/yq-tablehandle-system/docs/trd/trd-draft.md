# 工厂巡检报表自动生成与人工核对｜技术设计 V0.1
2026-12-02 · 研发评审稿。[需求基线](https://k11pnjpvz1.feishu.cn/docx/CfR7dQXhzorLcGxJ2DEchqHYnte) · [结构参考](https://k11pnjpvz1.feishu.cn/docx/DY4ZdaycoohJhsxQiNoc7h3rnld)。本文是拟实施方案，DDL 和接口均未部署。

## 1. 需求分析
配置、取数、分组、填充、核对分层：时间选择哪批源数据，splitFields 决定一个实际组合一张，字段绑定只决定格位置。按厂生成 8 张或按厂品项生成 9 张，与工作表是否显示拆表字段无关。无数据不是无生产，缺数厂进入任务明细，不产生空报表。

|功能|复用与开发边界|交付验收|
|---|---|---|
|OR-01/02 原件校对、变量绑定|沿用 TemplateWorkbench、templateSheet；发布时冻结原件与逐 Sheet 配置|双 Sheet 编辑互不影响；新记录替换样例值|
|OR-03 表达式与智能辅助|复用 bindingFormula；后台只执行确认后的表达式，不调用模型|无 AI 仍可生成，相同输入产出相同值|
|OR-04 条件格式|按 reportConditions 的有序规则展开重复区域|同格首条命中着色，数值未改变|
|OR-05 模板台账|扩展模板详情，显示草稿版本、启用发布版本|改草稿不篡改运行中任务|
|OR-06 数据源|元数据校验时间、范围和字段，浏览器本机文件不允许启用计划|未授权工厂不进入预览，空结果可解释|
|OR-07/08 横向重复、纵向行组|复用行级条件、inspectionDetailRows 与组高规则|两行同记录，跨界合并拒绝，表尾顺延|
|OR-09 动态列|按 columnLayout 区分一记录一列和批次列＋项目行|重复目标格报错，交错批次能对齐|
|OR-10 手动复核|保留 recordPrefix，自动执行无手动 take 参数|168 条不能被截成前 100 条|
|OR-11 签字及工作簿|复用 signature、snapshot、export；编辑保存与状态确认分离|签字不改日期，导出读取指定保存版本|
|OR-12 报表记录|扩展 ArchiveTable 与 reportLedger；旧本机只读|可联查工厂、产线、筛选规则；无工作簿禁打开|

## 2. 系统设计
沿用 GoFrame / database/sql、React 工作台、Excelize 和既有工作簿格式。新增 automation 服务（规则校验、时钟、源快照、工作项、核对授权）；controller/tablehandle 接口只传当前主体与请求。后台从发布原件读取，不使用需浏览器上传的临时 ID。提取现有布局算法为纯函数包，由 Node worker 计算工作表地址、插入区和写入值，Go 复用 column_report.go 中 Excelize 部件并为纵向行组等布局补齐写入适配。转换快照前将 snapshot.mjs 的 DOMParser 主题解析隔离为 XML→色板输入；保留浏览器包装，后台无 DOM。两条链路跑同一真实工作簿比对值、公式、合并、样式和签字栏，不达标的布局不得发布。任务后台运行不依赖浏览器、AI 或 IndexedDB。

## 3. 数据库设计
以下为 PostgreSQL 增量迁移，应用生成文本 UUID；保留 report_template、report_run 及原迁移。自动结果仍写 report_run；新增表只承载调度、授权索引、不可变材料与业务状态。时间列存绝对时点，界面按上海时区显示。
```sql
CREATE TABLE auto_release (
 id text PRIMARY KEY, template_code text NOT NULL, template_version integer NOT NULL,
 rules jsonb NOT NULL, original bytea NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE auto_schedule (
 template_code text PRIMARY KEY, release_id text NOT NULL REFERENCES auto_release,
 enabled boolean NOT NULL, next_at timestamptz NOT NULL, version integer NOT NULL DEFAULT 1);
CREATE INDEX auto_due ON auto_schedule(next_at) WHERE enabled;
CREATE TABLE auto_job (
 id text PRIMARY KEY, release_id text NOT NULL REFERENCES auto_release,
 scheduled_at timestamptz NOT NULL, start_at timestamptz NOT NULL, end_at timestamptz NOT NULL,
 generation integer NOT NULL, parent_id text, state text NOT NULL, lease_until timestamptz,
 fence bigint NOT NULL DEFAULT 0, request_key text UNIQUE, diagnostic jsonb,
 UNIQUE(release_id,scheduled_at,generation));
CREATE TABLE auto_input (
 job_id text REFERENCES auto_job, seq bigint NOT NULL, group_key text,
 factory text, line text, payload jsonb NOT NULL, PRIMARY KEY(job_id,seq));
CREATE INDEX auto_input_group ON auto_input(job_id,group_key,seq);
CREATE TABLE auto_item (
 job_id text REFERENCES auto_job, group_key text NOT NULL, dims jsonb NOT NULL,
 state text NOT NULL, error text, run_code text UNIQUE, reviewed_by text, reviewed_at timestamptz,
 edit_version integer NOT NULL DEFAULT 1, PRIMARY KEY(job_id,group_key));
CREATE TABLE auto_scope (
 run_code text NOT NULL, kind text NOT NULL, value text NOT NULL,
 PRIMARY KEY(run_code,kind,value));
CREATE INDEX auto_scope_match ON auto_scope(kind,value,run_code);
```
rules 冻结 source、时间字段、dailyTime、windowHours、有效工厂清单、筛选默认值、拆表字段顺序和模板布局。diagnostic 保存缺数厂、无效记录数及错误类别；逐行异常可由 group_key 为空的输入定位。维度索引保存所属厂、线、品项和发布时的规则标识，不按结果名称做权限判断。大快照与原件不进入列表查询；本机 SQLite 手动模式不执行这些 PG 迁移。

## 4. Redis 设计
不创建 key，不设置 TTL。计划、认领、快照、重试以同一台账库为准；不设置双写缓存。无需 MQ，数据库任务状态就是恢复入口。

## 5. API 设计
沿用 /api/report-templates、/api/report-runs；下列路径相对于 /api。写端从会话取 actor，不接收客户端指定的核对人。
|方法／路径|请求|响应／行为|
|---|---|---|
|POST /automation/preview|templateCode、templateVersion、rules、scheduledAt|窗口、总数、组合与条数、缺失维度、样表|
|PUT /automation/schedules/{templateCode}|templateVersion、scheduleVersion、enabled、rules|releaseId、version、nextAt；首次 version=0|
|GET /automation/jobs/{id}|无|时窗、状态、异常、可见组合及重试结果|
|POST /automation/jobs/{id}/retry|失败组合列表|原 jobId，只消费失败项|
|POST /automation/jobs/{id}/recalculate|requestKey|新 jobId、parentId；同请求返回已建版本|
|GET /report-runs|原分页＋factory、line、rule、product、reviewState、日期|授权过滤后的 items、total|
|GET /automation/results/{code}|无|冻结条件、归属、工作簿版本、来源明细分页入口|
|GET /automation/results/{code}/rows|page、pageSize|该组冻结行、total|
|PUT /automation/results/{code}/workbook|editVersion、snapshot|新 editVersion；仍待核对|
|POST /automation/results/{code}/confirm|editVersion|已核对、actor、时间、新版本|
|GET /automation/results/{code}/export|editVersion|该版本当前保存快照导出的 XLSX；版本已变则 409|
无效规则或不支持的布局返 422，登录缺失 401，无权限 403，资源不存在 404，版本冲突 409。权限同时保护原台账读写入口，不能仅在新页面隐藏按钮。

## 6. 核心流程
```text
到期：锁住到期计划；按 next_at 创建 generation=0 的任务并推进 next_at；一起提交。
取数：从 scheduled_at 倒推 N 小时，在同一只读快照按稳定主键分页取 [start,end)。
分组：按字段顺序编码有类型的值数组再取 SHA-256；保留原维度以验证相等。
冻结：完整快照可见后创建各组工作项；记录覆盖范围减实际命中厂的差集。
生成：只读该组冻结行；完整校验后渲染。短事务同时写 report_run、auto_scope 并关联工作项。
核对：按范围读取；保存只改工作簿；确认基于当前保存版本且记录主体和时间。
```
普通重试复用冻结输入，源取数尚未成功则从头建立快照；迟到重算固定原窗口与发布版，读取新源快照。详情并排读取父、子任务同一 group_key 的保存结果，按 Sheet＋格地址显示值差异，并区分新增／消失组合。停用取消未来触发，重新启用从下一个未来时刻开始。

## 7. 并发与一致性
调度使用 FOR UPDATE SKIP LOCKED；唯一键保证计划时点不重复建任务。worker 领取租约时递增 fence；续租及完成更新带 fence 条件，失效 worker 不能提交。单任务串行处理各组、任务间并发，绝不在渲染时长持事务。人工保存和确认使用 edit_version CAS；确认后禁止原版编辑，重算另存。job generation 由锁定原任务后分配。配置停用与发布使用 scheduleVersion CAS。

## 8. 异常与边界处理
筛选字段只认服务端元数据白名单，取值参数化；未知时间类型、缺绑定、不可达数据源、工厂范围缺失均不得启用。查询失败归任务错误；只有源扫描完成才判断缺数。缺维度隔离源行；重复目标格使本组失败，不影响成功组。单元格包含自由文本按文本写入，不升级成公式。按任一涉及产线可查，但多厂结果只向拥有全部涉及厂权限者开放。日志只存 jobId、阶段、耗时、计数与错误码，不写业务行内容。

## 9. 扩展性与投产验证
先迁移和部署关闭的功能，再用真实模板影子生成，与手动输出逐格对照，最后按厂启用。回退只停调度，保留历史台账和人工快照。测试包含跨天半开窗口、8/9 张、同厂双线、动态列冲突、源中断、重试撞车、并发核对、越权下载及旧本机报表。监测计划延迟、缺数厂数、成功／失败组合、渲染耗时、冲突数；现场确认数据量和到数时刻后制定告警阈值。外部事件及生产日以后作为新触发／窗口策略接入，不改分组器。
