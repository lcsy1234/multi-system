import {useRef,useState} from 'react';
import {Button,Input,InputNumber,Modal,Select,Space} from 'antd';
import type {ColumnLayout} from '../../types/columnLayout';
import type {InspectionRecord,SourceField} from '../../services/inspectionStore';
import {columnArea,renderColumnLayout} from '../../utils/columnLayout';
import {colName,coords,type SheetView} from '../../utils/templateSheet';
import Sheet from './Sheet';

type Props={sheet:SheetView;fields:SourceField[];records:InspectionRecord[];edits:Record<string,string>;initial?:ColumnLayout;onApply:(rule:ColumnLayout)=>void;onClose:()=>void};

export default function ColumnLayoutSettings({sheet,fields,records,edits,initial,onApply,onClose}:Props) {
  const [rule,setRule]=useState<ColumnLayout>(initial ?? {mode:'batch',start:'',end:'',header:'',item:'',value:'',lines:{}});
  const [review,setReview]=useState(false);
  const drag=useRef('');
  const update=(patch:Partial<ColumnLayout>)=>{setRule({...rule,...patch});setReview(false);};
  let area:ReturnType<typeof columnArea>|undefined;
  try {area=columnArea(sheet,rule.start,rule.end);} catch {area=undefined;}
  const labels=area ? Array.from({length:area.last.row-area.first.row},(_,index)=>{
    const row=area!.first.row+index+1,address=colName(area!.first.col)+row;
    return {row,label:edits[address] ?? sheet.rows[row-1].cells.find(cell=>cell.address===address)?.text ?? ''};
  }) : [];
  const picker=(label:string,key:string,change:(value:string)=>void)=><label>{label} <Select aria-label={label} showSearch optionFilterProp="label" style={{minWidth:180}} value={key || undefined} onChange={change} options={fields.map(field=>({value:field.key,label:`${field.label} · ${field.key}`}))}/></label>;
  const blockCells = area && rule.mode === 'block' ? sheet.rows.slice(area.first.row - 1, area.last.row).flatMap(row => row.cells.filter(cell => {
    const {col} = coords(cell.address);
    return col > area!.first.col && col <= Math.min(area!.last.col, area!.first.col + (rule.blockWidth ?? 2)) &&
      !cell.formula && (!cell.text.trim() || /\{[^{}]+\}/.test(cell.text));
  })) : [];
  let preview:ReturnType<typeof renderColumnLayout>|undefined,error='';
  if(review) try {preview=renderColumnLayout(sheet,rule,fields,records.slice(0,3),edits);} catch(problem){error=(problem as Error).message;}
  return <Modal visible title="配置动态列" width="85%" onCancel={onClose} footer={<Space><Button onClick={onClose}>取消</Button><Button disabled={!records.length} onClick={()=>setReview(true)}>预览前 3 条记录</Button><Button type="primary" disabled={!preview} onClick={()=>onApply(rule)}>确认采用规则</Button></Space>}>
    <p>从左上角拖到右下角，或输入坐标。首列保留行标签。服务器生成时在动态区末尾插入新增列，右侧固定区随之移动。</p>
    <Space wrap><label>一列代表什么 <select value={rule.mode} onChange={event=>update({mode:event.target.value as ColumnLayout['mode'],header:'',lines:{},blockWidth:2,blockBindings:{}})}><option value="batch">一次巡检（按批次）</option><option value="record">一条记录</option><option value="block">多列记录块</option></select></label>
    {rule.mode==='block' && <label>每条记录列数 <InputNumber aria-label="每条记录列数" min={2} precision={0}
      value={rule.blockWidth} onChange={value => update({blockWidth:value ?? 2,blockBindings:{}})} /></label>}
    <label>区域起点 <Input value={rule.start} onChange={event=>update({start:event.target.value.toUpperCase()})}/></label><label>区域终点 <Input value={rule.end} onChange={event=>update({end:event.target.value.toUpperCase()})}/></label></Space>
    <div style={{maxHeight:240,overflow:'auto',userSelect:'none'}} onPointerDown={event=>{drag.current=(event.target as Element).closest('td')?.dataset.address ?? '';}} onPointerUp={event=>{
      const end=(event.target as Element).closest('td')?.dataset.address,start=drag.current;drag.current=''; if(!start || !end) return;
      const from=coords(start),to=coords(end);update({start:colName(Math.min(from.col,to.col))+Math.min(from.row,to.row),end:colName(Math.max(from.col,to.col))+Math.max(from.row,to.row)});
    }}><Sheet view={sheet} edits={edits} label="框选动态区域" isSelected={address=>{const pos=coords(address);return !!area && pos.row>=area.first.row && pos.row<=area.last.row && pos.col>=area.first.col && pos.col<=area.last.col;}}/></div>
    {rule.mode==='block' ? <Space wrap>{blockCells.map(cell=><span key={cell.address}>{picker(`${cell.address} 来源字段`,rule.blockBindings?.[cell.address] ?? '',
      key=>update({blockBindings:{...rule.blockBindings,[cell.address]:key}}))}</span>)}</Space> : <>
    <Space wrap>{picker(rule.mode==='batch'?'巡检批次字段':'列头字段',rule.header,header=>update({header}))}
    {rule.mode==='batch' && <>{picker('项目编码字段',rule.item,item=>update({item}))}{picker('结果值字段',rule.value,value=>update({value}))}</>}</Space>
    {labels.map(({row,label})=><p key={row}>{row} · {label}　{rule.mode==='batch' ? <label>项目编码 <Input aria-label={`第 ${row} 行项目编码`} value={rule.lines[row] ?? ''} onChange={event=>update({lines:{...rule.lines,[row]:event.target.value}})}/></label> : picker(`第 ${row} 行字段`,rule.lines[row] ?? '',key=>update({lines:{...rule.lines,[row]:key}}))}</p>)}
    </>}
    {!records.length && <p>没有可预览的记录，请先调整数据筛选。</p>}
    {error && <p role="alert">{error}</p>}
    {preview && <><p>样本 {Math.min(3,records.length)} 条，生成 {preview.columns.length} 列，忽略未配置项目 {preview.skipped} 条。正式填报先截取记录，再分列；截取结果可能不包含某批次的全部项目。</p><table aria-label="动态列样本预览"><tbody>{[{row:area!.first.row,label:'列头'},...labels].map(({row,label})=><tr key={row}><th>{label}</th>{preview!.columns.map((column,index)=><td key={index}>{column.get(row) || '—'}</td>)}</tr>)}</tbody></table></>}
  </Modal>;
}
