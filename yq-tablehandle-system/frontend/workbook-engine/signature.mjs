export function separateSignatureFields(snapshot) {
  for (const sheet of Object.values(snapshot.sheets ?? {})) {
    for (const [rowIndex, cells] of Object.entries(sheet.cellData ?? {})) {
      for (const [columnIndex, cell] of Object.entries({...cells})) {
        if (cell?.f || typeof cell?.v !== 'string' || !/^记录人[：:]\s+复核[：:]\s+日期[：:]\s*年\s*月\s*日\s*$/.test(cell.v)) continue;
        const column = Number(columnIndex), row = Number(rowIndex);
        const end = column + 10;
        if (Object.entries(cells).some(([index, entry]) => Number(index)>column && Number(index)<=end && (entry?.v != null && entry.v !== '' || entry?.f))) continue;
        if ((sheet.mergeData ?? []).some(merge => row>=merge.startRow && row<=merge.endRow && column<=merge.endColumn && end>=merge.startColumn)) continue;
        const labels = ['记录人：','复核：','日期：','年','月','日'];
        labels.forEach((label,index) => { cells[column+index*2] = {...cell,v:label}; });
        for(let index=1;index<10;index+=2) cells[column+index]={...cell,v:''};
        sheet.columnCount=Math.max(sheet.columnCount,end+2);
      }
    }
  }
  return snapshot;
}
