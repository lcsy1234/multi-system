import { useState } from "react";
import { Button, Input, Select } from "antd";
import type { GeneratedReport } from "../../types/inspectionReport";
import { exportWorkbook } from "../../utils/templateSheet";
import { parseManualFields, formatManualField, formatManualFields } from "../../utils/manualReportFields";
import Sheet from "./Sheet";
import { downloadFile } from "../../utils/download";
import styles from "./ReportEditor.module.less";

export default function ReportEditor({ report, initialIndex }: { report: GeneratedReport; initialIndex: number }) {
  const [index, setIndex] = useState(initialIndex);
  const [changes, setChanges] = useState<Record<string, Record<string, string>>>({});
  const [manualInputs, setManualInputs] = useState<Record<string, string[]>>({});
  const [activeField, setActiveField] = useState<{ key: string; position: number }>();
  const [edit, setEdit] = useState<{ address: string; text: string }>();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const sheet = report.sheets[index];
  const values = { ...report.values[sheet.name], ...changes[sheet.name] };
  function manualFields(address: string, originalText: string) {
    const template = report.values[sheet.name][address] ?? originalText;
    const fields = parseManualFields(template);
    if (!fields.length) return null;
    if(changes[sheet.name]?.[address] !== undefined && !manualInputs[JSON.stringify([sheet.name,address])]) return null;
    const key = JSON.stringify([sheet.name, address]);
    const current = manualInputs[key] ?? fields.map(() => "");
    return <span>{template.slice(0, fields[0].index)}{fields.map((field, position) => {
      const active = activeField?.key === key && activeField.position === position;
      const display = formatManualField(field, current[position]);
      function finish(value: string) {
        const next = current.map((previous, index) => index === position ? value : previous);
        setManualInputs(previous => ({...previous, [key]:next}));
        const text = formatManualFields(template, fields, next);
        setChanges(previous => ({...previous, [sheet.name]: {...previous[sheet.name], [address]:text}}));
        setActiveField(undefined);
      }
      return <span key={position} className={styles.manualField}>
        <button type="button" aria-label={`编辑${field[1]}`} disabled={!!edit} tabIndex={active ? -1 : 0}
          onClick={() => setActiveField({key, position})}>{display}</button>
        {active && <input autoFocus aria-label={field[1]} type={field[1] === "日期" ? "date" : "text"}
          style={{left: `${field[1].length + 1}em`}} defaultValue={current[position]}
          onBlur={event => finish(event.currentTarget.value)} onKeyDown={event => {
            if (event.nativeEvent.isComposing) return;
            if (event.key === 'Enter') event.currentTarget.blur();
            if (event.key === 'Escape') {
              event.currentTarget.value = current[position];
              event.currentTarget.blur();
            }
          }} />}
      </span>;
    })}</span>;
  }
  const missing = report.missing.filter(item => !Object.entries(changes).some(([name, cells]) => Object.entries(cells).some(([address, value]) => value.trim() && (item === `${name} ${address}` || item.startsWith(`${name} ${address}（`)))));
  async function download() {
    setSaving(true); setError("");
    try {
      const url = URL.createObjectURL(await exportWorkbook(report.original, report.sheets, report.values, changes));
      downloadFile(url, report.name);
      window.setTimeout(() => URL.revokeObjectURL(url), 30000);
    } catch (reason) { setError(reason instanceof Error ? reason.message : "下载失败，请重试"); }
    finally { setSaving(false); }
  }
  return <>
    <p>巡检执行日期：{report.date || "—"}　任务编码：{report.code}</p>
    <label>报表工作表 <Select aria-label="报表工作表" className={styles.sheetSelect} disabled={!!edit} value={index} onChange={setIndex} options={report.sheets.map((item, value) => ({label: item.name, value}))} /></label>
    <p>点击单元格可修改标题、补填数据，或输入以 = 开头的 Excel 公式。确认后下载，公式在 Excel 打开时计算。</p>
    <Button htmlType="button" disabled={!!edit || saving} onClick={download}>{saving ? "正在导出…" : "下载完整 Excel"}</Button>
    {error && <p role="alert">{error}</p>}
    {report.notes.map(note=><p key={note}>{note}</p>)}
    <Sheet allowFormulaEdit label="本次报表" view={sheet} edits={values} canEdit={address => !edit || edit.address === address}
      onEdit={(address, text) => setEdit({address, text})} renderEditor={(address, originalText) => (edit?.address === address && edit ? <div>
        <Input.TextArea autoFocus aria-label={`报表 ${address} 的值`} value={edit.text} onChange={event => setEdit({...edit, text: event.target.value})} />
        <Button htmlType="button" onClick={() => { setChanges({...changes, [sheet.name]: {...changes[sheet.name], [address]: edit.text}}); setManualInputs(previous=>{const next={...previous};delete next[JSON.stringify([sheet.name,address])];return next;}); setEdit(undefined); }}>确认修改</Button>
        <Button htmlType="button" onClick={() => setEdit(undefined)}>取消修改</Button>
      </div> : manualFields(address, originalText))} />
    {!!missing.length && <p role="status">以下字段未匹配或没有值，已留空：{missing.join("、")}</p>}
  </>;
}
