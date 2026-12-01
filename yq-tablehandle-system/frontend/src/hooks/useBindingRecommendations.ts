import { bindingTargets, coords, type SheetView } from '../utils/templateSheet';
import { inspectionMatrix, matrixSlot } from '../utils/inspectionMatrix';

export function recommendationLabels(sheet: SheetView, edits?: Record<string, string>) {
  const labels: Record<string, string[]> = {};
  const headings = new Map<number, string>();
  for (const row of sheet.rows) {
    let left = '';
    for (const cell of row.cells) {
      const text = (edits?.[cell.address] ?? cell.text).trim();
      const { col } = coords(cell.address);
      const tokens = text.match(/\{[^{}]+\}/g);
      if (cell.formula) continue;
      if (text && !tokens) {
        left = text;
        for (let i = 0; i < (cell.colSpan ?? 1); i++) headings.set(col + i, text);
      }
      const heading = /[：:]$/.test(left) ? left.replace(/[：:]$/, '') : headings.get(col) || left;
      if (tokens) {
        const caption = text.replace(/\{[^{}]+\}/g, '').trim().replace(/[：:]$/, '').trim();
        labels[cell.address] = tokens.map((token) => [caption || heading, token].filter(Boolean).join(' '));
      }
      else if (heading) labels[cell.address] = [heading];
    }
  }
  const targets = bindingTargets(sheet, Object.keys(labels), edits);
  const matrix = inspectionMatrix(sheet, edits);
  if (matrix) {
    for (const row of sheet.rows) for (const cell of row.cells) {
      const slot = matrixSlot(matrix, cell.address);
      if (slot) labels[cell.address] = [matrix.lines.get(coords(slot).row) ?? '执行时间'];
      else if (coords(cell.address).row >= matrix.header || !(edits?.[cell.address] ?? cell.text).includes('{')) delete labels[cell.address];
    }
    return labels;
  }
  return Object.fromEntries(Object.entries(labels).filter(([address]) => targets.has(address)));
}
