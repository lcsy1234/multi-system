import { useEffect, useMemo, useRef, useState } from "react";
import { recommendationLabels,useBindingRecommendations } from "../../hooks/useBindingRecommendations";
import { executionField, sourceDay, type SourceMeta } from "../../services/inspectionStore";
import { fillDynamicRows } from "../../utils/dynamicReport";
import { compileFormula } from "../../utils/bindingFormula";
import styles from "./TemplateWorkbench.module.less";
import { Button, Select } from "antd";
import { bindingTargets, coords, colName, exportWorkbook, openSheets, templateFieldName, type SheetView } from "../../utils/templateSheet";
import {
  listDrafts,
  readDraft,
  saveDraft,
  type TemplateDraft,
} from "../../services/templateStore";
import InspectionChat from "./InspectionChat";
import FormulaEditor from "./FormulaEditor";
import Sheet from "./Sheet";
import { downloadFile } from "../../utils/download";
import ReportEditor from "./ReportEditor";
import type { GeneratedReport } from "../../types/inspectionReport";
import { useReportBindings } from "../../hooks/useReportBindings";
import type { SourceSelection } from "../../types/sourceSelection";
import InspectionSource from "./InspectionSource";

export default function TemplateWorkbench() {
  const [chatOpen,setChatOpen] = useState(false);
  const [repeat,setRepeat] = useState(false);
  const [rowKey,setRowKey] = useState("");
  const [rowValue,setRowValue] = useState("");
  const [sourceMeta,setSourceMeta]=useState<SourceMeta>();
  const [selection, setSelection] = useState<SourceSelection>();
  const [binding, setBinding] = useState("");
  const formulaRecommendations = useRef(new Map<string,Promise<string>>());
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
  const recommendations=useBindingRecommendations(showBindings,view,draft?.edits[view?.name],sourceMeta,draft?.id,draft?.recommendationCache);
  const matches = Object.entries(recommendations.entry?.mapping ?? {});
  const suggested=edit && recommendations.entry?.mapping[recommendations.labels[edit.address]?.[0]];
  const destination=edit && view && bindingTargets(view,[edit.address],draft?.edits[view.name]).get(edit.address);
  const dynamic=Object.values(draft?.repeats ?? {}).some(rules=>Object.keys(rules).length);
  const boundKeys = useMemo(() => new Set([...Object.values(draft?.bindings ?? {}).flatMap(Object.values).flatMap(item => typeof item === "string" ? [item] : compileFormula(item.formula).fields), executionField, "plan_start_time", "task_code"]), [draft?.bindings]);
  const filterFields = useMemo(() => (draft?.filterFields ?? []).filter(key => boundKeys.has(key)), [draft?.filterFields, boundKeys]);
  function selectCell(address: string, text: string) {
    if (!draft || !leaveCell()) return;
    setEdit({ address, text: draft.edits[view.name]?.[address] ?? text });
    const rule=draft.repeats?.[view.name]?.[address];
    const dest=bindingTargets(view,[address],draft.edits[view.name]).get(address);
    const labels=recommendations.labels;
    let repeatedHeading=false;
    if(dest && labels[dest]?.length) {
      const {col,row}=coords(dest);
      const right=colName(col+1)+row;
      const nextCell=view.rows[row-1].cells.find(cell=>cell.address===right);
      repeatedHeading=!!nextCell && !(draft.edits[view.name]?.[right] ?? nextCell.text).trim() &&
        labels[right]?.[0]===labels[dest][0];
    }
    setRepeat(!!rule || (!draft.bindings?.[view.name]?.[address] && repeatedHeading));setRowKey(rule?.key ?? "");setRowValue(rule?.value ?? "");
    const saved = draft.bindings?.[view.name]?.[address] ?? "";
    setBinding(typeof saved === "string" ? saved : "=formula");
    setFormula(typeof saved === "string" ? "" : saved.formula);
  }
  const bindings = Object.entries(draft?.bindings?.[view?.name] ?? {});
  function unbindCell(address: string) {
    if (!draft || !view || !leaveCell()) return;
    const fields = { ...draft.bindings?.[view.name] };
    delete fields[address];
    const rules={...draft.repeats?.[view.name]};delete rules[address];
    setDraft({ ...draft, repeats:{...draft.repeats,[view.name]:rules}, bindings: { ...draft.bindings, [view.name]: fields } });
    setDirty(true);
    setNotice(`${address} 已取消绑定，请保存模板`);
  }
  const {resolveBinding, targets, previewBindings, filled, slots} = useReportBindings(sheets, draft, selection, sourceMeta);
  const conflict=destination && bindings.find(([address])=>address!==edit?.address && targets.get(view?.name)?.get(address)===destination);
  const formulaPreview = binding === "=formula" && edit ? resolveBinding({ formula }) : undefined;
  const annotations = showBindings ? Object.fromEntries(bindings.map(([address, item]) => {
    const resolved = resolveBinding(item);
    return [address, { key: typeof item === "string" ? item : item.formula, label: typeof item === "string" ? selection?.meta.fields.find(field => field.key === item)?.label : "公式", value: resolved.error ?? resolved.value }];
  })) : undefined;
  async function generate() {
    if (!selection || !draft || generationBlocker) return;
    setReport(undefined);
    const results = sheets.map(filled);
    const values = Object.fromEntries(sheets.map((sheet, pos) => [sheet.name, results[pos].values]));
    const missing = results.flatMap(result => result.missing);
    for(const sheet of sheets) {
      const labels=recommendationLabels(sheet,draft.edits[sheet.name]);
      const mapping=recommendations.mappingFor(sheet.name,labels);
      const seen=new Set<string>();
      for(const slot of slots.filter(slot=>slot.sheet===sheet.name)) {
        if(seen.has(slot.address)) continue;
        seen.add(slot.address);
        let i=0;
        values[sheet.name][slot.address]=slot.text.replace(/\{[^{}]+\}/g,()=>{
          const key=mapping[labels[slot.address]?.[i++]];
          const value=key && resolveBinding(key).value;
          if(!value) missing.push(sheet.name+" "+slot.address);
          return value || "";
        });
      }
    }
    const result=await fillDynamicRows(sheets,draft,selection,targets,values,missing,resolveBinding);
    const blob = await exportWorkbook(draft.original, result.sheets, values);
    const url = URL.createObjectURL(blob);
    const code=selection.row?.code ?? "筛选结果";
    const name = `${draft.name.replace(/\.xlsx$/i, "")}-${code}.xlsx`;
    setReport({name,date:sourceDay(selection.row?.values[selection.meta.fields.findIndex(field=>field.key===executionField)]),code,sheets:result.sheets,values,missing:[...new Set(missing)],url,notes:result.notes,original:draft.original});
    setReportIndex(index);
    downloadFile(url, name);
  }
  const generationBlocker = generating ? "正在生成完整 Excel…" : busy ? "正在读取或保存模板，请稍等。"
    : edit ? "请先确认或取消当前单元格的编辑。"
    : dirty ? "模板或筛选项有未保存的修改，请先点「保存模板」。"
    : !selection ? "请检查巡检数据源连接，并等待筛选完成。"
    : dynamic ? "" : !selection.row && selection.count > 1 ? `命中 ${selection.count} 条记录，请在预览记录下点「选用这条记录」。` : !selection.row ? "未命中巡检记录，无法生成 Excel。" : "";
  return (
    <div className={chatOpen ? styles.withChat : undefined}>
    <InspectionChat key={draft?.id} open={chatOpen} setOpen={setChatOpen} context={{
      sheet: view?.name, cell: edit?.address, label: edit && view && draft ? templateFieldName(view, edit.address, edit.text, draft.edits[view.name]) : undefined,
      binding: edit ? (binding === "=formula" ? formula : binding) : undefined, fields: sourceMeta?.fields ?? [],
    }} />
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
              <p role="status">{recommendations.entry?.status==="pending" ? "正在推荐，可继续手动绑定" : recommendations.entry?.status==="ready" ? <> {matches.length ? `AI 推荐了 ${matches.length} 项字段匹配` : "AI 未匹配到可推荐的变量"} <Button onClick={recommendations.retry}>重新调用 AI</Button></> : recommendations.entry?.status==="error" ? <>推荐暂不可用，可手动绑定。<Button onClick={recommendations.retry}>重试推荐</Button></> : ""}</p>
              {matches.length > 0 && <ul aria-label="AI 推荐变量" className={styles.recommendationList}>
                {matches.map(([label,key])=><li key={label}><strong>{label}</strong> → {sourceMeta?.fields.find(field=>field.key===key)?.label} <code>{key}</code></li>)}
              </ul>}
              {!bindings.length ? <p>当前工作表还没有已确认的绑定。点击草稿单元格，选择来源字段后点「确认字段绑定」。</p> : <>
                <p>{!selection ? "等待后端返回巡检记录。" :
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
                {sourceMeta ? (
                  <>
                    <p>{destination ? `将写入 ${destination}` : "此处没有可填写的目标格，请选择空格或变量占位格。"}</p>
                    {conflict && <p>此格已由 {conflict[0]} 绑定，请先取消原绑定。</p>}
                    {suggested && <Button onClick={()=>setBinding(suggested)}>采用推荐 · {sourceMeta.fields.find(field=>field.key===suggested)?.label}（{suggested}）</Button>}
                    {binding!=="=formula" && recommendations.entry?.status==="ready" && !suggested && <p>此格暂无推荐，可手动选择字段或使用公式。</p>}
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
                        ...sourceMeta.fields.map(field => ({ value: field.key, label: `${field.label} · ${field.key}` })),
                      ]}
                    />
                    {binding === "=formula" && <FormulaEditor key={`${draft.id}:${view.name}:${edit.address}`} cache={formulaRecommendations.current} fieldLabel={recommendations.labels[edit.address]?.join(" / ") || templateFieldName(view,edit.address,edit.text,draft.edits[view.name],true)} formula={formula} setFormula={setFormula} fields={sourceMeta.fields} preview={formulaPreview} />}
                    <label><input type="checkbox" checked={repeat} onChange={event=>setRepeat(event.target.checked)} />按筛选记录向右填充</label>
                    {repeat && <div>
                      <p>每条记录占一列，含起始格最多 13 列。保留其他业务列，后续记录在右侧延伸。</p>
                      <label>本行筛选字段 <select value={rowKey} onChange={event=>setRowKey(event.target.value)}>
                        <option value="">使用报表筛选条件</option>
                        {sourceMeta.fields.map(field=><option key={field.key} value={field.key}>{field.label}</option>)}
                      </select></label>
                      {rowKey && <label>本行筛选值 <input value={rowValue} onChange={event=>setRowValue(event.target.value)} /></label>}
                    </div>}
                    <Button
                      disabled={formulaPreview?.invalid || (!!binding && (!destination || !!conflict || (repeat && !!rowKey && !rowValue.trim())))}
                      onClick={() => {
                        const fields = { ...draft.bindings?.[view.name] };
                        if (binding) fields[edit.address] = binding === "=formula" ? { formula: formula.trim() } : binding;
                        else delete fields[edit.address];
                        const rules={...draft.repeats?.[view.name]};
                        if(repeat && binding) rules[edit.address]={key:rowKey,value:rowValue.trim()};
                        else delete rules[edit.address];
                        setDraft({
                          ...draft,
                          repeats:{...draft.repeats,[view.name]:rules},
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
                ) : <p>请等待后端巡检数据源连接，再绑定来源字段。</p>}
                <Button aria-label="取消" onClick={() => setEdit(undefined)}>取消</Button>
              </div>
            )}
          </details>
        )}
        {view && draft && <Button
              disabled={!!edit || !dirty}
              onClick={() =>
                void run(async () => {
                  await saveDraft({ ...draft, recommendationCache:recommendations.snapshot(), updated: Date.now() });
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
      <fieldset className="desk-panel" disabled={busy || generating}><InspectionSource onSource={setSourceMeta} onSelection={setSelection} previewBindings={previewBindings} boundKeys={boundKeys} filterFields={filterFields} templateId={draft?.id}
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
        <p id="generation-hint" role="status">{generationBlocker || "使用已确认的绑定和就绪的变量匹配结果生成报表，空格可在线补填。"}</p>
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
    </div>
  );
}
