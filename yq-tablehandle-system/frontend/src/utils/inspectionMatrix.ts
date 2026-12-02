import { colName, coords, type SheetView } from './templateSheet';
import type { CellBinding } from '../services/templateStore';
import type { InspectionRecord } from '../services/inspectionStore';

export function inspectionMatrix(sheet: SheetView, edits: Record<string, string> = {}) {
  const text = (cell: SheetView['rows'][number]['cells'][number]) => (edits[cell.address] ?? cell.text).trim();
  const index = sheet.rows.findIndex(row => row.cells[0] && text(row.cells[0]) === '项目明细' && row.cells[1] && /^\{明细[.．]执行时间变量\}$/.test(text(row.cells[1])));
  if (index < 0) return;
  const headers = sheet.rows[index].cells.slice(1);
  const end = headers.findIndex(cell => text(cell) !== text(headers[0]));
  const times = headers.slice(0, end < 0 ? headers.length : end);
  const lines = new Map<number, string>();
  for (const row of sheet.rows.slice(index + 1)) {
    const cell = row.cells[0];
    const match = cell && /^\{明细[.．](.+?)变量\}$/.exec(text(cell));
    if (!match || coords(cell.address).col !== 1) break;
    lines.set(coords(cell.address).row, match[1]);
  }
  if (lines.size) return { header: index + 1, times: times.map(cell => cell.address), lines };
}

export type Matrix = NonNullable<ReturnType<typeof inspectionMatrix>>;

export function matrixSlot(matrix: Matrix, address: string) {
  const {row, col} = coords(address);
  if (matrix.times.includes(address)) return matrix.times[0];
  if (matrix.lines.has(row) && col <= matrix.times.length + 1) return 'A' + row;
}

export function fillInspectionMatrix(sheet: SheetView, matrix: Matrix, records: InspectionRecord[], bindings: Record<string, CellBinding>, values: Record<string,string>, missing: string[], resolve: (field: CellBinding, record: InspectionRecord) => {value?:string}) {
  const rows = sheet.rows.map(row => ({...row, cells: [...row.cells]}));
  const widths = [...sheet.widths];
  const repeatedCells:Record<string,string>={};
  const lineNumbers = [matrix.header, ...matrix.lines.keys()];
  const timeBinding = matrix.times.map(address => bindings[address]).find(Boolean);
  for (const [row, label] of matrix.lines) values['A' + row] = label;
  for (const address of matrix.times) values[address] = '';
  let column = 1;
  for (const record of records) {
    do { column++; } while (column <= widths.length && lineNumbers.some(row => {
      const address = colName(column) + row;
      const cell = rows[row-1].cells.find(item => item.address === address);
      return !cell || cell.formula || cell.colSpan || cell.rowSpan || (!matrix.times.includes(address) && !!(values[address] ?? cell.text).trim());
    }));
    if (column > widths.length) {
      if (column * rows.length > 12000) throw Error('结果超过工作表容量，请减少填报条数');
      widths.push(sheet.widths[1]);
      rows.forEach((line, index) => {
        const source = line.cells.find(cell => cell.address === 'B' + (index+1));
        line.cells.push({address: colName(column)+(index+1), text:'', formula:false, style:source?.style ?? {}, styleSource:source?.address});
      });
    }
    for (const row of lineNumbers) {
      const binding = row === matrix.header ? timeBinding : bindings['A'+row] ?? bindings['B'+row];
      const address = colName(column) + row;
      if(column>2) repeatedCells[address]='B'+row;
      values[address] = binding ? resolve(binding, record).value ?? '' : '';
      if (!values[address]) missing.push(`${sheet.name} ${address}`);
    }
  }
  return {...sheet, rows, widths, repeatedCells,lastColumn:colName(widths.length)};
}
