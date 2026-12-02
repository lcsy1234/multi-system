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
    await page.goto(`${base}/#online-report`);
    await page.waitForFunction(()=>document.querySelector('main input[type=file][accept=".xlsx"]:enabled'));
    await page.getByLabel('导入 XLSX 原件').setInputFiles(path);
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
    const columns=[2,3,4,5,6,7,11,12];
    const verify=book=>{
      const sheet=book.worksheets[0];
      for(const [position,column] of columns.entries()) for(let row=3;row<=8;row++) assert.equal(sheet.getCell(row,column).value,source.rows[position].values[index],`${row}/${column}`);
      assert.equal(sheet.getCell('J5').value,original.worksheets[0].getCell('J5').value);
      for (const column of [8,9]) for(let row=3;row<=8;row++) assert.ok(!sheet.getCell(row,column).value,'原模板区域外空白列不应出现重复记录');
      assert.deepEqual(sheet.model.merges.sort(),original.worksheets[0].model.merges.sort());
      assert.equal(sheet.getColumn(11).width,sheet.getColumn(2).width);
      assert.deepEqual(sheet.getCell('K4').border,sheet.getCell('B4').border);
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
    const download=page.waitForEvent('download');await button('导出 Excel').click();
    const exported=new ExcelJS.Workbook();await exported.xlsx.readFile(await (await download).path());verify(exported);
  } finally {await browser.close();}
});
