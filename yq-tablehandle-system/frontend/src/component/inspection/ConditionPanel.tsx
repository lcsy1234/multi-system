import {useState} from 'react';
import {Button, Input} from 'antd';
import type {SheetView} from '../../utils/templateSheet';
import {comparisons, fills, validateRule, type FormatRule} from '../../utils/reportConditions';

export default function ConditionPanel({sheet,range,setRange,labels,rules,onChange}:{sheet:SheetView;range:string;setRange:(value:string)=>void;labels:Record<string,string[]>;rules:FormatRule[];onChange:(rules:FormatRule[])=>void}) {
  const [mode,setMode]=useState<FormatRule['mode']>('text'),[value,setValue]=useState(''),[color,setColor]=useState<FormatRule['color']>('#FFC7CE'),[error,setError]=useState('');
  function suggest() {
    const context=(labels[range.split(':')[0]] ?? []).join(' ');
    const numeric=/数值|实测|实际值|温度|压力|重量|数量/.test(context);
    setMode(numeric?'greater':'text'); setValue(numeric?'':'不合格'); setColor('#FFC7CE');
    setError(numeric?'已推荐数值比较。请填写业务阈值，再添加。':'已推荐文字匹配。请核对实际使用的结果文字，再添加。');
  }
  return <section aria-label="模板条件格式"><p>点击模板选择位置，或输入区域。规则从上到下匹配，首条命中的颜色生效。</p>
    <label>应用区域 <Input value={range} onChange={event=>setRange(event.target.value.toUpperCase().trim())}/></label>
    <Button onClick={suggest}>推荐规则</Button>
    <label>匹配方式 <select value={mode} onChange={event=>setMode(event.target.value as FormatRule['mode'])}>{Object.entries(comparisons).map(([key,label])=><option key={key} value={key}>{label}</option>)}</select></label>
    <label>比较值 <Input value={value} onChange={event=>setValue(event.target.value)}/></label>
    <label>背景色 <select value={color} onChange={event=>setColor(event.target.value as FormatRule['color'])}>{Object.entries(fills).map(([key,label])=><option key={key} value={key}>{label}</option>)}</select></label>
    <Button onClick={()=>{try {const rule={range,mode,value,color}; validateRule(rule,sheet);onChange([...rules,rule]);setError('已添加，请保存模板。');} catch(reason){setError(String(reason instanceof Error?reason.message:reason));}}}>添加规则</Button>
    <p role="status">{error}</p>{rules.map((rule,index)=><div key={index}>{rule.range} · {comparisons[rule.mode]} {rule.value} → {fills[rule.color]} <Button onClick={()=>onChange(rules.filter((_,pos)=>pos!==index))}>移除规则</Button></div>)}
  </section>;
}
