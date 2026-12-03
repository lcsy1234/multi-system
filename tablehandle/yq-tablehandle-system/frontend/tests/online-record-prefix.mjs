import assert from 'node:assert/strict';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

test('动态列从 168 条中默认截取 100 条，自定义跨页条数后导出对应记录', async () => {
  const browser = await chromium.launch({channel:'chrome'});
  try {
    const page = await browser.newPage();
    const records = Array.from({length:168}, (_, index) => ({code:`R${index+1}`,values:[`记录${index+1}`]}));
    await page.route('**/api/inspections/*', route => {
      const {limit=20,offset=0} = route.request().postDataJSON();
      const endpoint = route.request().url().split('/').pop();
      const result = endpoint==='meta' ? {id:'source',name:'巡检',fields:[{key:'exec_value',label:'实际值'}],count:168} : endpoint==='choices' ? {} : {count:168,rows:records.slice(offset,offset+limit)};
      return route.fulfill({json:result});
    });
    const template = new ExcelJS.Workbook();
    template.addWorksheet('巡检').addRows([['项目明细','{明细.执行时间变量}'],['{明细.实际值变量}']]);
    await page.goto(process.env.WORKBENCH_URL || 'http://127.0.0.1:5175');
    await page.getByRole('menuitem',{name:'在线表格填报',exact:true}).click();
    await page.getByRole('button',{name:'新建模板',exact:true}).click();
    await page.waitForFunction(()=>document.querySelector('main input[type=file][accept=".xlsx"]:enabled')!==null);
    await page.getByLabel('导入 XLSX 原件').setInputFiles({name:'巡检.xlsx',mimeType:'application/octet-stream',buffer:Buffer.from(await template.xlsx.writeBuffer())});
    await page.getByRole('button',{name:'绑定变量',exact:true}).click();
    await page.getByRole('button',{name:'编辑 A2',exact:true}).click();
    const field = page.getByRole('combobox',{name:'绑定来源字段'});
    await field.fill('exec_value'); await field.press('Enter');
    await page.getByRole('button',{name:'确认字段绑定'}).click();
    await page.getByRole('button',{name:'保存模板',exact:true}).click();
    const generated = count => page.waitForResponse(response => response.url().endsWith('/api/column-reports') &&
      response.ok() && response.request().postDataJSON()?.take === count);
    const initial = generated(100);
    await page.getByRole('button',{name:'固定筛选',exact:true}).click();
    await initial;
    const take = page.getByLabel('本次截取条数',{exact:true});
    assert.equal(await take.inputValue(),'100');
    assert.equal(await page.getByLabel('预览记录',{exact:true}).count(), 0);
    for (const requested of [5,123,200]) {
      const actual = Math.min(requested,168);
      const result = generated(actual);
      await take.fill(String(requested)); await take.press('Tab');
      const workbook = new ExcelJS.Workbook();
      await workbook.xlsx.load(Buffer.from((await (await result).json()).workbook, 'base64'));
      assert.deepEqual(workbook.worksheets[0].getRow(2).values.slice(2), records.slice(0,actual).map(record => record.values[0]));
      const panel = page.getByRole('region', { name: '生成的完整报表' });
      await panel.locator('iframe[title="模板原件"], iframe[title="在线报表"]').waitFor();
      assert.equal(await panel.locator('summary').count(), 0);
      if (requested===123) {
        await page.getByRole('button',{name:'采用本次结果'}).click();
        const download = page.waitForEvent('download');
        await page.getByRole('button',{name:'导出 Excel'}).click();
        const excel = new ExcelJS.Workbook(); await excel.xlsx.readFile(await (await download).path());
        const values = excel.worksheets[0].getRow(2).values.slice(2);
        assert.deepEqual(values,records.slice(0,actual).map(record=>record.values[0]));
      }
    }
  } finally { await browser.close(); }
});
