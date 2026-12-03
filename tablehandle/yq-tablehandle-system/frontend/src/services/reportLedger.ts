import { FETCH_URLS } from '../config.url.tablehandle';
import type {JsonRequest} from '../service';
import {openSheets} from '../utils/templateSheet';
import {withClassificationHeaders} from '../utils/classificationDraft';
import type {Classification,TemplateDraft} from './templateStore';

export type ArchiveRow={classification?:Classification;filterStatus?:"fixed"|"pending"|"unconfigured";splitFields?:{key:string;label:string}[];id:string;name:string;source:string;version:number;created:string;updated?:string;creator?:string;updater?:string;imported?:string;importer?:string;summary?:string;filename?:string;config?:Partial<TemplateDraft>;templateName?:string;filled?:number;take?:number;filters?:{templateNames?:{general:string;classified:string};filters?:{key:string;value?:string;start?:string;end?:string}[];keyword?:string;record?:string;factories?:string[];lines?:string[];labels?:Record<string,string>};saved?:boolean};
export type ArchivePage={items:ArchiveRow[];total:number;page:number;pageSize:number};
export function filterSummary(row:ArchiveRow){if(!row.filters)return row.summary||'未设置';const {filters,labels,keyword,record}=row.filters;return [...(filters??[]).map(term=>`${labels?.[term.key]??term.key}：${term.value??[term.start,term.end].filter(Boolean).join(' 至 ')}`),keyword&&`搜索：${keyword}`,record&&`选用记录：${record}`].filter(Boolean).join('；')||'不限';}
export async function loadTemplate(request: JsonRequest, id: string): Promise<TemplateDraft> {
  const path = `${FETCH_URLS.templates}/${encodeURIComponent(id)}`;
  const row = await request<ArchiveRow>(path);
  const file = await request<{bytes:string}>(`${path}/original?version=${row.version}`);
  const original = new Blob([Uint8Array.from(atob(file.bytes),char=>char.charCodeAt(0))]);
  const draft: TemplateDraft = {
    ...row.config, classification:row.classification, edits:row.config?.edits ?? {}, id:row.id,
    name:row.name, filename:row.filename, version:row.version, updated:Date.parse(row.updated!), sourceName:row.source, original,
  };
  return draft.classification ? withClassificationHeaders(draft,await openSheets(original),draft.classification) : draft;
}
export async function persistTemplate(request:JsonRequest,draft:TemplateDraft,legacy=false):Promise<TemplateDraft>{
  const {original,version,id,name,filename=name,updated,sourceName,classification:_classification,...config}=draft;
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

export function deriveTemplates(request: JsonRequest, id: string, version: number, key: string, values: string[]) {
  return request<{ids: string[]}>(`${FETCH_URLS.templates}/${encodeURIComponent(id)}/classifications`,{version,key,values});
}
export function refreshClassification(request: JsonRequest, draft: TemplateDraft, parentVersion?: number) {
  return request(`${FETCH_URLS.templates}/${encodeURIComponent(draft.id)}/classification`,{version:draft.version,parentVersion},undefined,'put');
}
