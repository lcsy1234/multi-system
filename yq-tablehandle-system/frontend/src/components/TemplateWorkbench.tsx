import { useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { RequestContext } from "../service";
import { displayValue, executionField, sourceDay } from "./inspectionStore";
import { FETCH_URLS } from "../config.url.tablehandle";
import { compileFormula } from "./bindingFormula";
import styles from "./inspectionDesk.module.less";
import { Button, Select } from "antd";
import { bindingTargets, exportWorkbook, openSheets, templateFieldName, type SheetView } from "./templateSheet";
import {
  listDrafts,
  readDraft,
  saveDraft,
  type TemplateDraft,
  type CellBinding,
} from "./templateStore";
import InspectionSource, { type SourceSelection } from "./InspectionSource";

function Sheet({
  view,
  edits,
  annotations,
  onUnbind,
  onEdit,
  renderEditor,
  canEdit,
  label = onEdit ? "模板草稿" : "原件",
}: {
  view: SheetView;
  edits?: Record<string, string>;
  annotations?: Record<string, { key: string; label?: string; value?: string }>;
  onUnbind?: (address: string) => void;
  onEdit?: (address: string, text: string) => void;
  renderEditor?: (address: string, originalText: string) => ReactNode;
  canEdit?: (address: string, originalText: string) => boolean;
  label?: string;
}) {
  const extension = useMemo(() => {
    const measure = document.createElement("canvas").getContext("2d");
    const spans = new Map<string, number>();
    let columns = 0;
    view.rows.forEach((row, index) => {
      const cell = row.cells[row.cells.length - 1];
      if (!measure || !cell || cell.address !== `${view.lastColumn}${index + 1}` || cell.colSpan || cell.style.whiteSpace !== "pre" || cell.style.textAlign !== "left" || annotations?.[cell.address]) return;
      const text = edits?.[cell.address] ?? cell.text;
      if (!text) return;
      measure.font = `${cell.style.fontStyle || "normal"} ${cell.style.fontWeight || 400} ${cell.style.fontSize || "13px"} ${cell.style.fontFamily || "sans-serif"}`;
      const extra = Math.min(32, Math.ceil((measure.measureText(text).width + 8 - view.widths[view.widths.length - 1]) / view.defaultWidth));
      if (extra > 0) { spans.set(cell.address, extra); columns = Math.max(columns, extra); }
    });
    return { spans, columns };
  }, [view, edits, annotations]);
  const widths = [...view.widths, ...Array<number>(extension.columns).fill(view.defaultWidth)];
  return (
    <div style={{ minWidth: 0 }}>
      <h3>{label}</h3>
      <div style={{ overflow: "auto", maxHeight: "80vh" }}>
        <table
          aria-label={label}
          style={{
            tableLayout: "fixed",
            background: "white",
            color: "#171717",
            borderCollapse: "collapse",
            width: widths.reduce((sum, width) => sum + width, 0),
          }}
        >
          <colgroup>
            {widths.map((width, index) => (
              <col key={index} style={{ width }} />
            ))}
          </colgroup>
          <tbody>
            {view.rows.map((row, index) => (
              <tr key={index} style={{ height: `${row.height}pt` }}>
                {row.cells.map((cell, position) => {
                  const text = edits?.[cell.address] ?? cell.text;
                  const note = annotations?.[cell.address];
                  const editable = onEdit && !cell.formula && (!canEdit || canEdit(cell.address, cell.text));
                  const editor = !cell.formula && renderEditor?.(cell.address, cell.text);
                  const spill = !!text && cell.style.whiteSpace === "pre" && !editor && !note && !cell.colSpan && cell.style.textAlign === "left" && position === row.cells.length - 1;
                  return (
                    <td
                      key={cell.address}
                      data-address={cell.address}
                      onClick={editable && !editor ? () => onEdit(cell.address, text) : undefined}
                      style={{
                        whiteSpace: "pre-wrap",
                        overflowWrap: "anywhere",
                        border: "1px solid #dce3de",
                        padding: "0 3px",
                        ...cell.style,
                        overflow: spill || editor || note ? "visible" : "hidden",
                      }}
                      rowSpan={cell.rowSpan}
                      colSpan={cell.colSpan ?? (extension.spans.get(cell.address) ?? 0) + 1}
                    >
                      {editor || (editable ? (
                        <button
                          type="button"
                          aria-label={label === "本次报表" ? `编辑报表 ${cell.address}` : label === "原件" ? `编辑对应草稿 ${cell.address}` : `编辑 ${cell.address}`}
                          style={{
                            font: "inherit",
                            color: "inherit",
                            textAlign: "inherit",
                            whiteSpace: "inherit",
                            background: "transparent",
                            border: 0,
                            padding: 0,
                            width: "100%",
                            minHeight: "1.4em",
                          }}
                        >
                          <span style={spill ? { display: "inline-block", width: "max-content" } : undefined}>{text}</span>
                        </button>
                      ) : (
                        text
                      ))}
                      {note && <div className="cell-binding">
                        <strong>已绑定{note.label && ` · ${note.label}`}</strong>
                        <code>{note.key}</code>
                        {onUnbind && <Button className="unbind-cell" type="text" size="small" title="取消绑定" aria-label={`取消绑定 ${cell.address}`} onClick={event => {
                          event.stopPropagation();
                          onUnbind(cell.address);
                        }}>×</Button>}
                        {note.value !== undefined && <span>取值：{note.value}</span>}
                      </div>}
                    </td>
                  );
                })}
                {Array.from({ length: extension.columns - (extension.spans.get(`${view.lastColumn}${index + 1}`) ?? 0) }, (_, column) => <td key={`grid-${column}`} aria-hidden="true" style={{ border: "1px solid #dce3de", padding: 0 }} />)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

type GeneratedReport = {
  url: string; name: string; date: string; code: string; original: Blob;
  values: Record<string, Record<string, string>>; sheets: SheetView[]; missing: string[];
  writable: Record<string, Set<string>>;
};

function ReportEditor({ report, initialIndex }: { report: GeneratedReport; initialIndex: number }) {
  const [index, setIndex] = useState(initialIndex);
  const [changes, setChanges] = useState<Record<string, Record<string, string>>>({});
  const [manualInputs, setManualInputs] = useState<Record<string, string[]>>({});
  const [edit, setEdit] = useState<{ address: string; text: string }>();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const sheet = report.sheets[index];
  const values = { ...report.values[sheet.name], ...changes[sheet.name] };
  function manualFields(address: string, originalText: string) {
    const template = report.values[sheet.name][address] ?? originalText;
    if (!/^(?:\s*(?:记录人|复核人?|审核人?|填写人|签名|日期)\s*[:：]\s*(?:年\s*月\s*日\s*)?)+$/u.test(template)) return null;
    const fields = Array.from(template.matchAll(/(记录人|复核人?|审核人?|填写人|签名|日期)(\s*[:：])(\s*)(年\s*月\s*日)?/gu));
    const key = JSON.stringify([sheet.name, address]);
    const current = manualInputs[key] ?? fields.map(() => "");
    return <span>{fields.map((field, position) => <label key={position} style={{display:"inline-flex", alignItems:"center", marginRight:16}}>
      {field[1]}{field[2]}<input aria-label={field[1]} type={field[1] === "日期" ? "date" : "text"} style={{width: field[1] === "日期" ? "10em" : "7em"}} value={current[position]} onChange={event => {
        const next = current.map((value, index) => index === position ? event.target.value : value);
        setManualInputs(previous => ({...previous, [key]:next}));
        let text = template;
        for (let index = fields.length - 1; index >= 0; index--) {
          const match = fields[index], input = next[index];
          if (!input || match.index === undefined) continue;
          const formatted = match[4] ? input.replace(/^(\d+)-(\d+)-(\d+)$/, "$1年$2月$3日") : input;
          text = text.slice(0, match.index) + match[1] + match[2] + formatted + match[3] + text.slice(match.index + match[0].length);
        }
        setChanges(previous => ({...previous, [sheet.name]: {...previous[sheet.name], [address]:text}}));
      }} />
    </label>)}</span>;
  }
  const missing = report.missing.filter(item => !Object.entries(changes).some(([name, cells]) => Object.entries(cells).some(([address, value]) => value.trim() && (item === `${name} ${address}` || item.startsWith(`${name} ${address}（`)))));
  async function download() {
    setSaving(true); setError("");
    try {
      const all = Object.fromEntries(report.sheets.map(({name}) => [name, {...report.values[name], ...changes[name]}]));
      const url = URL.createObjectURL(await exportWorkbook(report.original, report.sheets, all));
      const link = document.createElement("a"); link.href = url; link.download = report.name; link.click();
      window.setTimeout(() => URL.revokeObjectURL(url), 30000);
    } catch (reason) { setError(reason instanceof Error ? reason.message : "下载失败，请重试"); }
    finally { setSaving(false); }
  }
  return <>
    <p>巡检执行日期：{report.date || "—"}　任务编码：{report.code}</p>
    <label>报表工作表 <select disabled={!!edit} value={index} onChange={event => setIndex(Number(event.target.value))}>
      {report.sheets.map((item, pos) => <option key={item.name} value={pos}>{item.name}</option>)}
    </select></label>
    <p>点击数据格可修改或补填。确认后请下载留存；修改不会写回模板或巡检记录。</p>
    <button type="button" disabled={!!edit || saving} onClick={download}>{saving ? "正在导出…" : "下载完整 Excel"}</button>
    {error && <p role="alert">{error}</p>}
    <Sheet label="本次报表" view={sheet} edits={values} canEdit={(address, text) => (!edit || edit.address === address) && (!text.trim() || report.writable[sheet.name].has(address))}
      onEdit={(address, text) => setEdit({address, text})} renderEditor={(address, originalText) => manualFields(address, originalText) || (edit?.address === address && edit && <div>
        <textarea autoFocus aria-label={`报表 ${address} 的值`} value={edit.text} onChange={event => setEdit({...edit, text: event.target.value})} />
        <button type="button" onClick={() => { setChanges({...changes, [sheet.name]: {...changes[sheet.name], [address]: edit.text}}); setEdit(undefined); }}>确认修改</button>
        <button type="button" onClick={() => setEdit(undefined)}>取消修改</button>
      </div>)} />
    {!!missing.length && <p role="status">以下字段未匹配或没有值，已留空：{missing.join("、")}</p>}
  </>;
}

export default function TemplateWorkbench() {
  const request = useContext(RequestContext);
  const [selection, setSelection] = useState<SourceSelection>();
  const [binding, setBinding] = useState("");
  const [formula, setFormula] = useState("");
  const formulaInput = useRef<HTMLTextAreaElement>(null);
  function insertFormula(token: string) {
    const input = formulaInput.current;
    if (!input) return;
    const start = input.selectionStart;
    setFormula(formula.slice(0, start) + token + formula.slice(input.selectionEnd));
    requestAnimationFrame(() => { input.focus(); input.setSelectionRange(start + token.length, start + token.length); });
  }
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
  function resolveBinding(item: CellBinding): { value?: string; error?: string; invalid?: boolean } {
    const position = (key: string) => selection?.meta.fields.findIndex(field => field.key === key) ?? -1;
    let parsed;
    try {
      if (typeof item !== "string") parsed = compileFormula(item.formula);
      for (const key of parsed?.fields ?? [item as string]) {
        if (selection && position(key) < 0) throw Error(`数据源中没有字段 ${key}`);
      }
    } catch (error) { return { error: (error as Error).message, invalid: true }; }
    if (!selection?.row) return {};
    const row = selection.row;
    const read = (key: string) => {
      const value = row.values[position(key)];
      if (!value?.trim()) throw Error(`${key} 字段为空，请核对`);
      return displayValue(key, value);
    };
    try { return { value: String(parsed ? parsed.evaluate(read) : read(item as string)) }; }
    catch (error) { return { error: (error as Error).message }; }
  }
  const formulaPreview = binding === "=formula" && edit ? resolveBinding({ formula }) : undefined;
  const annotations = showBindings ? Object.fromEntries(bindings.map(([address, item]) => {
    const resolved = resolveBinding(item);
    return [address, { key: typeof item === "string" ? item : item.formula, label: typeof item === "string" ? selection?.meta.fields.find(field => field.key === item)?.label : "公式", value: resolved.error ?? resolved.value }];
  })) : undefined;
  const targets = useMemo(() => new Map(sheets.map(sheet => [sheet.name, bindingTargets(sheet, Object.keys(draft?.bindings?.[sheet.name] ?? {}), draft?.edits[sheet.name])])), [draft, sheets]);
  const previewBindings = useMemo(() => sheets.flatMap(sheet => {
    const fields = draft?.bindings?.[sheet.name] ?? {};
    const edits = draft?.edits[sheet.name];
    return sheet.rows.flatMap(row => row.cells.flatMap(cell => {
      const item = fields[cell.address];
      if (!item) return [];
      const keys = typeof item === "string" ? [item] : compileFormula(item.formula).fields;
      const label = templateFieldName(sheet, cell.address, edits?.[cell.address] ?? cell.text, edits, true);
      const address = targets.get(sheet.name)?.get(cell.address) ?? cell.address;
      return keys.map(key => ({key, field: label, location: `${sheet.name} · ${address}`}));
    }));
  }), [draft, sheets, targets]);
  function filled(sheet: SheetView) {
    const values = { ...draft?.edits[sheet.name] },
      missing: string[] = [];
    for (const [bound, field] of Object.entries(
      draft?.bindings?.[sheet.name] || {},
    )) {
      const address = targets.get(sheet.name)?.get(bound);
      if (!address) { missing.push(`${sheet.name} ${bound}（没有可填写的目标格）`); continue; }
      if (address !== bound && targets.get(sheet.name)?.get(address) === address) continue;
      const resolved = resolveBinding(field);
      const result = resolved.value ?? "";
      const template =
        values[address] ??
        sheet.rows
          .flatMap((row) => row.cells)
          .find((cell) => cell.address === address)?.text ??
        "";
      values[address] = /\{[^{}]+\}/.test(template)
        ? template.replace(/\{[^{}]+\}/, () => result)
        : result;
      if (result === "") missing.push(`${sheet.name} ${address}${resolved.error ? `（${resolved.error}）` : ""}`);
    }
    return { values, missing };
  }
  const slots = useMemo(() => sheets.flatMap(sheet => {
    const assigned = new Set(targets.get(sheet.name)?.values());
    return sheet.rows.flatMap(row => row.cells.flatMap(cell => {
    if (cell.formula || assigned.has(cell.address)) return [];
    const text = draft?.edits[sheet.name]?.[cell.address] ?? cell.text;
    return Array.from(text.matchAll(/\{[^{}]+\}/g), match => ({ sheet: sheet.name, address: cell.address, text,
      label: `${sheet.name} ${templateFieldName(sheet, cell.address, text, draft?.edits[sheet.name])} ${match[0]}` }));
  })); }), [sheets, draft, targets]);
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
    const link = document.createElement("a"); link.href = url; link.download = name; link.click();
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
            <button type="button" onClick={() => leaveCell() && setPreviewMode(compare ? "draft" : "compare")}>
              {compare ? "返回草稿预览" : "对照原件"}
            </button>{" "}
            <button type="button" aria-expanded={showBindings} onClick={() => leaveCell() && setPreviewMode(showBindings ? "draft" : "bindings")}>
              {showBindings ? "收起绑定变量" : "绑定变量"}
            </button>
            {showBindings && <section aria-label="绑定变量预览" style={{ overflowX: "auto" }}>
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
                <button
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
                </button>{" "}
                <button onClick={() => setEdit(undefined)}>取消</button>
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
                      style={{ width: "100%" }}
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
                    {binding === "=formula" && <section aria-label="公式编辑器">
                      <label>公式表达式<textarea ref={formulaInput} value={formula} onChange={event => setFormula(event.target.value)} placeholder={'例如：[exec_value] * 2，或 [cycle_value] & "小时"'} /></label>
                      <Select aria-label="插入公式字段" showSearch value={null} placeholder="搜索并插入字段" optionFilterProp="label" style={{ minWidth: 220 }}
                        options={selection.meta.fields.map(field => ({ value: field.key, label: `${field.label} · ${field.key}` }))}
                        onChange={(key: string) => insertFormula(`[${key}]`)} />
                      {["+", "-", "*", "/", "(", ")", "&"].map(token => <button type="button" key={token} onClick={() => insertFormula(token)}>{token}</button>)}
                      <p>使用括号调整运算顺序；用 &amp; 拼接文本。文字常量放在英文双引号内。</p>
                      {["cycle_value", "cycle_unit_name"].every(key => selection.meta.fields.some(field => field.key === key)) &&
                        <button type="button" onClick={() => setFormula("[cycle_value] & [cycle_unit_name]")}>使用执行周期公式（数值＋单位）</button>}
                      <p role="status">{formulaPreview?.error ?? (formulaPreview?.value !== undefined ? `试算结果：${formulaPreview.value}` : "请选择唯一一条巡检记录查看试算结果。")}</p>
                    </section>}
                    <button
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
                    </button>
                  </>
                ) : <p>请先在下方导入巡检数据，再绑定来源字段。</p>}
                <button onClick={() => setEdit(undefined)}>取消</button>
              </div>
            )}
          </details>
        )}
        {view && draft && <button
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
            </button>}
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
        <button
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
        </button>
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
