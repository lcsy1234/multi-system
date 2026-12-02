import {reportRecordLimit, type InspectionRecord} from '../services/inspectionStore';

type Page={count:number;rows:InspectionRecord[]};

export async function recordPrefix(first:Page,limit:number,load:(size:number,offset:number)=>Promise<Page>):Promise<Page> {
  const count=Math.min(first.count,limit);
  const rows=first.rows.length>=count || first.rows.length>=reportRecordLimit ? first.rows.slice(0,count) : [];
  while(rows.length<count) {
    const size=Math.min(reportRecordLimit,count-rows.length);
    const page=await load(size,rows.length);
    if(page.count!==first.count || page.rows.length!==size) throw Error('筛选结果已变化或未读取完整，请重新生成。');
    rows.push(...page.rows);
  }
  return {count,rows};
}
