import type { ColumnLayout } from '../types/columnLayout';
import { displayValue, type InspectionRecord, type SourceField } from '../services/inspectionStore';
import { colName, coords, type SheetView } from './templateSheet';

export function columnArea(sheet: SheetView, start: string, end: string) {
  const first = coords(start), last = coords(end);
  if (first.row >= last.row || first.col >= last.col || last.row > sheet.rows.length || last.col > sheet.widths.length)
    throw Error('请选择至少两行、两列：首行为列头，首列为行标签。');
  return {first,last};
}

export function renderColumnLayout(sheet: SheetView, rule: ColumnLayout, fields: SourceField[], records: InspectionRecord[], edits: Record<string,string> = {}) {
  const {first,last} = columnArea(sheet,rule.start,rule.end);
  const positions = new Map(fields.map((field,index)=>[field.key,index]));
  const requireField = (key:string) => { if (!positions.has(key)) throw Error('请选择数据源中存在的字段。'); };
  requireField(rule.header);
  const batch = rule.mode === 'batch';
  if (batch) { requireField(rule.item); requireField(rule.value); if(rule.item===rule.header) throw Error('批次和项目不能使用同一字段。'); }
  const labels = new Map<string,number>();
  const cells = new Map(sheet.rows.flatMap(row=>row.cells.map(cell=>[cell.address,cell] as const)));
  const values: Record<string,string> = {...edits};
  for(let row=first.row;row<=last.row;row++) {
    if(row>first.row) {
      const key = rule.lines[row]?.trim();
      if(!key) throw Error(`请配置第 ${row} 行的${batch?'项目编码':'字段'}。`);
      if(batch && labels.has(key)) throw Error(`模板中项目编码 ${key} 重复。`);
      if(!batch) requireField(key);
      labels.set(key,row);
    }
    for(let col=first.col+1;col<=last.col;col++) {
      const address=colName(col)+row, cell=cells.get(address);
      if(!cell || cell.formula || cell.rowSpan || cell.colSpan || !/^(?:\{[^{}]+\})?$/.test((edits[address] ?? cell.text).trim()))
        throw Error(`${address} 含固定内容、公式或合并单元格，请重新框选可写区域。`);
      values[address]='';
    }
  }
  const read=(record:InspectionRecord,key:string)=>record.values[positions.get(key)!] ?? '';
  const groups = new Map<string,Map<number,string>>();
  let skipped=0;
  const matched:InspectionRecord[]=[];
  for(const [index,record] of records.entries()) {
    const header = read(record,rule.header);
    let itemRow:number|undefined;
    if(batch) {
      const item = read(record,rule.item).trim();
      if(!item) throw Error(`记录 ${record.code} 缺少项目编码。`);
      itemRow=labels.get(item);
      if(itemRow===undefined) { skipped++; continue; }
      if(!header.trim()) throw Error(`记录 ${record.code} 缺少巡检批次。`);
    }
    const key=batch ? header : String(index);
    matched.push(record);
    const column=groups.get(key) ?? new Map<number,string>();
    groups.set(key,column); column.set(first.row,displayValue(rule.header,header));
    if(itemRow!==undefined) {
      if(column.has(itemRow)) throw Error(`批次 ${header} 的项目 ${rule.lines[itemRow]} 有多条记录，无法唯一填入。`);
      column.set(itemRow,displayValue(rule.value,read(record,rule.value)));
    } else for(let row=first.row+1;row<=last.row;row++) column.set(row,displayValue(rule.lines[row],read(record,rule.lines[row])));
  }
  if(!groups.size) throw Error('当前记录没有匹配到所配置的项目。');
  const extra = Math.max(0,groups.size-(last.col-first.col));
  const width=sheet.widths.length+extra;
  if(width*sheet.rows.length>12000) throw Error('动态列展开超过工作表容量，请减少截取条数。');
  const widths=[...sheet.widths,...Array<number>(extra).fill(sheet.widths[first.col])];
  const rows=sheet.rows.map(row=>({...row,cells:[...row.cells]}));
  const columns=Array.from(groups.values());
  let empty=0;
  columns.forEach((column,index)=>{
    const relative=first.col+1+index;
    const dest=relative<=last.col ? relative : sheet.widths.length+relative-last.col;
    for(let row=first.row;row<=last.row;row++) {
      const address=colName(dest)+row;
      if(dest>sheet.widths.length) {
        const source=cells.get(colName(first.col+1)+row)!;
        rows[row-1].cells.push({...source,address,text:'',styleSource:source.address});
      }
      values[address]=column.get(row) ?? '';
      if(!values[address]) empty++;
    }
  });
  return {sheet:{...sheet,widths,rows,lastColumn:colName(width)},values,columns,skipped,empty,matched};
}
