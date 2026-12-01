import { colName, coords, type SheetView } from './templateSheet';
import type { CellBinding } from '../services/templateStore';
import type { InspectionRecord } from '../services/inspectionStore';

export function detailRowNumber(sheet: SheetView, edits: Record<string,string> = {}) {
  return sheet.rows.findIndex(row => row.cells.some(cell => /\{明细(?:[.．][^{}]+|变量)\}/u.test(edits[cell.address] ?? cell.text))) + 1;
}

export function fillDetailRows(sheet: SheetView, prototype: number, records: InspectionRecord[], edits: Record<string,string>, fields: Map<string,CellBinding>, resolve: (binding:CellBinding,record:InspectionRecord)=>{value?:string}, missing:string[], end=prototype) {
  if (!Number.isInteger(prototype) || !Number.isInteger(end) || prototype<1 || end<prototype || end>sheet.rows.length) throw Error(`${sheet.name}：明细区行号无效`);
  const height=end-prototype+1;
  const extra = Math.max(0, records.length-1)*height;
  if ((sheet.rows.length+extra)*sheet.widths.length > 12000) throw Error('明细展开后超过工作表容量，请缩小筛选范围');
  const values:Record<string,string> = {};
  const rows = Array.from({length:sheet.rows.length+extra},(_,index) => {
    const detail = index+1>=prototype && index+1<=end+extra;
    const offset=detail ? Math.floor((index+1-prototype)/height) : 0;
    const row=sheet.rows[index-(detail ? offset*height : index+1>end ? extra : 0)];
    return {...row,cells:row.cells.map(cell => {
      const address = colName(coords(cell.address).col)+(index+1);
      const template = edits[cell.address] ?? cell.text;
      const binding = fields.get(cell.address);
      if (!cell.formula && (binding || /\{[^{}]+\}/.test(template))) {
        if (new Set(template.match(/\{[^{}]+\}/g)).size>1) throw Error(`${sheet.name} ${cell.address}：同一格有多个不同变量，请拆分后绑定`);
        const selected = detail ? records.slice(offset,offset+1) : records;
        const value = binding ? [...new Set(selected.map(record=>resolve(binding,record).value).filter(Boolean))].join('、') : '';
        values[address] = template.includes('{') ? template.replace(/\{[^{}]+\}/g,()=>value) : value;
        if (!value && records.length) missing.push(`${sheet.name} ${address}`);
      } else if (edits[cell.address] !== undefined) values[address]=template;
      return {...cell,address};
    })};
  });
  return {sheet:{...sheet,rows,detailExpansion:{prototype,end,extra}},values};
}
