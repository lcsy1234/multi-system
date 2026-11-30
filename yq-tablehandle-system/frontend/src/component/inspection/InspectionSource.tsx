import { useEffect, useRef, useState } from "react";
import styles from "./InspectionSource.module.less";
import { AutoComplete, Button, Input } from "antd";
import ImportWorker from "../../workers/inspection.worker.ts?worker&inline";
import {
  currentSource,
  displayValue, executionField, isTimeField, periodBounds,
  inspectRecords,
  readFilterChoices,
  type FilterChoice,
  type InspectionPeriod,
  type InspectionRecord,
  type SourceMeta,
} from "../../services/inspectionStore";

import type { SourceSelection } from "../../types/sourceSelection";

function periodOptions() {
  return (["不限", "当天", "本周", "本月", "本年"] as const).map(period => {
    const bounds = periodBounds(period);
    const last = bounds && new Date(Date.parse(bounds[1]) - 86400000).toISOString().slice(0,10);
    return <option key={period} value={period}>{bounds ? `${period}（${bounds[0]}${bounds[0] === last ? "" : ` 至 ${last}`}）` : period}</option>;
  });
}

export default function InspectionSource({
  onSelection,
  boundKeys, previewBindings, filterFields, onFiltersChange, templateId,
}: {
  onSelection: (selection?: SourceSelection) => void;
  boundKeys: Set<string>;
  previewBindings: { key: string; field: string; location: string }[];
  filterFields: string[];
  onFiltersChange: (fields: string[]) => void;
  templateId?: string;
}) {
  const [values, setValues] = useState<Record<string, string>>({});
  const [period, setPeriod] = useState<InspectionPeriod>("不限");
  const [choices, setChoices] = useState<Record<string, FilterChoice[]>>({});
  const [search, setSearch] = useState("");
  const [keyword, setKeyword] = useState("");
  const [source, setSource] = useState<SourceMeta>(),
    [progress, setProgress] = useState<number>(),
    [error, setError] = useState("");
  const [result, setResult] = useState<{
      rows: InspectionRecord[];
      count: number;
    }>(),
    [sample, setSample] = useState(0);
  const [confirmed, setConfirmed] = useState("");
  const activeWorker = useRef<Worker>();
  useEffect(() => { setValues({}); setPeriod("不限"); setKeyword(""); }, [templateId, source?.id]);
  useEffect(() => {
    setChoices({});
    const categorical = filterFields.filter(key => !isTimeField(key));
    if (!source || !categorical.length) return;
    const controller = new AbortController();
    readFilterChoices(source, categorical, controller.signal).then(next => {
      if (!controller.signal.aborted) setChoices(next);
    }).catch(() => { if (!controller.signal.aborted) setError("筛选候选值读取失败，仍可手填筛选值。"); });
    return () => controller.abort();
  }, [source, filterFields]);
  useEffect(() => {
    let live = true;
    currentSource()
      .then((meta) => {
        if (live) setSource(meta);
      })
      .catch(() => {
        if (live) setError("无法读取本浏览器中的巡检数据");
      });
    return () => {
      live = false;
      activeWorker.current?.terminate();
    };
  }, []);
  useEffect(() => {
    let live = true;
    setResult(undefined);
    setSample(0);
    setConfirmed("");
    onSelection(undefined);
    const controller = new AbortController();
    const timer = window.setTimeout(() => {
      if (!source || progress !== undefined) return;
      inspectRecords(source, period, filterFields, values, controller.signal, keyword)
        .then((next) => {
          if (live) {
            setResult(next);
            onSelection({
              meta: source,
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
  }, [source, period, progress, onSelection, filterFields, values, keyword]);
  function importFile(file: File) {
    setProgress(0);
    setError("");
    const worker = new ImportWorker();
    activeWorker.current = worker;
    function end() {
      worker.terminate();
      activeWorker.current = undefined;
      setProgress(undefined);
    }
    worker.onerror = () => {
      setError("巡检文件无法解析，原有数据未替换");
      end();
    };
    worker.onmessage = ({ data }) => {
      if (data.error) {
        setError(data.error);
        end();
      } else if (data.meta) {
        setSource(data.meta);
        end();
      } else setProgress(data.progress);
    };
    worker.postMessage(file);
  }
  const record = result?.rows[sample];
  const taskNameIndex = source?.fields.findIndex(field => field.key === "task_name") ?? -1;
  const available = source?.fields.filter(field => boundKeys.has(field.key)) ?? [];
  const unused = available.filter(field => !filterFields.includes(field.key));
  const nextField = unused.find(field => !isTimeField(field.key) && field.key !== "task_code") ?? unused[0];
  function replaceFilter(oldKey: string, newKey?: string) {
    setValues(previous => {
      const updated = { ...previous };
      delete updated[oldKey];
      return updated;
    });
    onFiltersChange(filterFields.flatMap(key => key !== oldKey ? [key] : newKey ? [newKey] : []));
  }
  return (
    <section aria-label="巡检数据源">
      <h2><small aria-hidden="true">02</small>巡检数据源</h2>
      <p className="desk-caption">记录仅在本机处理，重新导入会替换旧数据。</p>
      <label className="desk-upload">
        导入巡检数据文件{" "}
        <input
          type="file"
          accept=".xlsx"
          disabled={progress !== undefined}
          onChange={(event) => {
            const file = event.target.files?.[0];
            event.target.value = "";
            if (file) importFile(file);
          }}
        />
      </label>
      {progress !== undefined && (
        <p role="status">正在导入，已读取 {progress} 条…</p>
      )}
      {error && <p role="alert">{error}</p>}
      {source && (
        <>
          <p>
            {source.name} · <span>已导入 {source.count} 条巡检记录</span>
          </p>
          <section aria-label="变量筛选">
            <h4>变量筛选</h4>
            <label>巡检执行时间范围（{executionField}）
              <select value={period} onChange={event => setPeriod(event.target.value as InspectionPeriod)}>
                {periodOptions()}
              </select>
            </label>
            <p>{available.length ? "时间字段按北京时间选择范围，本周为周一至周日；其他字段可搜索名称或编码。多项条件须同时匹配。" : "请选择模板以配置筛选项。"}</p>
            {filterFields.map((key, index) => <div className="example-row" key={key}>
              <label>筛选字段 {index + 1}<select defaultValue={key} onChange={event => replaceFilter(key, event.target.value)}>
                {!available.some(field => field.key === key) && <option value={key}>{key}（数据源中不存在）</option>}
                {available.filter(field => field.key === key || !filterFields.includes(field.key)).map(field => <option key={field.key} value={field.key}>{field.label} · {field.key}</option>)}
              </select></label>
              <div><label htmlFor={`inspection-value-${index}`}>筛选值 {index + 1}</label>
                {isTimeField(key) ? <select id={`inspection-value-${index}`} value={values[key] || "不限"} onChange={event => setValues({ ...values, [key]: event.target.value })}>{periodOptions()}</select> : <AutoComplete id={`inspection-value-${index}`} className={styles.filterValue} allowClear showArrow
                  placeholder="请选择，或输入名称 / 编码" value={values[key] ?? ""} onFocus={() => setSearch("")}
                  onSearch={setSearch} onChange={value => setValues(previous => ({ ...previous, [key]: value }))}
                  options={(choices[key] ?? []).filter(option => option.label.toLowerCase().includes(search.trim().toLowerCase())).slice(0, 200)}
                  notFoundContent={choices[key] ? "暂无匹配选项，可手填完整值" : "正在读取候选值…"} />}
              </div>
              <Button htmlType="button" onClick={() => replaceFilter(key)}>移除筛选项 {index + 1}</Button>
            </div>)}
            <Button htmlType="button" disabled={!templateId || !nextField} onClick={() => nextField && onFiltersChange([...filterFields, nextField.key])}>添加筛选项</Button>
          </section>
          <label>搜索预览记录
            <Input type="search" value={keyword} onChange={event => setKeyword(event.target.value)} placeholder="输入任务编码或任务名称，支持部分匹配" />
          </label>
          {result?.count === 0 && (
            <p>
              {keyword.trim() ? "当前筛选范围内没有匹配的预览记录，请更换关键词或清空搜索。" : "未找到记录，请核对筛选条件。"}
            </p>
          )}
          {result && result.count > 0 && (
            <>
              <p>
                命中 {result.count} 条。
                {result.count > 1
                  ? `可从下方 ${result.rows.length} 条候选中选用一条，或继续筛选。`
                  : ""}
              </p>
              <label>
                预览记录{" "}
                <select
                  aria-label="预览记录"
                  value={sample}
                  onChange={(event) => {
                    setSample(Number(event.target.value));
                    setConfirmed("");
                    onSelection({ meta: source, count: result.count });
                  }}
                >
                  {result.rows.map((row, index) => (
                    <option key={row.code} value={index}>
                      {row.code}{row.values[taskNameIndex] && ` · ${row.values[taskNameIndex]}`}
                    </option>
                  ))}
                </select>
              </label>
              {result.count > 1 && record && <div>
                <Button htmlType="button" disabled={confirmed === record.code} onClick={() => {
                  setConfirmed(record.code);
                  onSelection({ meta: source, count: result.count, row: record });
                }}>选用这条记录</Button>
                {confirmed && <span role="status"> 本次报表使用：{confirmed}</span>}
              </div>}
              <details>
                <summary>已绑定变量与当前记录值</summary>
                {!previewBindings.length ? <p>当前模板尚未绑定变量。</p> :
                <div className={styles.previewScroll}>
                  <table aria-label="巡检字段对照">
                    <thead>
                      <tr>
                        <th>已绑定变量</th>
                        <th>当前记录值</th>
                        <th>对应模板字段</th>
                      </tr>
                    </thead>
                    <tbody>
                      {previewBindings.map(({key, field, location}, index) => {
                        const column = source.fields.findIndex(item => item.key === key);
                        return <tr key={index}>
                          <td>{source.fields[column]?.label} <code>{key}</code></td>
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
