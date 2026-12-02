import {useContext,useEffect,useState} from 'react';
import {Button, Checkbox, DatePicker, Drawer, Input, Modal, Space, Table} from 'antd';
import type {Moment} from 'moment';
import {RequestContext} from '../../service';
import {FETCH_URLS} from '../../config.url.tablehandle';
import {filterSummary,persistTemplate,type ArchivePage,type ArchiveRow} from '../../services/reportLedger';
import {listDrafts,readDraft} from '../../services/templateStore';
import OnlineWorkbook from './OnlineWorkbook';
import styles from './ArchiveTable.module.less';

const stamp=(value?:string)=>value?new Date(value).toLocaleString('zh-CN',{hour12:false}):'历史未知';
type Props={runs?:boolean;active:boolean;onOpen?:(id:string,fill:boolean)=>void;onCreate?:()=>void;onLegacy?:()=>void};
export default function ArchiveTable({runs=false,active,onOpen,onCreate,onLegacy}:Props){
 const request=useContext(RequestContext),base=runs?FETCH_URLS.runs:FETCH_URLS.templates;
 const [fields,setFields]=useState<Record<string,string>>({}),[dates,setDates]=useState<[Moment|null,Moment|null]|null>(null),[query,setQuery]=useState(''),[page,setPage]=useState(1),[size,setSize]=useState(20),[refresh,reload]=useState(0);
 const [result,setResult]=useState<ArchivePage>(),[loading,setLoading]=useState(false),[error,setError]=useState(''),[detail,setDetail]=useState<ArchiveRow>(),[book,setBook]=useState<{row:ArchiveRow;snapshot:object}>();
 const [legacy,setLegacy]=useState<{id:string;name:string}[]>(),[checked,setChecked]=useState<string[]>([]),[importing,setImporting]=useState(false);
 useEffect(()=>{if(!active)return;let live=true;setLoading(true);setError('');request<ArchivePage>(`${base}?${query}&page=${page}&pageSize=${size}`).then(data=>{if(live)setResult(data)},reason=>{if(live){setResult(undefined);setError(String(reason))}}).finally(()=>{if(live)setLoading(false)});return()=>{live=false}},[active,base,page,size,query,refresh,request]);
 function search(reset=false){const params=new URLSearchParams();if(reset){setFields({});setDates(null)}else{Object.entries(fields).forEach(([key,value])=>{if(value.trim())params.set(key,value.trim())});if(dates?.[0]&&dates[1]){params.set('start',dates[0].clone().startOf('day').toISOString());params.set('end',dates[1].clone().add(1,'day').startOf('day').toISOString())}}setQuery(params.toString());setPage(1);reload(n=>n+1)}
 async function act(work:()=>Promise<void>){try{setError('');await work()}catch(reason){setError(String(reason))}}
 const filterNames=runs?{name:'报表名称',template:'来源模板'}:{name:'模板名称',source:'数据源',creator:'创建人'};
 if(book)return <section><Button onClick={()=>setBook(undefined)}>返回记录列表</Button><h3>{book.row.name}</h3><OnlineWorkbook name={book.row.name} snapshot={book.snapshot} runId={book.row.id}/></section>;
 return <section aria-label={runs?'报表记录':'模板列表'} className={styles.ledger}><h2>{runs?'报表记录':'模板列表'}</h2><form className={styles.filters} onSubmit={event=>{event.preventDefault();search()}}>{Object.entries(filterNames).map(([key,label])=><label key={key}>{label}<Input value={fields[key]??''} onChange={event=>setFields({...fields,[key]:event.target.value})} allowClear placeholder={`请输入${label}`}/></label>)}<label>{runs?'生成日期':'创建日期'}<DatePicker.RangePicker value={dates} onChange={setDates}/></label><Space><Button type="primary" htmlType="submit">查询</Button><Button onClick={()=>search(true)}>重置</Button></Space></form>
 <Space className={styles.tools}>{runs?<Button onClick={onLegacy}>本机旧报表（只读）</Button>:<><Button type="primary" onClick={onCreate}>新建模板</Button><Button onClick={()=>void act(async()=>{setChecked([]);setLegacy(await listDrafts())})}>导入本机旧模板</Button></>}</Space>
 {error&&<p role="alert">{error} <Button onClick={()=>reload(n=>n+1)}>重试查询</Button></p>}
 <Table<ArchiveRow> size="small" rowKey="id" loading={loading} dataSource={result?.items??[]} scroll={{x:1100}} locale={{emptyText:'没有符合条件的记录'}} pagination={{current:page,pageSize:size,total:result?.total??0,showSizeChanger:true,pageSizeOptions:['20','50','100'],showTotal:total=>`共 ${total} 条`,onChange:(next,count)=>{setPage(count===size?next:1);setSize(count)}}} columns={[
 {title:runs?'报表名称':'模板名称 / 编号',dataIndex:'name',render:(name,row)=><>{name}{!runs&&<small className={styles.id}>{row.id}</small>}</>},
 runs?{title:'来源模板',render:(_,row)=>`${row.templateName} · V${row.version}`}:{title:'数据源',dataIndex:'source',render:value=>value||'未配置'},
 {title:runs?'本次取数条件':'可筛字段 / 默认值',render:(_,row)=><span title={filterSummary(row)}>{filterSummary(row)}</span>,ellipsis:true},
 runs?{title:'填入记录数',dataIndex:'filled'}:{title:'创建人',dataIndex:'creator'},
 {title:runs?'生成时间':'创建时间',dataIndex:'created',render:stamp},...(!runs?[{title:'更新时间',dataIndex:'updated',render:stamp}]:[]),
 {title:'操作',fixed:'right',width:runs?170:180,render:(_,row)=><Space size={4}><Button size="small" type="link" onClick={()=>void act(async()=>setDetail(await request<ArchiveRow>(`${base}/${row.id}`)))}>{runs?'取数详情':'详情'}</Button>{runs?<Button size="small" type="link" disabled={!row.saved} onClick={()=>void act(async()=>setBook({row,snapshot:await request(`${base}/${row.id}/workbook`)}))}>打开报表</Button>:<><Button size="small" type="link" onClick={()=>onOpen?.(row.id,false)}>编辑</Button><Button size="small" type="link" onClick={()=>onOpen?.(row.id,true)}>去填报</Button></>}</Space>}]}/>
 <Drawer width="min(600px,95vw)" title={detail?.name} visible={!!detail} onClose={()=>setDetail(undefined)}>{detail&&<><p>编号：{detail.id}</p><p>数据源：{detail.source||'未配置'}</p><p>模板版本：V{detail.version}</p><p>{runs?'本次筛选条件':'模板筛选项'}：{filterSummary(detail)}</p>{runs?<><p>来源模板：{detail.templateName}</p><p>生成时间：{stamp(detail.created)}</p><p>截取上限：{detail.take??'不限'}；实际填入：{detail.filled} 条</p></>:<><p>原文件名：{detail.filename}</p><p>创建：{detail.creator} · {stamp(detail.created)}</p><p>更新：{detail.updater} · {stamp(detail.updated)}</p>{detail.imported&&<p>导入：{detail.importer} · {stamp(detail.imported)}</p>}<h4>字段绑定</h4><pre>{JSON.stringify(detail.config?.bindings??{},null,2)}</pre><h4>条件格式</h4><pre>{JSON.stringify(detail.config?.conditions??{},null,2)}</pre></>}</>}</Drawer>
 <Modal title="导入本机旧模板" visible={!!legacy} confirmLoading={importing} okText="导入所选" okButtonProps={{disabled:!checked.length}} onCancel={()=>{if(!importing)setLegacy(undefined)}} onOk={()=>void act(async()=>{setImporting(true);try{for(const id of checked){await persistTemplate(request,await readDraft(id),true);setChecked(old=>old.filter(key=>key!==id))}setLegacy(undefined)}finally{setImporting(false);reload(n=>n+1)}})}>{!legacy?.length?'本机没有旧模板。':legacy.map(item=><div key={item.id}><Checkbox disabled={importing} checked={checked.includes(item.id)} onChange={event=>setChecked(event.target.checked?[...checked,item.id]:checked.filter(id=>id!==item.id))}>{item.name} · {item.id}</Checkbox></div>)}{error&&<p role="alert">{error}</p>}</Modal></section>
}
