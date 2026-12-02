import assert from 'node:assert/strict';
import {test} from 'node:test';
import {separateSignatureFields} from '../workbook-engine/signature.mjs';

test('签字栏拆成标签和填写格，填写记录人不会覆盖复核日期；已有内容和合并格不覆盖',()=>{
  const text='记录人：                      复核：                      日期：        年    月    日';
  const snapshot={sheets:{main:{columnCount:104,cellData:{4:{103:{v:text,t:1,s:'style'}}}}}};
  separateSignatureFields(snapshot);
  const sheet=snapshot.sheets.main,cells=sheet.cellData[4];
  cells[104].v='张三';
  assert.equal(cells[105].v,'复核：');assert.equal(cells[107].v,'日期：');assert.equal(cells[113].v,'日');
  assert.equal(cells[104].s,'style');assert.ok(sheet.columnCount>113);
  assert.deepEqual(separateSignatureFields(structuredClone(snapshot)),snapshot);
  for(const blocked of [{cellData:{4:{103:{v:text},104:{v:'已有内容'}}}}, {cellData:{4:{103:{v:text}}},mergeData:[{startRow:4,endRow:4,startColumn:103,endColumn:105}]}]) {
    const original=structuredClone(blocked);separateSignatureFields({sheets:{main:blocked}});assert.deepEqual(blocked,original);
  }
});
