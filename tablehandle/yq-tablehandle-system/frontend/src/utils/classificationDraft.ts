import type { Classification, TemplateDraft } from '../services/templateStore';
import { detailRowNumber } from './inspectionDetailRows';
import { inspectionMatrix } from './inspectionMatrix';
import { bindingTargets, coords, type SheetView } from './templateSheet';

export function classificationHeaderCells(draft: TemplateDraft, sheets: SheetView[], key: string) {
  const displayField = key.endsWith('_code') ? key.replace(/_code$/, '_name') : key;
  return sheets.flatMap(sheet => {
    const bindings = draft.bindings?.[sheet.name] ?? {};
    const edits = draft.edits[sheet.name] ?? {};
    const layout = draft.columnLayouts?.[sheet.name];
    const headerEnd = Math.min(
      draft.detailBands?.[sheet.name]?.start ?? (detailRowNumber(sheet, edits) || Infinity),
      layout ? coords(layout.start).row : inspectionMatrix(sheet, edits)?.header ?? Infinity,
    );
    const targets = bindingTargets(sheet, Object.keys(bindings), edits);
    return Object.entries(bindings).flatMap(([binding, field]) => {
      const address = targets.get(binding);
      if (!address || (field !== key && field !== displayField) || coords(address).row >= headerEnd || draft.repeats?.[sheet.name]?.[binding]) return [];
      const cell = sheet.rows[coords(address).row - 1]?.cells.find(item => item.address === address);
      if (!cell || cell.formula) return [];
      return [{ sheet: sheet.name, address, binding, text: edits[address] ?? cell.text }];
    });
  });
}

export function withClassificationHeaders(draft: TemplateDraft, sheets: SheetView[], classification: Classification): TemplateDraft {
  const cells = classificationHeaderCells(draft, sheets, classification.key);
  if (!cells.length) throw Error('请先在通用模板中绑定拆表字段对应的表头单元格');
  const edits = { ...draft.edits };
  const bindings = { ...draft.bindings };
  for (const cell of cells) {
    const placeholder = /\{[^{}]+\}|\$[^\s$：:]+\.[A-Za-z_][A-Za-z_0-9]*/g;
    const text = cell.text.match(placeholder) ? cell.text.replace(placeholder, () => classification.label) : classification.label;
    edits[cell.sheet] = { ...edits[cell.sheet], [cell.address]: text };
    bindings[cell.sheet] = { ...bindings[cell.sheet] };
    delete bindings[cell.sheet][cell.binding];
  }
  return { ...draft, edits, bindings };
}
