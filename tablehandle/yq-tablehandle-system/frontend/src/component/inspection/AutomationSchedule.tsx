import { useContext, useEffect, useRef, useState } from 'react';
import { Alert, Button, Form, Input, InputNumber, Select, Space, Tabs, Tag } from 'antd';
import { FETCH_URLS } from '../../config.url.tablehandle';
import { RequestContext } from '../../service';
import { loadTemplate, type ArchivePage } from '../../services/reportLedger';
import type { TemplateDraft } from '../../services/templateStore';
import type { SourceMeta } from '../../services/inspectionStore';
import { openSheets } from '../../utils/templateSheet';
import { automationSheets, type RuleSheet } from '../../utils/automationSheets';
import AutomationResults from './AutomationResults';
import { resultFactoryCatalog } from './resultFactoryCatalog';
import { DiscoverySummary, type Discovery } from './DiscoverySummary';
import AutomationJobs from './AutomationJobs';

const base = FETCH_URLS.automation;
const factoryField = 'factory_code';
type Principal = { name: string; manage: boolean; factories: string[] };
type Rules = { replayMonth?:string; frequency?:string; weekday?:number; take?:number; timeField: string; factories: string[]; splitFields: string[]; sheets: RuleSheet[]; filters: { key: string; value: string }[] };
type Schedule = { enabled: boolean; scheduleVersion: number; nextAt: string; dailyTime: string; windowHours: number; rules: Rules };
type Preview = {
 discovery?: Discovery;
  from: string;
  until: string;
  matched: number;
  groups: { dimensions: string[]; count: number }[];
  coverage: Record<string, { Matched: number; Included: number; Invalid: number }>;
  sample: string | null;
};

const dateTime = (value: string) => new Date(value).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai', hour12: false });

export default function AutomationSchedule({ resultsOnly = false }: { resultsOnly?: boolean }) {
  const request = useContext(RequestContext);
  const [actor, setActor] = useState<Principal>();
  const [templateSearch,setTemplateSearch]=useState('');
  const [templates, setTemplates] = useState<ArchivePage['items']>([]);
  const [source, setSource] = useState<SourceMeta>();
  const [template, setTemplate] = useState<TemplateDraft>();
  const [schedule, setSchedule] = useState<Schedule>();
  const [sheets, setSheets] = useState<RuleSheet[]>([]);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let active = true;
    void request<Principal>(`${base}/access`).then(principal => { if (active) setActor(principal); }, () => undefined);
    return () => { active = false; };
  }, [request]);
  useEffect(() => {
    if (resultsOnly || !actor?.manage) return;
    let active = true;
    void request<SourceMeta>('/api/inspections/meta', {}).then(meta => {
      if (active) setSource(meta);
    }, reason => { if (active) setError(String(reason.message ?? reason)); });
    return () => { active = false; };
  }, [actor, request, resultsOnly]);

  useEffect(() => {
    if (!actor?.manage || resultsOnly) return;
    let active = true;
    const timer=window.setTimeout(()=>{
      const params=new URLSearchParams({page:'1', pageSize:'100', name:templateSearch});
      void request<ArchivePage>(FETCH_URLS.templates+'?'+params).then(page=>{
        if(active) setTemplates(page.items);
      }, reason=>{if(active) setError(String(reason.message ?? reason));});
    },templateSearch ? 150 : 0);
    return ()=>{active=false;window.clearTimeout(timer);};
  },[actor,request,resultsOnly,templateSearch]);

  async function chooseTemplate(id: string) {
    setBusy(true);
    setError('');
    setTemplate(undefined);
    try {
      const [draft, result] = await Promise.all([
        loadTemplate(request, id), request<{ schedule: Schedule | null }>(`${base}/schedules/${encodeURIComponent(id)}`),
      ]);
      const views = await openSheets(draft.original);
      setSheets(automationSheets(draft, views));
      setSchedule(result.schedule ?? undefined);
      setTemplate(draft);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  }

  return <section className="desk-panel" aria-label={resultsOnly ? "自动生成记录" : "自动巡检计划"}>
    <h2>{resultsOnly ? "报表记录" : "自动巡检计划"}</h2>
    {error && <Alert type="error" showIcon message={error} />}
    {!actor ? <Form layout="vertical" onFinish={({ token }) => {
      setError('');
      setBusy(true);
      void request<Principal>(`${base}/session`, { token }).then(setActor, reason => setError(String(reason.message ?? reason))).finally(() => setBusy(false));
    }}>
      <Form.Item name="token" label="自动巡检访问密钥" rules={[{ required: true, message: '请输入访问密钥' }]}>
        <Input.Password autoComplete="current-password" />
      </Form.Item>
      <Button type="primary" htmlType="submit" loading={busy}>登录自动巡检</Button>
    </Form> : <>
      <p>{actor.name} · 授权工厂 {actor.factories.join('、')}</p>
      {actor.manage && !resultsOnly ? <Tabs items={[{ key: 'schedule', label: '计划配置', children: <>
        {source && <p aria-label="固定巡检数据源">数据源 <code>{source.id}</code>，由系统统一接入。</p>}
        <Form layout="vertical"><Form.Item required label="选择已保存模板">
          <Select aria-required="true" aria-label="选择已保存模板" showSearch onSearch={setTemplateSearch} optionFilterProp="label" disabled={busy} onChange={(id: string) => void chooseTemplate(id)}
            options={templates.filter(row=>!row.classification||row.filterStatus==='fixed').map(row => ({ value: row.id, label: `${row.name}${row.classification ? `（${row.classification.value}）` : ''} · V${row.version}` }))} />
        </Form.Item></Form>
        {template && source && <PlanForm key={template.id} actor={actor} draft={template} fields={source.fields} sheets={sheets} initial={schedule} />}
        {template && <AutomationJobs key={template.id} templateId={template.id} />}
      </> }, { key: 'results', label: '生成结果', children: <AutomationResults canDelete={actor.manage} factories={actor.factories} /> }]} />
        : <AutomationResults canDelete={actor.manage} factories={actor.factories} />}
    </>}
  </section>;
}

function PlanForm({ actor, draft, fields, sheets, initial }: {
  actor: Principal; draft: TemplateDraft; fields: SourceMeta['fields']; sheets: RuleSheet[]; initial?: Schedule;
}) {
  const request = useContext(RequestContext);
  const [schedule, setSchedule] = useState(initial);
  const [timeField, setTimeField] = useState(initial?.rules.timeField ?? 'pkg_plan_start_time');
  const [dailyTime, setDailyTime] = useState(initial?.dailyTime ?? '02:30');
  const [windowHours, setWindowHours] = useState<number | null>(initial?.windowHours ?? 24);
  const [frequency,setFrequency]=useState(initial?.rules.frequency??'daily');
  const [weekday,setWeekday]=useState(initial?.rules.weekday??1);
  const [replayMonth,setReplayMonth]=useState(initial?.rules.replayMonth??'');
  const [take,setTake]=useState(initial?.rules.take??20);
  const [factories, setFactories] = useState(initial?.rules.factories ?? []);
  const [splitFields, setSplitFields] = useState(initial?.rules.splitFields.filter(key => key !== factoryField) ?? []);
  const [preview, setPreview] = useState<Preview>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const filters = (draft.filterFields ?? []).flatMap(key => {
    const value = draft.defaults?.[key];
    return value && (draft.classification || key !== timeField) ? [{key,value}] : [];
  });
  if (draft.classification) filters.push(...(draft.classification.conditions ?? [draft.classification]).map(({key,value})=>({key,value})));
  const path = `${base}/schedules/${encodeURIComponent(draft.id)}`;
  const coveredFactories = factories.length ? factories : actor.factories;
  const ready = Boolean(draft.version && sheets.length && dailyTime && windowHours && coveredFactories.length && timeField);
  const requestKey = useRef('');
  const [manualJob,setManualJob] = useState('');
  async function act(action: 'trigger' | 'preview'  | 'publish' | 'disable') {
    setBusy(true);
    setError('');
    try {
      const rules = { timeField, frequency, weekday, replayMonth, take, factories: coveredFactories, splitFields: draft.splitFields?.length ? draft.splitFields : [factoryField, ...splitFields], sheets, filters };
      const input = { templateCode: draft.id, templateVersion: draft.version, scheduleVersion: schedule?.scheduleVersion ?? 0,
        dailyTime, windowHours, enabled: action !== 'disable', rules };
      if (action === 'trigger') {
        requestKey.current ||= crypto.randomUUID();
        const job=await request<{id:string}>(base+'/trigger',{...input,requestKey:requestKey.current});
        requestKey.current='';setManualJob(job.id);
      } else if (action === 'preview') {
        setPreview(await request<Preview>(`${base}/preview`, input));
      } else {
        await request(path, input, undefined, 'put');
        setSchedule((await request<{ schedule: Schedule }>(path)).schedule);
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  }
  return <>
    {!sheets.length && <Alert type="warning" showIcon message="请先在模板校对中配置并保存动态列或纵向明细区。" />}
    {error && <Alert type="error" showIcon message={error} />}
    <Form layout="vertical">
      <h3>生成周期</h3>
      <Form.Item required label="频率"><Select aria-required="true" aria-label="频率" value={frequency} options={[{label:'每天',value:'daily'},{label:'每 12 小时',value:'halfDay'},{label:'每周',value:'weekly'}]} onChange={value=>{setFrequency(value);setPreview(undefined)}}/></Form.Item>
      {frequency==='weekly' && <Form.Item required label="触发星期"><Select aria-required="true" aria-label="触发星期" value={weekday} options={['日','一','二','三','四','五','六'].map((day,value)=>({label:'星期'+day,value}))} onChange={value=>{setWeekday(value);setPreview(undefined)}}/></Form.Item>}
      <Form.Item required label="取数时间字段"><Select aria-required="true" aria-label="取数时间字段" value={timeField} onChange={value => { setTimeField(value); setPreview(undefined); }}
        options={fields.filter(field => field.key !== 'stat_date' && (field.key.endsWith('_time') || field.key.endsWith('_at')))
          .map(field => ({ value: field.key, label: field.label }))} /></Form.Item>
      <Space wrap>
        <Form.Item required label="触发时刻（北京时间）"><Input aria-required="true" aria-label="每天触发时刻" type="time" step={60}
          value={dailyTime} onChange={event => { setDailyTime(event.target.value); setPreview(undefined); }} /></Form.Item>
        {!replayMonth && <Form.Item required label="取触发前小时数"><InputNumber aria-required="true" aria-label="取触发前小时数" min={1} precision={0} value={windowHours}
          onChange={value => { setWindowHours(value); setPreview(undefined); }} /></Form.Item>}
        <Form.Item label="历史回放月份（留空按触发时间取数）"><Input type="month" aria-label="历史回放月份" value={replayMonth} onChange={e=>{setReplayMonth(e.target.value);setPreview(undefined)}}/></Form.Item>
        <Form.Item required label="每次截取条数"><InputNumber aria-required="true" aria-label="每次截取条数" min={1} max={20} precision={0} value={take} onChange={n=>{setTake(n??20);setPreview(undefined)}}/></Form.Item>
      </Space>
      <Form.Item label="覆盖工厂"><Select allowClear showSearch optionFilterProp="label" placeholder="全部工厂" aria-label="覆盖工厂" mode="multiple" value={factories}
        options={actor.factories.map(value => ({ value, label: resultFactoryCatalog[value] ? `${resultFactoryCatalog[value].name}（${value}）` : value }))} onChange={values => { setFactories(values); setPreview(undefined); }} /></Form.Item>
      {draft.splitFields?.length ? <p>拆表字段：{draft.splitFields.map(key=>draft.fieldLabels?.[key] ?? key).join(' / ')}</p> : <Form.Item label="附加拆表字段" extra="每张结果表固定属于一家工厂。可加选品项、产线等字段。">
        <Select aria-label="附加拆表字段" mode="multiple" showSearch optionFilterProp="label" value={splitFields}
          options={fields.filter(field => field.key !== factoryField && field.key !== 'sku_names')
            .map(field => ({ value: field.key, label: field.key === 'sku_codes' ? '产品 SKU 编码（每个品项分别出表）' : field.label }))}
          onChange={values => { setSplitFields(values); setPreview(undefined); }} /></Form.Item>}
      <p>模板默认筛选：{filters.length ? filters.map(item => `${draft.fieldLabels?.[item.key] ?? item.key} = ${item.value}`).join('、') : '未设置'}</p>
      <Space wrap>
        <Button loading={busy} disabled={!ready} onClick={() => void act('preview')}>预览下一次取数</Button>
        <Button disabled={!ready || busy} onClick={()=>void act('trigger')}>立即触发</Button>
        <Button type="primary" aria-label="发布并启用" loading={busy} disabled={!ready || busy} onClick={() => void act('publish')}>发布并启用</Button>
        {schedule?.enabled && <Button loading={busy} onClick={() => void act('disable')}>停用计划</Button>}
      </Space>
    </Form>
    {manualJob && <p role="status">手动批次已登记 {manualJob}</p>}
    {schedule && <p role="status"><Tag color={schedule.enabled ? 'green' : 'default'}>{schedule.enabled ? '已启用' : '已停用'}</Tag>
      计划版本 {schedule.scheduleVersion}{schedule.enabled && ` · 下次 ${dateTime(schedule.nextAt)}`}</p>}
    {preview && <section aria-label="自动取数预览"><h3>取数预览</h3>{preview.discovery && <DiscoverySummary data={preview.discovery}/>}
      <p>{dateTime(preview.from)} 至 {dateTime(preview.until)}（不含结束时刻） · {preview.matched} 条记录 · {preview.groups.length} 张结果表</p>
      <ol>{preview.groups.map(group => <li key={JSON.stringify(group.dimensions)}>{group.dimensions.join(' / ')} · {group.count} 条</li>)}</ol>
      <ol>{Object.entries(preview.coverage).map(([factory, coverage]) => <li key={factory}>{factory} · {coverage.Matched === 0
        ? '无匹配数据，待核实' : `命中 ${coverage.Matched}，入表 ${coverage.Included}，异常 ${coverage.Invalid}`}</li>)}</ol>
      {preview.sample && <Button href={`data:application/vnd.openxmlformats-officedocument.spreadsheetml.sheet;base64,${preview.sample}`} download="巡检预览.xlsx">下载样表</Button>}
    </section>}
  </>;
}
