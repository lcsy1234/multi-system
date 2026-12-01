import { useContext, useEffect, useRef, useState } from "react";
import { Button, Select } from "antd";
import type { SourceField } from "../../services/inspectionStore";
import styles from "./FormulaEditor.module.less";

import { RequestContext } from "../../service";
import { FETCH_URLS } from "../../config.url.tablehandle";
import { compileFormula } from "../../utils/bindingFormula";

type Props = {
  fieldLabel: string;
  cache: Map<string, Promise<string>>;
  formula: string;
  setFormula: (value: string) => void;
  fields: SourceField[];
  preview?: { value?: string; error?: string };
};

export default function FormulaEditor({ formula, setFormula, fields, preview, fieldLabel, cache }: Props) {
  const formulaInput = useRef<HTMLTextAreaElement>(null);
  const request = useContext(RequestContext);
  const [candidate,setCandidate] = useState<string>();
  const [failed,setFailed] = useState(false);
  const [attempt,setAttempt] = useState(0);
  const cacheKey = JSON.stringify([fieldLabel,fields]);
  useEffect(()=>{
    let active=true;
    setCandidate(undefined);
    setFailed(false);
    let pending=cache.get(cacheKey);
    if (!pending) {
      pending=request<{formula:string}>(FETCH_URLS.inspectionFormula,{label:fieldLabel,fields}).then(({formula:expression})=>{
        if (expression === "") return "";
        const parsed=compileFormula(expression);
        if (!parsed.fields.length || parsed.fields.some(key=>!fields.some(field=>field.key===key))) throw Error("公式缺少有效来源字段");
        return expression;
      });
      cache.set(cacheKey,pending);
    }
    pending.then(value=>{if(active)setCandidate(value);}).catch(()=>{if(active)setFailed(true);});
    return ()=>{active=false;};
  },[fieldLabel,fields,cacheKey,cache,request,attempt]);
  function retry() {
    cache.delete(cacheKey);
    setAttempt(value=>value+1);
  }
  function insertFormula(token: string) {
    const input = formulaInput.current;
    if (!input) return;
    const start = input.selectionStart;
    setFormula(formula.slice(0, start) + token + formula.slice(input.selectionEnd));
    requestAnimationFrame(() => { input.focus(); input.setSelectionRange(start + token.length, start + token.length); });
  }
  return <section aria-label="公式编辑器">
    <div aria-label="AI 公式推荐" role="status">
      {failed ? <>AI 公式推荐暂不可用。<Button onClick={retry}>重试公式推荐</Button></> : candidate === undefined ? "AI 正在推荐公式，可继续编辑" : candidate ? <>
        AI 推荐公式　<code>{candidate}</code> <Button onClick={()=>setFormula(candidate)}>采用此公式</Button>
      </> : <>AI 暂无合适公式。<Button onClick={retry}>重新推荐公式</Button></>}
    </div>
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
