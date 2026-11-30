import { useEffect, useRef, useState } from "react";
import { AutoComplete } from "antd";
import ImportWorker from "./inspection.worker.ts?worker&inline";
import {
  currentSource,
  inspectDate,
  inspectFilteredDate,
  readFilterChoices,
  type FilterChoice,
  type InspectionRecord,
  type SourceMeta,
} from "./inspectionStore";

export type SourceSelection = {
  meta: SourceMeta;
  row?: InspectionRecord;
  count: number;
  date: string;
  code: string;
};

export default function InspectionSource({
  onSelection,
  boundKeys, filterFields, onFiltersChange, templateId,
}: {
  onSelection: (selection?: SourceSelection) => void;
  boundKeys: Set<string>;
  filterFields: string[];
  onFiltersChange: (fields: string[]) => void;
  templateId?: string;
}) {
  const [values, setValues] = useState<Record<string, string>>({});
  const [choices, setChoices] = useState<Record<string, FilterChoice[]>>({});
  const [search, setSearch] = useState("");
  const [source, setSource] = useState<SourceMeta>(),
    [progress, setProgress] = useState<number>(),
    [error, setError] = useState("");
  const [date, setDate] = useState(() =>
    new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Shanghai" }).format(
      new Date(),
    ),
  );
  const [code, setCode] = useState(""),
    [result, setResult] = useState<{
      rows: InspectionRecord[];
      count: number;
    }>(),
    [sample, setSample] = useState(0);
  const activeWorker = useRef<Worker>();
  useEffect(() => { setValues({}); }, [templateId, source?.id]);
  useEffect(() => {
    setChoices({});
    if (!source || !filterFields.length) return;
    const controller = new AbortController();
    readFilterChoices(source, filterFields, controller.signal).then(next => {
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
    onSelection(undefined);
    const controller = new AbortController();
    const timer = window.setTimeout(() => {
      if (!source || !date || progress !== undefined) return;
      const query = filterFields.length
        ? inspectFilteredDate(source, date, code.trim(), filterFields, values, controller.signal)
        : inspectDate(source.id, date, code.trim());
      query
        .then((next) => {
          if (live) {
            setResult(next);
            onSelection({
              meta: source,
              row: next.count === 1 ? next.rows[0] : undefined,
              count: next.count,
              date,
              code: code.trim(),
            });
          }
        })
        .catch(() => {
          if (live) setError("无法读取巡检记录，请重新选择日期");
        });
    }, filterFields.length ? 150 : 0);
    return () => {
      live = false;
      clearTimeout(timer);
      controller.abort();
    };
  }, [source, date, code, progress, onSelection, filterFields, values]);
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
  const available = source?.fields.filter(field => boundKeys.has(field.key)) ?? [];
  const nextField = available.find(field => !filterFields.includes(field.key));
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
      <h3>巡检数据源</h3>
      <p>仅在本浏览器处理，不发送给 AI。再次成功导入会替换旧数据。</p>
      <label>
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
          <label>
            巡检计划日期{" "}
            <input
              type="date"
              value={date}
              onChange={(event) => setDate(event.target.value)}
            />
          </label>
          　
          <label>
            任务编码（可选）{" "}
            <input
              value={code}
              onChange={(event) => setCode(event.target.value)}
              placeholder="精确匹配"
            />
          </label>
          <section aria-label="变量筛选">
            <h4>变量筛选</h4>
            <p>{available.length ? "点击筛选值查看整份数据中的选项，输入部分名称或编码即可搜索。也可手填完整值；留空不限，多项须同时匹配。" : "先在模板里确认变量绑定，即可添加对应的筛选项。"}</p>
            {filterFields.map((key, index) => <div className="example-row" key={key}>
              <label>筛选字段 {index + 1}<select value={key} onChange={event => replaceFilter(key, event.target.value)}>
                {!available.some(field => field.key === key) && <option value={key}>{key}（数据源中不存在）</option>}
                {available.filter(field => field.key === key || !filterFields.includes(field.key)).map(field => <option key={field.key} value={field.key}>{field.label} · {field.key}</option>)}
              </select></label>
              <div><label htmlFor={`inspection-value-${index}`}>筛选值 {index + 1}</label>
                <AutoComplete id={`inspection-value-${index}`} style={{ width: 260, maxWidth: "100%" }} allowClear showArrow
                  placeholder="请选择，或输入名称 / 编码" value={values[key] ?? ""} onFocus={() => setSearch("")}
                  onSearch={setSearch} onChange={value => setValues(previous => ({ ...previous, [key]: value }))}
                  options={(choices[key] ?? []).filter(option => option.label.toLowerCase().includes(search.trim().toLowerCase())).slice(0, 200)}
                  notFoundContent={choices[key] ? "暂无匹配选项，可手填完整值" : "正在读取候选值…"} />
              </div>
              <button type="button" onClick={() => replaceFilter(key)}>移除筛选项 {index + 1}</button>
            </div>)}
            <button type="button" disabled={!nextField} onClick={() => nextField && onFiltersChange([...filterFields, nextField.key])}>添加筛选项</button>
          </section>
          {result?.count === 0 && (
            <p>
              {filterFields.some(key => values[key]) ? "未找到记录，请核对筛选条件。" : code
                ? "没有同时匹配日期和任务编码的记录"
                : "当前导出文件没有该日期的数据"}
            </p>
          )}
          {result && result.count > 0 && (
            <>
              <p>
                命中 {result.count} 条。
                {result.count > 1
                  ? "请用任务编码或变量筛选缩小范围；以下仅为样例预览。"
                  : ""}
              </p>
              <label>
                预览记录{" "}
                <select
                  value={sample}
                  onChange={(event) => setSample(Number(event.target.value))}
                >
                  {result.rows.map((row, index) => (
                    <option key={row.code} value={index}>
                      {row.code}
                    </option>
                  ))}
                </select>
              </label>
              <details open>
                <summary>字段说明与样例值</summary>
                <div style={{ maxHeight: 240, overflow: "auto" }}>
                  <table aria-label="巡检字段对照">
                    <thead>
                      <tr>
                        <th>字段</th>
                        <th>说明</th>
                        <th>样例值</th>
                      </tr>
                    </thead>
                    <tbody>
                      {source.fields.map((field, index) => (
                        <tr key={field.key}>
                          <td>{field.key}</td>
                          <td>{field.label}</td>
                          <td>{record?.values[index] || "—"}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </details>
            </>
          )}
        </>
      )}
    </section>
  );
}
