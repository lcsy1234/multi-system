import {useEffect,useMemo,useState} from 'react';
import {Button, Input} from 'antd';
import type {SheetView} from '../../utils/templateSheet';
import {comparisons, conditionFill, expandConditions, fills, rangeBounds, validateRule, type FormatRule} from '../../utils/reportConditions';
import {coords} from '../../utils/sheetAddress';
import Sheet from './Sheet';

export type ConditionSample={sheet:SheetView;values:Record<string,string>;insert?:{after:number;extra:number};optionsByCell?:Record<string,string[]>};
export default function ConditionPanel({sheet,range,setRange,sample,sampleError,count,total,source,rules,onChange}:{sheet:SheetView;range:string;setRange:(value:string)=>void;sample?:ConditionSample;sampleError:string;count:number;total:number;source:string;rules:FormatRule[];onChange:(rules:FormatRule[])=>void}) {
  const [mode,setMode]=useState<FormatRule['mode']>('text'),[value,setValue]=useState(''),[color,setColor]=useState<FormatRule['color']>('#FFC7CE'),[error,setError]=useState('');
  useEffect(()=>{setValue('');setError('');},[range]);
  const preview=useMemo(()=>{
    if(!sample)return;
    const rule={range,mode,value,color};
    try {rangeBounds(range,sheet);} catch {return;}
    const expand=(items:FormatRule[])=>expandConditions(items,sample.sheet,sample.insert);
    const area=expand([rule]).map(item=>rangeBounds(item.range,sample.sheet)),prior=expand(rules);
    let pending:FormatRule[]=[];
    try {validateRule(rule,sheet);pending=expand([rule]);} catch {pending=[];}
    const options=new Set<string>();let hits=0;
    for(const row of sample.sheet.rows)for(const cell of row.cells){
      const text=sample.values[cell.address] ?? cell.text;
      const point=coords(cell.address);
      if(!text.trim() || !area.some(({from,to})=>point.col>=from.col && point.col<=to.col && point.row>=from.row && point.row<=to.row))continue;
      options.add(text);
      if(!conditionFill(prior,cell.address,text) && conditionFill(pending,cell.address,text))hits++;
    }
    return {options:sample.optionsByCell?.[range] ?? [...options],hits,view:{...sample.sheet,conditions:[...prior,...pending]}};
  },[sample,sheet,range,mode,value,color,rules]);
  return <section aria-label="模板条件格式"><p>点击模板选择位置，或输入区域。规则从上到下匹配，首条命中的颜色生效。</p>
    <label>应用区域 <Input value={range} onChange={event=>setRange(event.target.value.toUpperCase().trim())}/></label>
    <p>数据来源：{source || '无字段绑定'}　当前筛选预览 {count} 条，共命中 {total} 条记录。</p>
    <div aria-label="本批候选值">{preview?.options.length ? preview.options.map(option=><button type="button" key={option} onClick={()=>setValue(option)}>{option}</button>) : sampleError || '本批没有可用样例，可手动输入比较值。'}</div>
    <label>匹配方式 <select value={mode} onChange={event=>setMode(event.target.value as FormatRule['mode'])}>{Object.entries(comparisons).map(([key,label])=><option key={key} value={key}>{label}</option>)}</select></label>
    <label>比较值 <Input value={value} onChange={event=>setValue(event.target.value)}/></label>
    <label>背景色 <select value={color} onChange={event=>setColor(event.target.value as FormatRule['color'])}>{Object.entries(fills).map(([key,label])=><option key={key} value={key}>{label}</option>)}</select></label>
    {preview && sample && value && <><p role="status">本批命中 {preview.hits} 格</p><Sheet view={preview.view} edits={sample.values} label="条件试色预览"/></>}
    <Button onClick={()=>{try {const rule={range,mode,value,color}; validateRule(rule,sheet);onChange([...rules,rule]);setError('已添加，请保存模板。');} catch(reason){setError(String(reason instanceof Error?reason.message:reason));}}}>添加规则</Button>
    <p role="status">{error}</p>{rules.map((rule,index)=><div key={index}>{rule.range} · {comparisons[rule.mode]} {rule.value} → {fills[rule.color]} <Button onClick={()=>onChange(rules.filter((_,pos)=>pos!==index))}>移除规则</Button></div>)}
  </section>;
}
