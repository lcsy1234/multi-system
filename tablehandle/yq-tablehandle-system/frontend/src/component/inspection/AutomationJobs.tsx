import { rowNumberColumn } from './rowNumberColumn';
import { useContext, useEffect, useRef, useState } from 'react';
import { Alert, Button, Drawer, Popconfirm, Space, Table, Tag } from 'antd';
import { FETCH_URLS } from '../../config.url.tablehandle';
import { RequestContext } from '../../service';

import { DiscoverySummary, type Discovery } from './DiscoverySummary';

const base = FETCH_URLS.automation;
const status: Record<string, string> = { PENDING: '待执行', READING: '取数中', READY: '待生成', RUNNING: '生成中',
  DONE: '完成', PARTIAL: '部分失败', FAILED: '生成失败', SOURCE_FAILED: '取数失败' };
const kinds: Record<string, string> = { added: '本次新增组合', removed: '本次已无该组合', pending: '重算尚未完成',
  unavailable: '该组合缺少可对照的工作簿', same: '单元格值一致', changed: '单元格值有变化' };
const formatTime = (value: string) => new Date(value).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai', hour12: false });
const getError = (error: unknown) => error instanceof Error ? error.message : String(error);
const comparePath = (id: string) => `${base}/jobs/${encodeURIComponent(id)}/compare`;

type Job = {
  id: string; parentId?: string; generation: number; plannedAt: string; from: string; until: string; state: string;
  summary?: { error?:string; discovery?:Discovery; coverage?: Record<string, { Matched: number; Included: number; Invalid: number }> };
};
type Group = { groupKey: string; factory: string; dimensions: string[] };
type Cell = { sheet: string; address: string; before: string; after: string };
type Comparison = { kind: string; total: number; cells: Cell[] };

export default function AutomationJobs({ templateId }: { templateId: string }) {
  const request = useContext(RequestContext);
  const [jobPage, setJobPage] = useState(1);
  const [jobs, setJobs] = useState<Job[]>();
  const [compare, setCompare] = useState<Job>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const requestKeys = useRef(new Map<string, string>());
  async function reload() {
    setJobs((await request<{ items: Job[] }>(`${base}/schedules/${encodeURIComponent(templateId)}/jobs`)).items);
  }
  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError('');
    setNotice('');
    try { await action(); }
    catch (error) { setError(getError(error)); }
    finally { setBusy(false); }
  }
  async function replay(job: Job, operation: 'retry' | 'recalculate') {
    const path = `${base}/jobs/${encodeURIComponent(job.id)}/${operation}`;
    if (operation === 'recalculate') {
      const key = requestKeys.current.get(job.id) ?? crypto.randomUUID();
      requestKeys.current.set(job.id, key);
      await request(path, { requestKey: key });
      requestKeys.current.delete(job.id);
      setNotice('重算任务已登记，原报表仍可查看。');
    } else {
      await request(path, {});
      setNotice('失败任务已重新排队。');
    }
    await reload();
  }
  return <section aria-label="自动任务历史">
    <h3>任务历史</h3>
    {error && <Alert type="error" showIcon message={error} />}
    {notice && <p role="status">{notice}</p>}
    <Button loading={busy} onClick={() => void run(reload)}>{jobs ? '刷新任务历史' : '查看任务历史'}</Button>
    {jobs && <Table<Job> size="small" loading={busy} rowKey="id" dataSource={jobs} pagination={{ current: jobPage, pageSize: 10, showSizeChanger: false, onChange: setJobPage }}
      expandable={{ expandedRowRender: job => <>
        <p>执行窗口 {formatTime(job.from)} 至 {formatTime(job.until)}（不含结束时刻）</p>
        {job.summary?.discovery && <DiscoverySummary data={job.summary.discovery}/>}
        {job.summary?.error && <Alert type="error" message={job.summary.error}/>}
        {job.summary?.coverage && <ol>{Object.entries(job.summary.coverage).map(([factory, coverage]) => <li key={factory}>
          {factory} · {coverage.Matched === 0 ? '无匹配数据，待核实' : `命中 ${coverage.Matched}，入表 ${coverage.Included}，异常 ${coverage.Invalid}`}
        </li>)}</ol>}
      </> }}
      columns={[
        rowNumberColumn(jobPage, 10),
        { title: '原计划时点', render: (_, job) => formatTime(job.plannedAt) },
        { title: '批次', render: (_, job) => job.generation === 0 ? '首次生成' : `重算 ${job.generation}` },
        { title: '状态', render: (_, job) => <Tag>{status[job.state] ?? job.state}</Tag> },
        { title: '操作', render: (_, job) => <Space>
          {['SOURCE_FAILED', 'PARTIAL', 'FAILED'].includes(job.state) && <Button size="small" disabled={busy}
            onClick={() => void run(() => replay(job, 'retry'))}>重试失败</Button>}
          {['DONE', 'PARTIAL', 'FAILED'].includes(job.state) && <Popconfirm title="按原窗口重新取数并另起批次？"
            okText="确认重算" cancelText="取消" onConfirm={() => void run(() => replay(job, 'recalculate'))}>
            <Button size="small" disabled={busy}>迟到数据重算</Button>
          </Popconfirm>}
          {job.parentId && <Button size="small" onClick={() => setCompare(job)}>查看组合对照</Button>}
        </Space> },
      ]} />}
    <Drawer title="重算组合对照" width="min(900px, 95vw)" visible={!!compare} onClose={() => setCompare(undefined)} destroyOnClose>
      {compare && <ComparisonGroups key={compare.id} jobId={compare.id} />}
    </Drawer>
  </section>;
}

function ComparisonGroups({ jobId }: { jobId: string }) {
  const request = useContext(RequestContext);
  const [page, setPage] = useState(1);
  const [groups, setGroups] = useState<{ items: Group[]; total: number }>();
  const [selected, setSelected] = useState<Group>();
  const [error, setError] = useState('');
  useEffect(() => {
    let active = true;
    void request<{ items: Group[]; total: number }>(`${comparePath(jobId)}?page=${page}`).then(value => {
      if (active) { setGroups(value); setError(''); }
    }, error => { if (active) setError(getError(error)); });
    return () => { active = false; };
  }, [request, jobId, page]);
  return <>
    {error && <Alert type="error" showIcon message={error} />}
    <Table<Group> size="small" loading={!groups && !error} rowKey="groupKey" dataSource={groups?.items ?? []}
      pagination={{ current: page, pageSize: 20, total: groups?.total ?? 0, onChange: setPage }}
      columns={[
        rowNumberColumn(page, 20),
        { title: '工厂', dataIndex: 'factory' },
        { title: '拆表组合', render: (_, group) => group.dimensions.join(' / ') },
        { title: '操作', render: (_, group) => <Button type="link" onClick={() => setSelected(group)}>对照此组合</Button> },
      ]} />
    {selected && <WorkbookComparison key={selected.groupKey} jobId={jobId} groupKey={selected.groupKey} />}
  </>;
}

export function WorkbookComparison({ jobId, groupKey }: { jobId: string; groupKey: string }) {
  const request = useContext(RequestContext);
  const [cellPage, setCellPage] = useState(1);
  const [comparison, setComparison] = useState<Comparison>();
  const [error, setError] = useState('');
  useEffect(() => {
    let active = true;
    void request<Comparison>(`${comparePath(jobId)}/${encodeURIComponent(groupKey)}`).then(value => {
      if (active) setComparison(value);
    }, error => { if (active) setError(getError(error)); });
    return () => { active = false; };
  }, [request, jobId, groupKey]);
  if (error) return <Alert type="error" showIcon message={error} />;
  if (!comparison) return <p>正在读取工作簿差异…</p>;
  return <section aria-label="单元格差异">
    <p>{kinds[comparison.kind] ?? comparison.kind}{comparison.total > 0 && ` · 共 ${comparison.total} 处`}</p>
    {comparison.cells.length > 0 && <Table<Cell> size="small" rowKey={cell => JSON.stringify([cell.sheet, cell.address])}
      dataSource={comparison.cells} pagination={{ current: cellPage, pageSize: 10, showSizeChanger: false, onChange: setCellPage }} columns={[
        rowNumberColumn(cellPage, 10),
        { title: '工作表', dataIndex: 'sheet' }, { title: '坐标', dataIndex: 'address' },
        { title: '之前', dataIndex: 'before' }, { title: '重算后', dataIndex: 'after' },
      ]} />}
    {comparison.total > comparison.cells.length && <p>此处展示前 {comparison.cells.length} 处差异。</p>}
  </section>;
}
