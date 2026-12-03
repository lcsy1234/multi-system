export function columnAddress(index) {
  let remaining = Number(index) + 1;
  let address = '';
  while (remaining > 0) {
    remaining -= 1;
    address = String.fromCharCode(65 + remaining % 26) + address;
    remaining = Math.floor(remaining / 26);
  }
  return address;
}

function cellValue(cell) {
  if (cell?.v == null) return null;
  if (cell.t === 3) return cell.v === true || cell.v === 1;
  if (['string', 'number', 'boolean'].includes(typeof cell.v)) return cell.v;
  throw Error('仅支持文本、数值、布尔值和清空。');
}

export function workbookCellEdits(baseline, current) {
  if (JSON.stringify(baseline.sheetOrder) !== JSON.stringify(current.sheetOrder)) throw Error('请保留当前工作表结构。');
  const edits = [];
  for (const id of baseline.sheetOrder) {
    const before = baseline.sheets[id], after = current.sheets[id];
    if (before.name !== after?.name || before.rowCount !== after.rowCount || before.columnCount !== after.columnCount ||
      JSON.stringify(before.mergeData ?? []) !== JSON.stringify(after.mergeData ?? [])) throw Error('请保留当前工作表结构。');
    const rows = new Set([...Object.keys(before.cellData), ...Object.keys(after.cellData)]);
    for (const row of rows) {
      const oldCells = before.cellData[row] ?? {}, newCells = after.cellData[row] ?? {};
      const columns = new Set([...Object.keys(oldCells), ...Object.keys(newCells)]);
      for (const col of columns) {
        const oldCell = oldCells[col], newCell = newCells[col];
        if ((oldCell?.f ?? '') !== (newCell?.f ?? '')) throw Error('公式应在模板中维护。');
        if (oldCell?.f) continue;
        const value = cellValue(newCell);
        if (cellValue(oldCell) === value) continue;
        edits.push({ sheet: before.name, address: columnAddress(col) + (Number(row) + 1), value });
      }
    }
  }
  return edits;
}
