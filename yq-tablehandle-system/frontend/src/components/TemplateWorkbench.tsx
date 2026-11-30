import { useEffect, useMemo, useState } from "react";
import { Select } from "antd";
import { openSheets, templateFieldName, type SheetView } from "./templateSheet";
import {
  listDrafts,
  readDraft,
  saveDraft,
  type TemplateDraft,
} from "./templateStore";
import InspectionSource, { type SourceSelection } from "./InspectionSource";

function Sheet({
  view,
  edits,
  annotations,
  onEdit,
  label = onEdit ? "模板草稿" : "原件",
}: {
  view: SheetView;
  edits?: Record<string, string>;
  annotations?: Record<string, { key: string; label?: string; value?: string }>;
  onEdit?: (address: string, text: string) => void;
  label?: string;
}) {
  return (
    <div style={{ minWidth: 0 }}>
      <h3>{label}</h3>
      <div style={{ overflow: "auto", maxHeight: "80vh" }}>
        <table
          aria-label={label}
          style={{
            tableLayout: "fixed",
            borderCollapse: "collapse",
            width: view.widths.reduce((sum, width) => sum + width, 0),
          }}
        >
          <colgroup>
            {view.widths.map((width, index) => (
              <col key={index} style={{ width }} />
            ))}
          </colgroup>
          <tbody>
            {view.rows.map((row, index) => (
              <tr key={index} style={{ height: `${row.height}pt` }}>
                {row.cells.map((cell) => {
                  const text = edits?.[cell.address] ?? cell.text;
                  const note = annotations?.[cell.address];
                  return (
                    <td
                      key={cell.address}
                      data-address={cell.address}
                      onClick={onEdit && !cell.formula ? () => onEdit(cell.address, text) : undefined}
                      style={{
                        whiteSpace: "pre-wrap",
                        overflowWrap: "anywhere",
                        border: "1px solid #dce3de",
                        ...cell.style,
                      }}
                      rowSpan={cell.rowSpan}
                      colSpan={cell.colSpan}
                    >
                      {onEdit && !cell.formula ? (
                        <button
                          type="button"
                          aria-label={label === "原件" ? `编辑对应草稿 ${cell.address}` : `编辑 ${cell.address}`}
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
                          {text}
                        </button>
                      ) : (
                        text
                      )}
                      {note && <div className="cell-binding">
                        <strong>已绑定{note.label && ` · ${note.label}`}</strong>
                        <code>{note.key}</code>
                        {note.value !== undefined && <span>取值：{note.value}</span>}
                      </div>}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default function TemplateWorkbench() {
  const [selection, setSelection] = useState<SourceSelection>();
  const [binding, setBinding] = useState("");
  const [previewMode, setPreviewMode] = useState<"draft" | "compare" | "bindings">("draft");
  const compare = previewMode === "compare";
  const showBindings = previewMode === "bindings";
  const [report, setReport] = useState<{
    name: string;
    date: string;
    code: string;
    values: Record<string, Record<string, string>>;
    sheets: SheetView[];
    missing: string[];
  }>();
  const [reportIndex, setReportIndex] = useState(0);
  const [library, setLibrary] = useState<{ id: string; name: string }[]>([]);
  const [draft, setDraft] = useState<TemplateDraft>();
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
  const boundKeys = useMemo(() => new Set(Object.values(draft?.bindings ?? {}).flatMap(Object.values)), [draft?.bindings]);
  const filterFields = useMemo(() => (draft?.filterFields ?? []).filter(key => boundKeys.has(key)), [draft?.filterFields, boundKeys]);
  function selectCell(address: string, text: string) {
    if (!draft || !leaveCell()) return;
    setEdit({ address, text: draft.edits[view.name]?.[address] ?? text });
    setBinding(draft.bindings?.[view.name]?.[address] || "");
  }
  const bindings = Object.entries(draft?.bindings?.[view?.name] ?? {});
  const annotations = showBindings ? Object.fromEntries(bindings.map(([address, key]) => {
    const position = selection?.meta.fields.findIndex(field => field.key === key) ?? -1;
    const value = selection && position < 0 ? "数据源中没有此字段" : !selection?.row ? undefined : selection.row.values[position] || "字段为空，请核对";
    return [address, { key, label: selection?.meta.fields[position]?.label, value }];
  })) : undefined;
  function filled(sheet: SheetView) {
    const values = { ...draft?.edits[sheet.name] },
      missing: string[] = [];
    for (const [address, field] of Object.entries(
      draft?.bindings?.[sheet.name] || {},
    )) {
      const fieldIndex =
        selection?.meta.fields.findIndex((item) => item.key === field) ?? -1;
      const result = selection?.row?.values[fieldIndex] ?? "";
      const template =
        values[address] ??
        sheet.rows
          .flatMap((row) => row.cells)
          .find((cell) => cell.address === address)?.text ??
        "";
      values[address] = /\{[^{}]+\}/.test(template)
        ? template.replace(/\{[^{}]+\}/, () => result)
        : result;
      if (result === "") missing.push(`${sheet.name} ${address}`);
    }
    return { values, missing };
  }
  const canGenerate =
    draft &&
    !dirty &&
    !edit &&
    selection &&
    selection.count <= 1 &&
    Object.values(draft.bindings || {}).some(
      (fields) => Object.keys(fields).length,
    );
  return (
    <section className="card" aria-label="模板校对">
      <h2>模板校对</h2>
      <p>
        上传空白 XLSX
        表样，对照原件校对草稿文字。此版本的模板仅保存在当前浏览器。
      </p>
      <fieldset disabled={busy} style={{ border: 0, padding: 0, minWidth: 0 }}>
        <label>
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
          <div>
            <p>
              {draft.name}　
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
            </p>
            <button type="button" onClick={() => leaveCell() && setPreviewMode(compare ? "draft" : "compare")}>
              {compare ? "返回草稿预览" : "对照原件"}
            </button>{" "}
            <button type="button" aria-expanded={showBindings} onClick={() => leaveCell() && setPreviewMode(showBindings ? "draft" : "bindings")}>
              {showBindings ? "收起绑定变量" : "绑定变量"}
            </button>
            {showBindings && <section aria-label="绑定变量预览" style={{ overflowX: "auto" }}>
              <h3>{view.name} · 已绑定 {bindings.length} 个单元格</h3>
              {!bindings.length ? <p>当前工作表还没有已确认的绑定。点击草稿单元格，选择来源字段后点「确认字段绑定」。</p> : <>
                <p>{!selection ? "请在下方「巡检数据源」导入数据并选择计划日期。" :
                  `${selection.meta.name} · ${selection.date} · ${selection.row ? `任务 ${selection.row.code}` : selection.count ? `命中 ${selection.count} 条，请用任务编码筛选到一条再预览取值。` : "未找到记录，请核对。"}`}</p>
              </>}
            </section>}
            <div className={`template-preview${compare ? " comparing" : ""}`}>
              <Sheet
                view={view}
                label="模板草稿"
                annotations={annotations}
                edits={
                  previewMode === "draft" && selection?.row ? filled(view).values : draft.edits[view.name]
                }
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
                        ...selection.meta.fields.map(field => ({ value: field.key, label: `${field.label} · ${field.key}` })),
                      ]}
                    />
                    <button
                      onClick={() => {
                        const fields = { ...draft.bindings?.[view.name] };
                        if (binding) fields[edit.address] = binding;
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
                ) : <p>请先在下方导入巡检数据并选择计划日期，再绑定来源字段。</p>}
                <button onClick={() => setEdit(undefined)}>取消</button>
              </div>
            )}
            <button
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
            </button>
          </div>
        )}
      </fieldset>
      <p role="status">{busy ? "正在读取或保存模板…" : notice}</p>
      <InspectionSource onSelection={setSelection} boundKeys={boundKeys} filterFields={filterFields} templateId={draft?.id}
        onFiltersChange={filterFields => {
          if (!draft) return;
          setDraft({ ...draft, filterFields });
          setDirty(true);
          setNotice("筛选项已调整，请保存模板");
        }} />
      {draft && (
        <button
          disabled={!canGenerate || busy}
          onClick={() => {
            if (!selection || !canGenerate) return;
            const results = sheets.map(filled);
            setReport({
              name: draft.name,
              date: selection.date,
              code: selection.row?.code || selection.code,
              sheets,
              values: Object.fromEntries(
                sheets.map((sheet, pos) => [sheet.name, results[pos].values]),
              ),
              missing: results.flatMap((result) => result.missing),
            });
            setReportIndex(index);
          }}
        >
          生成本次报表
        </button>
      )}
      {report && (
        <section>
          <h3>本次报表 · {report.name}</h3>
          <p>
            巡检计划日期：{report.date}　任务编码：{report.code || "无匹配记录"}
          </p>
          <label>
            报表工作表{" "}
            <select
              value={reportIndex}
              onChange={(event) => setReportIndex(Number(event.target.value))}
            >
              {report.sheets.map((sheet, pos) => (
                <option key={sheet.name} value={pos}>
                  {sheet.name}
                </option>
              ))}
            </select>
          </label>
          <Sheet
            label="本次报表"
            view={report.sheets[reportIndex]}
            edits={report.values[report.sheets[reportIndex].name]}
          />
          {!!report.missing.length && (
            <p role="status">未找到记录，请核对：{report.missing.join("、")}</p>
          )}
        </section>
      )}
    </section>
  );
}
