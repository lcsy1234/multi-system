import { FETCH_URLS } from '../config.url.tablehandle';
import type { JsonRequest } from '../service';
import { colName, coords, type SheetView } from '../utils/templateSheet';
import type { TemplateDraft } from './templateStore';

export async function deleteBlankColumn(request: JsonRequest, draft: TemplateDraft, sheet: SheetView, label: string): Promise<TemplateDraft> {
  const columnName = label.trim().toUpperCase();
  if (!/^[A-Z]{1,3}$/.test(columnName)) throw Error('请输入列字母，例如 B 或 AA。');
  const { col: column } = coords(columnName + '1');
  if (column > sheet.widths.length) throw Error(`当前工作表的最后一列是 ${sheet.lastColumn}。`);
  const sheetName = sheet.name;
  const shift = (address: string) => {
    const { row, col } = coords(address);
    if (col === column) throw Error(`${address} 已设置模板文字或规则，请先清除该处配置。`);
    return colName(col > column ? col - 1 : col) + row;
  };
  const shiftAddresses = <T,>(maps?: Record<string, Record<string, T>>) => ({
    ...maps,
    [sheetName]: Object.fromEntries(Object.entries(maps?.[sheetName] ?? {}).map(([address, value]) => [shift(address), value])),
  });
  const next: TemplateDraft = {
    ...draft,
    edits: shiftAddresses(draft.edits),
    bindings: shiftAddresses(draft.bindings),
    repeats: shiftAddresses(draft.repeats),
  };
  const widths = draft.columnWidths?.[sheetName];
  if (widths) {
    next.columnWidths = {
      ...draft.columnWidths,
      [sheetName]: Object.fromEntries(Object.entries(widths).flatMap(([key, width]) => {
        const position = Number(key);
        return position === column ? [] : [[position > column ? position - 1 : position, width]];
      })),
    };
  }
  const layout = draft.columnLayouts?.[sheetName];
  if (layout) {
    if (coords(layout.start).col <= column && column <= coords(layout.end).col) {
      throw Error('该列属于动态列区域，请先调整动态列配置。');
    }
    next.columnLayouts = {
      ...draft.columnLayouts,
      [sheetName]: {
        ...layout, start: shift(layout.start), end: shift(layout.end),
        blockBindings: shiftAddresses({ [sheetName]: layout.blockBindings ?? {} })[sheetName],
      },
    };
  }
  if (draft.conditions?.[sheetName]) {
    next.conditions = {
      ...draft.conditions,
      [sheetName]: draft.conditions[sheetName].map(rule => {
        const [start, end = start] = rule.range.split(':');
        const from = coords(start), to = coords(end);
        if (from.col === column && to.col === column) throw Error(`请先调整只应用于 ${columnName} 列的条件格式。`);
        const first = colName(from.col > column ? from.col - 1 : from.col) + from.row;
        const last = colName(to.col >= column ? to.col - 1 : to.col) + to.row;
        return { ...rule, range: first === last ? first : `${first}:${last}` };
      }),
    };
  }

  const form = new FormData();
  form.append('file', draft.original, 'template.xlsx');
  form.append('sheet', sheetName);
  form.append('column', columnName);
  const { workbook } = await request<{workbook: string}>(FETCH_URLS.deleteBlankTemplateColumn, form);
  const bytes = Uint8Array.from(atob(workbook), char => char.charCodeAt(0));
  next.original = new Blob([bytes], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' });
  if (draft.version) {
    const copyName = (name: string) => name.replace(/(\.xlsx)?$/i, `（删 ${columnName} 列）$1`);
    next.name = copyName(draft.name);
    next.filename = copyName(draft.filename ?? draft.name);
    next.id = crypto.randomUUID();
    next.version = undefined;
    next.updated = 0;
  }
  return next;
}
