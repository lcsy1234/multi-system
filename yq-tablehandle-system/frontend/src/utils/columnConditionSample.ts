import type {SheetView} from './templateSheet';
import {coords,colName} from './sheetAddress';

export function columnConditionSample(template:SheetView,rendered:SheetView,values:Record<string,string>,start:string,end:string,dataColumns:number[]) {
  const first=coords(start),last=coords(end),capacity=last.col-first.col;
  const extra=Math.max(0,dataColumns.length-capacity);
  const widths=[...template.widths];widths.splice(last.col,0,...Array<number>(extra).fill(widths[first.col]));
  const shifted:Record<string,string>={},optionsByCell:Record<string,string[]>={};
  const rows=template.rows.map((row,index)=>{
    const number=index+1,inside=number>=first.row && number<=last.row;
    const original=new Map(row.cells.map(cell=>[coords(cell.address).col,cell]));
    const filled=new Map(rendered.rows[index].cells.map(cell=>[coords(cell.address).col,values[cell.address] ?? cell.text]));
    const samples=inside ? dataColumns.map(col=>filled.get(col) ?? '') : [];
    const options=[...new Set(samples.filter(value=>value.trim()))];
    const cells=[];
    for(let col=1;col<=widths.length;col++){
      const added=col>last.col && col<=last.col+extra;
      const source=original.get(added?first.col+1:col>last.col+extra?col-extra:col);
      if(!source)continue;
      const address=colName(col)+number;
      if(inside && col>first.col && col<=last.col+extra){
        shifted[address]=samples[col-first.col-1] ?? '';
        if(!added)optionsByCell[address]=options;
      }else shifted[address]=added?'':values[source.address] ?? source.text;
      cells.push({...source,address});
    }
    return {...row,cells};
  });
  return {sheet:{...template,rows,widths,lastColumn:colName(widths.length)},values:shifted,optionsByCell,insert:{after:last.col,extra}};
}
