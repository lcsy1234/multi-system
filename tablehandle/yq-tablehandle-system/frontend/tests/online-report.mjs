import assert from 'node:assert/strict';
import { test } from 'node:test';
import { join } from 'node:path';
import { mkdir } from 'node:fs/promises';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

const examples = [
  ['杀菌机无菌巡检记录（动态列） .xlsx', 'B3', 'first_exec_time', 2, 1, 6],
  ['杀菌机无菌巡检记录（变量模板） .xlsx', 'A4', 'task_name', 3, 0, 8],
  ['杀菌日点检记录表(模版).xlsx', 'A5', 'task_name', 4, 0, 2],
];
for (const [name, slot, key, row, column, merges] of examples) {
  test(`在线填报：${name}`, {skip: !process.env.INSPECTION_SAMPLE_DIR}, async () => {
    const browser = await chromium.launch({ channel: 'chrome' });
    try {
      const page = await browser.newPage({ viewport: {width:1500,height:960} });
      const base = process.env.WORKBENCH_URL || 'http://127.0.0.1:5175';
      const query = async (action, data) => (await page.request.post(`${base}/api/inspections/${action}`, {data})).json();
      const meta = await query('meta', {});
      const field = meta.fields.findIndex(item => item.key === key);
      const {rows} = await query('query', {limit:100});
      const record = rows.find(item => item.values[field]);
      assert.ok(record, '本地数据源应有可核对的记录');
      const downloads = [];
      page.on('download', item => downloads.push(item));
      if (!process.env.LIVE_SHRIMP) await page.route('**/api/inspection-mapping', route => {
        const body = route.request().postDataJSON();
        assert.ok(body.slots[slot]); assert.deepEqual(Object.keys(body).sort(), ['fields','slots']);
        return route.fulfill({json: {[slot]:key}});
      });
      await page.goto(base);
      await page.getByRole('menuitem',{name:'在线表格填报',exact:true}).click();
      await page.getByRole('button',{name:'新建模板',exact:true}).click();
      const online=page.getByRole('main').filter({has:page.getByRole('heading',{name:'在线表格填报',exact:true})});
      await online.getByRole('heading',{name:'在线表格填报',exact:true}).waitFor();
      const upload=online.getByLabel('导入 XLSX 原件');
      await page.waitForFunction(()=>document.querySelector('main input[type=file][accept=".xlsx"]:enabled')!==null);
      await upload.setInputFiles(join(process.env.INSPECTION_SAMPLE_DIR,name));
      try {await page.frameLocator('iframe[title="在线模板编辑器"]').locator('canvas').first().waitFor();}
      catch(error){throw new Error(`${error.message}; 状态：${await page.getByRole('status').allTextContents()}; 模板：${await page.locator('summary').allTextContents()}`);}
      await page.getByRole('button',{name:'绑定变量',exact:true}).click();
      if(name.includes('变量模板')) {
        await page.getByLabel('明细起始行').fill('4');await page.getByLabel('明细结束行').fill('4');
        await page.getByRole('button',{name:'采用明细区'}).click();
      }
      await page.getByRole('button',{name:'小虾米匹配变量'}).click();
      await page.getByRole('button',{name:/采用 \d+ 项映射/}).click({timeout:90000});
      if(process.env.LIVE_SHRIMP) {
        await online.getByRole('button',{name:`编辑 ${slot}`,exact:true}).click();
        const fieldPicker=online.getByRole('combobox',{name:'绑定来源字段'});
        await fieldPicker.fill(key);await fieldPicker.press('Enter');
        await online.getByRole('button',{name:'确认字段绑定'}).click();
      }
      await page.getByText('查看 ADS 字段和样例值').click();
      await page.getByRole('row').filter({has:page.getByText('task_code',{exact:true})}).getByRole('button',{name:'加入筛选'}).click();
      const filter = page.getByLabel('筛选值 1',{exact:true});
      await filter.fill('not-a-task-code');
      await page.getByRole('button',{name:'保存模板',exact:true}).click();
      await page.getByText('没有符合筛选条件的记录，请调整筛选条件。').waitFor();
      const generate = page.getByRole('button',{name:'生成本次报表'});
      assert.ok(await generate.isDisabled());
      await filter.fill(record.code);
      await page.getByText(/命中 1 条。/).first().waitFor();
      const backendGeneration = name.includes('动态列') ? page.waitForResponse(response => response.url().endsWith('/api/column-reports')) : undefined;
      await generate.click();
      if (backendGeneration) {
        const response = await backendGeneration;
        assert.equal(response.status(), 200, await response.text());
        const generated = await response.json();
        const workbook = new ExcelJS.Workbook();
        await workbook.xlsx.load(Buffer.from(generated.workbook, 'base64'));
        assert.equal(String(workbook.worksheets[0].getCell(row+1,column+1).value),record.values[field]);
        assert.equal(workbook.worksheets[0].model.merges.length,merges);
      }
      const ledger=page.locator('details').filter({has:page.getByText('核对回填明细（1 条）',{exact:true})});
      await ledger.locator('summary').click();assert.ok((await ledger.locator('tbody').innerText()).includes(record.values[field]));
      await page.getByRole('button',{name:'保存在线报表'}).click();
      await page.getByText('在线报表已保存到本机。').waitFor();
      if (process.env.E2E_ARTIFACT_DIR && name.includes('动态列')) {
        await mkdir(process.env.E2E_ARTIFACT_DIR, {recursive:true});
        await page.locator('iframe[title="在线报表"]').scrollIntoViewIfNeeded();
        await page.screenshot({path:join(process.env.E2E_ARTIFACT_DIR,'excelize-dynamic-columns.png')});
      }
      const saved = await page.evaluate(async () => {
        const {latestWorkbook} = await import('/src/services/onlineSnapshot.ts');
        return (await latestWorkbook()).snapshot;
      });
      const sheet = saved.sheets[saved.sheetOrder[0]];
      assert.equal(sheet.mergeData.length,merges);
      assert.equal(String(sheet.cellData[row][column].v),record.values[field]);
      if (name.includes('日点检')) assert.ok(saved.resources.some(resource => resource.data.includes('data:image/png')));
      await page.reload(); await page.getByRole('button',{name:'打开最近保存的报表'}).click();
      await page.frameLocator('iframe[title="在线报表"]').locator('canvas').first().waitFor();
      assert.deepEqual(downloads,[]);
      if(name.includes('变量模板')) {
        const grid=page.frameLocator('iframe[title="在线报表"]').locator('canvas[id^="univer-sheet-main-canvas"]');
        await grid.dblclick({position:{x:85,y:35}});
        await page.keyboard.press('End');await page.keyboard.insertText('导出校验');await page.keyboard.press('Enter');
      }
      const downloaded=page.waitForEvent('download');
      await page.getByRole('button',{name:'导出 Excel'}).click();
      const result=await downloaded;assert.match(result.suggestedFilename(),/\.xlsx$/i);
      const excel=new ExcelJS.Workbook();await excel.xlsx.readFile(await result.path());
      const exported=excel.worksheets[0];assert.equal(String(exported.getCell(row+1,column+1).value),record.values[field]);
      assert.equal(exported.model.merges.length,merges);
      if(name.includes('变量模板')) assert.ok(exported.getSheetValues().flat().some(value=>typeof value==='string' && value.includes('导出校验')));
      if(name.includes('日点检')) assert.equal(exported.getImages().length,1);
    } finally { await browser.close(); }
  });
}
