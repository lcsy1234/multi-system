export type Discovery = {counts:Record<string,number>;total:number;created:number;reused:number;filled:number;empty:number;invalid:number};
export function DiscoverySummary({data}:{data:Discovery}) {
  return <p>{data.total===0 && '本批次无匹配数据 · '}{Object.entries(data.counts).map(([key,n])=>key+' '+n+' 类').join('、')} · 预计 {data.total} 个组合 · 新建 {data.created} · 复用 {data.reused} · 有数据 {data.filled} · 无匹配数据 {data.empty} · 字段为空 {data.invalid} 条</p>;
}
