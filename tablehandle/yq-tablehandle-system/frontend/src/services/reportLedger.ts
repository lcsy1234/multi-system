import { FETCH_URLS } from '../config.url.tablehandle';
import type {JsonRequest} from '../service';
import type {TemplateDraft} from './templateStore';

export type ArchiveRow={filterStatus?:"fixed"|"pending"|"unconfigured";splitFields?:{key:string;label:string}[];id:string;name:string;source:string;version:number;created:string;updated?:string;creator?:string;updater?:string;imported?:string;importer?:string;summary?:string;filename?:string;config?:Partial<TemplateDraft>;templateName?:string;filled?:number;take?:number;filters?:{filters?:{key:string;value?:string;start?:string;end?:string}[];keyword?:string;record?:string;labels?:Record<string,string>};saved?:boolean};
export type ArchivePage={items:ArchiveRow[];total:number;page:number;pageSize:number};
export function filterSummary(row:ArchiveRow){if(!row.filters)return row.summary||'未设置';const {filters,labels,keyword,record}=row.filters;return [...(filters??[]).map(term=>`${labels?.[term.key]??term.key}：${term.value??[term.start,term.end].filter(Boolean).join(' 至 ')}`),keyword&&`搜索：${keyword}`,record&&`选用记录：${record}`].filter(Boolean).join('；')||'不限';}
export async function loadTemplate(request:JsonRequest,id:string):Promise<TemplateDraft>{const path=`${FETCH_URLS.templates}/${encodeURIComponent(id)}`;const [row,file]=await Promise.all([request<ArchiveRow>(path),request<{bytes:string}>(`${path}/original`)]);return {...row.config,edits:row.config?.edits??{},id:row.id,name:row.name,filename:row.filename,version:row.version,updated:Date.parse(row.updated!),sourceName:row.source,original:new Blob([Uint8Array.from(atob(file.bytes),char=>char.charCodeAt(0))])};}
export async function persistTemplate(request:JsonRequest,draft:TemplateDraft,legacy=false):Promise<TemplateDraft>{
  const {original,version,id,name,filename=name,updated,sourceName,...config}=draft;
  const summary=(config.filterFields??[]).map(key=>`${config.fieldLabels?.[key]??key}：${config.defaults?.[key]||'填报时选择'}`).join('；');
  const metadata={id,version,name,filename,config,summary,legacy};
  let result:{version:number};
  if(version&&!legacy){
    result=await request(`${FETCH_URLS.templates}/${id}`,metadata,undefined,'put');
  }else{
    const form=new FormData();
    form.append('metadata',JSON.stringify(metadata));
    form.append('file',original,filename);
    result=await request(FETCH_URLS.templates,form);
  }
  return {...draft,updated:Date.now(),version:result.version,filename};
}
