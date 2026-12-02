import ExcelJS from 'exceljs';
import { BorderStyleTypes, HorizontalAlign, VerticalAlign, WrapStrategy, LocaleType } from '@univerjs/core';

function themeColors(xml) {
  const theme = new DOMParser().parseFromString(xml || '<theme/>', 'application/xml');
  const scheme = theme.getElementsByTagNameNS('*', 'clrScheme')[0];
  return ['lt1','dk1','lt2','dk2','accent1','accent2','accent3','accent4','accent5','accent6','hlink','folHlink'].map(key => {
    const node = scheme?.getElementsByTagNameNS('*', key)[0]?.firstElementChild;
    return node?.getAttribute('lastClr') || node?.getAttribute('val');
  });
}
function styleOf(cell, palette) {
  function color(value) {
    const base = value?.argb?.slice(-6) || palette[value?.theme];
    if (!base || !/^[\da-f]{6}$/i.test(base)) return undefined;
    const tint = value?.tint || 0;
    return { rgb: '#' + base.match(/../g).map(pair => { const n = parseInt(pair,16); return Math.round(tint < 0 ? n*(1+tint) : n+(255-n)*tint).toString(16).padStart(2,'0'); }).join('') };
  }
  const { font = {}, fill = {}, alignment = {}, border = {} } = cell.style;
  const bd = {};
  for (const [side, short] of Object.entries({ left: 'l', right: 'r', top: 't', bottom: 'b' })) {
    const edge = border[side];
    if (edge?.style) bd[short] = { s: BorderStyleTypes[edge.style.toUpperCase()] ?? BorderStyleTypes.THIN, cl: color(edge.color) ?? { rgb: '#000000' } };
  }
  return { ff: font.name, fs: font.size, bl: Number(!!font.bold), it: Number(!!font.italic), cl: color(font.color),
    bg: fill.pattern === 'solid' ? color(fill.fgColor) : undefined, bd,
    ht: HorizontalAlign[alignment.horizontal?.toUpperCase()], vt: VerticalAlign[alignment.vertical === 'middle' ? 'MIDDLE' : alignment.vertical?.toUpperCase()],
    tb: alignment.wrapText ? WrapStrategy.WRAP : WrapStrategy.OVERFLOW, n: cell.numFmt ? { pattern: cell.numFmt } : undefined };
}

function position(address) {
  const [, letters, row] = /^([A-Z]+)(\d+)$/.exec(address);
  return [Number(row) - 1, [...letters].reduce((col, letter) => col * 26 + letter.charCodeAt(0) - 64, 0) - 1];
}

export async function snapshotFromExcel(bytes, name) {
  const excel = new ExcelJS.Workbook();
  await excel.xlsx.load(bytes);
  const palette = themeColors(excel.model.themes?.theme1);
  const textMeasure = document.createElement('canvas').getContext('2d');
  const pictures = [];
  const conditions = {};
  const snapshot = { id: crypto.randomUUID(), name, locale: LocaleType.ZH_CN, styles: {}, sheets: {}, sheetOrder: [], printSettings: {} };
  for (const worksheet of excel.worksheets) {
    const id = 'sheet-' + worksheet.id;
    const rules = (worksheet.conditionalFormattings ?? []).flatMap(group=>group.rules.flatMap(rule=>{
      const rgb=rule.style?.fill?.bgColor?.argb;
      if(rule.type!=='expression' || !rgb || !rule.formulae?.[0] || !/^[A-Z]+\d+(?::[A-Z]+\d+)?$/.test(group.ref)) return [];
      const [start,end=start]=group.ref.split(':').map(position);
      return [{priority:rule.priority, ranges:[{startRow:start[0],endRow:end[0],startColumn:start[1],endColumn:end[1]}],cfId:crypto.randomUUID(),stopIfTrue:!!rule.stopIfTrue,rule:{type:'highlightCell',subType:'formula',value:'='+rule.formulae[0],style:{bg:{rgb:'#'+rgb.slice(-6)}}}}];
    }));
    if(rules.length) conditions[id]=rules.sort((left,right)=>left.priority-right.priority);
    snapshot.printSettings[id] = {pageSetup: worksheet.pageSetup, headerFooter: worksheet.headerFooter};
    const sheet = { id, name: worksheet.name, rowCount: Math.max(32, worksheet.rowCount), columnCount: Math.max(12, worksheet.columnCount),
      defaultRowHeight: (worksheet.properties.defaultRowHeight || 15) * 4 / 3, defaultColumnWidth: 72, rowData: {}, columnData: {}, cellData: {},
      mergeData: worksheet.model.merges.map(range => {
        const [start, end] = range.split(':').map(position);
        return { startRow: start[0], startColumn: start[1], endRow: end[0], endColumn: end[1] };
      }) };
    worksheet.columns?.forEach((column, index) => { sheet.columnData[index] = { w: Math.round((column.width ?? 9) * 7 + 5), hd: Number(column.hidden) || 0 }; });
    worksheet.eachRow({ includeEmpty: true }, (row, number) => {
      sheet.rowData[number - 1] = { h: (row.height || worksheet.properties.defaultRowHeight || 15) * 4 / 3, hd: Number(row.hidden) || 0 };
      const cells = sheet.cellData[number - 1] = {};
      row.eachCell({ includeEmpty: true }, (cell, column) => {
        const entry = { s: styleOf(cell, palette) };
        if (cell.master === cell) {
          const value = cell.formula ? cell.result : cell.value;
          if (cell.formula) entry.f = '=' + cell.formula;
          if (value instanceof Date) entry.v = value.getTime() / 86400000 + 25569;
          else if (typeof value === 'boolean') { entry.v = Number(value); entry.t = 3; }
          else if (value != null) { entry.v = typeof value === 'object' ? cell.text : value; entry.t = typeof entry.v === 'number' ? 2 : 1; }
          if (typeof entry.v === 'string' && !cell.alignment?.wrapText && !cell.isMerged && !['right','center'].includes(cell.alignment?.horizontal)) {
            textMeasure.font = `${cell.font?.bold ? 'bold ' : ''}${(cell.font?.size || 11) * 4 / 3}px ${cell.font?.name || 'Arial'}`;
            const textWidth = Math.max(...entry.v.split(/\r?\n/).map(line => textMeasure.measureText(line).width)) + 16;
            let available = sheet.columnData[column - 1]?.w ?? sheet.defaultColumnWidth;
            let endColumn = column;
            while (available < textWidth && endColumn < 16384) {
              available += sheet.columnData[endColumn]?.w ?? sheet.defaultColumnWidth;
              endColumn++;
            }
            sheet.columnCount = Math.max(sheet.columnCount, endColumn + (endColumn < 16384 ? 1 : 0));
          }
        }
        cells[column - 1] = entry;
      });
    });
    snapshot.sheetOrder.push(id); snapshot.sheets[id] = sheet;
    for (const {imageId,range} of worksheet.getImages()) {
      const media = excel.getImage(imageId);
      if (!media?.buffer || !['jpeg','png','gif'].includes(media.extension)) continue;
      const src = await new Promise((resolve,reject) => {
        const reader = new FileReader(); reader.onload = () => resolve(reader.result); reader.onerror = () => reject(reader.error);
        reader.readAsDataURL(new Blob([media.buffer], { type: 'image/' + media.extension }));
      });
      const {tl,br,ext} = range;
      function span(start, end, axis, fallback) {
        if (!end) return fallback;
        const horizontal = axis === 'nativeCol';
        let pixels = (end[axis+'Off']-start[axis+'Off'])/9525;
        for(let idx=start[axis];idx<end[axis];idx++) pixels += horizontal ? (sheet.columnData[idx]?.w ?? sheet.defaultColumnWidth) : (sheet.rowData[idx]?.h ?? sheet.defaultRowHeight);
        return Math.max(1,pixels);
      }
      pictures.push({ id,src,col:tl.nativeCol,row:tl.nativeRow,x:tl.nativeColOff/9525,y:tl.nativeRowOff/9525,
        w:span(tl,br,'nativeCol',ext?.width),h:span(tl,br,'nativeRow',ext?.height) });
    }
  }
  if(Object.keys(conditions).length) snapshot.resources=[{name:'SHEET_CONDITIONAL_FORMATTING_PLUGIN',data:JSON.stringify(conditions)}];
  return { snapshot, pictures };
}
