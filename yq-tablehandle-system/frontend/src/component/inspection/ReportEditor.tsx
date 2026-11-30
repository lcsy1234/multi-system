import { useState } from "react";
import { Button, Input, Select } from "antd";
import type { GeneratedReport } from "../../types/inspectionReport";
import { exportWorkbook } from "../../utils/templateSheet";
import { parseManualFields, formatManualFields } from "../../utils/manualReportFields";
import Sheet from "./Sheet";
import { downloadFile } from "../../utils/download";
import styles from "./ReportEditor.module.less";

export default function ReportEditor({ report, initialIndex }: { report: GeneratedReport; initialIndex: number }) {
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
    const fields = parseManualFields(template);
    if (!fields.length) return null;
    const key = JSON.stringify([sheet.name, address]);
    const current = manualInputs[key] ?? fields.map(() => "");
    return <span>{fields.map((field, position) => <label key={position} className={styles.manualField}>
      {field[1]}{field[2]}<Input aria-label={field[1]} type={field[1] === "日期" ? "date" : "text"}  value={current[position]} onChange={event => {
        const next = current.map((value, index) => index === position ? event.target.value : value);
        setManualInputs(previous => ({...previous, [key]:next}));
        const text = formatManualFields(template, fields, next);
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
      downloadFile(url, report.name);
      window.setTimeout(() => URL.revokeObjectURL(url), 30000);
    } catch (reason) { setError(reason instanceof Error ? reason.message : "下载失败，请重试"); }
    finally { setSaving(false); }
  }
  return <>
    <p>巡检执行日期：{report.date || "—"}　任务编码：{report.code}</p>
    <label>报表工作表 <Select aria-label="报表工作表" className={styles.sheetSelect} disabled={!!edit} value={index} onChange={setIndex} options={report.sheets.map((item, value) => ({label: item.name, value}))} /></label>
    <p>点击数据格可修改或补填。确认后请下载留存；修改不会写回模板或巡检记录。</p>
    <Button htmlType="button" disabled={!!edit || saving} onClick={download}>{saving ? "正在导出…" : "下载完整 Excel"}</Button>
    {error && <p role="alert">{error}</p>}
    <Sheet label="本次报表" view={sheet} edits={values} canEdit={(address, text) => (!edit || edit.address === address) && (!text.trim() || report.writable[sheet.name].has(address))}
      onEdit={(address, text) => setEdit({address, text})} renderEditor={(address, originalText) => manualFields(address, originalText) || (edit?.address === address && edit && <div>
        <Input.TextArea autoFocus aria-label={`报表 ${address} 的值`} value={edit.text} onChange={event => setEdit({...edit, text: event.target.value})} />
        <Button htmlType="button" onClick={() => { setChanges({...changes, [sheet.name]: {...changes[sheet.name], [address]: edit.text}}); setEdit(undefined); }}>确认修改</Button>
        <Button htmlType="button" onClick={() => setEdit(undefined)}>取消修改</Button>
      </div>)} />
    {!!missing.length && <p role="status">以下字段未匹配或没有值，已留空：{missing.join("、")}</p>}
  </>;
}
