import ExcelJS from 'exceljs';
import {BorderStyleTypes,HorizontalAlign,VerticalAlign,WrapStrategy} from '@univerjs/core';

function color(value) {
  const rgb=value?.rgb?.replace(/^#/,'');
  return /^[0-9a-f]{6}$/i.test(rgb) ? {argb:'FF'+rgb} : undefined;
}

function applyStyle(cell,style) {
  if(!style) return;
  cell.font={name:style.ff,size:style.fs,bold:!!style.bl,italic:!!style.it,color:color(style.cl),underline:!!style.ul?.s,strike:!!style.st?.s};
  if(color(style.bg)) cell.fill={type:'pattern',pattern:'solid',fgColor:color(style.bg)};
  const vertical=VerticalAlign[style.vt]?.toLowerCase();
  cell.alignment={horizontal:HorizontalAlign[style.ht]?.toLowerCase(),vertical:vertical==='center'?'middle':vertical,wrapText:style.tb===WrapStrategy.WRAP};
  if(style.n?.pattern) cell.numFmt=style.n.pattern;
  for(const [side,key] of Object.entries({left:'l',right:'r',top:'t',bottom:'b'})) {
    const edge=style.bd?.[key];
    const border=BorderStyleTypes[edge?.s]?.toLowerCase().replace(/_(\w)/g,(_,letter)=>letter.toUpperCase());
    if(border && border!=='none') cell.border={...cell.border,[side]:{style:border,color:color(edge.cl)}};
  }
}

export async function exportCurrentWorkbook(workbook, printSettings = {}) {
  const snapshot=workbook.save();
  const excel=new ExcelJS.Workbook();
  excel.calcProperties.fullCalcOnLoad=true;
  for(const id of snapshot.sheetOrder) {
    const source=snapshot.sheets[id];
    const sheet=excel.addWorksheet(source.name,{state:source.hidden?'hidden':'visible'});
    let priority=0;
    for(const condition of workbook.getSheetBySheetId(id).getConditionalFormattingRules()) {
      const {rule}=condition;
      if(rule.subType!=='formula' || !color(rule.style?.bg)) throw Error('此条件格式暂不支持导出');
      for(const range of condition.ranges) {
        const start=sheet.getCell(range.startRow+1,range.startColumn+1).address,end=sheet.getCell(range.endRow+1,range.endColumn+1).address;
        sheet.addConditionalFormatting({ref:start===end?start:`${start}:${end}`,rules:[{priority:++priority,type:'expression',formulae:[rule.value.replace(/^=/,'')],stopIfTrue:condition.stopIfTrue,style:{fill:{type:'pattern',bgColor:color(rule.style.bg)}}}]});
      }
    }
    if(printSettings[id]) { sheet.pageSetup=printSettings[id].pageSetup; sheet.headerFooter=printSettings[id].headerFooter; }
    for(const [index,dimension] of Object.entries(source.columnData ?? {})) {
      const column=sheet.getColumn(Number(index)+1);if(dimension.w!=null) column.width=Math.max(0,(dimension.w-5)/7);column.hidden=!!dimension.hd;
    }
    for(const [index,dimension] of Object.entries(source.rowData ?? {})) {
      const row=sheet.getRow(Number(index)+1);if(dimension.h!=null) row.height=dimension.h*0.75;row.hidden=!!dimension.hd;
    }
    for(const [row,cells] of Object.entries(source.cellData ?? {})) for(const [column,entry] of Object.entries(cells ?? {})) {
      if(!entry) continue;
      const cell=sheet.getCell(Number(row)+1,Number(column)+1);
      const value=entry.p?.body?.dataStream?.replace(/\r\n$/,'') ?? (entry.t===3 ? !!entry.v : entry.v);
      cell.value=entry.f ? {formula:entry.f.replace(/^=/,''),result:value ?? undefined} : value ?? null;
      applyStyle(cell,typeof entry.s==='string' ? snapshot.styles?.[entry.s] : entry.s);
    }
    for(const merge of source.mergeData ?? []) sheet.mergeCells(merge.startRow+1,merge.startColumn+1,merge.endRow+1,merge.endColumn+1);
    for(const image of workbook.getSheetBySheetId(id).getImages()) {
      const builder=image.toBuilder();
      const base64=builder.getSource();
      const extension=/^data:image\/(png|jpeg|gif);base64,/i.exec(base64)?.[1];
      if(!extension) throw Error('图片格式不支持导出');
      const drawing=await builder.buildAsync();const from=drawing.sheetTransform.from;
      const imageId=excel.addImage({base64,extension});
      sheet.addImage(imageId,{tl:{nativeRow:from.row,nativeCol:from.column,nativeRowOff:Math.round(from.rowOffset*9525),nativeColOff:Math.round(from.columnOffset*9525)},ext:{width:drawing.transform.width,height:drawing.transform.height}});
    }
  }
  return excel.xlsx.writeBuffer();
}
