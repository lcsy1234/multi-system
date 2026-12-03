import { DeltaColumnWidthCommand, RemoveColByRangeCommand, RemoveColCommand, SetColWidthCommand, SetRangeValuesMutation, SetWorksheetColWidthMutation } from '@univerjs/sheets';
import { RemoveColConfirmCommand } from '@univerjs/sheets-ui';
import { columnAddress, workbookCellEdits } from './cell-edits.mjs';

const unsupportedTemplateCommand = /^sheet\.command\.(?:insert-|remove-|move-|(?:hide|show)-|delta-(?:column|row)|set-(?:style|border|protection|col-|row-|rows-)|(?:add|delete)-.*(?:merge|protection)|set-worksheet-(?!activate$))/;

export function bindTemplateEditing(api, workbook, port) {
  let baseline = structuredClone(workbook.save());
  function sync() {
    const current = workbook.save();
    const edits = workbookCellEdits(baseline, current);
    if (edits.length) {
      baseline = structuredClone(current);
      port.postMessage({ kind: 'template-edits', edits });
    }
  }
  function syncChangedCells() {
    try {
      sync();
    } catch (error) {
      port.postMessage({ kind: 'error', message: error.message });
    }
  }
  api.addEvent(api.Event.BeforeCommandExecute, event => {
    if (event.id === DeltaColumnWidthCommand.id || event.id === SetColWidthCommand.id) return;
    if ([RemoveColConfirmCommand.id, RemoveColCommand.id, RemoveColByRangeCommand.id].includes(event.id)) {
      event.cancel = true;
      const sheet = workbook.getActiveSheet();
      const ranges = sheet.getSelection().getActiveRangeList();
      const selected = event.params?.range;
      const first = selected?.startColumn ?? ranges[0]?.getColumn();
      const width = selected ? selected.endColumn - first + 1 : ranges[0]?.getWidth();
      if (first == null || width !== 1 || ranges.length > 1) {
        port.postMessage({ kind: 'error', message: '请选中一列后再删除。' });
        return;
      }
      port.postMessage({ kind: 'delete-template-column', sheet: sheet.getSheetName(), column: columnAddress(first) });
    } else if (unsupportedTemplateCommand.test(event.id)) {
      event.cancel = true;
      port.postMessage({ kind: 'error', message: '模板内可编辑单元格和删除空白列。' });
    } else if (event.id === SetRangeValuesMutation.id) {
      const cells = event.params?.cellValue ?? {};
      const savedSheet = baseline.sheets[event.params?.subUnitId];
      const changesFormula = Object.entries(cells).some(([row, columns]) =>
        Object.entries(columns ?? {}).some(([col, cell]) => cell?.f || (typeof cell?.v === 'string' && cell.v.startsWith('=')) ||
          (savedSheet?.cellData[row]?.[col]?.f && (cell == null || 'f' in cell))));
      if (changesFormula) {
        event.cancel = true;
        port.postMessage({ kind: 'error', message: '模板校对可修改普通单元格，公式保留原件内容。' });
      }
    }
  });
  api.addEvent(api.Event.CommandExecuted, event => {
    if (event.id === SetRangeValuesMutation.id) queueMicrotask(syncChangedCells);
    if (event.id === SetWorksheetColWidthMutation.id) {
      const sheet = workbook.getSheetBySheetId(event.params?.subUnitId);
      if (!sheet) return;
      const widths = {};
      for (const range of event.params.ranges) {
        for (let column = range.startColumn; column <= range.endColumn; column++) {
          widths[column + 1] = sheet.getColumnWidth(column);
        }
      }
      port.postMessage({ kind: 'template-widths', sheet: sheet.getSheetName(), widths });
    }
  });
  return async () => {
    await workbook.endEditingAsync(true);
    sync();
  };
}
