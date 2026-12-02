import type {SheetView} from './templateSheet';
import {colName,coords} from './sheetAddress';

export const comparisons = {text:'文本等于', greater:'数值大于', less:'数值小于'};
export const fills = {'#FFC7CE':'浅红', '#FFEB9C':'浅黄', '#C6EFCE':'浅绿'};
export type FormatRule = {range:string; mode:keyof typeof comparisons; value:string; color:keyof typeof fills};

function bounds(range:string) {
  const [start,end=start,...rest]=range.split(':');
  const from=coords(start),to=coords(end);
  if(rest.length || from.row>to.row || from.col>to.col || to.row>1048576 || to.col>16384) throw Error('请输入有效的单元格或矩形区域，如 B2:B10');
  return {from,to};
}

export function rangeBounds(range:string,sheet:SheetView) {
  const area=bounds(range),{to}=area;
  if(to.row>sheet.rows.length || to.col>sheet.widths.length) throw Error('应用区域超出当前模板');
  return area;
}

export function validateRule(rule:FormatRule, sheet:SheetView):void {
  rangeBounds(rule.range,sheet);
  if(!rule.value.trim() || rule.value.length>200) throw Error('请输入 1 至 200 字的比较值');
  if(rule.mode!=='text' && (!/^[+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?$/i.test(rule.value.trim()) || !Number.isFinite(Number(rule.value)))) throw Error('请输入有效的数值阈值');
}

export function excelCondition(rule:FormatRule):string {
  const ref=rule.range.split(':')[0];
  return rule.mode==='text' ? `IFERROR(EXACT(${ref},"${rule.value.replace(/"/g,'""')}"),FALSE)` : `IFERROR(AND(TRIM(${ref}&"")<>"",1*${ref}${rule.mode==='greater'?'>':'<'}${Number(rule.value)}),FALSE)`;
}

export function conditionFill(rules:FormatRule[]|undefined,address:string,text:string):FormatRule['color']|undefined {
  if(!rules?.length || !text.trim()) return;
  const point=coords(address);
  return rules.find(rule=>{
    const {from,to}=bounds(rule.range);
    if(point.row<from.row || point.row>to.row || point.col<from.col || point.col>to.col) return false;
    const number=Number(text);
    return rule.mode==='text' ? text===rule.value : Number.isFinite(number) && (rule.mode==='greater' ? number>Number(rule.value) : number<Number(rule.value));
  })?.color;
}

export function expandConditions(rules:FormatRule[], sheet:SheetView, insert?:{after:number;extra:number}):FormatRule[] {
  return rules.flatMap(rule=>{
    const {from,to}=bounds(rule.range);
    if(insert?.extra) {
      if(from.col>insert.after) from.col+=insert.extra;
      if(to.col>=insert.after) to.col+=insert.extra;
    }
    const spans:{start:number;end:number}[]=[];
    const add=(start:number,end:number)=>{
      if(start>end) return;
      const prev=spans[spans.length-1];
      if(prev?.end===start-1) prev.end=end; else spans.push({start,end});
    };
    const band=sheet.detailExpansion;
    if(band?.extra) {
      const end=band.end ?? band.prototype, height=end-band.prototype+1;
      add(from.row,Math.min(to.row,band.prototype-1));
      for(let offset=0;offset<=band.extra;offset+=height) add(Math.max(from.row,band.prototype)+offset,Math.min(to.row,end)+offset);
      add(Math.max(from.row,end+1)+band.extra,to.row+band.extra);
    } else add(from.row,to.row);
    const expanded=spans.map(span=>{
      const start=colName(from.col)+span.start,end=colName(to.col)+span.end;
      return {...rule,range:start===end ? start : `${start}:${end}`};
    });
    const columnsByRow=new Map<number,number[]>();
    for(const [destination,source] of Object.entries(sheet.repeatedCells ?? {})) {
      const anchor=coords(source),point=coords(destination);
      if(anchor.row<from.row || anchor.row>to.row || anchor.col<from.col || anchor.col>to.col || (point.col>=from.col && point.col<=to.col)) continue;
      const columns=columnsByRow.get(point.row) ?? []; columns.push(point.col); columnsByRow.set(point.row,columns);
    }
    for(const [row,columns] of columnsByRow) {
      columns.sort((left,right)=>left-right);
      for(let index=0;index<columns.length;index++) {
        const start=colName(columns[index])+row;
        while(columns[index+1]===columns[index]+1) index++;
        const end=colName(columns[index])+row;
        expanded.push({...rule,range:start===end?start:`${start}:${end}`});
      }
    }
    return expanded;
  });
}
