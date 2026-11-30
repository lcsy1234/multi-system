import { useContext, useEffect, useRef, useState } from "react";
import { RequestContext } from "../service";
import { userError } from "../errorMessages";
import { FETCH_URLS } from "../config.url.tablehandle";

import type { Options, Filters, Upload, Step, Report } from "../types/factoryReport";
import { checked, readEvents } from "../services/reportStream";
import ReportProgress from "../component/report/ReportProgress";
import ReportPreview from "../component/report/ReportPreview";

export default function ReportPage({ onMode }: { onMode?: (mode: string) => void }) {
  const request = useContext(RequestContext);
  const [opts, setOpts] = useState<Options>(),
    [filters, setFilters] = useState<Filters>({
      Factory: "",
      Start: "",
      End: "",
      Line: "",
      SKU: "",
      Note: "",
    });
  const [file, setFile] = useState<Upload>(),
    [sheet, setSheet] = useState(""),
    [busy, setBusy] = useState(false),
    [loading, setLoading] = useState(false),
    [drag, setDrag] = useState(false);
  const [steps, setSteps] = useState<Step[]>([]),
    [result, setResult] = useState<Report>(),
    [error, setError] = useState("");
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    request<Options>(FETCH_URLS.options)
      .then((o: Options) => {
        setOpts(o);
        onMode?.(o.mode);
        setFilters((f) => ({
          ...f,
          Factory: o.factories[0],
          Start: o.start,
          End: o.end,
        }));
      })
      .catch((e) => setError(userError(e, "无法加载筛选选项，请刷新重试。")));
  }, [onMode, request]);
  function reset() {
    setResult(undefined);
    setSteps([]);
    setError("");
  }
  function change(k: keyof Filters, v: string) {
    reset();
    setFilters((f) => ({ ...f, [k]: v }));
  }
  async function upload(f?: File) {
    if (!f || busy || loading) return;
    reset();
    setFile(undefined);
    setLoading(true);
    try {
      const form = new FormData();
      form.append("file", f);
      const data = await request<Omit<Upload, 'name'>>(FETCH_URLS.uploads, form);
      setFile({ ...data, name: f.name });
      setSheet(data.sheets[0]);
    } catch (e) {
      setError(userError(e, "上传失败，请检查文件后重试。"));
    } finally {
      setLoading(false);
    }
  }
  async function run() {
    if (!file) return;
    reset();
    setBusy(true);
    let finished = false;
    try {
      const res = await checked(
        await fetch(FETCH_URLS.run, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ id: file.id, sheet, filters }),
        }),
      );
      await readEvents(res, (kind, raw) => {
        const d = JSON.parse(raw);
        if (kind === "step") setSteps((s) => [...s, d]);
        if (kind === "failure") throw Error(d.message);
        if (kind === "result") {
          finished = true;
          setResult(d);
        }
      });
      if (!finished) throw Error("连接提前结束，请重新运行");
    } catch (e) {
      setError(userError(e, "填报失败，请检查模板和筛选条件后重试。"));
    } finally {
      setBusy(false);
    }
  }
  const locked = busy || loading;
  function select(
    label: string,
    key: "Factory" | "Line" | "SKU",
    values: string[],
    all?: string,
  ) {
    return (
      <label>
        {label}
        <select
          disabled={locked}
          value={filters[key]}
          onChange={(e) => change(key, e.target.value)}
        >
          {all && <option value="">{all}</option>}
          {values.map((v) => (
            <option key={v}>{v}</option>
          ))}
        </select>
      </label>
    );
  }
  return (
      <main>
        <div className="eyebrow">工厂工作台　/　智能填报</div>
        <h1>工厂生产日报</h1>
        <p className="lead">
          上传业务模板，按所选范围提取工厂数据，生成可下载的 Excel 报表。
        </p>
        <div className="workspace">
          <section>
            <div className="card">
              <h2>
                <small>01</small>上传 Excel 模板
                <a
                  className="sample"
                  href={FETCH_URLS.sample}
                  download="元气森林工厂生产日报模板.xlsx"
                >
                  ↓ 下载示例模板
                </a>
              </h2>
              <input
                hidden
                type="file"
                accept=".xlsx"
                ref={input}
                onChange={(e) => {
                  upload(e.target.files?.[0]);
                  e.target.value = "";
                }}
              />
              <button
                disabled={locked}
                className={"drop " + (drag ? "drag" : "")}
                onDragOver={(e) => {
                  e.preventDefault();
                  setDrag(true);
                }}
                onDragLeave={() => setDrag(false)}
                onDrop={(e) => {
                  e.preventDefault();
                  setDrag(false);
                  upload(e.dataTransfer.files[0]);
                }}
                onClick={() => input.current?.click()}
              >
                <span className="file-icon">XLSX</span>
                <strong>
                  {loading
                    ? "正在读取模板…"
                    : file
                      ? file.name
                      : "点击选择或拖入 Excel 模板"}
                </strong>
                <span>
                  {file ? "点击可更换模板" : "支持 .xlsx 格式，最大 8 MB"}
                </span>
              </button>
              {file && (
                <label className="mt-4">
                  目标工作表
                  <select
                    disabled={locked}
                    value={sheet}
                    onChange={(e) => {
                      reset();
                      setSheet(e.target.value);
                    }}
                  >
                    {file.sheets.map((s) => (
                      <option key={s}>{s}</option>
                    ))}
                  </select>
                </label>
              )}
            </div>
            <form
              className="card"
              onSubmit={(e) => {
                e.preventDefault();
                run();
              }}
            >
              <h2>
                <small>02</small>选择数据范围
              </h2>
              <div className="fields">
                {select("工厂", "Factory", opts?.factories || [])}
                {select("产线", "Line", opts?.lines || [], "全部产线")}
                <label>
                  开始日期
                  <input
                    required
                    disabled={locked}
                    type="date"
                    value={filters.Start}
                    max={filters.End}
                    onChange={(e) => change("Start", e.target.value)}
                  />
                </label>
                <label>
                  结束日期
                  <input
                    required
                    disabled={locked}
                    type="date"
                    value={filters.End}
                    min={filters.Start}
                    onChange={(e) => change("End", e.target.value)}
                  />
                </label>
                <div className="col-span-full">
                  {select("产品 / SKU", "SKU", opts?.skus || [], "全部 SKU")}
                </div>
              </div>
              <label className="mt-4">
                补充说明 <span>选填</span>
                <textarea
                  maxLength={600}
                  rows={2}
                  disabled={locked}
                  placeholder="例如：只填实际产量和良品率，汇总行保留公式"
                  value={filters.Note}
                  onChange={(e) => change("Note", e.target.value)}
                />
              </label>
              <button
                className="primary mt-5"
                disabled={!opts || !file || locked}
              >
                {busy ? "正在智能填报…" : "开始智能填报　→"}
              </button>
            </form>
          </section>
          <ReportProgress steps={steps} result={result} busy={busy} />
        </div>
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}
        {result && <ReportPreview result={result} />}
      </main>
  );
}
