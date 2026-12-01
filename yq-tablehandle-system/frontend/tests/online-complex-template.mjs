import assert from 'node:assert/strict';
import {test} from 'node:test';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';
import {chromium} from 'playwright-core';

test('任意名称的双行明细：按记录分组，保留合并、样式、公式和表尾；拒绝跨界合并',async()=>{
  const original=new ExcelJS.Workbook();
  const sheet=original.addWorksheet('车间明细');
  sheet.addRows([['巡检日报'],['分组','项目'],['设备','{项目}'],[null,'{测量}'],['合计']]);
  sheet.mergeCells('A1:C1');sheet.mergeCells('A3:A4');sheet.getRow(4).height=36;
  sheet.getCell('B4').font={bold:true};sheet.getCell('C3').value={formula:'LEN(B3)+LEN("B3")+$D$1'};
  sheet.getCell('C5').value={formula:'SUM(C3:C4)'};original.addWorksheet('说明').getCell('A1').value='保留';
  const browser=await chromium.launch({channel:'chrome'});
  try {
    const page=await browser.newPage();await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    const expand=async()=>page.evaluate(async bytes=>{
      const {openSheets,exportWorkbook}=await import('/src/utils/templateSheet.ts');
      const {fillDetailRows}=await import('/src/utils/inspectionDetailRows.ts');
      const file=new Blob([new Uint8Array(bytes)]), sheets=await openSheets(file);
      const records=[{name:'甲',value:'12'},{name:'乙',value:'08'}];
      const detail=fillDetailRows(sheets[0],3,records,{},new Map([['B3','name'],['B4','value']]),(key,record)=>({value:record[key]}),[],4);
      const output=await exportWorkbook(file,[detail.sheet,sheets[1]],{[detail.sheet.name]:detail.values});
      return Array.from(new Uint8Array(await output.arrayBuffer()));
    },Array.from(await original.xlsx.writeBuffer()));
    const output=new ExcelJS.Workbook();await output.xlsx.load(Buffer.from(await expand()));
    const result=output.worksheets[0];
    assert.deepEqual([3,4,5,6].map(row=>result.getCell(`B${row}`).value),['甲','12','乙','08']);
    assert.deepEqual(result.model.merges.sort(),['A1:C1','A3:A4','A5:A6']);
    assert.equal(result.getCell('C5').formula,'LEN(B5)+LEN("B3")+$D$1');assert.equal(result.getCell('C7').formula,'SUM(C3:C6)');
    assert.equal(result.getRow(6).height,36);assert.equal(result.getCell('B6').font.bold,true);assert.equal(result.getCell('A7').value,'合计');
    assert.equal(output.worksheets[1].getCell('A1').value,'保留');
    sheet.mergeCells('D4:D5');await assert.rejects(expand(),/D4:D5.*跨越明细区边界/);
  } finally {await browser.close();}
});
