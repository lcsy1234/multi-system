import assert from 'node:assert/strict';
import { test } from 'node:test';
import { workbookCellEdits } from '../workbook-engine/cell-edits.mjs';

test('核对改值保留类型，忽略公式计算缓存，拒绝公式和结构变更', () => {
  const before = { sheetOrder: ['main'], sheets: { main: { name: '巡检', rowCount: 32, columnCount: 30,
    cellData: { 0: { 0: { v: '08', t: 1 }, 1: { f: '=1+1', v: 2 }, 27: { v: true, t: 3 } } } } } };
  const after = structuredClone(before);
  delete after.sheets.main.cellData[0][0];
  after.sheets.main.cellData[0][1].v = 3;
  after.sheets.main.cellData[0][27] = { v: 0, t: 3 };
  assert.deepEqual(workbookCellEdits(before, after), [
    { sheet: '巡检', address: 'A1', value: null }, { sheet: '巡检', address: 'AB1', value: false },
  ]);
  after.sheets.main.cellData[0][1].f = '=1+2';
  assert.throws(() => workbookCellEdits(before, after), /公式/);
  after.sheets.main.rowCount++;
  assert.throws(() => workbookCellEdits(before, after), /结构/);
});
