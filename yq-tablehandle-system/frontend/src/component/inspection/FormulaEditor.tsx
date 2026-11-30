import { useRef } from "react";
import { Button, Select } from "antd";
import type { SourceField } from "../../services/inspectionStore";
import styles from "./FormulaEditor.module.less";

type Props = {
  formula: string;
  setFormula: (value: string) => void;
  fields: SourceField[];
  preview?: { value?: string; error?: string };
};

export default function FormulaEditor({ formula, setFormula, fields, preview }: Props) {
  const formulaInput = useRef<HTMLTextAreaElement>(null);
  function insertFormula(token: string) {
    const input = formulaInput.current;
    if (!input) return;
    const start = input.selectionStart;
    setFormula(formula.slice(0, start) + token + formula.slice(input.selectionEnd));
    requestAnimationFrame(() => { input.focus(); input.setSelectionRange(start + token.length, start + token.length); });
  }
  return <section aria-label="公式编辑器">
    <label>公式表达式<textarea ref={formulaInput} value={formula} onChange={event => setFormula(event.target.value)} placeholder={'例如：[exec_value] * 2，或 [cycle_value] & "小时"'} /></label>
    <Select aria-label="插入公式字段" showSearch value={null} placeholder="搜索并插入字段" optionFilterProp="label" className={styles.fieldPicker}
      options={fields.map(field => ({ value: field.key, label: `${field.label} · ${field.key}` }))}
      onChange={(key: string) => insertFormula(`[${key}]`)} />
    {["+", "-", "*", "/", "(", ")", "&"].map(token => <Button htmlType="button" key={token} onClick={() => insertFormula(token)}>{token}</Button>)}
    <p>使用括号调整运算顺序；用 &amp; 拼接文本。文字常量放在英文双引号内。</p>
    {["cycle_value", "cycle_unit_name"].every(key => fields.some(field => field.key === key)) &&
      <Button htmlType="button" onClick={() => setFormula("[cycle_value] & [cycle_unit_name]")}>使用执行周期公式（数值＋单位）</Button>}
    <p role="status">{preview?.error ?? (preview?.value !== undefined ? `试算结果：${preview.value}` : "请选择唯一一条巡检记录查看试算结果。")}</p>
  </section>;
}
