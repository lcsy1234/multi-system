import type { CellBinding, TemplateDraft } from '../services/templateStore';
import type { ColumnLayout } from '../types/columnLayout';
import { detailRowNumber } from './inspectionDetailRows';
import { inspectionMatrix } from './inspectionMatrix';
import type { FormatRule } from './reportConditions';
import { bindingTargets, colName, coords, type SheetView } from './templateSheet';

type Scalar = { field?: string; text?: string };

export type RuleSheet = {
  name: string;
  width: number;
  columnWidths?: Record<number, number>;
  height: number;
  rule?: ColumnLayout;
  conditions?: FormatRule[];
  detail?: { start: number; end: number; bindings: Record<string, string>; edits: Record<string, string> };
  computed: Record<string, string>;
  scalars?: Record<string, Scalar>;
};

export function automationSheets(draft: TemplateDraft, views: SheetView[]): RuleSheet[] {
  return views.flatMap<RuleSheet>(sheet => {
    const computed: Record<string, string> = {};
    const shape = {
      name: sheet.name, columnWidths: draft.columnWidths?.[sheet.name], width: sheet.widths.length, height: sheet.rows.length,
      conditions: draft.conditions?.[sheet.name], computed,
    };
    const fieldFor = (address: string, field: CellBinding | undefined) => {
      if (typeof field === 'string') return field;
      const key = field ? `__computed_${address}` : '__computed_blank';
      computed[key] = field?.formula ?? '""';
      return key;
    };
    const edits = draft.edits[sheet.name] ?? {};
    const source = draft.bindings?.[sheet.name] ?? {};
    const rule = draft.columnLayouts?.[sheet.name];
    const matrix = !rule && inspectionMatrix(sheet, edits);

    if (rule || matrix) {
      const scalars: Record<string, Scalar> = {};
      const marker = /\{[^{}]+\}/g;
      if (rule) {
        const first = coords(rule.start);
        const last = coords(rule.end);
        const outside = (address: string) => {
          const { row, col } = coords(address);
          return row < first.row || row > last.row || col <= first.col || col > last.col;
        };
        for (const [address, text] of Object.entries(edits)) {
          if (outside(address)) scalars[address] = { text };
        }
        const targets = bindingTargets(sheet, Object.keys(source), edits);
        for (const [label, field] of Object.entries(source)) {
          const address = targets.get(label);
          if (!address || !outside(address)) continue;
          if (scalars[address]?.field) throw Error(`${sheet.name} ${label}：请配置唯一的表头填报位置`);
          scalars[address] = { ...scalars[address], field: fieldFor(address, field) };
        }
        return [{ ...shape, rule, scalars }];
      }
      if (!matrix) return [];
      for (const row of sheet.rows.slice(0, matrix.header - 1)) {
        for (const cell of row.cells) {
          const address = cell.address;
          const text = edits[address] ?? cell.text;
          if (cell.formula) continue;
          if (text.includes('{')) {
            scalars[address] = source[address]
              ? { text, field: fieldFor(address, source[address]) }
              : { text: text.replace(marker, '') };
          } else if (address in edits) {
            scalars[address] = { text };
          }
        }
      }
      for (const [row, text] of matrix.lines) scalars[`A${row}`] = { text };
      const last = Math.max(...matrix.lines.keys());
      const band = draft.detailBands?.[sheet.name];
      const offset = detailRowNumber({ ...sheet, rows: sheet.rows.slice(last) }, edits);
      const start = band?.start ?? (offset ? last + offset : 0);
      let detail: RuleSheet['detail'];
      if (start) {
        const targets = bindingTargets(sheet, Object.keys(source), edits);
        const bindings: Record<string, string> = {};
        for (const [label, field] of Object.entries(source)) {
          if (coords(label).row <= last) continue;
          const target = targets.get(label);
          if (!target || bindings[target]) throw Error(`${sheet.name} ${label}：请配置唯一的明细填报位置`);
          bindings[target] = fieldFor(target, field);
        }
        detail = { start, end: band?.end ?? start, bindings,
          edits: Object.fromEntries(Object.entries(edits).filter(([address]) => coords(address).row > last)) };
      }
      for (const [address, text] of Object.entries(edits)) {
        if (!detail && coords(address).row > last) scalars[address] = { text };
      }
      return [{
        ...shape, scalars, detail,
        rule: {
          mode: 'record',
          start: `A${matrix.header}`,
          end: `${colName(detail ? shape.width : matrix.times.length + 1)}${last}`,
          header: fieldFor(matrix.times[0], matrix.times.map(address => source[address]).find(Boolean)),
          item: '', value: '',
          lines: Object.fromEntries([...matrix.lines.keys()].map(row => [
            row, fieldFor(`A${row}`, source[`A${row}`] ?? source[`B${row}`]),
          ])),
        },
      }];
    }

    const band = draft.detailBands?.[sheet.name];
    const start = band?.start ?? detailRowNumber(sheet, edits);
    if (!start) return [];
    const targets = bindingTargets(sheet, Object.keys(source), edits);
    const bindings: Record<string, string> = {};
    for (const [label, field] of Object.entries(source)) {
      const target = targets.get(label);
      if (!target || bindings[target]) throw Error(`${sheet.name} ${label}：请配置唯一的明细填报位置`);
      bindings[target] = fieldFor(target, field);
    }
    return [{ ...shape, detail: { start, end: band?.end ?? start, bindings, edits } }];
  });
}
