import { rowNumberColumn } from './rowNumberColumn';
import { useContext, useEffect, useState } from 'react';
import { Button, Table } from 'antd';
import { RequestContext } from '../../service';
import { FETCH_URLS } from '../../config.url.tablehandle';
import type { SourceField } from '../../services/inspectionStore';
import type { CellBinding } from '../../services/templateStore';
import { compileFormula } from '../../utils/bindingFormula';

type Props = { slots:Record<string,string>; fields:SourceField[]; onAccept:(bindings:Record<string,CellBinding>)=>void };
export default function MappingSuggestions({slots,fields,onAccept}:Props) {
 const request=useContext(RequestContext);
 const [matches,setMatches]=useState<Record<string,CellBinding>>({});
 const [message,setMessage]=useState('');
 const [loading,setLoading]=useState(false);
 const [retry,setRetry]=useState(0);
 const signature=JSON.stringify([slots,fields]);
 useEffect(()=>{
  let live=true;
  const controller=new AbortController();
  const timeout=window.setTimeout(()=>controller.abort(),25000);
  async function recommend(){
    const [labels,schema]=JSON.parse(signature) as [typeof slots,typeof fields];
    setMatches({});setMessage('');setLoading(Object.keys(labels).length>0);
    const result:Record<string,CellBinding>={};
    const unresolved:Record<string,string>={};
    const keys=new Set(schema.map(f=>f.key));
    const expressions=new Map<string,Promise<{formula:string}>>();
    let unavailable=false;
    const formulas=Promise.all(Object.entries(labels).map(async ([address,label])=>{
      const marker=label.match(/\{([^{}]+)\}/)?.[1]??label;
      if(marker.includes('执行时间变量') && keys.has('first_exec_time')){result[address]='first_exec_time';return;}
      const legacy = label.match(/\$([\p{L}\p{N}_]+)(?:\[\])?\.([A-Za-z_][A-Za-z0-9_]*)/u);
      if (legacy) {
        const caption = legacy[1];
        const byName = schema.filter(f=>f.label.split(/[（(，,：:]/)[0].trim()===caption);
        const snake = legacy[2].replace(/([a-z0-9])([A-Z])/g,'$1_$2').toLowerCase();
        const candidate = byName.length===1 ? byName[0].key : snake;
        if (keys.has(candidate) && !(caption.includes('任务包') && candidate.startsWith('task_'))) {
          result[address]=candidate;return;
        }
      }
      const field=schema.find(f=>marker.split(/[^a-zA-Z_0-9]+/).includes(f.key));
      if(field){result[address]=field.key;return;}
      const known=/执行周期/.test(label)?'[cycle_value] & [cycle_unit_name]':/标准范围|标准区间/.test(label)?'[const_min] & "~" & [const_max]':'';

      if(/范围|周期|公式|合计|差值|时长|平均|率/.test(label)){
        if(known && compileFormula(known).fields.every(key=>keys.has(key)))result[address]={formula:known};
        try{
          if(!expressions.has(label))expressions.set(label,request(FETCH_URLS.inspectionFormula,{label:marker,fields:known?schema.filter(f=>compileFormula(known).fields.includes(f.key)):schema},controller.signal));
          const {formula}=await expressions.get(label)!;
          if(formula && compileFormula(formula).fields.every(key=>keys.has(key))){result[address]={formula};return;}
        }catch{unavailable=true;}
        if(known && compileFormula(known).fields.every(key=>keys.has(key))){result[address]={formula:known};return;}
      }
      if(!controller.signal.aborted)unresolved[address]=label;
    }));
    if(live)setMatches({...result});
    if(Object.keys(unresolved).length){
      try{
        const remote=await request<Record<string,string>>(FETCH_URLS.inspectionMapping,{slots:unresolved,fields:schema},controller.signal);
        for(const [a,k] of Object.entries(remote))if(Object.hasOwn(unresolved,a)&&keys.has(k))result[a]=k;
      }catch{unavailable=true;}
    }
    await formulas;
    window.clearTimeout(timeout);
    if(live){setLoading(false);setMatches(result);setMessage(unavailable?'部分推荐服务暂不可用，可重试或手动绑定。':Object.keys(labels).length && !Object.keys(result).length?'未找到匹配的来源字段。':'');}
  }
  void recommend();return ()=>{live=false;window.clearTimeout(timeout);controller.abort();};
 },[signature,retry,request]);
 const rows=Object.entries(matches).map(([address,binding])=>({address,label:slots[address],value:typeof binding==='string'?binding:binding.formula}));
 return <section aria-label="变量与公式推荐"><h3>AI 推荐字段与公式</h3>{loading && <p role="status">正在匹配字段和公式…</p>}{!Object.keys(slots).length && <p>当前工作表没有待推荐的占位符。</p>}{message && <p>{message} <Button onClick={()=>setRetry(n=>n+1)}>重试推荐</Button></p>}
 {!!rows.length && <><Button onClick={()=>onAccept(matches)}>采用 {rows.length} 项推荐</Button><details><summary>查看推荐字段与公式</summary><Table size="small" rowKey="address" pagination={false} dataSource={rows} columns={[
          rowNumberColumn(),{title:'单元格',dataIndex:'address'},{title:'模板变量',dataIndex:'label'},{title:'字段或公式',dataIndex:'value'}]}/></details></>}</section>
}
