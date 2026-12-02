import {useMemo, useState} from 'react';
import {displayValue, type InspectionRecord, type SourceField} from '../../services/inspectionStore';
import styles from './TemplateWorkbench.module.less';

export default function FieldSamples({fields,rows,total}:{fields:SourceField[];rows:InspectionRecord[];total:number}) {
  const [query,setQuery]=useState('');
  const records=useMemo(()=>rows.map((row,index)=>({number:index+1,values:fields.map((field,column)=>displayValue(field.key,row.values[column] ?? ''))})),[fields,rows]);
  const keyword=query.trim().toLowerCase();
  const matches=(text:string)=>text.toLowerCase().includes(keyword);
  const columns=fields.map((field,index)=>({...field,index}));
  const matchingFields=keyword ? columns.filter(field=>matches(field.label)||matches(field.key)) : [];
  const visibleColumns=matchingFields.length ? matchingFields : columns;
  const visibleRows=keyword && !matchingFields.length ? records.filter(row=>row.values.some(matches)) : records;
  return <section aria-label="当前筛选数据" className={styles.fieldSamples}>
    <div className={styles.sampleHeading}><h3>数据预览</h3><small>当前筛选 {total.toLocaleString('zh-CN')} 条 · 预览 {rows.length} 条</small></div>
    <input type="search" aria-label="搜索字段或样例" placeholder="搜索字段或样例" value={query} onChange={event=>setQuery(event.target.value)}/>
    {!rows.length ? <p>本批没有样例。</p> : !visibleRows.length ? <p>本批没有匹配的字段或记录。</p> : <div className={styles.sampleGrid} tabIndex={0} aria-label="滚动查看预览数据" role="region">
      <table aria-label="本批记录"><thead><tr><th scope="col">序号</th>{visibleColumns.map(field=><th scope="col" key={field.key} title={`${field.label} · ${field.key}`}><span>{field.label}</span><code>{field.key}</code></th>)}</tr></thead>
        <tbody>{visibleRows.map(row=><tr key={row.number}><th scope="row">{row.number}</th>{visibleColumns.map(field=>{const value=row.values[field.index];return <td key={field.key} title={value}>{keyword && value && matches(value) ? <mark>{value}</mark> : value || '—'}</td>;})}</tr>)}</tbody>
      </table>
    </div>}
  </section>;
}
