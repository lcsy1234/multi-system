import assert from 'node:assert/strict';
import { test } from 'node:test';
import { chromium } from 'playwright-core';
import ExcelJS from '../workbook-engine/node_modules/exceljs/excel.js';

const api = process.env.SPLIT_EDITOR_TEST_API;
test('多路径弹窗：在旧模板的工厂下添加品项，保存并重新载入', {skip:!api}, async () => {
  const browser = await chromium.launch({channel:'chrome'});
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(10000);
    const id = `path-editor-${Date.now()}`;
    const book = new ExcelJS.Workbook();
    book.addWorksheet('巡检').addRow(['模板']);
    const fields = ['factory_name','line_name','position_name'];
    const result = await page.request.post(api+'/api/report-templates',{multipart:{
      metadata:JSON.stringify({id,name:id,filename:'test.xlsx',config:{edits:{},splitFields:fields,cascadeFields:fields}}),
      file:{name:'test.xlsx',mimeType:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',buffer:Buffer.from(await book.xlsx.writeBuffer())},
    }});
    assert.equal(result.status(),200,await result.text());
    await page.route('**/api/**',async route => {
      const url = new URL(route.request().url());
      await route.fulfill({response:await route.fetch({url:api+url.pathname+url.search})});
    });
    const workbench = process.env.SPLIT_EDITOR_TEST_UI ?? 'http://127.0.0.1:5175';
    async function openEditor() {
      await page.goto(workbench+'/#online-report');
      await page.getByRole('row').filter({hasText:id}).getByRole('button',{name:'编辑',exact:true}).click();
      await page.getByRole('button',{name:'自动拆表项',exact:true}).click();
    }
    await openEditor();
    const dialog = page.getByRole('dialog',{name:'自动拆表项'});
    await dialog.getByRole('button',{name:'添加级联组'}).click();
    const selector = dialog.getByRole('searchbox',{name:'级联组 2 的字段'});
    await selector.click();
    for (const key of ['factory_name','sku_codes']) {
      await selector.fill(key);
      await dialog.getByRole('region',{name:'级联组 2'}).getByRole('button',{name:new RegExp(key+'$')}).click();
      assert.equal(await selector.inputValue(),'');
    }
    assert.equal(await dialog.getByRole('button',{name:'添加单独模板'}).count(),0);
    await dialog.getByRole('button',{name:'保存拆表字段'}).click();
    await dialog.waitFor({state:'hidden'});
    const stored = await (await page.request.get(api+'/api/report-templates/'+id)).json();
    assert.deepEqual(stored.config.splitParents,['','factory_name','line_name','factory_name']);
    await page.reload();
    await openEditor();
    assert.equal(await dialog.getByRole('radio').count(),0);
    assert.equal(stored.config.actualOnly,false);
    assert.equal(await dialog.getByRole('region').count(),2);
    assert.equal(await dialog.getByRole('region',{name:'级联组 2'}).getByRole('listitem').count(),2);
  } finally { await browser.close(); }
});
