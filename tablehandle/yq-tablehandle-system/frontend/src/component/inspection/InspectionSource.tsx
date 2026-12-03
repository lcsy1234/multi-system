import { useEffect, useMemo, useState } from "react";
import { filePreview } from "../../services/inspectionFile";
import FieldSamples from "./FieldSamples";
import styles from "./InspectionSource.module.less";
import { AutoComplete, Button, DatePicker, Input, InputNumber, Select } from "antd";
import type { Moment } from 'moment';
import {
  currentSource, selectInspectionFile,
  displayValue, executionField, isTimeField, periodBounds, reportRecordLimit,
  inspectRecords, inspectionFilters, usesInspectionFile,
  readFilterChoices,
  type FilterChoice,
  type InspectionPeriod,
  type ExecutionRange,
  type InspectionRecord,
  type SourceMeta,
} from "../../services/inspectionStore";

import type { Classification } from "../../services/templateStore";
import type { SourceSelection } from "../../types/sourceSelection";

function periodOptions() {
  return (["不限", "当天", "本周", "本月", "本年"] as const).map(period => {
    const bounds = periodBounds(period);
    const last = bounds && new Date(Date.parse(bounds[1]) - 86400000).toISOString().slice(0,10);
    return <option key={period} value={period}>{bounds ? `${period}（${bounds[0]}${bounds[0] === last ? "" : ` 至 ${last}`}）` : period}</option>;
  });
}

export default function InspectionSource({
  onSelection, onSource, matrixMode, detailMode, take, onTake,
  previewRows, previewBindings, filterFields, onFiltersChange, templateId, defaults, onSaveFilters, classification,
}: {
  onSource: (source:SourceMeta)=>void;
  matrixMode: boolean;
  detailMode: boolean;
  take?:number|null;
  onTake?:(value:number|null)=>void;
  onSelection: (selection?: SourceSelection) => void;
  previewRows: InspectionRecord[];
  previewBindings: { key: string; field: string; location: string }[];
  filterFields: string[];
  onFiltersChange: (fields: string[]) => void;
  templateId?: string;
  classification?: Classification;
  defaults?:Record<string,string>;
  onSaveFilters?:(values:Record<string,string>)=>Promise<void>;
}) {
  const [filterNotice, setFilterNotice] = useState('');
  const [savingFilters, setSavingFilters] = useState(false);
  async function saveFilters() {
    if (!onSaveFilters || savingFilters) return;
    setSavingFilters(true);
    setFilterNotice('');
    try {
      await onSaveFilters(Object.fromEntries(filterFields.filter(key => values[key]).map(key => [key, values[key]])));
      setFilterNotice('筛选项已保存');
    } catch (error) {
      setFilterNotice(error instanceof Error ? error.message : '保存筛选项失败，请重试');
    } finally {
      setSavingFilters(false);
    }
  }
  const [opening, setOpening] = useState(false);
  const [values, setValues] = useState<Record<string, string>>({});
  const [period, setPeriod] = useState<InspectionPeriod | '自定义'>("不限");
  const [range,setRange] = useState<ExecutionRange>();
  const [dates,setDates] = useState<[Moment,Moment] | null>(null);
  const [withTime,setWithTime] = useState(false);
  const [choices, setChoices] = useState<Record<string, FilterChoice[]>>({});
  const [search, setSearch] = useState("");
  const [keyword, setKeyword] = useState("");
  const [source, setSource] = useState<SourceMeta>(),
    [error, setError] = useState("");
  const [result, setResult] = useState<{
      rows: InspectionRecord[];
      count: number;
    }>(),
    [sample, setSample] = useState(0);
  const [confirmed, setConfirmed] = useState("");
  useEffect(() => { setValues(defaults ?? {}); }, [templateId, source?.id, defaults]);
  useEffect(() => { setFilterNotice(''); setPeriod("不限"); setRange(undefined); setDates(null); setKeyword(""); }, [templateId, source?.id]);
  useEffect(() => {
    setChoices({});
    const categorical = filterFields.filter(key => !isTimeField(key));
    if (!source || !categorical.length) return;
    const controller = new AbortController();
    const timer = window.setTimeout(() => readFilterChoices(categorical, search, controller.signal).then(next => {
      if (!controller.signal.aborted) setChoices(next);
    }).catch(() => { if (!controller.signal.aborted) setError("筛选候选值读取失败，仍可手填筛选值。"); }), search ? 150 : 0);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [source, filterFields, search]);
  useEffect(() => {
    let live = true;
    if (filePreview) return;
    currentSource()
      .then((meta) => {
        if (live) {setSource(meta); onSource(meta);}
      })
      .catch(reason => {
        if (live) setError(reason.message || "无法连接巡检数据源");
      });
    return () => {
      live = false;
    };
  }, [onSource]);
  const fixedFilters = useMemo(() => classification
    ? [...inspectionFilters("不限", Object.keys(defaults ?? {}), defaults ?? {}, "").filters, ...(classification.conditions ?? [classification]).map(({key,value})=>({key,value}))]
    : [], [classification, defaults]);
  const incompleteRange = period === '自定义' && !range;
  const effectivePeriod = period === '自定义' ? range ?? '不限' : period;
  const loadRows = (limit:number,offset=0) => inspectRecords(effectivePeriod,filterFields,values,undefined,keyword,undefined,limit,offset,fixedFilters);
  const queryRow = (key:string,value:string,limit=reportRecordLimit,offset=0) => inspectRecords(effectivePeriod,filterFields,values,undefined,keyword,{key,value},limit,offset,fixedFilters);
  useEffect(() => {
    let live = true;
    setResult(undefined);
    setSample(0);
    setConfirmed("");
    onSelection(undefined);
    const controller = new AbortController();
    const timer = window.setTimeout(() => {
      if (!source || incompleteRange) return;
      inspectRecords(effectivePeriod, filterFields, values, controller.signal, keyword, undefined, undefined, undefined, fixedFilters)
        .then((next) => {
          if (live) {
            setResult(next);
            onSelection({
              meta: source, rows:next.rows, queryRow, loadRows,
              appliedQuery: inspectionFilters(effectivePeriod,filterFields,values,keyword,fixedFilters),
              query: usesInspectionFile() ? undefined : inspectionFilters(effectivePeriod,filterFields,values,keyword,fixedFilters),
              row: next.count === 1 ? next.rows[0] : undefined,
              count: next.count,
            });
          }
        })
        .catch(() => {
          if (live) setError("无法读取巡检记录，请重试");
        });
    }, filterFields.length || keyword ? 150 : 0);
    return () => {
      live = false;
      clearTimeout(timer);
      controller.abort();
    };
  }, [source, effectivePeriod, incompleteRange, onSelection, filterFields, values, keyword, fixedFilters]);
  const record = result?.rows[onTake ? 0 : sample];
  const taskNameIndex = source?.fields.findIndex(field => field.key === "task_name") ?? -1;
  const parts = classification?.conditions ?? (classification ? [classification] : []);
  const isClassificationField = (field: string) => parts.some(({key})=>field===key || field===(key==='sku_codes'?'sku_names':key.replace(/_code$/, '_name')));
  const available = (source?.fields ?? []).filter(field=>!isClassificationField(field.key));
  const unused = available.filter(field => !filterFields.includes(field.key));
  const nextField = unused.find(field => !isTimeField(field.key) && field.key !== "task_code") ?? unused[0];
  function addFilter(key: string) {
    setFilterNotice('');
    onFiltersChange([...filterFields, key]);
  }
  function replaceFilter(oldKey: string, newKey?: string) {
    setValues(previous => {
      const updated = { ...previous };
      delete updated[oldKey];
      return updated;
    });
    setFilterNotice('');
    onFiltersChange(filterFields.flatMap(key => key !== oldKey ? [key] : newKey ? [newKey] : []));
  }
  return (
    <section aria-label="巡检数据源">
      <h2><small aria-hidden="true">02</small>巡检数据源</h2>
      {filePreview ? <>
        <p className="desk-caption">选择本机的 inspection.sqlite，在当前浏览器中筛选和搜索巡检记录。</p>
        {!source && <label>选择巡检数据库 <input type="file" accept=".sqlite,.sqlite3,.db" disabled={opening} onChange={async event => {
          const file = event.target.files?.[0];
          event.target.value = "";
          if (!file) return;
          setOpening(true); setError("");
          try { const meta = await selectInspectionFile(file); setSource(meta); onSource(meta); }
          catch { setError("无法打开该文件，请选用包含巡检明细表的 SQLite 数据库。"); }
          finally { setOpening(false); }
        }} /></label>}
        {opening && <p role="status">正在读取巡检数据库…</p>}
      </> : <p className="desk-caption">系统自动读取巡检 ADS 数据。可按时间、工厂和模板筛选项查询。</p>}
      {error && <p role="alert">{error}</p>}
      {source && (
        <>
          <p>
            {source.name} · <span>共 {source.count} 条巡检记录</span>
          </p>
          <section aria-label="变量筛选" className={styles.sourceFilters}>
            <h4>ADS 数据筛选</h4>
            {classification && <p>分类条件 · {source.fields.find(field=>field.key===classification.key)?.label ?? classification.key}：{classification.label}（{classification.value}）</p>}
            <div className={styles.sourceColumns}>
              <div>
                <div className={styles.filterBar}>
                <label>巡检执行时间范围（{executionField}）
                  <select value={period} onChange={event => setPeriod(event.target.value as typeof period)}>
                    {periodOptions()}<option>自定义</option>
                  </select>
                </label>
                {period === '自定义' && <div className={styles.filterRow}>
                  <DatePicker.RangePicker value={dates} showTime={withTime} format={withTime ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD'}
                    placeholder={['开始时间','结束时间']} onChange={next=>{
                      const start=next?.[0], end=next?.[1];
                      setDates(start && end ? [start,end] : null);
                      const format=withTime ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD';
                      setRange(start && end ? {start:start.format(format),end:end.clone().add(1,withTime ? 'second' : 'day').format(format)} : undefined);
                    }} />
                  <label><input type="checkbox" checked={withTime} onChange={event=>{setWithTime(event.target.checked);setRange(undefined);setDates(null);}} /> 精确到秒</label>
                  {incompleteRange && <span>请选择开始和结束时间。</span>}
                </div>}
                <label>搜索预览记录
                  <Input type="search" value={keyword} onChange={event => setKeyword(event.target.value)} placeholder="输入任务编码或任务名称，支持部分匹配" />
                </label>
                {onTake && <label>本次截取条数 <InputNumber aria-label="本次截取条数" value={take} onChange={onTake} min={1} precision={0} /></label>}
                </div>
                <p>{available.length ? "时间字段按北京时间选择范围，本周为周一至周日；其他字段可搜索名称或编码。多项条件须同时匹配。" : "请选择模板以配置筛选项。"}</p>
                <div className={styles.filterGroups}>
                {filterFields.map((key, index) => <div className={styles.filterRow} key={key}>
                  <div><label htmlFor={`inspection-field-${index}`}>筛选字段 {index + 1}</label>
                    <Select id={`inspection-field-${index}`} className={styles.fieldSearch} showSearch listHeight={192}
                      value={key} onChange={next => replaceFilter(key,next)} optionFilterProp="label" notFoundContent="没有匹配的字段"
                      options={available.filter(field => field.key === key || !filterFields.includes(field.key)).map(field => ({value:field.key,label:`${field.label} · ${field.key}`}))} />
                  </div>
                  <div><label htmlFor={`inspection-value-${index}`}>筛选值 {index + 1}</label>
                    {isTimeField(key) ? <select id={`inspection-value-${index}`} value={values[key] || "不限"} onChange={event => { setFilterNotice(''); setValues({ ...values, [key]: event.target.value }); }}>{periodOptions()}</select> : <AutoComplete id={`inspection-value-${index}`} className={styles.filterValue} allowClear showArrow
                      placeholder="请选择，或输入名称 / 编码" value={values[key] ?? ""} onFocus={() => setSearch("")}
                      onSearch={setSearch} onChange={value => { setFilterNotice(''); setValues(previous => ({ ...previous, [key]: value })); }}
                      options={(choices[key] ?? []).filter(option => option.label.toLowerCase().includes(search.trim().toLowerCase())).slice(0, 200)}
                      notFoundContent={choices[key] ? "暂无匹配选项，可手填完整值" : "正在读取候选值…"} />}
                  </div>
                  <Button htmlType="button" onClick={() => replaceFilter(key)}>移除筛选项 {index + 1}</Button>
                </div>)}
                </div>
                <Button htmlType="button" disabled={!templateId || !nextField} onClick={() => nextField && addFilter(nextField.key)}>添加筛选项</Button>
                {onSaveFilters && <Button type="primary" htmlType="button" loading={savingFilters}
                  style={{marginInlineStart: 8}} onClick={() => void saveFilters()}>保存筛选项</Button>}
                {filterNotice && <span role="status"> {filterNotice}</span>}
              <details><summary>从 ADS 字段列表添加筛选项</summary>
                <div className={styles.previewScroll}><table aria-label="ADS 字段和样例值"><thead><tr><th>序号</th><th>字段名称</th><th>字段编码</th><th>筛选项</th></tr></thead>
                  <tbody>{source.fields.map((field,index) => <tr key={field.key}><td>{index + 1}</td><td>{field.label}</td><td><code>{field.key}</code></td>
                    <td><Button disabled={!templateId || isClassificationField(field.key) || filterFields.includes(field.key)} onClick={() => addFilter(field.key)}>{isClassificationField(field.key) ? '分类条件' : filterFields.includes(field.key) ? '已添加' : '加入筛选'}</Button></td>
                  </tr>)}</tbody></table></div>
              </details>
              </div>
              <FieldSamples fields={source.fields} rows={previewRows} total={result?.count ?? 0} />
            </div>
          </section>
          {result?.count === 0 && (
            <p>
              {keyword.trim() ? "当前筛选范围内没有匹配的预览记录，请更换关键词或清空搜索。" : "未找到记录，请核对筛选条件。"}
            </p>
          )}
          {result && result.count > 0 && (
            <>
              <p>
                命中 {result.count} 条。
                {onTake ? (take && take>0 ? `按查询顺序取前 ${Math.min(result.count,take)} 条填报。` : '请输入正整数条数。') : detailMode ? `本次填入 ${result.count} 行，每条记录一行；下方仅供预览。` : matrixMode ? `本次填入 ${Math.min(result.count,reportRecordLimit)} 条，每条记录按执行时间展开一列，预览不会改变结果范围。` : result.count > 1
                  ? `可从下方 ${result.rows.length} 条候选中选用一条，或继续筛选。`
                  : ""}
              </p>
              {!onTake && <>
                <label>
                  预览记录{" "}
                  <select
                    aria-label="预览记录"
                    value={sample}
                    onChange={(event) => {
                      setSample(Number(event.target.value));
                      setConfirmed("");
                      onSelection({ meta: source, rows:result.rows, queryRow, loadRows, count: result.count, appliedQuery:inspectionFilters(effectivePeriod,filterFields,values,keyword,fixedFilters) });
                    }}
                  >
                    {result.rows.map((row, index) => (
                      <option key={row.code} value={index}>
                        {row.code}{row.values[taskNameIndex] && ` · ${row.values[taskNameIndex]}`}
                      </option>
                    ))}
                  </select>
                </label>
                {!detailMode && !matrixMode && result.count > 1 && record && <div>
                  <Button htmlType="button" disabled={confirmed === record.code} onClick={() => {
                    setConfirmed(record.code);
                    onSelection({ meta: source, rows:result.rows, queryRow, loadRows, count: result.count, row: record, appliedQuery:inspectionFilters(effectivePeriod,filterFields,values,keyword,fixedFilters) });
                  }}>选用这条记录</Button>
                  {confirmed && <span role="status"> 本次报表使用：{confirmed}</span>}
                </div>}
              </>}
              <details>
                <summary>已绑定变量与当前记录值</summary>
                {!previewBindings.length ? <p>当前模板尚未绑定变量。</p> :
                <div className={styles.previewScroll}>
                  <table aria-label="巡检字段对照">
                    <thead>
                      <tr>
                        <th>序号</th><th>已绑定变量</th>
                        <th>当前记录值</th>
                        <th>对应模板字段</th>
                      </tr>
                    </thead>
                    <tbody>
                      {previewBindings.map(({key, field, location}, index) => {
                        const column = source.fields.findIndex(item => item.key === key);
                        return <tr key={index}>
                          <td>{index + 1}</td><td>{source.fields[column]?.label} <code>{key}</code></td>
                          <td>{column < 0 ? "来源字段不存在" : displayValue(key, record?.values[column] ?? "") || "—"}</td>
                          <td>{field}（{location}）</td>
                        </tr>
                      })}
                    </tbody>
                  </table>
                </div>}
              </details>
            </>
          )}
        </>
      )}
    </section>
  );
}
