import { useEffect, useRef, useState } from "react";
import ImportWorker from "./inspection.worker.ts?worker&inline";
import {
  currentSource,
  inspectDate,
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
}: {
  onSelection: (selection?: SourceSelection) => void;
}) {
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
    if (source && date && progress === undefined)
      inspectDate(source.id, date, code.trim())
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
    return () => {
      live = false;
    };
  }, [source, date, code, progress, onSelection]);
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
          {result?.count === 0 && (
            <p>
              {code
                ? "没有同时匹配日期和任务编码的记录"
                : "当前导出文件没有该日期的数据"}
            </p>
          )}
          {result && result.count > 0 && (
            <>
              <p>
                命中 {result.count} 条。
                {result.count > 1
                  ? "请填写任务编码缩小范围；以下仅为样例预览。"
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
