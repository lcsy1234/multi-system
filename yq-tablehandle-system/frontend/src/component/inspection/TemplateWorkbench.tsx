import { useContext, useEffect, useMemo, useRef, useState } from "react";
import { RequestContext } from "../../service";
import { executionField, sourceDay } from "../../services/inspectionStore";
import { FETCH_URLS } from "../../config.url.tablehandle";
import { compileFormula } from "../../utils/bindingFormula";
import styles from "./TemplateWorkbench.module.less";
import { Button, Select } from "antd";
import { exportWorkbook, openSheets, templateFieldName, type SheetView } from "../../utils/templateSheet";
import {
  listDrafts,
  readDraft,
  saveDraft,
  type TemplateDraft,
} from "../../services/templateStore";
import FormulaEditor from "./FormulaEditor";
import Sheet from "./Sheet";
import { downloadFile } from "../../utils/download";
import ReportEditor from "./ReportEditor";
import type { GeneratedReport } from "../../types/inspectionReport";
import { useReportBindings } from "../../hooks/useReportBindings";
import type { SourceSelection } from "../../types/sourceSelection";
import InspectionSource from "./InspectionSource";

export default function TemplateWorkbench() {
  const request = useContext(RequestContext);
  const [selection, setSelection] = useState<SourceSelection>();
  const [binding, setBinding] = useState("");
  const [formula, setFormula] = useState("");
  const [previewMode, setPreviewMode] = useState<"draft" | "compare" | "bindings">("draft");
  const compare = previewMode === "compare";
  const showBindings = previewMode === "bindings";
  const [report, setReport] = useState<GeneratedReport>();
  useEffect(() => () => { if (report) URL.revokeObjectURL(report.url); }, [report]);
  const [reportIndex, setReportIndex] = useState(0);
  const [library, setLibrary] = useState<{ id: string; name: string }[]>([]);
  const [draft, setDraft] = useState<TemplateDraft>();
  const [generating, setGenerating] = useState(false);
  const [reportError, setReportError] = useState("");
  const resultPanel = useRef<HTMLElement>(null);
  useEffect(() => { setReport(undefined); setReportError(""); }, [selection, draft]);
  useEffect(() => { if (report) resultPanel.current?.scrollIntoView({ block: "start" }); }, [report]);
  const [sheets, setSheets] = useState<SheetView[]>([]);
  const [index, setIndex] = useState(0),
    [busy, setBusy] = useState(true),
    [dirty, setDirty] = useState(false);
  const [edit, setEdit] = useState<{ address: string; text: string }>(),
    [notice, setNotice] = useState("");
  async function display(next: TemplateDraft) {
    const parsed = await openSheets(next.original);
    setSheets(parsed);
    setDraft(next);
    setIndex(0);
    setPreviewMode("draft");
    setReport(undefined);
    setEdit(undefined);
    setDirty(false);
  }
  async function run(action: () => Promise<void>) {
    setBusy(true);
    setNotice("");
    try {
      await action();
    } catch (error) {
      setNotice(error instanceof Error ? error.message : "操作失败，请重试");
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void run(async () => {
      const items = await listDrafts();
      setLibrary(items);
      if (items.length) await display(await readDraft(items[0].id));
    });
  }, []);
  function maySwitch() {
    return (!dirty && !edit) || window.confirm("放弃尚未保存的修改？");
  }
  function leaveCell() {
    if (edit && !window.confirm("放弃当前单元格尚未确认的修改？")) return false;
    setEdit(undefined);
    return true;
  }
  const view = sheets[index];
  const boundKeys = useMemo(() => new Set([...Object.values(draft?.bindings ?? {}).flatMap(Object.values).flatMap(item => typeof item === "string" ? [item] : compileFormula(item.formula).fields), executionField, "plan_start_time", "task_code"]), [draft?.bindings]);
  const filterFields = useMemo(() => (draft?.filterFields ?? []).filter(key => boundKeys.has(key)), [draft?.filterFields, boundKeys]);
  function selectCell(address: string, text: string) {
    if (!draft || !leaveCell()) return;
    setEdit({ address, text: draft.edits[view.name]?.[address] ?? text });
    const saved = draft.bindings?.[view.name]?.[address] ?? "";
    setBinding(typeof saved === "string" ? saved : "=formula");
    setFormula(typeof saved === "string" ? "" : saved.formula);
  }
  const bindings = Object.entries(draft?.bindings?.[view?.name] ?? {});
  function unbindCell(address: string) {
    if (!draft || !view || !leaveCell()) return;
    const fields = { ...draft.bindings?.[view.name] };
    delete fields[address];
    setDraft({ ...draft, bindings: { ...draft.bindings, [view.name]: fields } });
    setDirty(true);
    setNotice(`${address} 已取消绑定，请保存模板`);
  }
  const {resolveBinding, targets, previewBindings, filled, slots} = useReportBindings(sheets, draft, selection);
  const formulaPreview = binding === "=formula" && edit ? resolveBinding({ formula }) : undefined;
  const annotations = showBindings ? Object.fromEntries(bindings.map(([address, item]) => {
    const resolved = resolveBinding(item);
    return [address, { key: typeof item === "string" ? item : item.formula, label: typeof item === "string" ? selection?.meta.fields.find(field => field.key === item)?.label : "公式", value: resolved.error ?? resolved.value }];
  })) : undefined;
  async function generate() {
    if (!selection?.row || !draft || generationBlocker) return;
    setReport(undefined);
    const results = sheets.map(filled);
    const values = Object.fromEntries(sheets.map((sheet, pos) => [sheet.name, results[pos].values]));
    const missing = results.flatMap(result => result.missing);
    if (slots.length) {
      const mapping = await request<Record<string,string>>(FETCH_URLS.inspectionMapping, {
        fields: selection.meta.fields, slots: Object.fromEntries(slots.map((slot, pos) => [pos, slot.label])),
      });
      for (let pos = 0; pos < slots.length;) {
        const slot = slots[pos];
        values[slot.sheet][slot.address] = slot.text.replace(/\{[^{}]+\}/g, () => {
          const key = mapping[pos++];
          const value = key && resolveBinding(key).value;
          if (!value) missing.push(`${slot.sheet} ${slot.address}`);
          return value ?? "";
        });
      }
    }
    const blob = await exportWorkbook(draft.original, sheets, values);
    const url = URL.createObjectURL(blob);
    const name = `${draft.name.replace(/\.xlsx$/i, "")}-${selection.row.code}.xlsx`;
    const writable = Object.fromEntries(sheets.map(sheet => [sheet.name, new Set([...(targets.get(sheet.name)?.values() ?? []), ...slots.filter(slot => slot.sheet === sheet.name).map(slot => slot.address)])]));
    setReport({ name, date: sourceDay(selection.row.values[selection.meta.fields.findIndex(field => field.key === executionField)]), code: selection.row.code, sheets, values, missing, url, writable, original: draft.original });
    setReportIndex(index);
    downloadFile(url, name);
  }
  const generationBlocker = generating ? "正在生成完整 Excel…" : busy ? "正在读取或保存模板，请稍等。"
    : edit ? "请先确认或取消当前单元格的编辑。"
    : dirty ? "模板或筛选项有未保存的修改，请先点「保存模板」。"
    : !slots.length && !Object.values(draft?.bindings ?? {}).some(fields => Object.keys(fields).length) ? "请添加模板变量或至少绑定一个模板字段并保存。"
    : !selection ? "请检查巡检数据文件，并等待筛选完成。"
    : !selection.row && selection.count > 1 ? `命中 ${selection.count} 条记录，请在预览记录下点「选用这条记录」。` : !selection.row ? "未命中巡检记录，无法生成 Excel。" : "";
  return (
    <section className={styles.desk} aria-label="模板校对">
      <section className="desk-panel">
      <h2><small aria-hidden="true">01</small>报表模板</h2>
      <p className="desk-caption">选择空白表样，校对后保存在当前浏览器。</p>
      <fieldset disabled={busy || generating}>
        <label className="desk-upload">
          导入 XLSX 原件{" "}
          <input
            type="file"
            accept=".xlsx"
            onChange={(event) => {
              const file = event.target.files?.[0];
              event.target.value = "";
              if (!file || !maySwitch()) return;
              void run(async () => {
                if (!/\.xlsx$/i.test(file.name))
                  throw Error("请选择 XLSX 原件");
                await display({
                  id: crypto.randomUUID(),
                  name: file.name,
                  original: file,
                  updated: 0,
                  edits: {},
                });
                setDirty(true);
              });
            }}
          />
        </label>
        {!!library.length && (
          <label>
            {" "}
            已保存模板{" "}
            <select
              value={
                library.some((item) => item.id === draft?.id) ? draft?.id : ""
              }
              onChange={(event) => {
                const id = event.target.value;
                if (id && maySwitch())
                  void run(async () => display(await readDraft(id)));
              }}
            >
              <option value="" disabled>
                选择模板
              </option>
              {library.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </label>
        )}
        {view && draft && (
          <details className="desk-editor" key={draft.id} open={!draft.updated}>
            <summary>模板校对 <span>{draft.name}</span></summary>
              <label>
                工作表{" "}
                <select
                  value={index}
                  onChange={(event) => {
                    if (leaveCell()) {
                      setIndex(Number(event.target.value));
                    }
                  }}
                >
                  {sheets.map((sheet, position) => (
                    <option key={sheet.name} value={position}>
                      {sheet.name}
                    </option>
                  ))}
                </select>
              </label>
            <Button htmlType="button" onClick={() => leaveCell() && setPreviewMode(compare ? "draft" : "compare")}>
              {compare ? "返回草稿预览" : "对照原件"}
            </Button>{" "}
            <Button htmlType="button" aria-expanded={showBindings} onClick={() => leaveCell() && setPreviewMode(showBindings ? "draft" : "bindings")}>
              {showBindings ? "收起绑定变量" : "绑定变量"}
            </Button>
            {showBindings && <section aria-label="绑定变量预览" className={styles.horizontalScroll}>
              <h3>{view.name} · 已绑定 {bindings.length} 个单元格</h3>
              {!bindings.length ? <p>当前工作表还没有已确认的绑定。点击草稿单元格，选择来源字段后点「确认字段绑定」。</p> : <>
                <p>{!selection ? "请在下方「巡检数据源」导入数据。" :
                  `${selection.meta.name} · ${selection.row ? `任务 ${selection.row.code}` : selection.count ? `命中 ${selection.count} 条，请用筛选条件缩小范围到一条再预览取值。` : "未找到记录，请核对。"}`}</p>
              </>}
            </section>}
            <div className={`template-preview${compare ? " comparing" : ""}`}>
              <Sheet
                view={view}
                label="模板草稿"
                annotations={annotations}
                onUnbind={unbindCell}
                edits={draft.edits[view.name]}
                onEdit={previewMode === "draft" ? undefined : selectCell}
              />
              {compare && <Sheet view={view} label="原件" onEdit={selectCell} />}
            </div>
            {edit && compare && (
              <div>
                <label>
                  {edit.address} · 单元格文字{" "}
                  <textarea
                    key={edit.address}
                    autoFocus
                    aria-label="单元格文字"
                    value={edit.text}
                    onChange={(event) =>
                      setEdit({ ...edit, text: event.target.value })
                    }
                  />
                </label>
                <Button
                  onClick={() => {
                    setDraft({
                      ...draft,
                      edits: {
                        ...draft.edits,
                        [view.name]: {
                          ...draft.edits[view.name],
                          [edit.address]: edit.text,
                        },
                      },
                    });
                    setEdit(undefined);
                    setDirty(true);
                    setNotice("文字已应用，请保存模板");
                  }}
                >
                  应用文字
                </Button>{" "}
                <Button aria-label="取消" onClick={() => setEdit(undefined)}>取消</Button>
              </div>
            )}
            {edit && showBindings && (
              <div>
                <strong>当前模板字段：{templateFieldName(view, edit.address, edit.text, draft.edits[view.name])}（{edit.address}）</strong>
                {selection ? (
                  <>
                    <label htmlFor="binding-source-field">绑定来源字段</label>
                    <Select
                      key={`${view.name}:${edit.address}`}
                      id="binding-source-field"
                      className={styles.fullWidth}
                      showSearch
                      disabled={busy}
                      value={binding}
                      onChange={setBinding}
                      filterOption={(query, option) => (option?.label ?? "").toLowerCase().includes(query.trim().toLowerCase())}
                      notFoundContent="没有匹配的字段"
                      options={[
                        { value: "", label: "不绑定" },
                        { value: "=formula", label: "使用公式" },
                        ...selection.meta.fields.map(field => ({ value: field.key, label: `${field.label} · ${field.key}` })),
                      ]}
                    />
                    {binding === "=formula" && <FormulaEditor formula={formula} setFormula={setFormula} fields={selection.meta.fields} preview={formulaPreview} />}
                    <Button
                      disabled={formulaPreview?.invalid}
                      onClick={() => {
                        const fields = { ...draft.bindings?.[view.name] };
                        if (binding) fields[edit.address] = binding === "=formula" ? { formula: formula.trim() } : binding;
                        else delete fields[edit.address];
                        setDraft({
                          ...draft,
                          bindings: { ...draft.bindings, [view.name]: fields },
                        });
                        setDirty(true);
                        setEdit(undefined);
                        setNotice("字段绑定已应用，请保存模板");
                      }}
                    >
                      确认字段绑定
                    </Button>
                  </>
                ) : <p>请先在下方导入巡检数据，再绑定来源字段。</p>}
                <Button aria-label="取消" onClick={() => setEdit(undefined)}>取消</Button>
              </div>
            )}
          </details>
        )}
        {view && draft && <Button
              disabled={!!edit || !dirty}
              onClick={() =>
                void run(async () => {
                  await saveDraft({ ...draft, updated: Date.now() });
                  setDirty(false);
                  setLibrary(await listDrafts());
                  setNotice("已保存到本浏览器");
                })
              }
            >
              保存模板
            </Button>}
      </fieldset>
      <p role="status">{busy ? "正在读取或保存模板…" : notice}</p>
      </section>
      <fieldset className="desk-panel" disabled={busy || generating}><InspectionSource onSelection={setSelection} previewBindings={previewBindings} boundKeys={boundKeys} filterFields={filterFields} templateId={draft?.id}
        onFiltersChange={filterFields => {
          if (!draft) return;
          setDraft({ ...draft, filterFields });
          setDirty(true);
          setNotice("筛选项已调整，请保存模板");
        }} /></fieldset>
      {draft && (
        <div className="desk-actions">
        <Button type="primary"
          disabled={!!generationBlocker}
          aria-describedby="generation-hint"
          onClick={async () => {
            setGenerating(true);
            setReportError("");
            try { await generate(); }
            catch (error) { setReportError(error instanceof Error ? error.message : "请重试"); }
            finally { setGenerating(false); }
          }}
        >
          生成本次报表
        </Button>
        <p id="generation-hint" role="status">{generationBlocker || (slots.length ? "AI 将根据模板变量、标题和来源字段名匹配，不发送巡检记录。生成后下载完整 Excel。" : "使用已保存的绑定回填原模板，生成后下载完整 Excel。")}</p>
        {reportError && <p role="alert">本次报表生成失败：{reportError}</p>}
        </div>
      )}
      {report && (
        <section className="desk-panel desk-result" ref={resultPanel} aria-label="生成的完整报表">
          <h3>本次报表 · {report.name}</h3>
          <ReportEditor key={report.url} report={report} initialIndex={reportIndex} />
        </section>
      )}
    </section>
  );
}
