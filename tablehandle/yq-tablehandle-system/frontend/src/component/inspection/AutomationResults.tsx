import { useContext, useEffect, useState } from 'react';
import { Alert, Button, Drawer, Form, Input, Select, Space, Table, Tag } from 'antd';
import { FETCH_URLS } from '../../config.url.tablehandle';
import { RequestContext } from '../../service';
import { downloadFile } from '../../utils/download';
import OnlineWorkbook from './OnlineWorkbook';
import AutomationReviewWorkbook from './AutomationReviewWorkbook';
import { WorkbookComparison } from './AutomationJobs';

const base = `${FETCH_URLS.automation}/results`;
const size = 20;
const states: Record<string, string> = { PENDING_REVIEW: '待核对', CONFIRMED: '已确认', FAILED: '生成失败' };
const asBeijing = (value: string) => new Date(value).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai', hour12: false });
const errorText = (error: unknown) => error instanceof Error ? error.message : String(error);

type Result = {
  jobId: string;
  parentJobId?: string;
  groupKey: string;
  factory: string;
  lines?: string[] | null;
  products?: string[] | null;
  rules?: string[] | null;
  dimensions: string[];
  splitFields: string[];
  state: string;
  errorMessage?: string;
  hasWorkbook: boolean;
  templateName: string;
  templateVersion: number;
  plannedAt: string;
  generatedAt: string;
  from: string;
  until: string;
};

type ResultPage = { items: Result[]; total: number };
type SourcePage = { fields: string[]; rows: Record<string, string>[]; total: number };
type SourceRow = { index: number; values: Record<string, string> };
type Search = { line?: string; product?: string; rule?: string; date?: string };

const resultPath = (result: Result) => `${base}/${encodeURIComponent(result.jobId)}/${encodeURIComponent(result.groupKey)}`;

export default function AutomationResults({ factories }: { factories: string[] }) {
  const request = useContext(RequestContext);
  const [factory, setFactory] = useState<string>();
  const [state, setState] = useState<string>();
  const [search, setSearch] = useState<Search>({});
  const [page, setPage] = useState(1);
  const [revision, refresh] = useState(0);
  const [result, setResult] = useState<ResultPage>({ items: [], total: 0 });
  const [selected, setSelected] = useState<Result>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let active = true;
    const params = new URLSearchParams({ page: String(page) });
    if (factory) params.set('factory', factory);
    if (state) params.set('state', state);
    for (const [key, value] of Object.entries(search)) {
      if (value?.trim()) params.set(key, value.trim());
    }
    setBusy(true);
    setError('');
    void request<ResultPage>(`${base}?${params}`).then(value => {
      if (active) setResult(value);
    }, error => {
      if (active) setError(errorText(error));
    }).finally(() => { if (active) setBusy(false); });
    return () => { active = false; };
  }, [request, factory, state, search, page, revision]);
  return <section aria-label="自动报表结果">
    <h3>自动报表结果</h3>
    {error && <Alert type="error" showIcon message={error} />}
    <Form layout="inline" onFinish={values => { setSearch(values as Search); setPage(1); }}>
      <Form.Item label="工厂"><Select aria-label="结果工厂" allowClear style={{ minWidth: 145 }} value={factory}
        options={factories.map(value => ({ value, label: value }))} onChange={value => { setFactory(value); setPage(1); }} /></Form.Item>
      <Form.Item label="状态"><Select aria-label="结果状态" allowClear style={{ minWidth: 145 }} value={state}
        options={Object.entries(states).map(([value, label]) => ({ value, label }))} onChange={value => { setState(value); setPage(1); }} /></Form.Item>
      <Form.Item name="line" label="产线"><Input aria-label="结果产线编码" placeholder="输入产线编码" maxLength={128} allowClear /></Form.Item>
      <Form.Item name="product" label="产品品项"><Input aria-label="结果产品 SKU" placeholder="输入 SKU 编码" maxLength={128} allowClear /></Form.Item>
      <Form.Item name="rule" label="筛选规则"><Input aria-label="结果筛选规则" placeholder="模板名或筛选条件" maxLength={128} allowClear /></Form.Item>
      <Form.Item name="date" label="计划日期"><Input aria-label="结果计划日期" type="date" /></Form.Item>
      <Form.Item><Button type="primary" htmlType="submit">查询结果</Button></Form.Item>
      <Form.Item><Button onClick={() => refresh(value => value + 1)}>刷新结果</Button></Form.Item>
    </Form>
    <Table<Result> size="small" loading={busy} scroll={{ x: 'max-content' }} rowKey={row => `${row.jobId}/${row.groupKey}`} dataSource={result.items}
      pagination={{ current: page, pageSize: size, total: result.total, showSizeChanger: false, onChange: setPage }}
      columns={[
        { title: '模板', render: (_, row) => `${row.templateName} · V${row.templateVersion}` },
        { title: '工厂', dataIndex: 'factory' },
        { title: '产品品项', render: (_, row) => row.products?.join('、') || '—' },
        { title: '涉及产线', render: (_, row) => row.lines?.join('、') || '—' },
        { title: '筛选规则', render: (_, row) => row.rules?.join('；') || '—' },
        { title: '取数窗口（北京时间）', render: (_, row) => `${asBeijing(row.from)} 至 ${asBeijing(row.until)}` },
        { title: '计划时点（北京时间）', render: (_, row) => asBeijing(row.plannedAt) },
        { title: '首次生成（北京时间）', render: (_, row) => asBeijing(row.generatedAt) },
        { title: '状态', render: (_, row) => <Tag color={row.state === 'FAILED' ? 'red' : 'blue'}>{states[row.state] ?? row.state}</Tag> },
        { title: '操作', render: (_, row) => <Button type="link" onClick={() => setSelected(row)}>查看详情</Button> },
      ]} />
    <Drawer width="min(1120px, 96vw)" title={selected?.templateName} visible={!!selected} onClose={() => setSelected(undefined)} destroyOnClose>
      {selected && <ResultDetail key={resultPath(selected)} selection={selected} onChanged={() => refresh(value => value + 1)} />}
    </Drawer>
  </section>;
}

function ResultDetail({ selection, onChanged }: { selection: Result; onChanged: () => void }) {
  const request = useContext(RequestContext);
  const path = resultPath(selection);
  const [detail, setDetail] = useState<Result>();
  const [workbook, setWorkbook] = useState<Blob>();
  const [source, setSource] = useState<SourcePage>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [page, setPage] = useState(1);
  const [comparisonVisible, setComparisonVisible] = useState(false);
  useEffect(() => {
    let active = true;
    void request<Result>(path).then(row => { if (active) setDetail(row); }, reason => { if (active) setError(errorText(reason)); });
    return () => { active = false; };
  }, [request, path]);
  async function openWorkbook() {
    setError('');
    setBusy(true);
    try {
      const result = await request<{ workbook: string }>(`${path}/workbook`);
      setWorkbook(new Blob([Uint8Array.from(atob(result.workbook), char => char.charCodeAt(0))],
        { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }));
    } catch (reason) {
      setError(errorText(reason));
    } finally {
      setBusy(false);
    }
  }
  async function loadSource(current: number) {
    setError('');
    setBusy(true);
    try {
      setSource(await request<SourcePage>(`${path}/rows?page=${current}`));
      setPage(current);
    } catch (reason) {
      setError(errorText(reason));
    } finally {
      setBusy(false);
    }
  }
  return <>
    {error && <Alert type="error" showIcon message={error} />}
    {!detail ? !error && <p>正在加载报表详情…</p> : <>
      <p>工厂 {detail.factory} · 模板 V{detail.templateVersion} · {states[detail.state] ?? detail.state}</p>
      <p>取数窗口 {asBeijing(detail.from)} 至 {asBeijing(detail.until)}（不含结束时刻）</p>
      <p>拆表组合 {detail.dimensions.map((value, index) => `${detail.splitFields?.[index] ?? ''} ${value}`.trim()).join(' · ')}</p>
      {detail.lines?.length ? <p>涉及产线 {detail.lines.join('、')}</p> : null}
      {detail.products?.length ? <p>产品品项 {detail.products.join('、')}</p> : null}
      {detail.rules?.length ? <p>发布时筛选 {detail.rules.join('；')}</p> : null}
      {detail.errorMessage && <Alert type="error" showIcon message={detail.errorMessage} />}
      <Space wrap>
        {detail.hasWorkbook && <Button loading={busy} onClick={() => void openWorkbook()}>打开自动工作簿</Button>}
        {workbook && <Button onClick={() => {
          const url = URL.createObjectURL(workbook);
          downloadFile(url, `${detail.templateName}-${detail.factory}.xlsx`);
          window.setTimeout(() => URL.revokeObjectURL(url), 1000);
        }}>下载基准 XLSX</Button>}
        <Button loading={busy} onClick={() => void loadSource(1)}>查看本组来源</Button>
        {detail.parentJobId && <Button onClick={() => setComparisonVisible(value => !value)}>查看重算差异</Button>}
      </Space>
      {workbook && <OnlineWorkbook readonly readonlyTitle="自动报表预览" name={detail.templateName} file={workbook} />}
      {comparisonVisible && detail.parentJobId && <WorkbookComparison jobId={detail.jobId} groupKey={detail.groupKey} />}
      {detail.hasWorkbook && <AutomationReviewWorkbook path={path} name={detail.templateName} onChanged={() => {
        onChanged();
        void request<Result>(path).then(setDetail, reason => setError(errorText(reason)));
      }} />}
      {source && <Table<SourceRow> size="small" loading={busy} scroll={{ x: 'max-content' }}
        rowKey={(row) => String(row.index)} dataSource={source.rows.map((values, index) => ({ index, values }))}
        columns={source.fields.map(field => ({ title: field, render: (_, row) => row.values[field] ?? '' }))}
        pagination={{ current: page, pageSize: size, total: source.total, showSizeChanger: false, onChange: current => void loadSource(current) }} />}
    </>}
  </>;
}
