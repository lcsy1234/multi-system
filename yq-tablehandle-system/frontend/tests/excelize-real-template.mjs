import assert from 'node:assert/strict';
import {test} from 'node:test';
import {mkdir} from 'node:fs/promises';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

test('真实动态列模板：八条记录经 Go 生成，固定签字栏及样式保留，在线导出一致', {skip:!process.env.INSPECTION_SAMPLE_DIR}, async()=>{
  const browser=await chromium.launch({channel:'chrome'});
  try {
    const page=await browser.newPage({viewport:{width:1500,height:960}});
    const base=process.env.WORKBENCH_URL || 'http://127.0.0.1:5175';
    assert.ok((await page.request.get(`${base}/api/health`)).ok(),'后端服务必须启动');
    const meta=await (await page.request.post(`${base}/api/inspections/meta`,{data:{}})).json();
    const source=await (await page.request.post(`${base}/api/inspections/query`,{data:{limit:8}})).json();
    assert.equal(source.rows.length,8);
    const index=meta.fields.findIndex(field=>field.key==='task_code');
    assert.ok(index>=0);
    const original=new ExcelJS.Workbook();
    const path=join(process.env.INSPECTION_SAMPLE_DIR,'杀菌机无菌巡检记录（动态列） .xlsx');
    await original.xlsx.readFile(path);
    original.worksheets[0].pageSetup.printArea='A1:J9';
    original.worksheets[0].pageSetup.orientation='landscape';
    await page.goto(`${base}/#online-report`);
    await page.waitForFunction(()=>document.querySelector('main input[type=file][accept=".xlsx"]:enabled'));
    await page.getByLabel('导入 XLSX 原件').setInputFiles({name:'动态列打印验证.xlsx',mimeType:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',buffer:Buffer.from(await original.xlsx.writeBuffer())});
    const button=name=>page.getByRole('button',{name,exact:true});
    await button('绑定变量').click();
    for(const address of ['B3','A4','A5','A6','A7','A8']) {
      await button(`编辑 ${address}`).click();
      const picker=page.getByRole('combobox',{name:'绑定来源字段'});
      await picker.fill('task_code');await picker.press('Enter');
      await button('确认字段绑定').click();
    }
    await button('保存模板').click();
    const take=page.getByLabel('本次截取条数',{exact:true});
    await take.fill('8');await take.press('Tab');
    const generatedResponse=page.waitForResponse(response=>response.url().endsWith('/api/column-reports'));
    await button('生成本次报表').click();
    const response=await generatedResponse;
    const requestBody=response.request().postDataJSON();
    assert.ok(requestBody.query, '正式生成应提交筛选条件交由后端取数');
    assert.equal(requestBody.records,undefined,'不应把浏览器记录作为数据库来源');
    assert.equal(response.status(),200,await response.text());
    const payload=await response.json();
    const generated=new ExcelJS.Workbook();await generated.xlsx.load(Buffer.from(payload.workbook,'base64'));
    const columns=[2,3,4,5,6,7,8,9];
    const verify=(book,edited=false)=>{
      const sheet=book.worksheets[0];
      for(const [position,column] of columns.entries()) for(let row=3;row<=8;row++) assert.equal(sheet.getCell(row,column).value,source.rows[position].values[index],`${row}/${column}`);
      assert.equal(sheet.getCell('L5').value,edited ? '记录人：' : original.worksheets[0].getCell('J5').value);
      if(edited) { assert.equal(sheet.getCell('M5').value,'张三');assert.equal(sheet.getCell('N5').value,'复核：');assert.equal(sheet.getCell('P5').value,'日期：'); }
      assert.ok(sheet.model.merges.includes('F1:I1'));
      assert.ok(sheet.model.merges.includes('E2:I2'));
      assert.equal(sheet.getColumn(8).width,sheet.getColumn(2).width);
      assert.deepEqual(sheet.getCell('H4').border,sheet.getCell('B4').border);
      assert.equal(sheet.pageSetup.printArea,'A1:L9');
      assert.equal(sheet.pageSetup.orientation,'landscape');
    };
    verify(generated);
    await page.frameLocator('iframe[title="在线报表"]').locator('canvas').first().waitFor();
    await page.waitForFunction(()=>[...document.querySelectorAll('button')].some(button=>button.textContent==='导出 Excel' && !button.disabled));
    if(process.env.E2E_ARTIFACT_DIR) {
      await mkdir(process.env.E2E_ARTIFACT_DIR,{recursive:true});
      await generated.xlsx.writeFile(join(process.env.E2E_ARTIFACT_DIR,'excelize-eight-records.xlsx'));
      await page.locator('iframe[title="在线报表"]').scrollIntoViewIfNeeded();
      await page.screenshot({path:join(process.env.E2E_ARTIFACT_DIR,'excelize-eight-records.png')});
    }
    await button('保存在线报表').click({trial:true});
    const canvas=page.frameLocator('iframe[title="在线报表"]').locator('canvas[id^="univer-sheet-main-canvas"]');
    await canvas.click({position:{x:85,y:35}});
    for(let step=0;step<4;step++) await page.keyboard.press('ArrowDown');
    for(let step=0;step<12;step++) await page.keyboard.press('ArrowRight');
    await page.keyboard.press('F2');
    await page.keyboard.type('Z');await page.keyboard.press('Backspace');await page.keyboard.insertText('张三');await page.keyboard.press('Enter');
    await button('保存在线报表').click();
    await page.getByText('在线报表已保存到本机。').waitFor();
    const saved = await page.evaluate(async()=>{
      const {latestWorkbook}=await import('/src/services/onlineSnapshot.ts');
      return (await latestWorkbook()).snapshot;
    });
    const savedSheet=saved.sheets[saved.sheetOrder[0]];
    assert.equal(savedSheet.cellData[4][12].v,'张三');
    assert.equal(savedSheet.cellData[4][13].v,'复核：');
    assert.equal(savedSheet.cellData[4][15].v,'日期：');
    assert.ok(savedSheet.columnCount>14,'签字长文本后应保留可横向滚动的显示空间');
    await page.reload();await button('打开最近保存的报表').click();
    const download=page.waitForEvent('download');await button('导出 Excel').click();
    const exported=new ExcelJS.Workbook();await exported.xlsx.readFile(await (await download).path());verify(exported,true);
  } finally {await browser.close();}
});
